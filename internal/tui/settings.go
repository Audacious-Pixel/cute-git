package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Audacious-Pixel/cute-git/internal/git"
)

type sStep int

const (
	sMenu sStep = iota
	sUserScope
	sUserName
	sUserEmail
	sAliasScope
	sUnaliasScope
	sShowConfig
	sRunning
	sDone
)

type sConfigMsg struct{ text string }

type SettingsPage struct {
	parent *Model
	w, h   int
	mode   Mode
	log    *Log
	step   sStep

	menuCur  int
	menuOpts []string

	scopeCur  int
	scopeOpts []string
	scope     string // global or local

	nameInput  textinput.Model
	emailInput textinput.Model

	configText string

	preview *previewState
}

func NewSettingsPage(parent *Model) *SettingsPage {
	p := &SettingsPage{
		parent: parent,
		log:    NewLog(),
		menuOpts: []string{
			"Set user.name and user.email",
			"Install 'git next' alias",
			"Remove 'git next' alias",
			"Show current git config",
		},
		scopeOpts: []string{"global (all repos)", "local (this repo only)"},
	}
	p.nameInput = newInput("user.name", git.ConfigGet("global", "user.name"))
	p.emailInput = newInput("user.email", git.ConfigGet("global", "user.email"))
	return p
}

func (p *SettingsPage) Init() tea.Cmd     { return nil }
func (p *SettingsPage) Title() string     { return "settings" }
func (p *SettingsPage) SetSize(w, h int)  { p.w, p.h = w, h }
func (p *SettingsPage) SetMode(m Mode)    { p.mode = m }

func (p *SettingsPage) ShortHelp() string {
	if p.preview != nil {
		return previewHelp()
	}
	switch p.step {
	case sMenu:
		return KeyStyle.Render("↑/↓") + " · " + KeyStyle.Render("enter") + " · " + KeyStyle.Render("esc") + " back"
	case sUserScope, sAliasScope, sUnaliasScope:
		return KeyStyle.Render("↑/↓") + " · " + KeyStyle.Render("enter") + " next · " + KeyStyle.Render("esc") + " back"
	case sUserName, sUserEmail:
		return KeyStyle.Render("enter") + " next · " + KeyStyle.Render("esc") + " back"
	case sShowConfig:
		return KeyStyle.Render("enter") + " back"
	case sDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("esc") + " back"
}

// Alias command: "next = "!f() { ... }; f"
// We use git config to set/unset alias.next
const gitNextAliasBody = `!f() { current=$(git rev-parse --abbrev-ref HEAD); next=$(echo "$current" | awk 'match($0, /-[0-9]{2}$/){n=substr($0,RSTART+1)+1; printf "%s-%02d", substr($0,1,RSTART-1), n; next} {print $0 "-01"}'); git add . && git commit -m "progress: $current" && git push && git switch -c "$next"; }; f`

func (p *SettingsPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case sConfigMsg:
		p.configText = msg.text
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
			if p.step == sMenu || p.step == sDone {
				return p, func() tea.Msg { return goBackMsg{} }
			}
			p.step = sMenu
			return p, nil
		}
		switch p.step {
		case sMenu:
			return p.updateMenu(msg)
		case sUserScope:
			return p.updateScope(msg, sUserName)
		case sAliasScope:
			return p.updateScope(msg, -1) // -1 sentinel = run alias install
		case sUnaliasScope:
			return p.updateScope(msg, -2)
		case sUserName:
			if key.Matches(msg, kEnter) {
				p.step = sUserEmail
				p.emailInput.Focus()
				return p, nil
			}
			var cmd tea.Cmd
			p.nameInput, cmd = p.nameInput.Update(msg)
			return p, cmd
		case sUserEmail:
			if key.Matches(msg, kEnter) {
				name := strings.TrimSpace(p.nameInput.Value())
				email := strings.TrimSpace(p.emailInput.Value())
				if name == "" || email == "" {
					return p, nil
				}
				if p.mode == ModeCopy {
					return p, nil
				}
				return p.runSetIdentity(name, email)
			}
			var cmd tea.Cmd
			p.emailInput, cmd = p.emailInput.Update(msg)
			return p, cmd
		case sShowConfig:
			if key.Matches(msg, kEnter) {
				p.step = sMenu
				return p, nil
			}
		case sDone:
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
		p.step = sDone
	}
	return p, nil
}

func (p *SettingsPage) updateMenu(msg tea.KeyMsg) (Page, tea.Cmd) {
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
			p.step = sUserScope
		case 1:
			p.step = sAliasScope
		case 2:
			p.step = sUnaliasScope
		case 3:
			p.step = sShowConfig
			return p, p.loadConfig()
		}
	}
	return p, nil
}

func (p *SettingsPage) loadConfig() tea.Cmd {
	return func() tea.Msg {
		out, _ := git.ConfigList("")
		return sConfigMsg{text: out}
	}
}

func (p *SettingsPage) updateScope(msg tea.KeyMsg, next sStep) (Page, tea.Cmd) {
	switch {
	case key.Matches(msg, kUp):
		if p.scopeCur > 0 {
			p.scopeCur--
		}
	case key.Matches(msg, kDown):
		if p.scopeCur < len(p.scopeOpts)-1 {
			p.scopeCur++
		}
	case key.Matches(msg, kEnter):
		if p.scopeCur == 0 {
			p.scope = "global"
		} else {
			p.scope = "local"
		}
		switch next {
		case sUserName:
			p.step = sUserName
			p.nameInput.SetValue(git.ConfigGet(p.scope, "user.name"))
			p.emailInput.SetValue(git.ConfigGet(p.scope, "user.email"))
			p.nameInput.Focus()
		case -1:
			if p.mode == ModeCopy {
				p.step = sDone // will render copy block via step name
				p.log.Clear()
				return p, nil
			}
			return p.runAliasInstall()
		case -2:
			if p.mode == ModeCopy {
				p.step = sDone
				p.log.Clear()
				return p, nil
			}
			return p.runAliasRemove()
		}
	}
	return p, nil
}

