package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Audacious-Pixel/cute-git/internal/git"
)

type bumpStep int

const (
	bumpVersionInput bumpStep = iota
	bumpCommitInput
	bumpConfirm
	bumpRunning
	bumpDone
)

const (
	bExecAdd = iota + 1
	bExecCommit
	bExecTag
	bExecPushBranch
	bExecPushTag
)

type BumpPage struct {
	parent *Model
	w, h   int
	mode   Mode
	log    *Log
	step   bumpStep

	versionInput textinput.Model
	commitInput  textinput.Model

	currentBranch string
	currentTag    string
	version       string
	commitMsg     string
	failed        bool
	finished      bool

	preview *previewState
}

func NewBumpPage(parent *Model) *BumpPage {
	branch := parent.repo.Branch
	if branch == "" {
		branch = "main"
	}
	cur := latestTag()
	suggested := nextPatch(cur)
	p := &BumpPage{
		parent:        parent,
		log:           NewLog(),
		currentBranch: branch,
		currentTag:    cur,
	}
	p.versionInput = newInput("new version (e.g. 1.2.3)", suggested)
	p.commitInput = newInput("commit message", "Bump version to "+suggested)
	return p
}

func latestTag() string {
	r := git.Run("describe", "--tags", "--abbrev=0")
	if !r.OK() {
		return ""
	}
	return strings.TrimSpace(r.Output)
}

// nextPatch returns the suggested next patch version given a current tag.
// Strips a leading "v" if present. Falls back to "0.1.0" when no tag exists
// or the tag isn't parseable.
func nextPatch(tag string) string {
	s := strings.TrimPrefix(strings.TrimSpace(tag), "v")
	if s == "" {
		return "0.1.0"
	}
	parts := strings.SplitN(s, ".", 3)
	if len(parts) < 3 {
		return s
	}
	patch := 0
	for i := 0; i < len(parts[2]); i++ {
		c := parts[2][i]
		if c < '0' || c > '9' {
			parts[2] = parts[2][:i]
			break
		}
	}
	if parts[2] == "" {
		return s
	}
	for _, c := range parts[2] {
		patch = patch*10 + int(c-'0')
	}
	return parts[0] + "." + parts[1] + "." + itoa(patch+1)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func (p *BumpPage) Init() tea.Cmd    { return nil }
func (p *BumpPage) Title() string    { return "bump version" }
func (p *BumpPage) SetSize(w, h int) { p.w, p.h = w, h }
func (p *BumpPage) SetMode(m Mode)   { p.mode = m }

func (p *BumpPage) ShortHelp() string {
	if p.preview != nil {
		return previewHelp()
	}
	switch p.step {
	case bumpVersionInput, bumpCommitInput:
		return KeyStyle.Render("enter") + " next · " + KeyStyle.Render("esc") + " back"
	case bumpConfirm:
		if p.mode == ModeCopy {
			return KeyStyle.Render("esc") + " back · " + KeyStyle.Render("tab") + " switch mode"
		}
		if p.mode == ModeSeeRun {
			return KeyStyle.Render("enter") + " preview · " + KeyStyle.Render("esc") + " back · " + KeyStyle.Render("tab") + " switch mode"
		}
		return KeyStyle.Render("enter") + " run · " + KeyStyle.Render("esc") + " back · " + KeyStyle.Render("tab") + " switch mode"
	case bumpDone:
		return KeyStyle.Render("enter") + " menu · " + KeyStyle.Render("esc") + " back"
	}
	return KeyStyle.Render("esc") + " back"
}

func (p *BumpPage) tag() string { return "v" + p.version }

func (p *BumpPage) plan() [][]string {
	return [][]string{
		{"git", "add", "."},
		{"git", "commit", "-m", p.commitMsg},
		{"git", "tag", p.tag()},
		{"git", "push", "origin", p.currentBranch},
		{"git", "push", "origin", p.tag()},
	}
}

func (p *BumpPage) Update(msg tea.Msg) (Page, tea.Cmd) {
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
			if p.step == bumpVersionInput || p.step == bumpDone {
				return p, func() tea.Msg { return goBackMsg{} }
			}
			p.step = p.previous()
			return p, nil
		}
		switch p.step {
		case bumpVersionInput:
			if key.Matches(msg, kEnter) {
				v := strings.TrimSpace(p.versionInput.Value())
				v = strings.TrimPrefix(v, "v")
				if v == "" {
					return p, nil
				}
				p.version = v
				p.commitInput.SetValue("Bump version to " + v)
				p.step = bumpCommitInput
				p.commitInput.Focus()
				return p, nil
			}
			var cmd tea.Cmd
			p.versionInput, cmd = p.versionInput.Update(msg)
			return p, cmd
		case bumpCommitInput:
			if key.Matches(msg, kEnter) {
				v := strings.TrimSpace(p.commitInput.Value())
				if v == "" {
					return p, nil
				}
				p.commitMsg = v
				p.step = bumpConfirm
				return p, nil
			}
			var cmd tea.Cmd
			p.commitInput, cmd = p.commitInput.Update(msg)
			return p, cmd
		case bumpConfirm:
			if p.mode == ModeCopy {
				return p, nil
			}
			if !key.Matches(msg, kEnter) {
				return p, nil
			}
			if p.mode == ModeSeeRun {
				p.preview = &previewState{cmd: git.JoinCmds(p.plan()), exec: p.start}
				return p, nil
			}
			return p.start()
		case bumpDone:
			if key.Matches(msg, kEnter) {
				return p, func() tea.Msg { return goBackMsg{} }
			}
		}
	case runStepMsg:
		return p.handleResult(msg)
	}
	return p, nil
}

