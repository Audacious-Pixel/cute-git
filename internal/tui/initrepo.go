package tui

import (
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Audacious-Pixel/cute-git/internal/git"
)

type initStep int

const (
	initURLInput initStep = iota
	initBranchInput
	initCommitInput
	initReadmeChoice
	initConfirm
	initRunning
	initDone
)

const (
	iExecInit = iota + 1
	iExecReadme
	iExecAdd
	iExecCommit
	iExecRemoteAdd
	iExecRemoteSetURL
	iExecPush
)

type InitPage struct {
	parent *Model
	w, h   int
	mode   Mode
	log    *Log
	step   initStep

	urlInput    textinput.Model
	branchInput textinput.Model
	commitInput textinput.Model

	readmeOpts   []string
	readmeChoice int

	url       string
	repoName  string
	branch    string
	commitMsg string
	addReadme bool

	failed     bool
	previewing bool
}

func NewInitPage(parent *Model) *InitPage {
	p := &InitPage{
		parent:     parent,
		log:        NewLog(),
		readmeOpts: []string{"Yes — add a starter README.md", "No — use what's already here"},
	}
	p.urlInput = newInput("git@github.com:owner/repo.git", "")
	p.branchInput = newInput("default branch", "main")
	p.commitInput = newInput("first commit message", "first commit")
	return p
}

func (p *InitPage) Init() tea.Cmd    { return nil }
func (p *InitPage) Title() string    { return "new repo" }
func (p *InitPage) SetSize(w, h int) { p.w, p.h = w, h }
func (p *InitPage) SetMode(m Mode)   { p.mode = m }

func (p *InitPage) ShortHelp() string {
	switch p.step {
	case initURLInput, initBranchInput, initCommitInput:
		return KeyStyle.Render("enter") + " next · " + KeyStyle.Render("esc") + " back"
	case initReadmeChoice:
		return KeyStyle.Render("↑/↓") + " · " + KeyStyle.Render("enter") + " next · " + KeyStyle.Render("esc") + " back"
	case initConfirm:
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
	case initDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("esc") + " back"
}

func gitIdentityConfigured() bool {
	return git.ConfigGet("", "user.email") != "" && git.ConfigGet("", "user.name") != ""
}

func parseRepoName(url string) string {
	s := strings.TrimSuffix(strings.TrimSpace(url), ".git")
	s = strings.TrimRight(s, "/")
	if i := strings.LastIndexAny(s, "/:"); i >= 0 {
		return s[i+1:]
	}
	return s
}

func (p *InitPage) plan() [][]string {
	var out [][]string
	out = append(out, []string{"git", "init", "-b", p.branch})
	if p.addReadme {
		out = append(out, []string{"sh", "-c", "echo '# " + p.repoName + "' > README.md"})
	}
	out = append(out, []string{"git", "add", "."})
	out = append(out, []string{"git", "commit", "-m", p.commitMsg})
	out = append(out, []string{"git", "remote", "add", "origin", p.url})
	out = append(out, []string{"git", "push", "-u", "origin", p.branch})
	return out
}

func (p *InitPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, kEsc) {
			if p.previewing {
				p.previewing = false
				return p, nil
			}
			if p.step == initURLInput || p.step == initDone {
				return p, func() tea.Msg { return goBackMsg{} }
			}
			p.step = p.previous()
			return p, nil
		}
		switch p.step {
		case initURLInput:
			if key.Matches(msg, kEnter) {
				v := strings.TrimSpace(p.urlInput.Value())
				if v == "" {
					return p, nil
				}
				p.url = v
				p.repoName = parseRepoName(v)
				p.step = initBranchInput
				p.branchInput.Focus()
				return p, nil
			}
			var cmd tea.Cmd
			p.urlInput, cmd = p.urlInput.Update(msg)
			return p, cmd
		case initBranchInput:
			if key.Matches(msg, kEnter) {
				v := strings.TrimSpace(p.branchInput.Value())
				if v == "" {
					return p, nil
				}
				p.branch = v
				p.step = initCommitInput
				p.commitInput.Focus()
				return p, nil
			}
			var cmd tea.Cmd
			p.branchInput, cmd = p.branchInput.Update(msg)
			return p, cmd
		case initCommitInput:
			if key.Matches(msg, kEnter) {
				v := strings.TrimSpace(p.commitInput.Value())
				if v == "" {
					return p, nil
				}
				p.commitMsg = v
				p.step = initReadmeChoice
				return p, nil
			}
			var cmd tea.Cmd
			p.commitInput, cmd = p.commitInput.Update(msg)
			return p, cmd
		case initReadmeChoice:
			switch {
			case key.Matches(msg, kUp):
				if p.readmeChoice > 0 {
					p.readmeChoice--
				}
			case key.Matches(msg, kDown):
				if p.readmeChoice < len(p.readmeOpts)-1 {
					p.readmeChoice++
				}
			case key.Matches(msg, kEnter):
				p.addReadme = p.readmeChoice == 0
				p.step = initConfirm
			}
		case initConfirm:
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
			p.log.Clear()
			if !gitIdentityConfigured() {
				p.log.Append(LogError, "git user.name and user.email are not set")
				p.log.Append(LogInfo, "Set your identity first, then retry:")
				p.log.Append(LogInfo, "  • In cute-git: Settings → Set user.name and user.email")
				p.log.Append(LogInfo, "  • Or manually:")
				p.log.Append(LogInfo, "      git config --global user.name \"Your Name\"")
				p.log.Append(LogInfo, "      git config --global user.email \"you@example.com\"")
				p.failed = true
				p.previewing = false
				p.step = initDone
				return p, nil
			}
			p.step = initRunning
			p.previewing = false
			p.log.Append(LogStep, "git init -b "+p.branch)
			return p, runGit(iExecInit, "init", "-b", p.branch)
		case initDone:
			if key.Matches(msg, kEnter) {
				return p, func() tea.Msg { return goBackMsg{} }
			}
		}
	case runStepMsg:
		return p.handleResult(msg)
	}
	return p, nil
}

