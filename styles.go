package main

import "github.com/charmbracelet/lipgloss"

// ── Palette ───────────────────────────────────────────────────────────────────

const (
	clrAccent = lipgloss.Color("#ffff89")
	clrText   = lipgloss.Color("#ffe6cb")
	clrMuted  = lipgloss.Color("#4a6a6a")
	clrDim    = lipgloss.Color("#2a4a4a")
	clrGreen  = lipgloss.Color("#68d391")
	clrRed    = lipgloss.Color("#fc8181")
	clrBorder = lipgloss.Color("#1e3a3a")
	clrGlitch = lipgloss.Color("#00ff88")

	// log level colours
	clrLvlInfo = lipgloss.Color("#68d391") // green
	clrLvlData = lipgloss.Color("#63b3ed") // blue
	clrLvlWarn = lipgloss.Color("#f6ad55") // orange
	clrLvlSys  = lipgloss.Color("#ffff89") // accent/yellow
	clrTs      = lipgloss.Color("#2a5a5a") // dim timestamp

	// panel
	clrPanelBorder    = lipgloss.Color("#1e3a3a")
	clrPanelBorderSel = lipgloss.Color("#ffff89")
)

// ── Base styles ───────────────────────────────────────────────────────────────

var (
	sAccent = lipgloss.NewStyle().Foreground(clrAccent).Bold(true)
	sText   = lipgloss.NewStyle().Foreground(clrText)
	sMuted  = lipgloss.NewStyle().Foreground(clrMuted)
	sDim    = lipgloss.NewStyle().Foreground(clrDim)
	sGreen  = lipgloss.NewStyle().Foreground(clrGreen)
	sGlitch = lipgloss.NewStyle().Foreground(clrGlitch)

	// log level badges
	sLvlInfo = lipgloss.NewStyle().Foreground(clrLvlInfo).Bold(true)
	sLvlData = lipgloss.NewStyle().Foreground(clrLvlData).Bold(true)
	sLvlWarn = lipgloss.NewStyle().Foreground(clrLvlWarn).Bold(true)
	sLvlSys  = lipgloss.NewStyle().Foreground(clrLvlSys).Bold(true)
	sLvlHigh = lipgloss.NewStyle().Foreground(clrAccent).Bold(true).Italic(true)
	sTs      = lipgloss.NewStyle().Foreground(clrTs)
	sLogText = lipgloss.NewStyle().Foreground(clrText)

	// menu panel
	sMenuSelected = lipgloss.NewStyle().
			Foreground(clrAccent).
			Bold(true)
	sMenuNormal = lipgloss.NewStyle().
			Foreground(clrMuted)
	sMenuTag = lipgloss.NewStyle().
			Foreground(clrDim)

	// section header
	sHeaderSelected = lipgloss.NewStyle().
			Foreground(clrAccent).
			Bold(true)
	sHeaderNormal = lipgloss.NewStyle().
			Foreground(clrText)

	sDivider = lipgloss.NewStyle().Foreground(clrBorder)

	sHintKey = lipgloss.NewStyle().
			Foreground(clrAccent).
			Bold(true)
	sHintDesc = lipgloss.NewStyle().
			Foreground(clrMuted)
)

func divider(w int) string {
	if w <= 0 {
		w = 60
	}
	line := ""
	for i := 0; i < w; i++ {
		line += "─"
	}
	return sDivider.Render(line)
}