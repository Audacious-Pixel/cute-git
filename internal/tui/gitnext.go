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

type gnStep int

const (
	gnPath gnStep = iota
	gnBaseName
	gnCommitMsg
	gnMergeTarget
	gnFolder
	gnConfirm
	gnRunning
	gnDone
)

const (
	execAdd = iota + 1
	execStagedCheck
	execCommit
	execPushNoUpstream
	execPushNormal
	execSwitchTarget
	execPullTarget
	execMerge
	execPushTarget
	execSwitchNext
)

type GitNextPage struct {
	parent *Model
	w, h   int
	mode   Mode
	log    *Log
	step   gnStep

	pathChoice int // 0 continue, 1 new
	pathOpts   []string

	baseInput   textinput.Model
	commitInput textinput.Model
	folderInput textinput.Model

	targetChoice int
	targetOpts   []string

	currentBranch string
	nextBranch    string
	commitMsg     string
	mergeTarget   string
	folder        string
	finished      bool
	failed        bool

	previewing bool
}

func NewGitNextPage(parent *Model) *GitNextPage {
	cur := parent.repo.Branch
	p := &GitNextPage{
		parent:        parent,
		log:           NewLog(),
		currentBranch: cur,
		pathOpts:      []string{"Continue (increment current branch)", "New name (start a fresh series)"},
		targetOpts:    []string{"none (skip merge)", "main", "master", "staging"},
	}
	p.commitInput = newInput("commit message", "progress: "+cur)
	p.folderInput = newInput("folder scope for git add", ".")
	p.baseInput = newInput("new branch base name", "")
	return p
}

func (p *GitNextPage) Init() tea.Cmd        { return nil }
func (p *GitNextPage) Title() string        { return "git next" }
func (p *GitNextPage) SetSize(w, h int)     { p.w, p.h = w, h }
func (p *GitNextPage) SetMode(m Mode)       { p.mode = m }

func (p *GitNextPage) ShortHelp() string {
	switch p.step {
	case gnPath, gnMergeTarget:
		return KeyStyle.Render("↑/↓") + " choose · " + KeyStyle.Render("enter") + " next · " + KeyStyle.Render("esc") + " back"
	case gnBaseName, gnCommitMsg, gnFolder:
		return KeyStyle.Render("enter") + " next · " + KeyStyle.Render("esc") + " back"
	case gnConfirm:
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
	case gnRunning:
		return KeyStyle.Render("esc") + " back"
	case gnDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("esc") + " back"
}

func (p *GitNextPage) computeNext() {
	if p.pathChoice == 0 {
		p.nextBranch = git.NextBranchName(p.currentBranch)
	} else {
		base := strings.TrimSpace(p.baseInput.Value())
		if base == "" {
			base = p.currentBranch
		}
		p.nextBranch = git.NextBranchFromBase(base)
	}
}

func (p *GitNextPage) plan() [][]string {
	out := [][]string{{"git", "add", p.folder}}
	out = append(out, []string{"git", "commit", "-m", p.commitMsg})
	if !git.HasUpstream() {
		out = append(out, []string{"git", "push", "-u", "origin", p.currentBranch})
	} else {
		out = append(out, []string{"git", "push"})
	}
	if p.mergeTarget != "" && p.mergeTarget != "none" {
		out = append(out, []string{"git", "switch", p.mergeTarget})
		out = append(out, []string{"git", "pull", "origin", p.mergeTarget})
		out = append(out, []string{"git", "merge", "--no-edit", p.currentBranch})
		out = append(out, []string{"git", "push", "origin", p.mergeTarget})
	}
	out = append(out, []string{"git", "switch", "-c", p.nextBranch})
	return out
}

func (p *GitNextPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, kEsc) {
			if p.previewing {
				p.previewing = false
				return p, nil
			}
			if p.step == gnPath || p.step == gnDone {
				return p, func() tea.Msg { return goBackMsg{} }
			}
			p.step = p.previous()
			return p, nil
		}
		switch p.step {
		case gnPath:
			return p.updatePath(msg)
		case gnBaseName:
			return p.updateBaseName(msg)
		case gnCommitMsg:
			return p.updateCommit(msg)
		case gnMergeTarget:
			return p.updateMergeTarget(msg)
		case gnFolder:
			return p.updateFolder(msg)
		case gnConfirm:
			return p.updateConfirm(msg)
		case gnDone:
			if key.Matches(msg, kEnter) {
				return p, func() tea.Msg { return goBackMsg{} }
			}
		}
	case runStepMsg:
		return p.handleStepResult(msg)
	}
	return p, nil
}

