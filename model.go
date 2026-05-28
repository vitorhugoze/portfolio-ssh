package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Phase ─────────────────────────────────────────────────────────────────────

type phase int

const (
	phaseBoot phase = iota
	phaseMenu
)

// ── Panel dimensions ─────────────────────────────────────────────────────────

const (
	menuPanelWidth = 28 // left panel fixed width
	panelDivider   = 1  // the │ separator
)

// ── Section state ─────────────────────────────────────────────────────────────

type secState int

const (
	stateClosed secState = iota
	stateScanning
	stateDecoding
	stateOpen
)

type sectionEntry struct {
	def     sectionDef
	state   secState
	glitch  glitchBlock
	visible []string
	scan    int // tick count for scanning animation
}

// ── Scan tick for section transitions ──────────────────────────────────────────

type scanTickMsg struct{ id int }

func scanTickCmd(id int) tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		return scanTickMsg{id: id}
	})
}

// ── Blink msg ─────────────────────────────────────────────────────────────────

type blinkMsg struct{}

func blinkCmd() tea.Cmd {
	return tea.Tick(550*time.Millisecond, func(time.Time) tea.Msg { return blinkMsg{} })
}

// ── Timestamp ticker ──────────────────────────────────────────────────────────

type tsTickMsg struct{}

func tsTickCmd() tea.Cmd {
	return tea.Tick(1*time.Second, func(time.Time) tea.Msg { return tsTickMsg{} })
}

// ── Root model ────────────────────────────────────────────────────────────────

type rootModel struct {
	width  int
	height int
	phase  phase
	boot   bootModel
	rain   *rainModel // matrix rain background

	cursor   int
	sections []sectionEntry
	blink    bool
	nowTime  time.Time
	uptime   int
	stats    sysStats
}

func newRootModel(w, h int) rootModel {
	defs := allSections()
	entries := make([]sectionEntry, len(defs))
	for i, d := range defs {
		entries[i] = sectionEntry{def: d, state: stateClosed}
	}
	r := newRainModel()
	r.resize(w, h)
	m := rootModel{
		width:    w,
		height:   h,
		phase:    phaseBoot,
		boot:     newBootModel(w, h),
		rain:     &r,
		sections: entries,
		nowTime:  time.Now(),
	}
	return m
}

// ── Init ──────────────────────────────────────────────────────────────────────

func (m rootModel) Init() tea.Cmd {
	return tea.Batch(m.boot.Init(), m.rain.Init())
}

// ── Update ────────────────────────────────────────────────────────────────────

func (m rootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.phase {
	case phaseBoot:
		return m.updateBoot(msg)
	case phaseMenu:
		return m.updateMenu(msg)
	}
	return m, nil
}

func (m rootModel) updateBoot(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case bootDoneMsg:
		m.phase = phaseMenu
		m.nowTime = time.Now()
		m, cmd := m.openSection(0)
		return m, tea.Batch(cmd, blinkCmd(), tsTickCmd())

	case tea.KeyMsg:
		k := msg.(tea.KeyMsg)
		if k.String() == "ctrl+c" || k.String() == "q" {
			return m, tea.Quit
		}
		// Any other key skips the boot animation
		m.phase = phaseMenu
		m.nowTime = time.Now()
		daemon := m.sections[0].def.daemon
		m.stats.tick(1, daemon)
		m, cmd := m.openSection(0)
		return m, tea.Batch(cmd, blinkCmd(), tsTickCmd())
	}

	var bootCmd tea.Cmd
	m.boot, bootCmd = m.boot.Update(msg)
	var rainCmd tea.Cmd
	*m.rain, rainCmd = m.rain.Update(msg)
	return m, tea.Batch(bootCmd, rainCmd)
}

func (m rootModel) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case rainTickMsg:
		*m.rain, _ = m.rain.Update(msg)
		return m, nil

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.rain.resize(m.width, m.height)

	case blinkMsg:
		m.blink = !m.blink
		return m, blinkCmd()

	case tsTickMsg:
		m.nowTime = time.Now()
		m.uptime++
		daemon := m.sections[m.cursor].def.daemon
		m.stats.tick(m.uptime, daemon)
		return m, tsTickCmd()

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				prev := m.cursor
				m.cursor--
				m.sections[prev].state = stateClosed
				m.sections[prev].visible = nil
				m.sections[prev].scan = 0
				nm, cmd := m.openSection(m.cursor)
				return nm, cmd
			}

		case "down", "j":
			if m.cursor < len(m.sections)-1 {
				prev := m.cursor
				m.cursor++
				m.sections[prev].state = stateClosed
				m.sections[prev].visible = nil
				m.sections[prev].scan = 0
				nm, cmd := m.openSection(m.cursor)
				return nm, cmd
			}
		}

	case glitchTickMsg:
		return m.handleGlitchTick(msg.id)

	case scanTickMsg:
		return m.handleScanTick(msg.id)
	}

	return m, nil
}

