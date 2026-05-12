package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
)

var (
	ColorBG        = lipgloss.Color("#0e0e14")
	ColorFG        = lipgloss.Color("#e6e6e6")
	ColorPink      = lipgloss.Color("#ff5fd2")
	ColorMagenta   = lipgloss.Color("#c061cb")
	ColorCyan      = lipgloss.Color("#5fd7ff")
	ColorGreen     = lipgloss.Color("#5fff87")
	ColorYellow    = lipgloss.Color("#ffd75f")
	ColorRed       = lipgloss.Color("#ff5f87")
	ColorDim       = lipgloss.Color("#6c6c80")
	ColorBorder    = lipgloss.Color("#3a3a52")
	ColorBorderHi  = lipgloss.Color("#ff5fd2")
	ColorPanel     = lipgloss.Color("#1a1a26")
)

var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPink).
			Padding(0, 1)

	SubtleStyle = lipgloss.NewStyle().Foreground(ColorDim)

	HeaderBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorBorderHi).
			Padding(0, 1)

	PanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorBorder).
			Padding(0, 1)

	LogPanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorCyan).
			Padding(0, 1)

	FocusedPanelStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColorPink).
				Padding(0, 1)

	FooterStyle = lipgloss.NewStyle().
			Foreground(ColorDim).
			Padding(0, 1)

	KeyStyle = lipgloss.NewStyle().Foreground(ColorCyan).Bold(true)
	HintStyle = lipgloss.NewStyle().Foreground(ColorDim)

	ModeRunStyle    = lipgloss.NewStyle().Foreground(ColorGreen).Bold(true)
	ModeCopyStyle   = lipgloss.NewStyle().Foreground(ColorYellow).Bold(true)
	ModeSeeRunStyle = lipgloss.NewStyle().Foreground(ColorCyan).Bold(true)

	SuccessStyle = lipgloss.NewStyle().Foreground(ColorGreen)
	ErrorStyle   = lipgloss.NewStyle().Foreground(ColorRed)
	WarnStyle    = lipgloss.NewStyle().Foreground(ColorYellow)
	InfoStyle    = lipgloss.NewStyle().Foreground(ColorCyan)

	BranchStyle = lipgloss.NewStyle().Foreground(ColorPink).Bold(true)
	PathStyle   = lipgloss.NewStyle().Foreground(ColorCyan)
	DirtyStyle  = lipgloss.NewStyle().Foreground(ColorYellow)
	CleanStyle  = lipgloss.NewStyle().Foreground(ColorGreen)

	CodeBlockStyle = lipgloss.NewStyle().
			Foreground(ColorCyan).
			Background(ColorPanel).
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorCyan)

	SelectedItemStyle = lipgloss.NewStyle().
				Foreground(ColorPink).
				Bold(true)

	UnselectedItemStyle = lipgloss.NewStyle().Foreground(ColorFG)

	LabelStyle = lipgloss.NewStyle().Foreground(ColorMagenta).Bold(true)
)

const Banner = ` ▄▄▄▄▄▄▄                          ▄▄▄▄▄▄▄
███▀▀▀▀▀        ██               ███▀▀▀▀▀  ▀▀  ██
███      ██ ██ ▀██▀▀ ▄█▀█▄       ███       ██ ▀██▀▀
███      ██ ██  ██   ██▄█▀ ▀▀▀▀▀ ███  ███▀ ██  ██
▀███████ ▀██▀█  ██   ▀█▄▄▄       ▀██████▀  ██▄ ██`

// GradientText applies a multi-stop horizontal+vertical gradient to text.
// Stops are interpolated in CIE Luv space for smoother transitions.
func GradientText(s string, stops ...string) string {
	if len(stops) < 2 {
		return s
	}
	cs := make([]colorful.Color, len(stops))
	for i, hex := range stops {
		c, err := colorful.Hex(hex)
		if err != nil {
			c = colorful.Color{R: 1, G: 1, B: 1}
		}
		cs[i] = c
	}
	lines := strings.Split(s, "\n")
	maxLen := 0
	for _, l := range lines {
		if rl := len([]rune(l)); rl > maxLen {
			maxLen = rl
		}
	}
	if maxLen == 0 {
		return s
	}
	rows := len(lines)
	if rows == 0 {
		rows = 1
	}
	var out []string
	for y, l := range lines {
		runes := []rune(l)
		var b strings.Builder
		for x, r := range runes {
			// diagonal mix: weight x more than y for a sweeping horizontal feel
			denomX := float64(maxLen - 1)
			if denomX <= 0 {
				denomX = 1
			}
			tx := float64(x) / denomX
			ty := 0.0
			if rows > 1 {
				ty = float64(y) / float64(rows-1)
			}
			t := 0.75*tx + 0.25*ty
			if t < 0 {
				t = 0
			}
			if t > 1 {
				t = 1
			}
			c := sampleGradient(cs, t)
			b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(c.Hex())).Render(string(r)))
		}
		out = append(out, b.String())
	}
	return strings.Join(out, "\n")
}

func sampleGradient(stops []colorful.Color, t float64) colorful.Color {
	if t <= 0 {
		return stops[0]
	}
	if t >= 1 {
		return stops[len(stops)-1]
	}
	scaled := t * float64(len(stops)-1)
	idx := int(scaled)
	if idx >= len(stops)-1 {
		return stops[len(stops)-1]
	}
	local := scaled - float64(idx)
	return stops[idx].BlendLuv(stops[idx+1], local).Clamped()
}
