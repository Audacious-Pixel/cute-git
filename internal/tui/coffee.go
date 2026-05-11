package tui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type CoffeePage struct {
	parent *Model
	w, h   int
	mode   Mode
}

func NewCoffeePage(parent *Model) *CoffeePage {
	return &CoffeePage{parent: parent}
}

func (p *CoffeePage) Init() tea.Cmd    { return nil }
func (p *CoffeePage) Title() string    { return "buy me a coffee" }
func (p *CoffeePage) SetSize(w, h int) { p.w, p.h = w, h }
func (p *CoffeePage) SetMode(m Mode)   { p.mode = m }

func (p *CoffeePage) ShortHelp() string {
	return KeyStyle.Render("esc") + " back"
}

func (p *CoffeePage) Update(msg tea.Msg) (Page, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		if key.Matches(k, kEsc) || key.Matches(k, kEnter) {
			return p, func() tea.Msg { return goBackMsg{} }
		}
	}
	return p, nil
}

func (p *CoffeePage) View() string {
	contentW := p.w - 6
	if contentW > 80 {
		contentW = 80
	}
	if contentW < 20 {
		contentW = 20
	}
	wrap := lipgloss.NewStyle().Width(contentW).Foreground(ColorFG)

	title := lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("Buy Me a Coffee ☕")
	tagline := lipgloss.NewStyle().Foreground(ColorCyan).Render("cute-git is free and always will be.")

	p1 := wrap.Render("It started as a personal tool — a handful of git commands I kept forgetting, wrapped in a terminal UI. Turns out other people forget them too.")
	p2 := wrap.Render("If cute-git saves you a few minutes a day (or just makes your terminal feel a little more fun), consider buying me a coffee. It keeps the project alive and the updates coming.")
	p3 := wrap.Render("No pressure. No paywalls. No \"premium tier.\" Just a small studio building tools we actually use.")

	link := lipgloss.NewStyle().Foreground(ColorPink).Bold(true).Render("☕ ") +
		lipgloss.NewStyle().Foreground(ColorCyan).Underline(true).Render("https://ko-fi.com/audaciouspixel")

	footer := SubtleStyle.Render("Made by Audacious Pixel — part of our Plenty Tools initiative.")

	body := title + "\n\n" +
		tagline + "\n\n" +
		p1 + "\n\n" +
		p2 + "\n\n" +
		p3 + "\n\n" +
		link + "\n\n" +
		footer

	return PanelStyle.Width(p.w - 2).Height(p.h - 2).Render(body)
}
