package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── System stats ──────────────────────────────────────────────────────────────

type sysStats struct {
	cpu    int // 0-100
	mem    int // 0-100
	netRx  int
	netTx  int
	procs  int
	daemon string // active daemon name
}

func (s *sysStats) tick(uptime int, daemon string) {
	// Oscillate CPU between 20-70%
	s.cpu = 20 + (uptime*7)%50
	if s.cpu > 70 {
		s.cpu = 70
	}

	// Memory trends up slowly then flattens at ~65%
	s.mem = 30 + uptime/4
	if s.mem > 65 {
		s.mem = 65
	}

	// Network packets grow with uptime
	s.netRx = uptime * 3
	s.netTx = uptime * 2

	// Processes
	s.procs = 84 + uptime/10
	if s.procs > 120 {
		s.procs = 120
	}

	s.daemon = daemon
}

// ── Heartbeat states ──────────────────────────────────────────────────────────

var hbChars = []string{"◐", "◓", "◑", "◒"}
var hbColors = []string{"#68d391", "#68d391", "#4a6a6a", "#2a4a4a"}

// ── Status bar render ─────────────────────────────────────────────────────────

func viewStatusBar(width int, s sysStats, blink bool, uptime int) string {
	if width < 30 {
		return ""
	}

	// Heartbeat
	hbIdx := uptime % len(hbChars)
	hb := lipgloss.NewStyle().
		Foreground(lipgloss.Color(hbColors[hbIdx])).
		Render(hbChars[hbIdx])

	// Left side: daemon + heartbeat + CPU
	left := fmt.Sprintf(" %s  %s  %s",
		sDim.Render(s.daemon),
		hb,
		cpuBarStr(s.cpu),
	)

	var right string
	if width >= 80 {
		right = fmt.Sprintf("%s %s %s %s %s %s %s",
			sDim.Render("PROCS"),
			sAccent.Render(fmt.Sprintf("%d", s.procs)),
			sDim.Render("·"),
			sDim.Render("MEM"),
			memBarStr(s.mem),
			sDim.Render("·"),
			sDim.Render(fmt.Sprintf("↑%d ↓%d", s.netTx, s.netRx)),
		)
	} else if width >= 50 {
		right = fmt.Sprintf("%s %s %s %s",
			sAccent.Render(fmt.Sprintf("%d", s.procs)),
			sDim.Render("↑"+fmt.Sprintf("%d", s.netTx)),
			sDim.Render("·"),
			sDim.Render(fmt.Sprintf("MEM %d%%", s.mem)),
		)
	} else {
		right = fmt.Sprintf("%s %s",
			sAccent.Render(fmt.Sprintf("%d", s.procs)),
			sDim.Render(fmt.Sprintf("%d%%", s.mem)),
		)
	}

	gap := width - stripANSIWidth(left) - stripANSIWidth(right)
	if gap < 1 {
		gap = 1
	}

	return fmt.Sprintf("%s%s%s",
		left,
		strings.Repeat(" ", gap),
		right,
	)
}

func cpuBarStr(pct int) string {
	filled := pct / 10
	empty := 10 - filled
	if empty < 0 {
		empty = 0
	}

	// Color the bar based on load
	var fillColor string
	switch {
	case pct >= 50:
		fillColor = "#f6ad55" // orange
	default:
		fillColor = "#68d391" // green
	}

	fill := lipgloss.NewStyle().Foreground(lipgloss.Color(fillColor)).Render(strings.Repeat("█", filled))
	emp := sDim.Render(strings.Repeat("░", empty))
	return fmt.Sprintf("%sCPU %s[%s%s] %d%%%s",
		sDim.Render(""),
		sDim.Render(""),
		fill, emp, pct,
		sDim.Render(""),
	)
}

func memBarStr(pct int) string {
	filled := pct / 10
	empty := 10 - filled
	if empty < 0 {
		empty = 0
	}

	fill := sGreen.Render(strings.Repeat("▓", filled))
	emp := sDim.Render(strings.Repeat("░", empty))
	return fmt.Sprintf("[%s%s] %d%%", fill, emp, pct)
}

// stripANSIWidth returns the visible width of a string (without ANSI codes).
func stripANSIWidth(s string) int {
	var count int
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			i++ // skip 'm'
		} else {
			count++
			i++
		}
	}
	return count
}