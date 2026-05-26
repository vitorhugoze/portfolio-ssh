package main

import (
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// ── Timing ────────────────────────────────────────────────────────────────────
//
// Each global tick fires every tickInterval ms.
// A line at index i starts scrambling at tick (i * waveSpread).
// It spends scrambleDuration ticks fully scrambled, then reveals
// the whole line at once.
//
// The "wave" is the leading edge of scrambling descending line by line.

const (
	tickInterval     = 40 // ms per global tick — comfortable pace
	waveSpread       = 2  // ticks between each line starting (controls wave slope)
	scrambleDuration = 6  // ticks a line stays fully scrambled
)

const glitchChars = "!@#$%^&*<>?/|\\[]{}~`0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// ── glitchTickMsg ─────────────────────────────────────────────────────────────

type glitchTickMsg struct{ id int }

func glitchTickCmd(id int) tea.Cmd {
	return tea.Tick(tickInterval*time.Millisecond, func(time.Time) tea.Msg {
		return glitchTickMsg{id: id}
	})
}

// ── lineDec — state for a single line ────────────────────────────────────────

type lineDec struct {
	target  []rune
	current []rune
	startAt int // global tick when this line begins scrambling
}

func newLineDec(target string, startAt int) lineDec {
	runes := []rune(target)
	cur := make([]rune, len(runes))
	copy(cur, runes) // start as clean text — no scramble yet
	return lineDec{target: runes, current: cur, startAt: startAt}
}

// render returns the line's visual string at the given global tick.
func (l *lineDec) render(tick int) string {
	rel := tick - l.startAt // ticks since this line started

	if rel < 0 {
		// not started yet — show clean original text
		return string(l.target)
	}

	if rel >= scrambleDuration {
		// fully resolved — show clean text
		return string(l.target)
	}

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

// ── glitchBlock — manages all lines for one section ──────────────────────────

type glitchBlock struct {
	id    int
	lines []lineDec
	tick  int // current global tick
	total int // tick at which all lines are fully resolved
	done  bool
}

func newGlitchBlock(id int, rawLines []string) glitchBlock {
	lines := make([]lineDec, len(rawLines))
	for i, l := range rawLines {
		startAt := i * waveSpread
		lines[i] = newLineDec(l, startAt)
	}

	lastStart := (len(rawLines) - 1) * waveSpread
	total := lastStart + scrambleDuration + 1

	return glitchBlock{
		id:    id,
		lines: lines,
		total: total,
	}
}

// Tick advances the animation by one global tick.
func (g *glitchBlock) Tick() {
	if g.done {
		return
	}
	g.tick++
	if g.tick >= g.total {
		g.done = true
	}
}

// Lines returns the current visual state of every line.
func (g *glitchBlock) Lines() []string {
	out := make([]string, len(g.lines))
	for i := range g.lines {
		out[i] = g.lines[i].render(g.tick)
	}
	return out
}
