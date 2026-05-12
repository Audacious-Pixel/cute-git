package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type menuItem struct {
	icon  string
	title string
	desc  string
	build func(parent *Model) Page
}

type MenuPage struct {
	parent *Model
	items  []menuItem
	cursor int
	mode   Mode
	w, h   int
}

func NewMenuPage(parent *Model) *MenuPage {
	return &MenuPage{
		parent: parent,
		items: []menuItem{
			{"⚡", "Git Next", "Commit, push, optionally merge, and start the next branch", func(p *Model) Page { return NewGitNextPage(p) }},
			{"🌱", "New Repo", "Init this folder, connect it to a fresh remote, and push", func(p *Model) Page { return NewInitPage(p) }},
			{"📦", "Clone Repos", "Paste git URLs (one per line) and clone in parallel", func(p *Model) Page { return NewClonePage(p) }},
			{"🔄", "Pull / Sync", "Pull from remote with optional stash and rebase", func(p *Model) Page { return NewPullPage(p) }},
			{"🔀", "Switch Branch", "Switch between local and remote branches", func(p *Model) Page { return NewSwitchPage(p) }},
			{"📦", "Stash Manager", "Stash, list, pop, apply, and drop", func(p *Model) Page { return NewStashPage(p) }},
			{"🔧", "Fix Nested .git", "Detect and remove nested .git folders", func(p *Model) Page { return NewNestedPage(p) }},
			{"🔗", "Remotes", "Show, add, change, or remove git remotes", func(p *Model) Page { return NewRemotesPage(p) }},
			{"🚀", "Fix Upstream", "Set the current branch's upstream to origin/<branch>", func(p *Model) Page { return NewUpstreamPage(p) }},
			{"🔖", "Bump Version", "Commit, tag vX.Y.Z, and push the branch + tag", func(p *Model) Page { return NewBumpPage(p) }},
			{"🧰", "Settings", "Configure user identity and install the git next alias", func(p *Model) Page { return NewSettingsPage(p) }},
			{"☕", "Buy Me a Coffee", "Support cute-git — it stays free, this just keeps it alive", func(p *Model) Page { return NewCoffeePage(p) }},
		},
	}
}

func (p *MenuPage) Init() tea.Cmd                          { return nil }
func (p *MenuPage) Title() string                          { return "menu" }
func (p *MenuPage) SetSize(w, h int)                       { p.w, p.h = w, h }
func (p *MenuPage) SetMode(m Mode)                         { p.mode = m }
func (p *MenuPage) ShortHelp() string {
	return KeyStyle.Render("↑/↓") + " move · " +
		KeyStyle.Render("enter") + " select · " +
		KeyStyle.Render("tab") + " switch mode · " +
		KeyStyle.Render("q") + " quit"
}

func (p *MenuPage) Update(msg tea.Msg) (Page, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch {
		case key.Matches(k, key.NewBinding(key.WithKeys("up", "k"))):
			if p.cursor > 0 {
				p.cursor--
			}
		case key.Matches(k, key.NewBinding(key.WithKeys("down", "j"))):
			if p.cursor < len(p.items)-1 {
				p.cursor++
			}
		case key.Matches(k, key.NewBinding(key.WithKeys("home", "g"))):
			p.cursor = 0
		case key.Matches(k, key.NewBinding(key.WithKeys("end", "G"))):
			p.cursor = len(p.items) - 1
		case key.Matches(k, key.NewBinding(key.WithKeys("enter"))):
			page := p.items[p.cursor].build(p.parent)
			page.SetSize(p.w, p.h)
			page.SetMode(p.mode)
			return page, page.Init()
		}
	}
	return p, nil
}

func (p *MenuPage) View() string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().PaddingLeft(2).Render(GradientText(Banner, "#ff5fd2", "#c061cb", "#7aa2ff", "#5fd7ff")))
	b.WriteString("\n\n")
	iconCell := lipgloss.NewStyle().Width(3)
	for i, it := range p.items {
		selected := i == p.cursor
		var line string
		icon := iconCell.Render(it.icon)
		if selected {
			marker := lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("▸ ")
			titlePart := SelectedItemStyle.Render(it.title)
			descPart := lipgloss.NewStyle().Foreground(ColorCyan).Render("  " + it.desc)
			line = marker + icon + titlePart + descPart
		} else {
			marker := "  "
			titlePart := UnselectedItemStyle.Render(it.title)
			descPart := SubtleStyle.Render("  " + it.desc)
			line = marker + icon + titlePart + descPart
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return PanelStyle.Width(p.w - 2).Height(p.h - 2).Render(b.String())
}
