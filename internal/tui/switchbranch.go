package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Audacious-Pixel/cute-git/internal/git"
)

type swStep int

const (
	swLoading swStep = iota
	swList
	swDirtyChoice
	swRunning
	swDone
)

const (
	swExecStash = iota + 1
	swExecSwitch
	swExecSwitchCreate
)

type swBranch struct {
	name     string
	remote   bool
	current  bool
	display  string
}

type swFetchedMsg struct {
	branches []swBranch
	err      error
}

func fetchBranches() tea.Cmd {
	return func() tea.Msg {
		// run fetch first
		git.Run("fetch", "origin")
		locals, err := git.LocalBranches()
		if err != nil {
			return swFetchedMsg{err: err}
		}
		remotes, _ := git.RemoteBranches()
		cur, _ := git.CurrentBranch()
		out := make([]swBranch, 0, len(locals)+len(remotes))
		for _, l := range locals {
			b := swBranch{name: l}
			if l == cur {
				b.current = true
				b.display = SuccessStyle.Render("● ") + BranchStyle.Render(l) + SubtleStyle.Render(" (current)")
			} else {
				b.display = "  " + l
			}
			out = append(out, b)
		}
		for _, r := range remotes {
			if strings.HasSuffix(r, "/HEAD") {
				continue
			}
			out = append(out, swBranch{
				name:    r,
				remote:  true,
				display: SubtleStyle.Render("⌂ ") + lipgloss.NewStyle().Foreground(ColorCyan).Render(r),
			})
		}
		return swFetchedMsg{branches: out}
	}
}

type SwitchPage struct {
	parent    *Model
	w, h      int
	mode      Mode
	log       *Log
	step      swStep
	branches  []swBranch
	cursor    int
	target    swBranch
	createNew bool // when switching from remote, create local
	stashCur  int
	stashOpts []string
	stashed   bool // true after we stashed and should pop
	popAfter  bool // true if the user chose stash+pop
	willStash bool // true if the plan starts with a stash push

	preview *previewState
}

func NewSwitchPage(parent *Model) *SwitchPage {
	return &SwitchPage{
		parent:    parent,
		log:       NewLog(),
		step:      swLoading,
		stashOpts: []string{"stash, switch, then pop", "stash and switch (no pop)", "abort"},
	}
}

func (p *SwitchPage) Init() tea.Cmd     { return fetchBranches() }
func (p *SwitchPage) Title() string     { return "switch branch" }
func (p *SwitchPage) SetSize(w, h int)  { p.w, p.h = w, h }
func (p *SwitchPage) SetMode(m Mode)    { p.mode = m }

func (p *SwitchPage) ShortHelp() string {
	if p.preview != nil {
		return previewHelp()
	}
	switch p.step {
	case swList:
		base := KeyStyle.Render("↑/↓") + " choose · " + KeyStyle.Render("enter") + " switch · " +
			KeyStyle.Render("c") + " create-from-remote · " + KeyStyle.Render("esc") + " back"
		return base + " · " + KeyStyle.Render("tab") + " switch mode"
	case swDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("esc") + " back"
}

func (p *SwitchPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case swFetchedMsg:
		if msg.err != nil {
			p.log.Append(LogError, msg.err.Error())
			p.step = swDone
			return p, nil
		}
		p.branches = msg.branches
		p.step = swList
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
			if p.step == swList || p.step == swDone {
				return p, func() tea.Msg { return goBackMsg{} }
			}
			p.step = swList
			return p, nil
		}
		switch p.step {
		case swList:
			return p.updateList(msg)
		case swDirtyChoice:
			return p.updateDirty(msg)
		case swDone:
			if key.Matches(msg, kEnter) {
				return p, func() tea.Msg { return goBackMsg{} }
			}
		}
	case runStepMsg:
		return p.handleResult(msg)
	}
	return p, nil
}

func (p *SwitchPage) updateList(msg tea.KeyMsg) (Page, tea.Cmd) {
	switch {
	case key.Matches(msg, kUp):
		if p.cursor > 0 {
			p.cursor--
		}
	case key.Matches(msg, kDown):
		if p.cursor < len(p.branches)-1 {
			p.cursor++
		}
	case key.Matches(msg, kEnter):
		if len(p.branches) == 0 {
			return p, nil
		}
		p.target = p.branches[p.cursor]
		if p.target.current {
			return p, nil
		}
		p.createNew = false
		return p.beginSwitch()
	case key.Matches(msg, key.NewBinding(key.WithKeys("c"))):
		if len(p.branches) == 0 {
			return p, nil
		}
		p.target = p.branches[p.cursor]
		if !p.target.remote {
			return p, nil
		}
		p.createNew = true
		return p.beginSwitch()
	}
	return p, nil
}

func (p *SwitchPage) updateDirty(msg tea.KeyMsg) (Page, tea.Cmd) {
	switch {
	case key.Matches(msg, kUp):
		if p.stashCur > 0 {
			p.stashCur--
		}
	case key.Matches(msg, kDown):
		if p.stashCur < len(p.stashOpts)-1 {
			p.stashCur++
		}
	case key.Matches(msg, kEnter):
		if p.stashCur == 2 {
			p.step = swList
			return p, nil
		}
		p.popAfter = p.stashCur == 0
		p.willStash = true
		return p.maybePreviewThenStart()
	}
	return p, nil
}

