package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Audacious-Pixel/cute-git/internal/git"
)

type stashStep int

const (
	stashMenu stashStep = iota
	stashPushInput
	stashListView
	stashConfirmDrop
	stashRunning
	stashDone
)

const (
	stExecPush = iota + 1
	stExecPop
	stExecApply
	stExecDrop
)

type StashPage struct {
	parent *Model
	w, h   int
	mode   Mode
	log    *Log
	step   stashStep

	menuCur  int
	menuOpts []string

	pushInput textinput.Model

	stashes  []git.Stash
	listCur  int
	action   string // pop, apply, drop
}

func NewStashPage(parent *Model) *StashPage {
	p := &StashPage{
		parent:   parent,
		log:      NewLog(),
		menuOpts: []string{"Stash current changes", "List & manage stashes"},
	}
	p.pushInput = newInput("optional message", "")
	return p
}

func (p *StashPage) Init() tea.Cmd     { return nil }
func (p *StashPage) Title() string     { return "stash" }
func (p *StashPage) SetSize(w, h int)  { p.w, p.h = w, h }
func (p *StashPage) SetMode(m Mode)    { p.mode = m }

func (p *StashPage) ShortHelp() string {
	switch p.step {
	case stashMenu:
		return KeyStyle.Render("↑/↓") + " · " + KeyStyle.Render("enter") + " select · " + KeyStyle.Render("esc") + " back"
	case stashListView:
		return KeyStyle.Render("p") + " pop · " + KeyStyle.Render("a") + " apply · " + KeyStyle.Render("d") + " drop · " + KeyStyle.Render("esc") + " back"
	case stashPushInput:
		return KeyStyle.Render("enter") + " stash · " + KeyStyle.Render("esc") + " back"
	case stashConfirmDrop:
		return KeyStyle.Render("y") + " confirm · " + KeyStyle.Render("n") + " cancel"
	case stashDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("esc") + " back"
}

func (p *StashPage) loadStashes() tea.Cmd {
	return func() tea.Msg {
		s, _ := git.StashList()
		return stashListMsg{list: s}
	}
}

type stashListMsg struct{ list []git.Stash }

func (p *StashPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case stashListMsg:
		p.stashes = msg.list
		if p.listCur >= len(p.stashes) {
			p.listCur = 0
		}
		return p, nil
	case tea.KeyMsg:
		if key.Matches(msg, kEsc) {
			if p.step == stashMenu || p.step == stashDone {
				return p, func() tea.Msg { return goBackMsg{} }
			}
			p.step = stashMenu
			return p, nil
		}
		switch p.step {
		case stashMenu:
			switch {
			case key.Matches(msg, kUp):
				if p.menuCur > 0 {
					p.menuCur--
				}
			case key.Matches(msg, kDown):
				if p.menuCur < len(p.menuOpts)-1 {
					p.menuCur++
				}
			case key.Matches(msg, kEnter):
				if p.menuCur == 0 {
					p.step = stashPushInput
					p.pushInput.Focus()
				} else {
					p.step = stashListView
					return p, p.loadStashes()
				}
			}
		case stashPushInput:
			if key.Matches(msg, kEnter) {
				msgText := strings.TrimSpace(p.pushInput.Value())
				if p.mode == ModeCopy {
					return p, nil
				}
				p.step = stashRunning
				p.log.Clear()
				args := []string{"stash", "push"}
				if msgText != "" {
					args = append(args, "-m", msgText)
				}
				p.log.Append(LogStep, "git "+strings.Join(args, " "))
				return p, runGit(stExecPush, args...)
			}
			var cmd tea.Cmd
			p.pushInput, cmd = p.pushInput.Update(msg)
			return p, cmd
		case stashListView:
			switch {
			case key.Matches(msg, kUp):
				if p.listCur > 0 {
					p.listCur--
				}
			case key.Matches(msg, kDown):
				if p.listCur < len(p.stashes)-1 {
					p.listCur++
				}
			case key.Matches(msg, key.NewBinding(key.WithKeys("p"))):
				if len(p.stashes) == 0 {
					return p, nil
				}
				if p.mode == ModeCopy {
					p.action = "pop"
					return p, nil
				}
				p.step = stashRunning
				p.log.Clear()
				ref := p.stashes[p.listCur].Ref
				p.log.Append(LogStep, "git stash pop "+ref)
				return p, runGit(stExecPop, "stash", "pop", ref)
			case key.Matches(msg, key.NewBinding(key.WithKeys("a"))):
				if len(p.stashes) == 0 {
					return p, nil
				}
				if p.mode == ModeCopy {
					p.action = "apply"
					return p, nil
				}
				p.step = stashRunning
				p.log.Clear()
				ref := p.stashes[p.listCur].Ref
				p.log.Append(LogStep, "git stash apply "+ref)
				return p, runGit(stExecApply, "stash", "apply", ref)
			case key.Matches(msg, key.NewBinding(key.WithKeys("d"))):
				if len(p.stashes) == 0 {
					return p, nil
				}
				p.step = stashConfirmDrop
			}
		case stashConfirmDrop:
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("y"))):
				if p.mode == ModeCopy {
					p.action = "drop"
					p.step = stashListView
					return p, nil
				}
				p.step = stashRunning
				p.log.Clear()
				ref := p.stashes[p.listCur].Ref
				p.log.Append(LogStep, "git stash drop "+ref)
				return p, runGit(stExecDrop, "stash", "drop", ref)
			case key.Matches(msg, key.NewBinding(key.WithKeys("n", "esc"))):
				p.step = stashListView
			}
		case stashDone:
			if key.Matches(msg, kEnter) {
				return p, func() tea.Msg { return goBackMsg{} }
			}
		}
	case runStepMsg:
		r := msg.result
		p.log.Append(LogOutput, trimOut(r.Output))
		if r.OK() {
			p.log.Append(LogSuccess, "done")
		} else {
			p.log.Append(LogError, "failed")
		}
		p.step = stashDone
		return p, tea.Batch(func() tea.Msg { return refreshRepoMsg{} }, p.loadStashes())
	}
	return p, nil
}

