package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Audacious-Pixel/cute-git/internal/git"
)

type nstStep int

const (
	nstLoading nstStep = iota
	nstList
	nstRunning
	nstDone
)

type nstScanMsg struct {
	dirs []string
	err  error
}

type nstStepMsg struct {
	idx int
	op  string // rm or add
	out string
	ok  bool
}

type NestedPage struct {
	parent   *Model
	w, h     int
	mode     Mode
	log      *Log
	step     nstStep
	dirs     []string
	selected map[int]bool
	cursor   int
	done     int
	total    int

	preview *previewState
}

func NewNestedPage(parent *Model) *NestedPage {
	return &NestedPage{
		parent:   parent,
		log:      NewLog(),
		selected: map[int]bool{},
	}
}

func (p *NestedPage) Init() tea.Cmd {
	return func() tea.Msg {
		root, err := git.RepoRoot()
		if err != nil {
			return nstScanMsg{err: err}
		}
		dirs, err := git.FindNestedGits(root)
		return nstScanMsg{dirs: dirs, err: err}
	}
}

func (p *NestedPage) Title() string     { return "fix nested .git" }
func (p *NestedPage) SetSize(w, h int)  { p.w, p.h = w, h }
func (p *NestedPage) SetMode(m Mode)    { p.mode = m }

func (p *NestedPage) ShortHelp() string {
	if p.preview != nil {
		return previewHelp()
	}
	switch p.step {
	case nstList:
		base := KeyStyle.Render("space") + " toggle · " + KeyStyle.Render("a") + " all · " + KeyStyle.Render("enter") + " " + p.modeVerb() + " · " + KeyStyle.Render("esc") + " back"
		return base
	case nstDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("esc") + " back"
}

func (p *NestedPage) modeVerb() string {
	if p.mode == ModeCopy {
		return "show command"
	}
	return "remove"
}

func (p *NestedPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case nstScanMsg:
		if msg.err != nil {
			p.log.Append(LogError, msg.err.Error())
			p.step = nstDone
			return p, nil
		}
		p.dirs = msg.dirs
		p.step = nstList
		if len(p.dirs) == 0 {
			p.log.Append(LogInfo, "no nested .git folders found")
		}
		return p, nil
	case tea.KeyMsg:
		if p.preview != nil {
			if key.Matches(msg, kEsc) {
				p.preview = nil
				return p, nil
			}
			if key.Matches(msg, kEnter) {
				exec := p.preview.exec
				p.preview = nil
				return exec()
			}
			return p, nil
		}
		if key.Matches(msg, kEsc) {
			return p, func() tea.Msg { return goBackMsg{} }
		}
		switch p.step {
		case nstList:
			return p.updateList(msg)
		case nstDone:
			if key.Matches(msg, kEnter) {
				return p, func() tea.Msg { return goBackMsg{} }
			}
		}
	case nstStepMsg:
		if msg.ok {
			p.log.Append(LogSuccess, fmt.Sprintf("%s %s", msg.op, p.dirs[msg.idx]))
		} else {
			p.log.Append(LogError, fmt.Sprintf("%s %s: %s", msg.op, p.dirs[msg.idx], strings.TrimSpace(msg.out)))
		}
		p.done++
		if p.done >= p.total {
			p.step = nstDone
			return p, func() tea.Msg { return refreshRepoMsg{} }
		}
	}
	return p, nil
}

func (p *NestedPage) updateList(msg tea.KeyMsg) (Page, tea.Cmd) {
	switch {
	case key.Matches(msg, kUp):
		if p.cursor > 0 {
			p.cursor--
		}
	case key.Matches(msg, kDown):
		if p.cursor < len(p.dirs)-1 {
			p.cursor++
		}
	case key.Matches(msg, kSpace):
		p.selected[p.cursor] = !p.selected[p.cursor]
	case key.Matches(msg, key.NewBinding(key.WithKeys("a"))):
		allOn := len(p.selected) == len(p.dirs)
		p.selected = map[int]bool{}
		if !allOn {
			for i := range p.dirs {
				p.selected[i] = true
			}
		}
	case key.Matches(msg, kEnter):
		if p.mode == ModeCopy {
			return p, nil
		}
		picked := p.pickedIndices()
		if len(picked) == 0 {
			return p, nil
		}
		var cmdLines []string
		for _, idx := range picked {
			cmdLines = append(cmdLines, "rm -rf "+p.dirs[idx]+"/.git && git add "+p.dirs[idx])
		}
		cmdStr := strings.Join(cmdLines, "\n")
		exec := func() (Page, tea.Cmd) {
			p.step = nstRunning
			p.total = len(picked) * 2 // rm + add per dir
			p.log.Clear()
			cmds := make([]tea.Cmd, 0, len(picked)*2)
			for _, idx := range picked {
				d := p.dirs[idx]
				i := idx
				cmds = append(cmds, func() tea.Msg {
					r := git.RunRaw("rm", "-rf", d+"/.git")
					return nstStepMsg{idx: i, op: "rm", out: r.Output, ok: r.OK()}
				})
				cmds = append(cmds, func() tea.Msg {
					r := git.Run("add", d)
					return nstStepMsg{idx: i, op: "git add", out: r.Output, ok: r.OK()}
				})
				p.log.Append(LogStep, "rm -rf "+d+"/.git && git add "+d)
			}
			return p, tea.Sequence(cmds...)
		}
		if p.mode == ModeSeeRun {
			p.preview = &previewState{cmd: cmdStr, exec: exec}
			return p, nil
		}
		return exec()
	}
	return p, nil
}

func (p *NestedPage) pickedIndices() []int {
	var out []int
	for i := range p.dirs {
		if p.selected[i] {
			out = append(out, i)
		}
	}
	return out
}

func (p *NestedPage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *NestedPage) renderLeft() string {
	if p.preview != nil {
		return renderPreview(p.preview, p.w/2-4)
	}
	switch p.step {
	case nstLoading:
		return InfoStyle.Render("Scanning for nested .git directories…")
	case nstList:
		var b strings.Builder
		b.WriteString(LabelStyle.Render("Nested .git folders"))
		b.WriteString("\n")
		if len(p.dirs) == 0 {
			b.WriteString(SubtleStyle.Render("  (none found — your repo is clean)"))
			return b.String()
		}
		for i, d := range p.dirs {
			marker := "  "
			style := UnselectedItemStyle
			if i == p.cursor {
				marker = lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("▸ ")
				style = SelectedItemStyle
			}
			check := SubtleStyle.Render("[ ]")
			if p.selected[i] {
				check = SuccessStyle.Render("[x]")
			}
			b.WriteString(fmt.Sprintf("%s%s %s\n", marker, check, style.Render(displayPath(d))))
		}
		b.WriteString("\n" + SubtleStyle.Render("space=toggle a=all enter="+p.modeVerb()))
		if p.mode == ModeCopy && len(p.pickedIndices()) > 0 {
			var cmds []string
			for _, idx := range p.pickedIndices() {
				d := p.dirs[idx]
				cmds = append(cmds, "rm -rf "+d+"/.git && git add "+d)
			}
			b.WriteString("\n\n" + renderCodeBlockMulti("Run:", strings.Join(cmds, " && "), p.w/2-4))
		}
		return b.String()
	case nstRunning:
		return InfoStyle.Render(fmt.Sprintf("Cleaning… (%d/%d)", p.done, p.total))
	case nstDone:
		return SuccessStyle.Render("Done.")
	}
	return ""
}