func (m rootModel) openSection(idx int) (rootModel, tea.Cmd) {
	s := &m.sections[idx]
	s.state = stateScanning
	s.scan = 0
	s.visible = nil
	return m, scanTickCmd(idx)
}

func (m rootModel) handleScanTick(id int) (tea.Model, tea.Cmd) {
	s := &m.sections[id]
	if s.state != stateScanning {
		return m, nil
	}
	s.scan++
	if s.scan < 3 {
		return m, scanTickCmd(id)
	}

	// scanning done — start decoding
	lines := s.def.lines()
	s.glitch = newGlitchBlock(id, lines)
	s.visible = s.glitch.Lines()
	s.state = stateDecoding
	return m, glitchTickCmd(id)
}

func (m rootModel) handleMouse(msg tea.Msg) (tea.Model, tea.Cmd) {
	ms, ok := msg.(tea.MouseMsg)
	if !ok {
		return m, nil
	}
	// Only react to left-click
	if ms.Button != tea.MouseButtonLeft {
		return m, nil
	}

	// Menu panel is first menuPanelWidth columns; sections start at y=4
	if ms.X >= menuPanelWidth {
		return m, nil
	}
	secIdx := ms.Y - 4
	if secIdx < 0 || secIdx >= len(m.sections) {
		return m, nil
	}
	if secIdx == m.cursor {
		return m, nil
	}

	// Navigate to clicked section
	prev := m.cursor
	m.cursor = secIdx
	m.sections[prev].state = stateClosed
	m.sections[prev].visible = nil
	m.sections[prev].scan = 0
	return m.openSection(m.cursor)
}

func (m rootModel) handleGlitchTick(id int) (tea.Model, tea.Cmd) {
	s := &m.sections[id]
	if s.state != stateDecoding {
		return m, nil
	}

	s.glitch.Tick()
	s.visible = s.glitch.Lines()

	if s.glitch.done {
		s.state = stateOpen
		s.visible = s.def.lines()
		return m, nil
	}

	return m, glitchTickCmd(id)
}

// ── View ──────────────────────────────────────────────────────────────────────

func (m rootModel) View() string {
	if m.phase == phaseBoot {
		rainLines := m.rain.Render(m.width, m.height, 0.35)
		content := m.boot.View()
		return overlayOnRain(rainLines, content, m.width, m.height)
	}
	return m.viewSplit()
}

func (m rootModel) viewSplit() string {
	contentWidth := m.width - menuPanelWidth - panelDivider
	if contentWidth < 20 {
		contentWidth = 20
	}

	// inner heights (subtract header + footer rows)
	// header: 2 lines (bar + blank), footer: 3 lines (blank + divider + hints)
	innerH := m.height - 2 - 3
	if innerH < 1 {
		innerH = 1
	}

	leftLines := m.renderMenuPanel(innerH)
	rightLines := m.renderContentPanel(contentWidth, innerH)

	// join side by side
	var sb strings.Builder

	// ── top header ──
	sb.WriteString(m.viewHeader())
	sb.WriteString("\n")

	// ── panels ──
	divLine := sDim.Render("│")
	for i := 0; i < innerH; i++ {
		left := ""
		if i < len(leftLines) {
			left = leftLines[i]
		}
		right := ""
		if i < len(rightLines) {
			right = rightLines[i]
		}
		// pad left to fixed width
		leftVis := lipgloss.Width(left)
		if leftVis < menuPanelWidth {
			left += strings.Repeat(" ", menuPanelWidth-leftVis)
		}
		sb.WriteString(left + divLine + right + "\n")
	}

	// ── footer ──
	sb.WriteString(m.viewStatusBar())
	sb.WriteString("\n")
	sb.WriteString(divider(m.width))
	sb.WriteString("\n")
	sb.WriteString(m.viewHints())

	return sb.String()
}

func (m rootModel) viewHeader() string {
	ts := m.nowTime.Format("2006-01-02 15:04:05")
	left := sAccent.Render(" VITOR_HUGO_ZEFERINO") +
		sDim.Render(".SYS") +
		sMuted.Render("  //  SOFTWARE ENGINEER")

	right := sTs.Render(ts+"  ") +
		sDim.Render("UP ") + sGreen.Render(fmt.Sprintf("%ds  ", m.uptime)) +
		sAccent.Render("● CORE_ACTIVE")

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}

	line := left + strings.Repeat(" ", gap) + right
	return lipgloss.NewStyle().
		BorderBottom(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(clrBorder).
		Width(m.width).
		Render(line)
}

