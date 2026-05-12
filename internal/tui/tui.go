package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Audacious-Pixel/cute-git/internal/git"
)

type Mode int

const (
	ModeRun Mode = iota
	ModeCopy
	ModeSeeRun
)

func (m Mode) String() string {
	switch m {
	case ModeCopy:
		return "COPY"
	case ModeSeeRun:
		return "SEE-RUN"
	}
	return "RUN"
}

type RepoInfo struct {
	Path   string
	Branch string
	Dirty  bool
	IsRepo bool
}

func loadRepoInfo() RepoInfo {
	cwd, _ := os.Getwd()
	info := RepoInfo{Path: cwd}
	if !git.IsRepo() {
		return info
	}
	info.IsRepo = true
	if r, err := git.RepoRoot(); err == nil {
		info.Path = r
	}
	if b, err := git.CurrentBranch(); err == nil {
		info.Branch = b
	}
	if d, err := git.IsDirty(); err == nil {
		info.Dirty = d
	}
	return info
}

type Page interface {
	Init() tea.Cmd
	Update(tea.Msg) (Page, tea.Cmd)
	View() string
	Title() string
	ShortHelp() string
	SetSize(w, h int)
	SetMode(Mode)
}

type goBackMsg struct{}

func GoBack() tea.Msg { return goBackMsg{} }

type refreshRepoMsg struct{}

func RefreshRepo() tea.Msg { return refreshRepoMsg{} }

type Model struct {
	width, height int
	mode          Mode
	repo          RepoInfo
	page          Page
	err           error
	quitting      bool
}

func New() *Model {
	m := &Model{
		mode: ModeRun,
		repo: loadRepoInfo(),
	}
	m.page = NewMenuPage(m)
	return m
}

func (m *Model) Init() tea.Cmd {
	if m.page != nil {
		return m.page.Init()
	}
	return nil
}

var (
	keyQuit = key.NewBinding(key.WithKeys("q", "ctrl+c"))
	keyTab  = key.NewBinding(key.WithKeys("tab"))
	keyEsc  = key.NewBinding(key.WithKeys("esc"))
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.page != nil {
			m.page.SetSize(m.contentWidth(), m.contentHeight())
		}
	case tea.KeyMsg:
		if key.Matches(msg, keyTab) {
			switch m.mode {
			case ModeRun:
				m.mode = ModeCopy
			case ModeCopy:
				m.mode = ModeSeeRun
			default:
				m.mode = ModeRun
			}
			if m.page != nil {
				m.page.SetMode(m.mode)
			}
			return m, nil
		}
		if _, isMenu := m.page.(*MenuPage); isMenu && key.Matches(msg, keyQuit) {
			m.quitting = true
			return m, tea.Quit
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+c"))) {
			m.quitting = true
			return m, tea.Quit
		}
	case goBackMsg:
		m.page = NewMenuPage(m)
		m.page.SetSize(m.contentWidth(), m.contentHeight())
		m.page.SetMode(m.mode)
		return m, m.page.Init()
	case refreshRepoMsg:
		m.repo = loadRepoInfo()
		return m, nil
	}
	if m.page != nil {
		var cmd tea.Cmd
		m.page, cmd = m.page.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) contentWidth() int {
	w := m.width
	if w < 40 {
		w = 80
	}
	return w
}

func (m *Model) contentHeight() int {
	// header: 3 lines (top border, content, bottom border)
	// footer: 1 line
	h := m.height - 4
	if h < 10 {
		h = 20
	}
	return h
}

func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	w := m.contentWidth()
	header := m.renderHeader(w)
	var body string
	if m.page != nil {
		body = m.page.View()
	}
	footer := m.renderFooter(w)
	bodyH := m.height - lipgloss.Height(header) - lipgloss.Height(footer)
	if bodyH < 1 {
		bodyH = 1
	}
	body = lipgloss.Place(w, bodyH, lipgloss.Left, lipgloss.Top, body)
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m *Model) renderHeader(w int) string {
	title := TitleStyle.Render("cute-git")
	repo := m.repo.Path
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(repo, home) {
		repo = "~" + strings.TrimPrefix(repo, home)
	}
	branch := m.repo.Branch
	state := ""
	if !m.repo.IsRepo {
		state = WarnStyle.Render("not a git repo")
	} else if m.repo.Dirty {
		state = DirtyStyle.Render("● dirty")
	} else {
		state = CleanStyle.Render("● clean")
	}
	left := lipgloss.JoinHorizontal(lipgloss.Top,
		title,
		"  ",
		PathStyle.Render(repo),
		"  ",
		SubtleStyle.Render("⎇ "),
		BranchStyle.Render(orDash(branch)),
		"  ",
		state,
	)
	page := SubtleStyle.Render("· " + m.page.Title())
	line := lipgloss.JoinHorizontal(lipgloss.Top, left, "  ", page)
	box := HeaderBoxStyle.Width(w - 2).Render(line)
	return box
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func (m *Model) renderFooter(w int) string {
	var modeBadge string
	switch m.mode {
	case ModeRun:
		modeBadge = ModeRunStyle.Render(" RUN ")
	case ModeCopy:
		modeBadge = ModeCopyStyle.Render(" COPY ")
	case ModeSeeRun:
		modeBadge = ModeSeeRunStyle.Render(" SEE-RUN ")
	}
	hint := m.page.ShortHelp()
	if hint == "" {
		hint = defaultHelp()
	}
	left := lipgloss.JoinHorizontal(lipgloss.Top, modeBadge, "  ", HintStyle.Render(hint))
	right := HintStyle.Render(fmt.Sprintf("mode: %s", m.mode))
	gap := w - lipgloss.Width(left) - lipgloss.Width(right) - 4
	if gap < 1 {
		gap = 1
	}
	line := left + strings.Repeat(" ", gap) + right
	return FooterStyle.Render(line)
}

func defaultHelp() string {
	return KeyStyle.Render("q") + " quit · " +
		KeyStyle.Render("enter") + " select · " +
		KeyStyle.Render("esc") + " back · " +
		KeyStyle.Render("tab") + " switch mode"
}

func Run() error {
	p := tea.NewProgram(New(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// Helpers shared across pages

func displayPath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return filepath.Clean(p)
}
