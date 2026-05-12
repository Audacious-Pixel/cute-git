package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Audacious-Pixel/cute-git/internal/git"
)

type pullStep int

const (
	pullChooseBranch pullStep = iota
	pullCustomInput
	pullOptions
	pullConfirm
	pullRunning
	pullDone
)

const (
	pExecStash = iota + 1
	pExecPull
	pExecStashPop
)

type PullPage struct {
	parent     *Model
	w, h       int
	mode       Mode
	log        *Log
	step       pullStep
	branchOpts []string
	branchCur  int
	customIn   textinput.Model
	branch     string

	stashFirst bool
	useRebase  bool
	optsCur    int // 0=stash 1=rebase 2=continue

	failed     bool
	finished   bool
	previewing bool
}

func NewPullPage(parent *Model) *PullPage {
	p := &PullPage{
		parent:     parent,
		log:        NewLog(),
		branchOpts: []string{"main", "master", "staging", "custom…"},
	}
	p.customIn = newInput("branch name", "")
	return p
}

func (p *PullPage) Init() tea.Cmd     { return nil }
func (p *PullPage) Title() string     { return "pull / sync" }
func (p *PullPage) SetSize(w, h int)  { p.w, p.h = w, h }
func (p *PullPage) SetMode(m Mode)    { p.mode = m }

func (p *PullPage) ShortHelp() string {
	switch p.step {
	case pullConfirm:
		if p.mode == ModeCopy {
			return KeyStyle.Render("esc") + " back · " + KeyStyle.Render("tab") + " switch mode"
		}
		if p.mode == ModeSeeRun && p.previewing {
			return KeyStyle.Render("enter") + " run · " + KeyStyle.Render("esc") + " back · " + KeyStyle.Render("tab") + " switch mode"
		}
		if p.mode == ModeSeeRun {
			return KeyStyle.Render("enter") + " preview · " + KeyStyle.Render("esc") + " back · " + KeyStyle.Render("tab") + " switch mode"
		}
		return KeyStyle.Render("enter") + " run · " + KeyStyle.Render("esc") + " back · " + KeyStyle.Render("tab") + " switch mode"
	case pullDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("↑/↓") + " choose · " + KeyStyle.Render("enter") + " next · " + KeyStyle.Render("esc") + " back"
}

func (p *PullPage) plan() [][]string {
	var out [][]string
	if p.stashFirst {
		out = append(out, []string{"git", "stash", "push", "-m", "cute-git auto-stash"})
	}
	pullArgs := []string{"git", "pull", "origin", p.branch}
	if p.useRebase {
		pullArgs = []string{"git", "pull", "--rebase", "origin", p.branch}
	}
	out = append(out, pullArgs)
	if p.stashFirst {
		out = append(out, []string{"git", "stash", "pop"})
	}
	return out
}

func (p *PullPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, kEsc) {
			if p.previewing {
				p.previewing = false
				return p, nil
			}
			switch p.step {
			case pullChooseBranch, pullDone:
				return p, func() tea.Msg { return goBackMsg{} }
			case pullCustomInput:
				p.step = pullChooseBranch
			case pullOptions:
				p.step = pullChooseBranch
			case pullConfirm:
				p.step = pullOptions
			}
			return p, nil
		}
		switch p.step {
		case pullChooseBranch:
			switch {
			case key.Matches(msg, kUp):
				if p.branchCur > 0 {
					p.branchCur--
				}
			case key.Matches(msg, kDown):
				if p.branchCur < len(p.branchOpts)-1 {
					p.branchCur++
				}
			case key.Matches(msg, kEnter):
				if p.branchOpts[p.branchCur] == "custom…" {
					p.step = pullCustomInput
					p.customIn.Focus()
				} else {
					p.branch = p.branchOpts[p.branchCur]
					p.step = pullOptions
					if d, _ := git.IsDirty(); d {
						p.stashFirst = true
					}
				}
			}
		case pullCustomInput:
			if key.Matches(msg, kEnter) {
				v := strings.TrimSpace(p.customIn.Value())
				if v == "" {
					return p, nil
				}
				p.branch = v
				p.step = pullOptions
				if d, _ := git.IsDirty(); d {
					p.stashFirst = true
				}
				return p, nil
			}
			var cmd tea.Cmd
			p.customIn, cmd = p.customIn.Update(msg)
			return p, cmd
		case pullOptions:
			switch {
			case key.Matches(msg, kUp):
				if p.optsCur > 0 {
					p.optsCur--
				}
			case key.Matches(msg, kDown):
				if p.optsCur < 2 {
					p.optsCur++
				}
			case key.Matches(msg, kSpace):
				if p.optsCur == 0 {
					p.stashFirst = !p.stashFirst
				} else if p.optsCur == 1 {
					p.useRebase = !p.useRebase
				}
			case key.Matches(msg, kEnter):
				if p.optsCur == 2 {
					p.step = pullConfirm
				} else if p.optsCur == 0 {
					p.stashFirst = !p.stashFirst
				} else {
					p.useRebase = !p.useRebase
				}
			}
		case pullConfirm:
			if p.mode == ModeCopy {
				return p, nil
			}
			if !key.Matches(msg, kEnter) {
				return p, nil
			}
			if p.mode == ModeSeeRun && !p.previewing {
				p.previewing = true
				return p, nil
			}
			p.step = pullRunning
			p.previewing = false
			p.log.Clear()
			return p, p.startRun()
		case pullDone:
			if key.Matches(msg, kEnter) {
				return p, func() tea.Msg { return goBackMsg{} }
			}
		}
	case runStepMsg:
		return p.handleResult(msg)
	}
	return p, nil
}

