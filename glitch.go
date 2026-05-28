package main

import (
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Timing ────────────────────────────────────────────────────────────────────

const (
	tickInterval     = 35 // ms per global tick — faster pace
	waveSpread       = 1  // ticks between each line starting
	scrambleDuration = 8  // ticks a line stays in scramble/flash phase
	totalGlitchDur   = scrambleDuration + 4 // extra ticks for reveal phase
)

const glitchChars = "!@#$%^&*<>?/|\\[]{}~`0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// ── Glitch phase ──────────────────────────────────────────────────────────────

type glitchPhase int

const (
	gPhaseScramble glitchPhase = iota
	gPhaseFlash
	gPhaseReveal
	gPhaseDone
)

// ── glitchTickMsg ──────────────────────────────────────────────────────────────

type glitchTickMsg struct{ id int }

func glitchTickCmd(id int) tea.Cmd {
	return tea.Tick(tickInterval*time.Millisecond, func(time.Time) tea.Msg {
		return glitchTickMsg{id: id}
	})
}

// ── lineDec — state for a single line ────────────────────────────────────────

type lineDec struct {
	target      []rune
	current     []rune
	startAt     int // global tick when this line begins
	revealedIdx int // number of characters revealed so far (used in reveal phase)
}

func newLineDec(target string, startAt int) lineDec {
	runes := []rune(target)
	cur := make([]rune, len(runes))
	copy(cur, runes)
	return lineDec{target: runes, current: cur, startAt: startAt}
}

func (l *lineDec) phase(tick int) glitchPhase {
	rel := tick - l.startAt
	if rel < 0 {
		return gPhaseDone // show clean text before starting
	}
	if rel < scrambleDuration/3 {
		return gPhaseScramble
	}
	if rel < scrambleDuration {
		return gPhaseFlash
	}
	if rel < totalGlitchDur {
		return gPhaseReveal
	}
	return gPhaseDone
}

// render returns the line's visual string at the given global tick.
func (l *lineDec) render(tick int) string {
	p := l.phase(tick)
	switch p {
	case gPhaseDone:
		return string(l.target)
	case gPhaseScramble:
		return l.renderScramble()
	case gPhaseFlash:
		return l.renderFlash(tick)
	case gPhaseReveal:
		return l.renderReveal(tick)
	}
	return string(l.target)
}

func (l *lineDec) renderScramble() string {
	var sb strings.Builder
	for _, r := range l.target {
		if r == ' ' {
			sb.WriteRune(r)
		} else {
			g := rune(glitchChars[rand.Intn(len(glitchChars))])
			sb.WriteString(sGlitch.Render(string(g)))
		}
	}
	return sb.String()
}

// Color palette for flash phase
var flashColors = []lipgloss.Color{
	lipgloss.Color("#00ff88"), // green
	lipgloss.Color("#00ffff"), // cyan
	lipgloss.Color("#ffff89"), // yellow
	lipgloss.Color("#ff00ff"), // magenta
}

func (l *lineDec) renderFlash(tick int) string {
	col := flashColors[(tick/2)%len(flashColors)]
	flashStyle := lipgloss.NewStyle().Foreground(col).Bold(true)
	var sb strings.Builder
	for _, r := range l.target {
		if r == ' ' {
			sb.WriteRune(r)
		} else {
			g := rune(glitchChars[rand.Intn(len(glitchChars))])
			sb.WriteString(flashStyle.Render(string(g)))
		}
	}
	return sb.String()
}

func (l *lineDec) renderReveal(tick int) string {
	rel := tick - l.startAt
	revealProgress := rel - scrambleDuration
	totalReveal := totalGlitchDur - scrambleDuration // 4 ticks

	// Reveal characters gradually: each tick reveals more chars
	charsToReveal := len(l.target) * (revealProgress + 1) / totalReveal
	if charsToReveal > len(l.target) {
		charsToReveal = len(l.target)
	}

	// "glow" effect: brighter green for just-revealed chars
	glowStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#aaffcc")).Bold(true)

	var sb strings.Builder
	for i, r := range l.target {
		if r == ' ' {
			sb.WriteRune(r)
		} else if i < charsToReveal {
			if i >= charsToReveal-1 {
				// Last revealed character gets a glow effect
				sb.WriteString(glowStyle.Render(string(r)))
			} else {
				sb.WriteString(sGlitch.Render(string(r)))
			}
		} else {
			g := rune(glitchChars[rand.Intn(len(glitchChars))])
			sb.WriteString(sDim.Render(string(g)))
		}
	}
	return sb.String()
}

// ── glitchBlock — manages all lines for one section ──────────────────────────

type glitchBlock struct {
	id    int
	lines []lineDec
	tick  int
	total int
	done  bool
}

func newGlitchBlock(id int, rawLines []string) glitchBlock {
	lines := make([]lineDec, len(rawLines))
	for i, l := range rawLines {
		startAt := i * waveSpread
		lines[i] = newLineDec(l, startAt)
	}

	lastStart := (len(rawLines) - 1) * waveSpread
	total := lastStart + totalGlitchDur + 1

	return glitchBlock{
		id:    id,
		lines: lines,
		total: total,
	}
}

func (g *glitchBlock) Tick() {
	if g.done {
		return
	}
	g.tick++
	if g.tick >= g.total {
		g.done = true
	}
}

func (g *glitchBlock) Lines() []string {
	out := make([]string, len(g.lines))
	for i := range g.lines {
		out[i] = g.lines[i].render(g.tick)
	}
	return out
}