func (p *StashPage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *StashPage) renderLeft() string {
	switch p.step {
	case stashMenu:
		return renderChoice("Stash actions", p.menuOpts, p.menuCur)
	case stashPushInput:
		v := renderInput("Stash with optional message", p.pushInput)
		if p.mode == ModeCopy {
			msg := strings.TrimSpace(p.pushInput.Value())
			cmd := "git stash push"
			if msg != "" {
				cmd = "git stash push -m '" + msg + "'"
			}
			v += "\n\n" + renderCodeBlockMulti("Run:", cmd, p.w/2-4)
		}
		return v
	case stashListView:
		var b strings.Builder
		b.WriteString(LabelStyle.Render("Stashes"))
		b.WriteString("\n")
		if len(p.stashes) == 0 {
			b.WriteString(SubtleStyle.Render("  (no stashes)"))
		}
		for i, s := range p.stashes {
			marker := "  "
			style := UnselectedItemStyle
			if i == p.listCur {
				marker = lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("▸ ")
				style = SelectedItemStyle
			}
			b.WriteString(fmt.Sprintf("%s%s %s\n", marker, style.Render(s.Ref), SubtleStyle.Render(s.Message)))
		}
		b.WriteString("\n" + SubtleStyle.Render("p=pop a=apply d=drop"))
		if p.mode == ModeCopy && len(p.stashes) > 0 && p.action != "" {
			ref := p.stashes[p.listCur].Ref
			cmd := "git stash " + p.action + " " + ref
			b.WriteString("\n\n" + renderCodeBlockMulti("Run:", cmd, p.w/2-4))
		}
		return b.String()
	case stashConfirmDrop:
		ref := ""
		if p.listCur < len(p.stashes) {
			ref = p.stashes[p.listCur].Ref
		}
		return WarnStyle.Render("Drop stash "+ref+"?") + "\n" + SubtleStyle.Render("y=yes n=no")
	case stashDone:
		return SuccessStyle.Render("Done.")
	}
	return ""
}
