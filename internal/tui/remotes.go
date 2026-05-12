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

type rmStep int

const (
	rmMenu rmStep = iota
	rmShow
	rmPickForURL
	rmEnterURL
	rmAddName
	rmAddURL
	rmPickForRemove
	rmConfirmRemove
	rmRunning
	rmDone
)

type rmListMsg struct{ list []git.Remote }

type RemotesPage struct {
	parent *Model
	w, h   int
	mode   Mode
	log    *Log
	step   rmStep

	menuCur  int
	menuOpts []string

	remotes []git.Remote
	pickCur int
	picked  string

	nameInput textinput.Model
	urlInput  textinput.Model

	preview *previewState
}

func NewRemotesPage(parent *Model) *RemotesPage {
	p := &RemotesPage{
		parent: parent,
		log:    NewLog(),
		menuOpts: []string{
			"Show remotes",
			"Change a remote URL",
			"Add a remote",
			"Remove a remote",
		},
	}
	p.nameInput = newInput("remote name (e.g. origin)", "")
	p.urlInput = newInput("git URL", "")
	return p
}

func (p *RemotesPage) Init() tea.Cmd     { return p.loadRemotes() }
func (p *RemotesPage) Title() string     { return "remotes" }
func (p *RemotesPage) SetSize(w, h int)  { p.w, p.h = w, h }
func (p *RemotesPage) SetMode(m Mode)    { p.mode = m }

func (p *RemotesPage) ShortHelp() string {
	if p.preview != nil {
		return previewHelp()
	}
	switch p.step {
	case rmMenu, rmShow, rmPickForURL, rmPickForRemove:
		return KeyStyle.Render("↑/↓") + " · " + KeyStyle.Render("enter") + " · " + KeyStyle.Render("esc") + " back"
	case rmEnterURL, rmAddName, rmAddURL:
		return KeyStyle.Render("enter") + " next · " + KeyStyle.Render("esc") + " back"
	case rmConfirmRemove:
		return KeyStyle.Render("y") + " confirm · " + KeyStyle.Render("n") + " cancel"
	case rmDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("esc") + " back"
}

func (p *RemotesPage) loadRemotes() tea.Cmd {
	return func() tea.Msg {
		l, _ := git.Remotes()
		return rmListMsg{list: l}
	}
}

func (p *RemotesPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case rmListMsg:
		p.remotes = msg.list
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
			if p.step == rmMenu || p.step == rmDone {
				return p, func() tea.Msg { return goBackMsg{} }
			}
			p.step = rmMenu
			return p, nil
		}
		switch p.step {
		case rmMenu:
			return p.updateMenu(msg)
		case rmShow:
			if key.Matches(msg, kEnter) {
				p.step = rmMenu
			}
		case rmPickForURL:
			return p.updatePick(msg, rmEnterURL)
		case rmPickForRemove:
			return p.updatePick(msg, rmConfirmRemove)
		case rmEnterURL:
			if key.Matches(msg, kEnter) {
				v := strings.TrimSpace(p.urlInput.Value())
				if v == "" {
					return p, nil
				}
				if p.mode == ModeCopy {
					return p, nil
				}
				return p.run("set-url", p.picked, v)
			}
			var cmd tea.Cmd
			p.urlInput, cmd = p.urlInput.Update(msg)
			return p, cmd
		case rmAddName:
			if key.Matches(msg, kEnter) {
				if strings.TrimSpace(p.nameInput.Value()) == "" {
					return p, nil
				}
				p.step = rmAddURL
				p.urlInput.SetValue("")
				p.urlInput.Focus()
				return p, nil
			}
			var cmd tea.Cmd
			p.nameInput, cmd = p.nameInput.Update(msg)
			return p, cmd
		case rmAddURL:
			if key.Matches(msg, kEnter) {
				v := strings.TrimSpace(p.urlInput.Value())
				if v == "" {
					return p, nil
				}
				if p.mode == ModeCopy {
					return p, nil
				}
				return p.run("add", strings.TrimSpace(p.nameInput.Value()), v)
			}
			var cmd tea.Cmd
			p.urlInput, cmd = p.urlInput.Update(msg)
			return p, cmd
		case rmConfirmRemove:
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("y"))):
				if p.mode == ModeCopy {
					return p, nil
				}
				return p.run("remove", p.picked)
			case key.Matches(msg, key.NewBinding(key.WithKeys("n"))):
				p.step = rmMenu
			}
		case rmDone:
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
		p.step = rmDone
		return p, p.loadRemotes()
	}
	return p, nil
}