func (p *GitNextPage) previous() gnStep {
	switch p.step {
	case gnBaseName:
		return gnPath
	case gnCommitMsg:
		if p.pathChoice == 1 {
			return gnBaseName
		}
		return gnPath
	case gnMergeTarget:
		return gnCommitMsg
	case gnFolder:
		return gnMergeTarget
	case gnConfirm:
		return gnFolder
	case gnRunning, gnDone:
		return gnConfirm
	}
	return gnPath
}

func (p *GitNextPage) updatePath(msg tea.KeyMsg) (Page, tea.Cmd) {
	switch {
	case key.Matches(msg, kUp):
		if p.pathChoice > 0 {
			p.pathChoice--
		}
	case key.Matches(msg, kDown):
		if p.pathChoice < len(p.pathOpts)-1 {
			p.pathChoice++
		}
	case key.Matches(msg, kEnter):
		if p.pathChoice == 1 {
			p.step = gnBaseName
			p.baseInput.Focus()
		} else {
			p.step = gnCommitMsg
			p.commitInput.Focus()
		}
	}
	return p, nil
}

func (p *GitNextPage) updateBaseName(msg tea.KeyMsg) (Page, tea.Cmd) {
	if key.Matches(msg, kEnter) {
		if strings.TrimSpace(p.baseInput.Value()) == "" {
			return p, nil
		}
		p.step = gnCommitMsg
		p.commitInput.Focus()
		return p, nil
	}
	var cmd tea.Cmd
	p.baseInput, cmd = p.baseInput.Update(msg)
	return p, cmd
}

func (p *GitNextPage) updateCommit(msg tea.KeyMsg) (Page, tea.Cmd) {
	if key.Matches(msg, kEnter) {
		if strings.TrimSpace(p.commitInput.Value()) == "" {
			return p, nil
		}
		p.step = gnMergeTarget
		return p, nil
	}
	var cmd tea.Cmd
	p.commitInput, cmd = p.commitInput.Update(msg)
	return p, cmd
}

func (p *GitNextPage) updateMergeTarget(msg tea.KeyMsg) (Page, tea.Cmd) {
	switch {
	case key.Matches(msg, kUp):
		if p.targetChoice > 0 {
			p.targetChoice--
		}
	case key.Matches(msg, kDown):
		if p.targetChoice < len(p.targetOpts)-1 {
			p.targetChoice++
		}
	case key.Matches(msg, kEnter):
		p.step = gnFolder
		p.folderInput.Focus()
	}
	return p, nil
}

func (p *GitNextPage) updateFolder(msg tea.KeyMsg) (Page, tea.Cmd) {
	if key.Matches(msg, kEnter) {
		if strings.TrimSpace(p.folderInput.Value()) == "" {
			return p, nil
		}
		// finalize captured values
		p.commitMsg = strings.TrimSpace(p.commitInput.Value())
		p.folder = strings.TrimSpace(p.folderInput.Value())
		if p.targetChoice == 0 {
			p.mergeTarget = ""
		} else {
			p.mergeTarget = p.targetOpts[p.targetChoice]
		}
		p.computeNext()
		p.step = gnConfirm
		return p, nil
	}
	var cmd tea.Cmd
	p.folderInput, cmd = p.folderInput.Update(msg)
	return p, cmd
}

func (p *GitNextPage) updateConfirm(msg tea.KeyMsg) (Page, tea.Cmd) {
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
	p.step = gnRunning
	p.previewing = false
	p.log.Clear()
	p.log.Append(LogStep, "git add "+p.folder)
	return p, runGit(execAdd, "add", p.folder)
}

