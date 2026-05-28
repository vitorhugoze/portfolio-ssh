package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Msgs ──────────────────────────────────────────────────────────────────────

type bootDoneMsg struct{}
type bootTickMsg struct{}

// ── Boot model ────────────────────────────────────────────────────────────────

const bootBarLen = 24
const bootStepCount = 6

// bigLogo is a large ASCII art for "VITOR" in box-drawing characters.
const bigLogo = `
██████╗ ██╗   ██╗██╗████████╗ ██████╗ ██████╗
██╔══██╗██║   ██║██║╚══██╔══╝██╔═══██╗██╔══██╗
██║  ██║██║   ██║██║   ██║   ██║   ██║██████╔╝
██║  ██║╚██╗ ██╔╝██║   ██║   ██║   ██║██╔══██╗
██████╔╝ ╚████╔╝ ██║   ██║   ╚██████╔╝██║  ██║
╚═════╝   ╚═══╝  ╚═╝   ╚═╝    ╚═════╝ ╚═╝  ╚═╝`

// barChars cycles through animated fill characters.
var barChars = []string{"▏", "▎", "▍", "▌", "▋", "▊", "▉", "█"}

type bootModel struct {
	width    int
	height   int
	progress int // 0 .. bootBarLen
	tick     int // raw tick counter

	logoFade int // how many logo lines are currently visible
}

func newBootModel(w, h int) bootModel {
	return bootModel{width: w, height: h}
}

func (b bootModel) Init() tea.Cmd {
	return bootTick()
}

func bootTick() tea.Cmd {
	return tea.Tick(70*time.Millisecond, func(time.Time) tea.Msg {
		return bootTickMsg{}
	})
}

func (b bootModel) Update(msg tea.Msg) (bootModel, tea.Cmd) {
	switch msg.(type) {
	case bootTickMsg:
		b.tick++
		b.progress = b.tick

		// logo fades in over first 8 ticks
		logoLines := strings.Count(bigLogo, "\n")
		if b.tick < 8 {
			b.logoFade = b.tick
		} else {
			b.logoFade = logoLines
		}

		if b.progress >= bootBarLen {
			b.progress = bootBarLen
			return b, func() tea.Msg { return bootDoneMsg{} }
		}
		return b, bootTick()
	}
	return b, nil
}

func (b bootModel) View() string {
	var sb strings.Builder

	// ── Big ASCII Logo ──
	logoLines := strings.Split(bigLogo, "\n")
	showLines := b.logoFade
	if showLines > len(logoLines) {
		showLines = len(logoLines)
	}
	for i := 0; i < showLines; i++ {
		line := logoLines[i]
		// color each line with a gradient: first line accent, last line green
		var style lipgloss.Style
		switch {
		case i == 0:
			style = sAccent
		case i == showLines-1:
			style = sGreen
		default:
			// interpolate between accent and green
			style = lipgloss.NewStyle().Foreground(lipgloss.Color(
				interpColor(i, showLines, "#ffff89", "#68d391"),
			))
		}
		sb.WriteString("  ")
		sb.WriteString(style.Render(line))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")

	// ── Subtitle ──
	sb.WriteString("  ")
	sb.WriteString(sMuted.Render("SOFTWARE ENGINEER  ·  BLUMENAU, BR"))
	sb.WriteString("\n\n")

	// ── Progress bar ──
	filled := b.progress
	empty := bootBarLen - filled

	// animated bar character
	barCh := barChars[b.tick%len(barChars)]

	bar := sAccent.Render(strings.Repeat("█", filled))
	if filled > 0 {
		bar += sAccent.Render(barCh)
		empty--
	}
	if empty > 0 {
		bar += sDim.Render(strings.Repeat("░", empty))
	}

	pct := (filled * 100) / bootBarLen
	sb.WriteString(fmt.Sprintf("  [%s] %3d%%\n", bar, pct))
	sb.WriteString("\n")

	// ── Boot steps ──
	steps := []struct {
		label   string
		trigger int
		msg     string
	}{
		{"KERNEL_INIT  ", 2, "loading system core v4.2.1..."},
		{"NETWORK_STACK", 6, "establishing encrypted tunnel..."},
		{"STACK_LOAD   ", 10, "resolving 36 capability modules..."},
		{"CLOUD_SYNC   ", 14, "synchronizing remote assets..."},
		{"AI_CORE      ", 18, "initializing neural pathways..."},
		{"AGENT_READY  ", 22, "system online. awaiting input."},
	}

	for _, s := range steps {
		if b.progress >= s.trigger {
			sb.WriteString(fmt.Sprintf("  %s  %s  %s\n",
				sMuted.Render(s.label),
				sDim.Render("·····"),
				sGreen.Render("OK"),
			))
		} else if b.progress >= s.trigger-3 {
			dots := strings.Repeat("·", (b.progress-(s.trigger-3))*3)
			// flashing dots
			if b.tick%4 < 2 {
				sb.WriteString(fmt.Sprintf("  %s  %s\n",
					sMuted.Render(s.label),
					sDim.Render(dots),
				))
			} else {
				sb.WriteString(fmt.Sprintf("  %s  %s\n",
					sMuted.Render(s.label),
					sGreen.Render(dots),
				))
			}
		}
	}

	// ── Status line at bottom ──
	sb.WriteString("\n")
	sb.WriteString("  ")
	sb.WriteString(sDim.Render("SYSTEM LOAD: "))
	sb.WriteString(sGreen.Render(fmt.Sprintf("%d%%", 15+b.progress*3)))
	sb.WriteString(sDim.Render("  |  "))
	sb.WriteString(sDim.Render("SEC: "))
	sb.WriteString(sAccent.Render(fmt.Sprintf("%d", b.tick)))
	sb.WriteString("\n\n")
	sb.WriteString(sDim.Italic(true).Render("  [any key to skip]  "))

	return sb.String()
}

// interpColor returns a hex color string interpolated between a and b at t/nt.
func interpColor(i, n int, a, b string) string {
	if n <= 1 {
		return b
	}
	t := float64(i) / float64(n-1)
	// parse RGB
	r1, g1, b1 := parseHex(a)
	r2, g2, b2 := parseHex(b)
	r := int(float64(r1)*(1-t) + float64(r2)*t)
	g := int(float64(g1)*(1-t) + float64(g2)*t)
	bl := int(float64(b1)*(1-t) + float64(b2)*t)
	return fmt.Sprintf("#%02x%02x%02x", r, g, bl)
}

func parseHex(h string) (int, int, int) {
	h = strings.TrimPrefix(h, "#")
	if len(h) != 6 {
		return 0, 0, 0
	}
	var r, g, b int
	fmt.Sscanf(h, "%02x%02x%02x", &r, &g, &b)
	return r, g, b
}
