package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// ── Msgs ──────────────────────────────────────────────────────────────────────

type bootDoneMsg struct{}
type bootTickMsg struct{}

// ── Boot model ────────────────────────────────────────────────────────────────

const bootBarLen = 24
const bootStepCount = 4

type bootModel struct {
	width    int
	progress int // 0 .. bootBarLen
	tick     int // raw tick counter for step timing
}

func newBootModel(w int) bootModel {
	return bootModel{width: w}
}

func (b bootModel) Init() tea.Cmd {
	return bootTick()
}

func bootTick() tea.Cmd {
	return tea.Tick(55*time.Millisecond, func(time.Time) tea.Msg {
		return bootTickMsg{}
	})
}

func (b bootModel) Update(msg tea.Msg) (bootModel, tea.Cmd) {
	switch msg.(type) {
	case bootTickMsg:
		b.tick++
		b.progress = b.tick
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

	// title
	sb.WriteString("\n")
	title := sAccent.Render("  INITIALIZING") + " " +
		sText.Render("VITOR_HUGO_ZEFERINO") +
		sDim.Render(".SYS")
	sb.WriteString(title + "\n\n")

	// progress bar
	filled := b.progress
	empty := bootBarLen - filled
	bar := sAccent.Render(strings.Repeat("█", filled)) +
		sDim.Render(strings.Repeat("░", empty))
	pct := (filled * 100) / bootBarLen
	sb.WriteString(fmt.Sprintf("  [%s] %3d%%\n\n", bar, pct))

	// step labels — appear as bar crosses threshold
	steps := []struct {
		label   string
		trigger int
	}{
		{"KERNEL     ", 4},
		{"STACK      ", 9},
		{"CLOUD      ", 15},
		{"AGENTIC_AI ", 21},
	}

	for _, s := range steps {
		if b.progress >= s.trigger {
			sb.WriteString(fmt.Sprintf("  %s  %s  %s\n",
				sMuted.Render(s.label),
				sDim.Render("·····"),
				sGreen.Render("OK"),
			))
		} else if b.progress >= s.trigger-3 {
			// loading indicator
			dots := strings.Repeat("·", (b.progress-(s.trigger-3))*2)
			sb.WriteString(fmt.Sprintf("  %s  %s\n",
				sMuted.Render(s.label),
				sDim.Render(dots),
			))
		}
	}

	return sb.String()
}