// renderMenuPanel renders the left menu as a slice of lines.
func (m rootModel) renderMenuPanel(height int) []string {
	var lines []string

	// panel title
	lines = append(lines,
		sTs.Render(" SECTIONS"),
		sDim.Render(" "+strings.Repeat("─", menuPanelWidth-2)),
	)

	for i, s := range m.sections {
		selected := i == m.cursor
		cursor := "  "
		if selected {
			if m.blink {
				cursor = sAccent.Render(" ▶")
			} else {
				cursor = sAccent.Render(" ▷")
			}
		}

		tag := sMenuTag.Render(s.def.tag)

		var label string
		if selected {
			label = sMenuSelected.Render(s.def.label)
		} else {
			label = sMenuNormal.Render(s.def.label)
		}

		isActive := s.state == stateOpen || s.state == stateDecoding
		dot := sDim.Render("  ·")
		if isActive {
			dot = sGreen.Render("  ●")
		}

		line := fmt.Sprintf("%s %s %s%s", cursor, tag, label, dot)
		lines = append(lines, line)
	}

	// pad to height
	for len(lines) < height {
		lines = append(lines, "")
	}

	return lines
}

// renderContentPanel renders the right content panel as a slice of lines.
func (m rootModel) renderContentPanel(width, height int) []string {
	s := m.sections[m.cursor]

	// panel title
	daemonLabel := sTs.Render(" "+s.def.daemon) +
		sDim.Render("  ") +
		sLvlSys.Render("[ACTIVE]")

	var lines []string
	lines = append(lines,
		daemonLabel,
		sDim.Render(" "+strings.Repeat("─", width-2)),
	)

	// content lines
	scanDots := []string{"·", "··", "···", "····"}
	scanState := scanDots[s.scan%len(scanDots)]

	switch s.state {

	case stateScanning:
		scanLines := []string{
			"",
			sLvlSys.Render("[SYS ]  ") + sLogText.Render("scanning daemon "+s.def.daemon+"..."),
			sDim.Render("        ") + sGreen.Render(scanState+" "+s.def.hint),
			sDim.Render("        establishing connection " + scanState),
			"",
			sDim.Render("        " + s.def.daemon + " " + scanState),
		}
		for _, l := range scanLines {
			lines = append(lines, l)
		}

	case stateDecoding:
		for _, raw := range s.visible {
			lines = append(lines, " "+raw)
		}

	case stateOpen:
		lls := s.def.logLines()
		for _, l := range lls {
			lines = append(lines, renderStyledLogLine(l, width))
		}

	default:
		lines = append(lines, sDim.Render(" waiting for daemon..."))
	}

	// pad / truncate to height
	for len(lines) < height {
		lines = append(lines, "")
	}
	if len(lines) > height {
		lines = lines[:height]
	}

	return lines
}

// renderStyledLogLine renders a logLine with ANSI colors.
func renderStyledLogLine(l logLine, width int) string {
	if l.level == lvlBlank {
		return ""
	}

	var lvlStr string
	switch l.level {
	case lvlInfo:
		lvlStr = sLvlInfo.Render("[INFO]")
	case lvlData:
		lvlStr = sLvlData.Render("[DATA]")
	case lvlWarn:
		lvlStr = sLvlWarn.Render("[WARN]")
	case lvlSys:
		lvlStr = sLvlSys.Render("[SYS ]")
	case lvlHigh:
		lvlStr = sLvlHigh.Render("[HIGHLIGHT]")
	default:
		lvlStr = sDim.Render("[    ]")
	}

	content := sLogText.Render(l.content)
	return fmt.Sprintf(" %s  %s", lvlStr, content)
}

func (m rootModel) viewHints() string {
	hints := []struct{ key, desc string }{
		{"↑↓ / jk", "navigate"},
		{"q", "disconnect"},
	}

	var parts []string
	for _, h := range hints {
		parts = append(parts,
			sHintKey.Render(" "+h.key+" ")+
				sHintDesc.Render(h.desc),
		)
	}
	return "  " + strings.Join(parts, sDim.Render("  ·  ")) + "\n"
}

func (m rootModel) viewStatusBar() string {
	return viewStatusBar(m.width, m.stats, m.blink, m.uptime)
}
