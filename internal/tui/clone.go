package tui

import (
	"fmt"
	"strings"
	"sync"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Audacious-Pixel/cute-git/internal/git"
)

type cloneStep int

const (
	cloneInput cloneStep = iota
	cloneTargetInput
	cloneRunning
	cloneDone
)

type cloneJob struct {
	url    string
	status string // pending, cloning, done, error
	output string
}

type cloneDoneMsg struct {
	idx     int
	output  string
	success bool
}

type ClonePage struct {
	parent *Model
	w, h   int
	mode   Mode
	log    *Log

	step     cloneStep
	urls     textarea.Model
	target   string
	jobs     []cloneJob
	mu       sync.Mutex
	finished int

	preview *previewState
}

func NewClonePage(parent *Model) *ClonePage {
	ta := textarea.New()
	ta.Placeholder = "git@github.com:user/repo.git\nhttps://github.com/user/other.git"
	ta.SetWidth(60)
	ta.SetHeight(8)
	ta.Focus()
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle().Background(ColorPanel)
	ta.FocusedStyle.Prompt = lipgloss.NewStyle().Foreground(ColorPink)
	ta.FocusedStyle.Text = lipgloss.NewStyle().Foreground(ColorFG)

	return &ClonePage{
		parent: parent,
		log:    NewLog(),
		urls:   ta,
		target: ".",
	}
}

func (p *ClonePage) Init() tea.Cmd     { return nil }
func (p *ClonePage) Title() string     { return "clone repos" }
func (p *ClonePage) SetSize(w, h int)  { p.w, p.h = w, h; p.urls.SetWidth(w/2 - 6) }
func (p *ClonePage) SetMode(m Mode)    { p.mode = m }

func (p *ClonePage) ShortHelp() string {
	if p.preview != nil {
		return previewHelp()
	}
	switch p.step {
	case cloneInput:
		return KeyStyle.Render("ctrl+d") + " continue · " + KeyStyle.Render("esc") + " back"
	case cloneTargetInput:
		return KeyStyle.Render("enter") + " " + p.modeVerb() + " · " + KeyStyle.Render("esc") + " back"
	case cloneRunning:
		return KeyStyle.Render("esc") + " back"
	case cloneDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("esc") + " back"
}

func (p *ClonePage) modeVerb() string {
	if p.mode == ModeCopy {
		return "show command"
	}
	return "clone"
}

func (p *ClonePage) parseURLs() []string {
	var out []string
	for _, l := range strings.Split(p.urls.Value(), "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (p *ClonePage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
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
			if p.step == cloneInput {
				return p, func() tea.Msg { return goBackMsg{} }
			}
			if p.step == cloneDone {
				return p, func() tea.Msg { return goBackMsg{} }
			}
			p.step = cloneInput
			return p, nil
		}
		switch p.step {
		case cloneInput:
			if key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+d"))) {
				if len(p.parseURLs()) == 0 {
					return p, nil
				}
				p.step = cloneTargetInput
				return p, nil
			}
			var cmd tea.Cmd
			p.urls, cmd = p.urls.Update(msg)
			return p, cmd
		case cloneTargetInput:
			if key.Matches(msg, kEnter) {
				if p.target == "" {
					p.target = "."
				}
				if p.mode == ModeCopy {
					return p, nil
				}
				if p.mode == ModeSeeRun {
					urls := p.parseURLs()
					cmds := make([][]string, 0, len(urls))
					for _, u := range urls {
						if p.target != "" && p.target != "." {
							cmds = append(cmds, []string{"git", "clone", u, p.target})
						} else {
							cmds = append(cmds, []string{"git", "clone", u})
						}
					}
					p.preview = &previewState{cmd: git.JoinCmds(cmds), exec: p.startClones}
					return p, nil
				}
				return p.startClones()
			}
			switch msg.Type {
			case tea.KeyBackspace:
				if len(p.target) > 0 {
					p.target = p.target[:len(p.target)-1]
				}
			case tea.KeyRunes, tea.KeySpace:
				p.target += string(msg.Runes)
			}
			return p, nil
		case cloneDone:
			if key.Matches(msg, kEnter) {
				return p, func() tea.Msg { return goBackMsg{} }
			}
		}
	case cloneDoneMsg:
		p.mu.Lock()
		if msg.success {
			p.jobs[msg.idx].status = "done"
		} else {
			p.jobs[msg.idx].status = "error"
		}
		p.jobs[msg.idx].output = msg.output
		p.finished++
		done := p.finished
		p.mu.Unlock()
		if msg.success {
			p.log.Append(LogSuccess, "cloned "+p.jobs[msg.idx].url)
		} else {
			p.log.Append(LogError, "failed "+p.jobs[msg.idx].url+": "+strings.TrimSpace(msg.output))
		}
		if done >= len(p.jobs) {
			p.step = cloneDone
		}
		return p, nil
	}
	return p, nil
}

