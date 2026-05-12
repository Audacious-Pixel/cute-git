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

// runStepMsg is emitted after a single git step runs.
type runStepMsg struct {
	stepID int
	result git.Result
}

func runGit(stepID int, args ...string) tea.Cmd {
	return func() tea.Msg {
		return runStepMsg{stepID: stepID, result: git.Run(args...)}
	}
}

func runGitIn(stepID int, dir string, args ...string) tea.Cmd {
	return func() tea.Msg {
		return runStepMsg{stepID: stepID, result: git.RunIn(dir, args...)}
	}
}

func runRaw(stepID int, name string, args ...string) tea.Cmd {
	return func() tea.Msg {
		return runStepMsg{stepID: stepID, result: git.RunRaw(name, args...)}
	}
}

// newInput builds a textinput with our color scheme.
func newInput(placeholder, initial string) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.SetValue(initial)
	ti.CharLimit = 256
	ti.Width = 50
	ti.Prompt = "› "
	ti.PromptStyle = lipgloss.NewStyle().Foreground(ColorPink).Bold(true)
	ti.TextStyle = lipgloss.NewStyle().Foreground(ColorFG)
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(ColorDim)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(ColorPink)
	ti.Focus()
	return ti
}

// renderChoice renders a horizontal/vertical multi-choice.
func renderChoice(label string, opts []string, cursor int) string {
	var lines []string
	lines = append(lines, LabelStyle.Render(label))
	for i, o := range opts {
		marker := "  "
		style := UnselectedItemStyle
		if i == cursor {
			marker = lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("▸ ")
			style = SelectedItemStyle
		}
		lines = append(lines, marker+style.Render(o))
	}
	return strings.Join(lines, "\n")
}

func renderInput(label string, ti textinput.Model) string {
	return LabelStyle.Render(label) + "\n" + ti.View()
}

func renderCodeBlock(title, cmd string) string {
	return InfoStyle.Render(title) + "\n" +
		CodeBlockStyle.Render(cmd) + "\n" +
		SubtleStyle.Render("(copy the command above and paste in your terminal)")
}

func renderCodeBlockMulti(title string, cmd string, width int) string {
	style := CodeBlockStyle
	if width > 6 {
		style = style.Width(width - 2)
	}
	return InfoStyle.Render(title) + "\n" +
		style.Render(cmd)
}

// previewState holds a pending command (or sequence) that is waiting for
// user confirmation in SEE-RUN mode. exec runs the actual work.
type previewState struct {
	cmd  string
	exec func() (Page, tea.Cmd)
}

// renderPreview renders the SEE-RUN preview block with a "press enter to run / esc to go back" hint.
func renderPreview(pv *previewState, width int) string {
	if pv == nil {
		return ""
	}
	return renderCodeBlockMulti("About to run:", pv.cmd, width) +
		"\n\n" + InfoStyle.Render("Press "+KeyStyle.Render("enter")+" to run, "+KeyStyle.Render("esc")+" to go back.")
}

// previewHelp returns the standard SEE-RUN preview help line for ShortHelp().
func previewHelp() string {
	return KeyStyle.Render("enter") + " run · " + KeyStyle.Render("esc") + " back · " + KeyStyle.Render("tab") + " switch mode"
}

// summary renders a key/value box for a step plan.
func summaryBox(title string, items []kv) string {
	var lines []string
	lines = append(lines, lipgloss.NewStyle().Foreground(ColorMagenta).Bold(true).Render(title))
	for _, it := range items {
		lines = append(lines, fmt.Sprintf("  %s %s",
			SubtleStyle.Render(it.K+":"),
			lipgloss.NewStyle().Foreground(ColorFG).Render(it.V),
		))
	}
	return strings.Join(lines, "\n")
}

type kv struct{ K, V string }

// commonKeys
var (
	kEnter  = key.NewBinding(key.WithKeys("enter"))
	kEsc    = key.NewBinding(key.WithKeys("esc"))
	kSpace  = key.NewBinding(key.WithKeys(" "))
	kUp     = key.NewBinding(key.WithKeys("up", "k"))
	kDown   = key.NewBinding(key.WithKeys("down", "j"))
	kLeft   = key.NewBinding(key.WithKeys("left", "h"))
	kRight  = key.NewBinding(key.WithKeys("right", "l"))
	kBackTab = key.NewBinding(key.WithKeys("shift+tab"))
)

// resultBadge formats a quick badge for a git.Result.
func resultBadge(r git.Result) string {
	if r.OK() {
		return SuccessStyle.Render("✓ ok")
	}
	return ErrorStyle.Render("✗ failed")
}

// trimOut trims and returns "(no output)" for empty.
func trimOut(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(no output)"
	}
	return s
}
