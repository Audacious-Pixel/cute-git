package tui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type UpstreamPage struct {
	parent *Model
	mode   Mode
	w, h   int
	log    *Log
	branch string
	ran    bool
}

func NewUpstreamPage(parent *Model) *UpstreamPage {
	branch := parent.repo.Branch
	if branch == "" {
		branch = "HEAD"
	}
	return &UpstreamPage{parent: parent, log: NewLog(), branch: branch}
}

func (p *UpstreamPage) Init() tea.Cmd     { return nil }
func (p *UpstreamPage) Title() string     { return "fix upstream" }
func (p *UpstreamPage) SetSize(w, h int)  { p.w, p.h = w, h }
func (p *UpstreamPage) SetMode(m Mode)    { p.mode = m }

func (p *UpstreamPage) ShortHelp() string {
	if p.mode == ModeCopy {
		return KeyStyle.Render("esc") + " back · " + KeyStyle.Render("tab") + " switch to run"
	}
	return KeyStyle.Render("enter") + " run · " +
		KeyStyle.Render("esc") + " back · " +
		KeyStyle.Render("tab") + " switch to copy"
}

func (p *UpstreamPage) command() []string {
	return []string{"git", "push", "-u", "origin", p.branch}
}

func (p *UpstreamPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, kEsc) {
			return p, func() tea.Msg { return goBackMsg{} }
		}
		if key.Matches(msg, kEnter) {
			if p.mode == ModeCopy || p.ran {
				return p, nil
			}
			p.ran = true
			p.log.Append(LogStep, "git push -u origin "+p.branch)
			return p, runGit(0, "push", "-u", "origin", p.branch)
		}
	case runStepMsg:
		out := trimOut(msg.result.Output)
		if msg.result.OK() {
			p.log.Append(LogOutput, out)
			p.log.Append(LogSuccess, "upstream set")
			return p, func() tea.Msg { return refreshRepoMsg{} }
		}
		p.log.Append(LogOutput, out)
		p.log.Append(LogError, "failed to set upstream")
	}
	return p, nil
}

func (p *UpstreamPage) View() string {
	var content string
	if p.mode == ModeCopy {
		content = renderCodeBlockMulti("Command to set upstream:", "git push -u origin "+p.branch, p.w/2-4)
	} else {
		intro := lipgloss.NewStyle().Foreground(ColorFG).Render(
			"Press " + KeyStyle.Render("enter") + " to run: ") +
			lipgloss.NewStyle().Foreground(ColorCyan).Render("git push -u origin "+p.branch)
		content = intro
	}
	left := PanelStyle.Width(p.w/2 - 2).Render(content)
	right := p.log.Render(p.w/2-2, p.h)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}
