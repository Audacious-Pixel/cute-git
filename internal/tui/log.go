package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type LogKind int

const (
	LogInfo LogKind = iota
	LogStep
	LogOutput
	LogSuccess
	LogError
	LogWarn
)

type LogEntry struct {
	Kind LogKind
	Text string
}

type Log struct {
	entries []LogEntry
	max     int
}

func NewLog() *Log {
	return &Log{max: 500}
}

func (l *Log) Append(kind LogKind, text string) {
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		l.entries = append(l.entries, LogEntry{Kind: kind, Text: line})
	}
	if len(l.entries) > l.max {
		l.entries = l.entries[len(l.entries)-l.max:]
	}
}

func (l *Log) Clear() { l.entries = nil }

func (l *Log) Empty() bool { return len(l.entries) == 0 }

func (l *Log) Render(width, height int) string {
	if width < 4 {
		width = 4
	}
	if height < 3 {
		height = 3
	}
	inner := height - 2
	if inner < 1 {
		inner = 1
	}
	innerW := width - 4
	if innerW < 1 {
		innerW = 1
	}
	start := 0
	if len(l.entries) > inner {
		start = len(l.entries) - inner
	}
	var b strings.Builder
	for i := start; i < len(l.entries); i++ {
		e := l.entries[i]
		var styled string
		switch e.Kind {
		case LogStep:
			styled = lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("▸ " + e.Text)
		case LogSuccess:
			styled = SuccessStyle.Render("✓ " + e.Text)
		case LogError:
			styled = ErrorStyle.Render("✗ " + e.Text)
		case LogWarn:
			styled = WarnStyle.Render("! " + e.Text)
		case LogInfo:
			styled = InfoStyle.Render("• " + e.Text)
		default:
			styled = SubtleStyle.Render("  " + e.Text)
		}
		styled = lipgloss.NewStyle().MaxWidth(innerW).Render(styled)
		b.WriteString(styled)
		b.WriteByte('\n')
	}
	content := strings.TrimRight(b.String(), "\n")
	return LogPanelStyle.Width(width - 2).Height(inner).Render(content)
}