func (p *InitPage) previous() initStep {
	switch p.step {
	case initBranchInput:
		return initURLInput
	case initCommitInput:
		return initBranchInput
	case initReadmeChoice:
		return initCommitInput
	case initConfirm:
		return initReadmeChoice
	}
	return initURLInput
}

func (p *InitPage) handleResult(msg runStepMsg) (Page, tea.Cmd) {
	r := msg.result
	p.log.Append(LogOutput, trimOut(r.Output))

	switch msg.stepID {
	case iExecInit:
		if !r.OK() {
			return p.fail("init failed")
		}
		p.log.Append(LogSuccess, "initialized")
		if p.addReadme {
			p.log.Append(LogStep, "write README.md")
			return p, p.writeReadme()
		}
		p.log.Append(LogStep, "git add .")
		return p, runGit(iExecAdd, "add", ".")
	case iExecReadme:
		if !r.OK() {
			return p.fail("could not write README.md")
		}
		p.log.Append(LogSuccess, "README.md created")
		p.log.Append(LogStep, "git add .")
		return p, runGit(iExecAdd, "add", ".")
	case iExecAdd:
		if !r.OK() {
			return p.fail("git add failed")
		}
		p.log.Append(LogSuccess, "added")
		staged, _ := git.HasStagedChanges()
		if !staged {
			p.log.Append(LogWarn, "nothing to commit — skipping")
			return p.doRemoteAdd()
		}
		p.log.Append(LogStep, "git commit -m '"+p.commitMsg+"'")
		return p, runGit(iExecCommit, "commit", "-m", p.commitMsg)
	case iExecCommit:
		if !r.OK() {
			return p.fail("commit failed")
		}
		p.log.Append(LogSuccess, "committed")
		return p.doRemoteAdd()
	case iExecRemoteAdd:
		if !r.OK() {
			if strings.Contains(strings.ToLower(r.Output), "already exists") {
				p.log.Append(LogWarn, "origin exists — updating URL")
				p.log.Append(LogStep, "git remote set-url origin "+p.url)
				return p, runGit(iExecRemoteSetURL, "remote", "set-url", "origin", p.url)
			}
			return p.fail("git remote add failed")
		}
		p.log.Append(LogSuccess, "remote added")
		return p.doPush()
	case iExecRemoteSetURL:
		if !r.OK() {
			return p.fail("remote set-url failed")
		}
		p.log.Append(LogSuccess, "remote updated")
		return p.doPush()
	case iExecPush:
		if !r.OK() {
			return p.fail("push failed")
		}
		p.log.Append(LogSuccess, "pushed to "+p.url)
		p.step = initDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	}
	return p, nil
}

