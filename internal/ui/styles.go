package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// palette holds a theme's colours as #rrggbb, for lipgloss and glamour.
type palette struct {
	accent, text, muted, faint, green, yellow, red, selBg, selBlurBg string
	blue, orange, purple, pink, grey                                 string
}

var (
	darkPalette = palette{
		accent: "#A594FF", text: "#E6E6EA", muted: "#9A9AA6", faint: "#4A4A55",
		green: "#5FD787", yellow: "#E5C07B", red: "#FF7B72", selBg: "#3B2F7A", selBlurBg: "#2E2E36",
		blue: "#61AFEF", orange: "#F5A05A", purple: "#C792EA", pink: "#F78FB3", grey: "#8B8B96",
	}
	lightPalette = palette{
		accent: "#5A3FD6", text: "#1F1F24", muted: "#6B6B76", faint: "#B4B4BE",
		green: "#1F7A3A", yellow: "#9A6700", red: "#B42318", selBg: "#DCD5FF", selBlurBg: "#E8E8EE",
		blue: "#0B63C5", orange: "#C2410C", purple: "#7E3AF2", pink: "#C0267A", grey: "#76767F",
	}
)

// theme holds the colours and styles for one terminal background.
type theme struct {
	dark bool
	pal  palette

	cAccent, cText, cMuted, cFaint, cGreen, cYellow, cRed, cSelBg, cSelBlurBg color.Color

	title, titleMuted       lipgloss.Style
	sectionHeader           lipgloss.Style
	muted, faintText        lipgloss.Style
	green, yellow, red      lipgloss.Style
	blue, pink, accent      lipgloss.Style
	bold                    lipgloss.Style
	rowSelected, rowBlurred lipgloss.Style
	status                  lipgloss.Style
}

func newTheme(dark bool) theme {
	p := lightPalette
	if dark {
		p = darkPalette
	}
	c := lipgloss.Color
	t := theme{
		dark:       dark,
		pal:        p,
		cAccent:    c(p.accent),
		cText:      c(p.text),
		cMuted:     c(p.muted),
		cFaint:     c(p.faint),
		cGreen:     c(p.green),
		cYellow:    c(p.yellow),
		cRed:       c(p.red),
		cSelBg:     c(p.selBg),
		cSelBlurBg: c(p.selBlurBg),
	}
	t.title = lipgloss.NewStyle().Bold(true).Foreground(t.cAccent)
	t.titleMuted = lipgloss.NewStyle().Foreground(t.cMuted)
	t.sectionHeader = lipgloss.NewStyle().Bold(true).Foreground(t.cAccent)
	t.muted = lipgloss.NewStyle().Foreground(t.cMuted)
	t.faintText = lipgloss.NewStyle().Foreground(t.cFaint)
	t.green = lipgloss.NewStyle().Foreground(t.cGreen)
	t.yellow = lipgloss.NewStyle().Foreground(t.cYellow)
	t.red = lipgloss.NewStyle().Foreground(t.cRed)
	t.blue = lipgloss.NewStyle().Foreground(c(p.blue))
	t.pink = lipgloss.NewStyle().Foreground(c(p.pink))
	t.accent = lipgloss.NewStyle().Foreground(t.cAccent)
	t.bold = lipgloss.NewStyle().Bold(true).Foreground(t.cText)
	t.rowSelected = lipgloss.NewStyle().Bold(true).Foreground(t.cText).Background(t.cSelBg)
	t.rowBlurred = lipgloss.NewStyle().Foreground(t.cText).Background(t.cSelBlurBg)
	t.status = lipgloss.NewStyle().Foreground(t.cYellow)
	return t
}

func (t theme) pane(focused bool) lipgloss.Style {
	c := t.cFaint
	if focused {
		c = t.cAccent
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(c)
}

// fit returns s cut or padded to exactly w columns and h lines.
func fit(s string, w, h int) string {
	if w < 0 {
		w = 0
	}
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for i, l := range lines {
		lines[i] = padRight(ansi.Truncate(l, w, ""), w)
	}
	for len(lines) < h {
		lines = append(lines, strings.Repeat(" ", w))
	}
	return strings.Join(lines, "\n")
}

func padRight(s string, w int) string {
	if n := lipgloss.Width(s); n < w {
		return s + strings.Repeat(" ", w-n)
	}
	return s
}

// truncate cuts s to w columns with an ellipsis.
func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return ansi.Truncate(s, w, "…")
}