func (p *PullPage) startRun() tea.Cmd {
	if p.stashFirst {
		p.log.Append(LogStep, "git stash push -m \"cute-git auto-stash\"")
		return runGit(pExecStash, "stash", "push", "-m", "cute-git auto-stash")
	}
	return p.doPull()
}

func (p *PullPage) doPull() tea.Cmd {
	if p.useRebase {
		p.log.Append(LogStep, "git pull --rebase origin "+p.branch)
		return runGit(pExecPull, "pull", "--rebase", "origin", p.branch)
	}
	p.log.Append(LogStep, "git pull origin "+p.branch)
	return runGit(pExecPull, "pull", "origin", p.branch)
}

func (p *PullPage) handleResult(msg runStepMsg) (Page, tea.Cmd) {
	r := msg.result
	p.log.Append(LogOutput, trimOut(r.Output))
	if !r.OK() {
		p.log.Append(LogError, "step failed — aborting")
		p.failed = true
		p.step = pullDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	}
	switch msg.stepID {
	case pExecStash:
		p.log.Append(LogSuccess, "stashed")
		return p, p.doPull()
	case pExecPull:
		p.log.Append(LogSuccess, "pulled")
		if p.stashFirst {
			p.log.Append(LogStep, "git stash pop")
			return p, runGit(pExecStashPop, "stash", "pop")
		}
		p.finished = true
		p.step = pullDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	case pExecStashPop:
		p.log.Append(LogSuccess, "stash popped")
		p.finished = true
		p.step = pullDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	}
	return p, nil
}

func (p *PullPage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *PullPage) renderLeft() string {
	switch p.step {
	case pullChooseBranch:
		return LabelStyle.Render("On branch: ") + BranchStyle.Render(p.parent.repo.Branch) + "\n\n" +
			renderChoice("Pull from origin/<branch>:", p.branchOpts, p.branchCur)
	case pullCustomInput:
		return renderInput("Custom branch", p.customIn)
	case pullOptions:
		var b strings.Builder
		b.WriteString(LabelStyle.Render("Branch: "))
		b.WriteString(BranchStyle.Render(p.branch))
		b.WriteString("\n\n")
		b.WriteString(LabelStyle.Render("Options"))
		b.WriteString("\n")
		b.WriteString(p.renderToggle(0, "stash dirty changes first (auto-pop after)", p.stashFirst))
		b.WriteString("\n")
		b.WriteString(p.renderToggle(1, "use --rebase", p.useRebase))
		b.WriteString("\n")
		b.WriteString(p.renderContinue(2))
		b.WriteString("\n\n")
		b.WriteString(SubtleStyle.Render("space toggles · enter on Continue advances"))
		return b.String()
	case pullConfirm, pullRunning, pullDone:
		box := summaryBox("Plan", []kv{
			{"branch", p.branch},
			{"stash first", boolStr(p.stashFirst)},
			{"rebase", boolStr(p.useRebase)},
		})
		if p.mode == ModeCopy && p.step == pullConfirm {
			return box + "\n\n" + renderCodeBlockMulti("Run:", git.JoinCmds(p.plan()), p.w/2-4)
		}
		if p.step == pullConfirm && p.previewing {
			return box + "\n\n" + renderCodeBlockMulti("About to run:", git.JoinCmds(p.plan()), p.w/2-4) +
				"\n\n" + InfoStyle.Render("Press "+KeyStyle.Render("enter")+" to run, "+KeyStyle.Render("esc")+" to go back.")
		}
		if p.step == pullConfirm {
			hint := "Press " + KeyStyle.Render("enter") + " to run."
			if p.mode == ModeSeeRun {
				hint = "Press " + KeyStyle.Render("enter") + " to preview the command before running."
			}
			return box + "\n\n" + InfoStyle.Render(hint)
		}
		if p.step == pullDone {
			if p.failed {
				return box + "\n\n" + ErrorStyle.Render("Pull failed — see log.")
			}
			return box + "\n\n" + SuccessStyle.Render("Pull complete.")
		}
		return box + "\n\n" + InfoStyle.Render("Running…")
	}
	return ""
}

func (p *PullPage) renderToggle(idx int, label string, on bool) string {
	cursor := "  "
	style := UnselectedItemStyle
	if idx == p.optsCur {
		cursor = lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("▸ ")
		style = SelectedItemStyle
	}
	mark := SubtleStyle.Render("[ ]")
	if on {
		mark = SuccessStyle.Render("[x]")
	}
	return cursor + mark + " " + style.Render(label)
}

func (p *PullPage) renderContinue(idx int) string {
	cursor := "  "
	style := UnselectedItemStyle
	if idx == p.optsCur {
		cursor = lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("▸ ")
		style = SelectedItemStyle
	}
	return cursor + style.Render("Continue →")
}

func boolStr(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