func (p *ClonePage) startClones() (Page, tea.Cmd) {
	urls := p.parseURLs()
	p.jobs = make([]cloneJob, len(urls))
	for i, u := range urls {
		p.jobs[i] = cloneJob{url: u, status: "cloning"}
	}
	p.step = cloneRunning
	p.log.Clear()
	cmds := make([]tea.Cmd, len(urls))
	for i, u := range urls {
		idx := i
		url := u
		dir := p.target
		cmds[i] = func() tea.Msg {
			args := []string{"clone", url}
			if dir != "" && dir != "." {
				args = []string{"clone", url, dir}
			}
			r := git.Run(args...)
			return cloneDoneMsg{idx: idx, output: r.Output, success: r.OK()}
		}
		p.log.Append(LogStep, "cloning "+url)
	}
	return p, tea.Batch(cmds...)
}

func (p *ClonePage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *ClonePage) renderLeft() string {
	if p.preview != nil {
		return renderPreview(p.preview, p.w/2-4)
	}
	switch p.step {
	case cloneInput:
		return LabelStyle.Render("Paste URLs (one per line)") + "\n" +
			p.urls.View() + "\n\n" +
			SubtleStyle.Render("press ctrl+d to continue")
	case cloneTargetInput:
		urls := p.parseURLs()
		summary := summaryBox("URLs", urlsToKVs(urls))
		if p.mode == ModeCopy {
			cmds := make([][]string, 0, len(urls))
			for _, u := range urls {
				if p.target != "" && p.target != "." {
					cmds = append(cmds, []string{"git", "clone", u, p.target})
				} else {
					cmds = append(cmds, []string{"git", "clone", u})
				}
			}
			return summary + "\n\n" +
				LabelStyle.Render("Target dir: ") + p.target + "\n\n" +
				renderCodeBlockMulti("Run:", git.JoinCmds(cmds), p.w/2-4)
		}
		return summary + "\n\n" +
			LabelStyle.Render("Target dir (blank or '.' for cwd):") + "\n" +
			lipgloss.NewStyle().Foreground(ColorPink).Render("› ") +
			lipgloss.NewStyle().Foreground(ColorFG).Render(p.target+"_")
	case cloneRunning, cloneDone:
		var lines []string
		lines = append(lines, LabelStyle.Render("Clone status"))
		for _, j := range p.jobs {
			var badge string
			switch j.status {
			case "cloning":
				badge = WarnStyle.Render("⟳")
			case "done":
				badge = SuccessStyle.Render("✓")
			case "error":
				badge = ErrorStyle.Render("✗")
			default:
				badge = SubtleStyle.Render("·")
			}
			lines = append(lines, fmt.Sprintf("  %s %s", badge, j.url))
		}
		if p.step == cloneDone {
			lines = append(lines, "", SuccessStyle.Render("All clones finished."))
		}
		return strings.Join(lines, "\n")
	}
	return ""
}

func urlsToKVs(urls []string) []kv {
	out := make([]kv, len(urls))
	for i, u := range urls {
		out[i] = kv{fmt.Sprintf("%d", i+1), u}
	}
	return out
}