func (p *RemotesPage) updateMenu(msg tea.KeyMsg) (Page, tea.Cmd) {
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
		switch p.menuCur {
		case 0:
			p.step = rmShow
		case 1:
			if len(p.remotes) == 0 {
				p.log.Append(LogWarn, "no remotes")
				return p, nil
			}
			p.step = rmPickForURL
			p.pickCur = 0
		case 2:
			p.step = rmAddName
			p.nameInput.SetValue("")
			p.nameInput.Focus()
		case 3:
			if len(p.remotes) == 0 {
				p.log.Append(LogWarn, "no remotes")
				return p, nil
			}
			p.step = rmPickForRemove
			p.pickCur = 0
		}
	}
	return p, nil
}

func (p *RemotesPage) updatePick(msg tea.KeyMsg, next rmStep) (Page, tea.Cmd) {
	switch {
	case key.Matches(msg, kUp):
		if p.pickCur > 0 {
			p.pickCur--
		}
	case key.Matches(msg, kDown):
		if p.pickCur < len(p.remotes)-1 {
			p.pickCur++
		}
	case key.Matches(msg, kEnter):
		p.picked = p.remotes[p.pickCur].Name
		p.step = next
		if next == rmEnterURL {
			p.urlInput.SetValue(p.remotes[p.pickCur].URL)
			p.urlInput.Focus()
		}
	}
	return p, nil
}

func (p *RemotesPage) run(action string, args ...string) (Page, tea.Cmd) {
	gitArgs := append([]string{"remote", action}, args...)
	cmdStr := "git " + strings.Join(gitArgs, " ")
	exec := func() (Page, tea.Cmd) {
		p.step = rmRunning
		p.log.Clear()
		p.log.Append(LogStep, cmdStr)
		return p, runGit(1, gitArgs...)
	}
	if p.mode == ModeSeeRun {
		p.preview = &previewState{cmd: cmdStr, exec: exec}
		return p, nil
	}
	return exec()
}

func (p *RemotesPage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *RemotesPage) renderRemotesTable() string {
	if len(p.remotes) == 0 {
		return SubtleStyle.Render("  (no remotes)")
	}
	maxName := 4
	for _, r := range p.remotes {
		if len(r.Name) > maxName {
			maxName = len(r.Name)
		}
	}
	var lines []string
	header := lipgloss.NewStyle().Foreground(ColorMagenta).Bold(true).Render(
		fmt.Sprintf("  %-*s  %s", maxName, "name", "url"))
	lines = append(lines, header)
	for _, r := range p.remotes {
		lines = append(lines, fmt.Sprintf("  %s  %s",
			lipgloss.NewStyle().Foreground(ColorPink).Render(padRight(r.Name, maxName)),
			lipgloss.NewStyle().Foreground(ColorCyan).Render(r.URL),
		))
	}
	return strings.Join(lines, "\n")
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

func (p *RemotesPage) renderLeft() string {
	if p.preview != nil {
		return renderPreview(p.preview, p.w/2-4)
	}
	switch p.step {
	case rmMenu:
		header := LabelStyle.Render("Current remotes") + "\n" + p.renderRemotesTable() + "\n\n"
		return header + renderChoice("Action", p.menuOpts, p.menuCur)
	case rmShow:
		return LabelStyle.Render("Remotes") + "\n" + p.renderRemotesTable() + "\n\n" +
			SubtleStyle.Render("enter to go back")
	case rmPickForURL, rmPickForRemove:
		var lines []string
		lines = append(lines, LabelStyle.Render("Select remote"))
		for i, r := range p.remotes {
			marker := "  "
			style := UnselectedItemStyle
			if i == p.pickCur {
				marker = lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("▸ ")
				style = SelectedItemStyle
			}
			lines = append(lines, marker+style.Render(r.Name)+SubtleStyle.Render("  "+r.URL))
		}
		return strings.Join(lines, "\n")
	case rmEnterURL:
		v := LabelStyle.Render("New URL for "+p.picked) + "\n" + p.urlInput.View()
		if p.mode == ModeCopy {
			v += "\n\n" + renderCodeBlockMulti("Run:", "git remote set-url "+p.picked+" "+strings.TrimSpace(p.urlInput.Value()), p.w/2-4)
		}
		return v
	case rmAddName:
		return renderInput("Remote name", p.nameInput)
	case rmAddURL:
		v := renderInput("Remote URL for "+strings.TrimSpace(p.nameInput.Value()), p.urlInput)
		if p.mode == ModeCopy {
			v += "\n\n" + renderCodeBlockMulti("Run:", "git remote add "+strings.TrimSpace(p.nameInput.Value())+" "+strings.TrimSpace(p.urlInput.Value()), p.w/2-4)
		}
		return v
	case rmConfirmRemove:
		v := WarnStyle.Render("Remove remote ") + lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render(p.picked) + WarnStyle.Render(" ?") + "\n" +
			SubtleStyle.Render("y=yes n=no")
		if p.mode == ModeCopy {
			v += "\n\n" + renderCodeBlockMulti("Run:", "git remote remove "+p.picked, p.w/2-4)
		}
		return v
	case rmDone:
		return SuccessStyle.Render("Done.")
	}
	return ""
}