func (p *BumpPage) previous() bumpStep {
	switch p.step {
	case bumpCommitInput:
		return bumpVersionInput
	case bumpConfirm:
		return bumpCommitInput
	}
	return bumpVersionInput
}

func (p *BumpPage) start() (Page, tea.Cmd) {
	p.step = bumpRunning
	p.log.Clear()
	p.log.Append(LogStep, "git add .")
	return p, runGit(bExecAdd, "add", ".")
}

func (p *BumpPage) handleResult(msg runStepMsg) (Page, tea.Cmd) {
	r := msg.result
	p.log.Append(LogOutput, trimOut(r.Output))
	if !r.OK() {
		// Empty commit after add is a soft failure — treat "nothing to commit"
		// as OK and proceed straight to tagging.
		if msg.stepID == bExecCommit && strings.Contains(strings.ToLower(r.Output), "nothing to commit") {
			p.log.Append(LogWarn, "nothing to commit — tagging existing HEAD")
			p.log.Append(LogStep, "git tag "+p.tag())
			return p, runGit(bExecTag, "tag", p.tag())
		}
		p.log.Append(LogError, "step failed — aborting")
		p.failed = true
		p.step = bumpDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	}
	switch msg.stepID {
	case bExecAdd:
		p.log.Append(LogSuccess, "added")
		p.log.Append(LogStep, "git commit -m "+strconvQuote(p.commitMsg))
		return p, runGit(bExecCommit, "commit", "-m", p.commitMsg)
	case bExecCommit:
		p.log.Append(LogSuccess, "committed")
		p.log.Append(LogStep, "git tag "+p.tag())
		return p, runGit(bExecTag, "tag", p.tag())
	case bExecTag:
		p.log.Append(LogSuccess, "tagged "+p.tag())
		p.log.Append(LogStep, "git push origin "+p.currentBranch)
		return p, runGit(bExecPushBranch, "push", "origin", p.currentBranch)
	case bExecPushBranch:
		p.log.Append(LogSuccess, "pushed "+p.currentBranch)
		p.log.Append(LogStep, "git push origin "+p.tag())
		return p, runGit(bExecPushTag, "push", "origin", p.tag())
	case bExecPushTag:
		p.log.Append(LogSuccess, "pushed "+p.tag())
		p.finished = true
		p.step = bumpDone
		return p, func() tea.Msg { return refreshRepoMsg{} }
	}
	return p, nil
}

func (p *BumpPage) View() string {
	left := p.renderLeft()
	right := p.log.Render(p.w/2-2, p.h)
	leftBoxed := PanelStyle.Width(p.w/2 - 2).Height(p.h - 2).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBoxed, right)
}

func (p *BumpPage) renderLeft() string {
	if p.preview != nil {
		return renderPreview(p.preview, p.w/2-4)
	}
	curTag := p.currentTag
	if curTag == "" {
		curTag = "(none)"
	}
	header := summaryBox("Repo", []kv{
		{"branch", p.currentBranch},
		{"latest tag", curTag},
	})
	switch p.step {
	case bumpVersionInput:
		return header + "\n\n" + renderInput("New version", p.versionInput)
	case bumpCommitInput:
		return header + "\n\n" + summaryBox("So far", []kv{
			{"version", p.version},
			{"tag", "v" + p.version},
		}) + "\n\n" + renderInput("Commit message", p.commitInput)
	case bumpConfirm, bumpRunning, bumpDone:
		box := summaryBox("Plan", []kv{
			{"branch", p.currentBranch},
			{"tag", p.tag()},
			{"commit", p.commitMsg},
		})
		if p.mode == ModeCopy && p.step == bumpConfirm {
			return box + "\n\n" + renderCodeBlockMulti("Run this:", git.JoinCmds(p.plan()), p.w/2-4)
		}
		if p.step == bumpConfirm {
			hint := "Press " + KeyStyle.Render("enter") + " to run."
			if p.mode == ModeSeeRun {
				hint = "Press " + KeyStyle.Render("enter") + " to preview the command before running."
			}
			return box + "\n\n" + InfoStyle.Render(hint)
		}
		if p.step == bumpDone {
			if p.failed {
				return box + "\n\n" + ErrorStyle.Render("Bump failed — see log.")
			}
			return box + "\n\n" + SuccessStyle.Render("Released "+p.tag()+" 🎉")
		}
		return box + "\n\n" + InfoStyle.Render("Running…")
	}
	return ""
}