func (p *GitNextPage) handleStepResult(msg runStepMsg) (Page, tea.Cmd) {
	r := msg.result
	p.log.Append(LogOutput, trimOut(r.Output))
	if !r.OK() {
		switch msg.stepID {
		case execMerge:
			p.log.Append(LogError, "merge failed — resolve conflicts manually, then come back")
		default:
			p.log.Append(LogError, "step failed — aborting")
		}
		p.failed = true
		p.step = gnDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	}
	switch msg.stepID {
	case execAdd:
		p.log.Append(LogSuccess, "added")
		staged, err := git.HasStagedChanges()
		if err != nil {
			p.log.Append(LogError, "could not check staged changes: "+err.Error())
			p.failed = true
			p.step = gnDone
			return p, nil
		}
		if !staged {
			p.log.Append(LogWarn, "nothing staged — skipping commit")
			return p, p.afterCommit()
		}
		p.log.Append(LogStep, "git commit -m "+strconvQuote(p.commitMsg))
		return p, runGit(execCommit, "commit", "-m", p.commitMsg)
	case execCommit:
		p.log.Append(LogSuccess, "committed")
		return p, p.afterCommit()
	case execPushNoUpstream, execPushNormal:
		p.log.Append(LogSuccess, "pushed")
		return p, p.afterPush()
	case execSwitchTarget:
		p.log.Append(LogSuccess, "switched to "+p.mergeTarget)
		p.log.Append(LogStep, "git pull origin "+p.mergeTarget)
		return p, runGit(execPullTarget, "pull", "origin", p.mergeTarget)
	case execPullTarget:
		p.log.Append(LogSuccess, "pulled "+p.mergeTarget)
		p.log.Append(LogStep, "git merge --no-edit "+p.currentBranch)
		return p, runGit(execMerge, "merge", "--no-edit", p.currentBranch)
	case execMerge:
		p.log.Append(LogSuccess, "merged")
		p.log.Append(LogStep, "git push origin "+p.mergeTarget)
		return p, runGit(execPushTarget, "push", "origin", p.mergeTarget)
	case execPushTarget:
		p.log.Append(LogSuccess, "pushed "+p.mergeTarget)
		p.log.Append(LogStep, "git switch -c "+p.nextBranch)
		return p, runGit(execSwitchNext, "switch", "-c", p.nextBranch)
	case execSwitchNext:
		p.log.Append(LogSuccess, "now on "+p.nextBranch)
		p.finished = true
		p.step = gnDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	}
	return p, nil
}

func (p *GitNextPage) afterCommit() tea.Cmd {
	if !git.HasUpstream() {
		p.log.Append(LogStep, "git push -u origin "+p.currentBranch)
		return runGit(execPushNoUpstream, "push", "-u", "origin", p.currentBranch)
	}
	p.log.Append(LogStep, "git push")
	return runGit(execPushNormal, "push")
}

func (p *GitNextPage) afterPush() tea.Cmd {
	if p.mergeTarget == "" {
		p.log.Append(LogStep, "git switch -c "+p.nextBranch)
		return runGit(execSwitchNext, "switch", "-c", p.nextBranch)
	}
	p.log.Append(LogStep, "git switch "+p.mergeTarget)
	return runGit(execSwitchTarget, "switch", p.mergeTarget)
}

func strconvQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func (p *GitNextPage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *GitNextPage) renderLeft() string {
	switch p.step {
	case gnPath:
		return renderChoice("Which path?", p.pathOpts, p.pathChoice)
	case gnBaseName:
		return renderInput("New branch base name", p.baseInput)
	case gnCommitMsg:
		return renderInput("Commit message", p.commitInput)
	case gnMergeTarget:
		return renderChoice("Merge target (optional)", p.targetOpts, p.targetChoice)
	case gnFolder:
		return renderInput("Folder scope for git add", p.folderInput)
	case gnConfirm, gnRunning, gnDone:
		return p.renderConfirm()
	}
	return ""
}

func (p *GitNextPage) renderConfirm() string {
	mergeStr := p.mergeTarget
	if mergeStr == "" {
		mergeStr = "(none)"
	}
	box := summaryBox("Plan", []kv{
		{"current", p.currentBranch},
		{"next", p.nextBranch},
		{"commit", p.commitMsg},
		{"merge", mergeStr},
		{"folder", p.folder},
	})
	if p.mode == ModeCopy {
		cmd := git.JoinCmds(p.plan())
		return box + "\n\n" + renderCodeBlockMulti("Run this:", cmd, p.w/2-4)
	}
	if p.step == gnConfirm && p.previewing {
		cmd := git.JoinCmds(p.plan())
		return box + "\n\n" + renderCodeBlockMulti("About to run:", cmd, p.w/2-4) +
			"\n\n" + lipgloss.NewStyle().Foreground(ColorCyan).Render("Press "+KeyStyle.Render("enter")+" to run, "+KeyStyle.Render("esc")+" to go back.")
	}
	if p.step == gnConfirm {
		hint := "Press " + KeyStyle.Render("enter") + " to execute."
		if p.mode == ModeSeeRun {
			hint = "Press " + KeyStyle.Render("enter") + " to preview the command before running."
		}
		return box + "\n\n" + lipgloss.NewStyle().Foreground(ColorCyan).Render(hint)
	}
	if p.step == gnDone {
		if p.failed {
			return box + "\n\n" + ErrorStyle.Render("Run failed — see the log on the right.")
		}
		return box + "\n\n" + SuccessStyle.Render(fmt.Sprintf("Done — now on %s", p.nextBranch))
	}
	return box + "\n\n" + lipgloss.NewStyle().Foreground(ColorCyan).Render("Running…")
}