func (p *InitPage) doRemoteAdd() (Page, tea.Cmd) {
	p.log.Append(LogStep, "git remote add origin "+p.url)
	return p, runGit(iExecRemoteAdd, "remote", "add", "origin", p.url)
}

func (p *InitPage) doPush() (Page, tea.Cmd) {
	p.log.Append(LogStep, "git push -u origin "+p.branch)
	return p, runGit(iExecPush, "push", "-u", "origin", p.branch)
}

func (p *InitPage) fail(reason string) (Page, tea.Cmd) {
	p.log.Append(LogError, reason)
	p.failed = true
	p.step = initDone
	return p, func() tea.Msg { return refreshRepoMsg{} }
}

func (p *InitPage) writeReadme() tea.Cmd {
	repoName := p.repoName
	return func() tea.Msg {
		path := "README.md"
		// Don't clobber if it already exists.
		if _, err := os.Stat(path); err == nil {
			return runStepMsg{stepID: iExecReadme, result: git.Result{
				Args: []string{"echo", "(README.md already exists — left untouched)"},
			}}
		}
		content := "# " + repoName + "\n"
		err := os.WriteFile(path, []byte(content), 0644)
		res := git.Result{Args: []string{"sh", "-c", "echo '# " + repoName + "' > README.md"}}
		if err != nil {
			res.Err = err
			res.Output = err.Error()
		}
		return runStepMsg{stepID: iExecReadme, result: res}
	}
}

func (p *InitPage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *InitPage) renderLeft() string {
	switch p.step {
	case initURLInput:
		intro := SubtleStyle.Render("Quick setup — paste the remote URL from your fresh GitHub/GitLab repo.")
		return intro + "\n\n" + renderInput("Remote URL", p.urlInput)
	case initBranchInput:
		return summaryBox("So far", []kv{
			{"url", p.url},
			{"repo", p.repoName},
		}) + "\n\n" + renderInput("Default branch", p.branchInput)
	case initCommitInput:
		return summaryBox("So far", []kv{
			{"url", p.url},
			{"branch", strings.TrimSpace(p.branchInput.Value())},
		}) + "\n\n" + renderInput("First commit message", p.commitInput)
	case initReadmeChoice:
		return summaryBox("So far", []kv{
			{"url", p.url},
			{"branch", strings.TrimSpace(p.branchInput.Value())},
			{"commit", strings.TrimSpace(p.commitInput.Value())},
		}) + "\n\n" + renderChoice("Add a README.md?", p.readmeOpts, p.readmeChoice)
	case initConfirm, initRunning, initDone:
		readmeStr := "no"
		if p.addReadme {
			readmeStr = "yes"
		}
		box := summaryBox("Plan", []kv{
			{"url", p.url},
			{"branch", p.branch},
			{"commit", p.commitMsg},
			{"README.md", readmeStr},
		})
		if p.mode == ModeCopy && p.step == initConfirm {
			return box + "\n\n" + renderCodeBlockMulti("Run this:", p.copyCommand(), p.w/2-4)
		}
		if p.step == initConfirm && p.previewing {
			return box + "\n\n" + renderCodeBlockMulti("About to run:", p.copyCommand(), p.w/2-4) +
				"\n\n" + InfoStyle.Render("Press "+KeyStyle.Render("enter")+" to run, "+KeyStyle.Render("esc")+" to go back.")
		}
		if p.step == initConfirm {
			hint := "Press " + KeyStyle.Render("enter") + " to run."
			if p.mode == ModeSeeRun {
				hint = "Press " + KeyStyle.Render("enter") + " to preview the command before running."
			}
			return box + "\n\n" + InfoStyle.Render(hint)
		}
		if p.step == initDone {
			if p.failed {
				return box + "\n\n" + ErrorStyle.Render("Setup failed — see the log on the right.")
			}
			return box + "\n\n" + SuccessStyle.Render("Repo is live at "+p.url)
		}
		return box + "\n\n" + InfoStyle.Render("Running…")
	}
	return ""
}

func (p *InitPage) copyCommand() string {
	var parts []string
	parts = append(parts, "git init -b "+p.branch)
	if p.addReadme {
		parts = append(parts, `echo "# `+p.repoName+`" > README.md`)
	}
	parts = append(parts, "git add .")
	parts = append(parts, `git commit -m '`+p.commitMsg+`'`)
	parts = append(parts, "git remote add origin "+p.url)
	parts = append(parts, "git push -u origin "+p.branch)
	return strings.Join(parts, " && \\\n  ")
}