func (p *SettingsPage) runSetIdentity(name, email string) (Page, tea.Cmd) {
	args1 := []string{"config", "--" + p.scope, "user.name", name}
	args2 := []string{"config", "--" + p.scope, "user.email", email}
	cmdStr := "git " + strings.Join(args1, " ") + " && \\\n" + "git " + strings.Join(args2, " ")
	exec := func() (Page, tea.Cmd) {
		p.step = sRunning
		p.log.Clear()
		p.log.Append(LogStep, "git "+strings.Join(args1, " "))
		p.log.Append(LogStep, "git "+strings.Join(args2, " "))
		cmd := tea.Sequence(
			func() tea.Msg { return runStepMsg{result: git.Run(args1...)} },
			func() tea.Msg { return runStepMsg{result: git.Run(args2...)} },
		)
		return p, cmd
	}
	if p.mode == ModeSeeRun {
		p.preview = &previewState{cmd: cmdStr, exec: exec}
		return p, nil
	}
	return exec()
}

func (p *SettingsPage) runAliasInstall() (Page, tea.Cmd) {
	args := []string{"config", "--" + p.scope, "alias.next", gitNextAliasBody}
	cmdStr := "git config --" + p.scope + " alias.next \"" + gitNextAliasBody + "\""
	exec := func() (Page, tea.Cmd) {
		p.step = sRunning
		p.log.Clear()
		p.log.Append(LogStep, "git config --"+p.scope+" alias.next …")
		return p, runGit(1, args...)
	}
	if p.mode == ModeSeeRun {
		p.preview = &previewState{cmd: cmdStr, exec: exec}
		return p, nil
	}
	return exec()
}

func (p *SettingsPage) runAliasRemove() (Page, tea.Cmd) {
	args := []string{"config", "--" + p.scope, "--unset", "alias.next"}
	cmdStr := "git " + strings.Join(args, " ")
	exec := func() (Page, tea.Cmd) {
		p.step = sRunning
		p.log.Clear()
		p.log.Append(LogStep, cmdStr)
		return p, runGit(1, args...)
	}
	if p.mode == ModeSeeRun {
		p.preview = &previewState{cmd: cmdStr, exec: exec}
		return p, nil
	}
	return exec()
}

func (p *SettingsPage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *SettingsPage) renderLeft() string {
	if p.preview != nil {
		return renderPreview(p.preview, p.w/2-4)
	}
	switch p.step {
	case sMenu:
		return renderChoice("Settings", p.menuOpts, p.menuCur)
	case sUserScope:
		return renderChoice("Scope", p.scopeOpts, p.scopeCur)
	case sAliasScope:
		v := renderChoice("Install 'git next' alias — scope", p.scopeOpts, p.scopeCur)
		if p.mode == ModeCopy {
			scope := "global"
			if p.scopeCur == 1 {
				scope = "local"
			}
			cmd := "git config --" + scope + " alias.next \"" + gitNextAliasBody + "\""
			v += "\n\n" + renderCodeBlockMulti("Run:", cmd, p.w/2-4)
		}
		return v
	case sUnaliasScope:
		v := renderChoice("Remove 'git next' alias — scope", p.scopeOpts, p.scopeCur)
		if p.mode == ModeCopy {
			scope := "global"
			if p.scopeCur == 1 {
				scope = "local"
			}
			v += "\n\n" + renderCodeBlockMulti("Run:", "git config --"+scope+" --unset alias.next", p.w/2-4)
		}
		return v
	case sUserName:
		return LabelStyle.Render("Scope: ") + p.scope + "\n\n" + renderInput("user.name", p.nameInput)
	case sUserEmail:
		v := LabelStyle.Render("Scope: ") + p.scope + "\n" +
			LabelStyle.Render("user.name: ") + strings.TrimSpace(p.nameInput.Value()) + "\n\n" +
			renderInput("user.email", p.emailInput)
		if p.mode == ModeCopy {
			name := strings.TrimSpace(p.nameInput.Value())
			email := strings.TrimSpace(p.emailInput.Value())
			cmd := "git config --" + p.scope + " user.name '" + name + "' && " +
				"git config --" + p.scope + " user.email '" + email + "'"
			v += "\n\n" + renderCodeBlockMulti("Run:", cmd, p.w/2-4)
		}
		return v
	case sShowConfig:
		text := p.configText
		if text == "" {
			text = "(loading…)"
		}
		// Limit lines for the box
		lines := strings.Split(text, "\n")
		maxLines := p.h - 8
		if maxLines > 0 && len(lines) > maxLines {
			lines = lines[:maxLines]
			lines = append(lines, "  …")
		}
		body := strings.Join(lines, "\n")
		return LabelStyle.Render("Current git config") + "\n" +
			CodeBlockStyle.Render(body) + "\n" +
			SubtleStyle.Render("press enter to go back")
	case sRunning:
		return InfoStyle.Render("Running…")
	case sDone:
		return SuccessStyle.Render("Done.")
	}
	return ""
}