func (p *SwitchPage) beginSwitch() (Page, tea.Cmd) {
	dirty, _ := git.IsDirty()
	if p.mode == ModeCopy {
		p.step = swRunning // reuse to display
		return p, nil
	}
	if dirty {
		p.step = swDirtyChoice
		return p, nil
	}
	p.willStash = false
	p.popAfter = false
	return p.maybePreviewThenStart()
}

func (p *SwitchPage) plan() []string {
	var out []string
	if p.willStash {
		out = append(out, `git stash push -m "cute-git auto-stash"`)
	}
	if p.createNew {
		local := strings.TrimPrefix(p.target.name, "origin/")
		out = append(out, "git switch -c "+local+" --track "+p.target.name)
	} else {
		tgt := p.target.name
		if p.target.remote {
			tgt = strings.TrimPrefix(p.target.name, "origin/")
		}
		out = append(out, "git switch "+tgt)
	}
	if p.popAfter {
		out = append(out, "git stash pop")
	}
	return out
}

func (p *SwitchPage) maybePreviewThenStart() (Page, tea.Cmd) {
	if p.mode == ModeSeeRun {
		p.preview = &previewState{
			cmd:  strings.Join(p.plan(), " && \\\n"),
			exec: p.startChain,
		}
		return p, nil
	}
	return p.startChain()
}

func (p *SwitchPage) startChain() (Page, tea.Cmd) {
	if p.willStash {
		p.step = swRunning
		p.log.Clear()
		p.log.Append(LogStep, `git stash push -m "cute-git auto-stash"`)
		return p, runGit(swExecStash, "stash", "push", "-m", "cute-git auto-stash")
	}
	return p.startSwitch()
}

func (p *SwitchPage) startSwitch() (Page, tea.Cmd) {
	p.step = swRunning
	p.log.Clear()
	if p.createNew {
		local := strings.TrimPrefix(p.target.name, "origin/")
		p.log.Append(LogStep, "git switch -c "+local+" --track "+p.target.name)
		return p, runGit(swExecSwitchCreate, "switch", "-c", local, "--track", p.target.name)
	}
	tgt := p.target.name
	if p.target.remote {
		tgt = strings.TrimPrefix(p.target.name, "origin/")
	}
	p.log.Append(LogStep, "git switch "+tgt)
	return p, runGit(swExecSwitch, "switch", tgt)
}

func (p *SwitchPage) handleResult(msg runStepMsg) (Page, tea.Cmd) {
	r := msg.result
	p.log.Append(LogOutput, trimOut(r.Output))
	if !r.OK() {
		p.log.Append(LogError, "step failed")
		p.step = swDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	}
	switch msg.stepID {
	case swExecStash:
		p.log.Append(LogSuccess, "stashed")
		p.stashed = true
		return p.startSwitch()
	case swExecSwitch, swExecSwitchCreate:
		p.log.Append(LogSuccess, "switched")
		if p.stashed && p.popAfter {
			p.log.Append(LogStep, "git stash pop")
			return p, runGit(swExecStash+99, "stash", "pop")
		}
		p.step = swDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	case swExecStash + 99:
		p.log.Append(LogSuccess, "stash popped")
		p.step = swDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	}
	return p, nil
}

func (p *SwitchPage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *SwitchPage) renderLeft() string {
	if p.preview != nil {
		return renderPreview(p.preview, p.w/2-4)
	}
	switch p.step {
	case swLoading:
		return InfoStyle.Render("Fetching branches…")
	case swList:
		var b strings.Builder
		b.WriteString(LabelStyle.Render("Branches"))
		b.WriteString("\n")
		max := p.h - 10
		if max < 5 {
			max = 5
		}
		start := 0
		if p.cursor >= max {
			start = p.cursor - max + 1
		}
		end := start + max
		if end > len(p.branches) {
			end = len(p.branches)
		}
		for i := start; i < end; i++ {
			marker := "  "
			if i == p.cursor {
				marker = lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("▸ ")
			}
			b.WriteString(marker + p.branches[i].display + "\n")
		}
		if p.mode == ModeCopy && len(p.branches) > 0 {
			tgt := p.branches[p.cursor]
			name := tgt.name
			if tgt.remote {
				name = strings.TrimPrefix(name, "origin/")
			}
			b.WriteString("\n")
			b.WriteString(renderCodeBlockMulti("Run:", "git switch "+name, p.w/2-4))
		}
		return b.String()
	case swDirtyChoice:
		header := LabelStyle.Render("Worktree is dirty") + "\n" +
			SubtleStyle.Render("How should we handle uncommitted changes before switching?") + "\n\n"
		return header + renderChoice("Choose:", p.stashOpts, p.stashCur)
	case swRunning:
		if p.mode == ModeCopy {
			tgt := p.target.name
			if p.target.remote {
				tgt = strings.TrimPrefix(p.target.name, "origin/")
			}
			cmd := "git switch " + tgt
			if p.createNew {
				cmd = "git switch -c " + tgt + " --track " + p.target.name
			}
			return renderCodeBlockMulti("Switch command:", cmd, p.w/2-4)
		}
		return InfoStyle.Render("Switching…")
	case swDone:
		return SuccessStyle.Render("Done.")
	}
	return ""
}
