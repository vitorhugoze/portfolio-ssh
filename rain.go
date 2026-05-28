package main

import (
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// ── Rain tick ─────────────────────────────────────────────────────────────────

const (
	rainInterval = 70   // ms per rain tick
	rainMaxDrops = 100  // max active drops
	maxColumns   = 120  // max column width to track
)

// katakana + alphanumeric for that Matrix feel
const rainSet = "アイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワヲンガギグゲゴザジズゼゾダヂヅデドバビブベボパピプペポ0123456789ABCDEF"

type rainTickMsg struct{}

// ── Column state ───────────────────────────────────────────────────────────────

type rainCol struct {
	x     int
	y     float64
	speed float64
	len   int      // trail length
	chars []string // pre-generated chars for this column
}

// ── Model ─────────────────────────────────────────────────────────────────────

type rainModel struct {
	width  int
	height int
	cols   []rainCol
	tick   int
}

func newRainModel() rainModel {
	return rainModel{cols: make([]rainCol, 0, maxColumns)}
}

func (r *rainModel) resize(w, h int) {
	r.width = w
	r.height = h
	// ensure we have enough columns
	rlen := len(r.cols)
	for i := rlen; i < w && i < maxColumns; i++ {
		r.cols = append(r.cols, r.newCol(float64(i)))
	}
	// trim excess
	if w < maxColumns && len(r.cols) > w {
		r.cols = r.cols[:w]
	}
}

func (r *rainModel) newCol(x float64) rainCol {
	return rainCol{
		x:     int(x),
		y:     float64(rand.Intn(r.height*3) * -1),
		speed: 0.3 + rand.Float64()*1.8,
		len:   3 + rand.Intn(8),
	}
}

func (r rainModel) Init() tea.Cmd {
	return rainTick()
}

func rainTick() tea.Cmd {
	return tea.Tick(rainInterval*time.Millisecond, func(time.Time) tea.Msg {
		return rainTickMsg{}
	})
}

func (r rainModel) Update(msg tea.Msg) (rainModel, tea.Cmd) {
	switch msg.(type) {
	case rainTickMsg:
		r.tick++
		for i := range r.cols {
			c := &r.cols[i]
			c.y += c.speed
			if c.y > float64(r.height)+2 {
				*c = r.newCol(float64(c.x))
			}
		}
		return r, rainTick()
	}
	return r, nil
}

// Render generates the full-screen matrix rain as a slice of lines.
// intensity: 0.0 (off) to 1.0 (full brightness) — controls how visible the rain is.
func (r *rainModel) Render(width, height int, intensity float64) []string {
	if width < 1 || height < 1 || len(r.cols) == 0 {
		lines := make([]string, height)
		for i := range lines {
			lines[i] = ""
		}
		return lines
	}

	// reset dimensions
	r.resize(width, height)

	// Build a 2D grid of characters: grid[y][x] = char or space
	grid := make([][]rune, height)
	for y := range grid {
		grid[y] = make([]rune, width)
		for x := range grid[y] {
			grid[y][x] = ' '
		}
	}

	// Pick the dim style for background rain
	rainStyle := sDim
	if intensity > 0.5 {
		rainStyle = sGlitch
	}

	// Draw each column
	for _, c := range r.cols {
		if c.x >= width {
			continue
		}
		headY := int(c.y)
		for j := 0; j < c.len; j++ {
			yy := headY - j
			if yy < 0 || yy >= height {
				continue
			}
			// pick a random char from the rain set
			ch := rune(rainSet[(r.tick+yy+c.x*7)%len(rainSet)])
			grid[yy][c.x] = ch
		}
	}

	// Render to strings with dim style
	lines := make([]string, height)
	for y := 0; y < height; y++ {
		var sb strings.Builder
		for x := 0; x < width; x++ {
			if grid[y][x] == ' ' {
				sb.WriteByte(' ')
			} else {
				sb.WriteString(rainStyle.Render(string(grid[y][x])))
			}
		}
		lines[y] = sb.String()
	}
	return lines
}

//─ Helper to overlay centered content on a rain background ─────────────

// overlayOnRain takes a rain background grid and a content string,
// and overlays the content centered horizontally and vertically.
// Content spaces show the rain underneath; non-space chars show content.
func overlayOnRain(rainLines []string, content string, width, height int) string {
	contentLines := strings.Split(content, "\n")

	// Calculate centering offset
	cH := len(contentLines)
	cW := 0
	for _, l := range contentLines {
		// strip ANSI to get visible width
		plain := stripANSI(l)
		if len(plain) > cW {
			cW = len(plain)
		}
	}
	if cW > width {
		cW = width
	}
	if cH > height {
		cH = height
	}

	offY := (height - cH) / 2
	offX := (width - cW) / 2
	if offY < 0 {
		offY = 0
	}
	if offX < 0 {
		offX = 0
	}

	var result strings.Builder
	for y := 0; y < height; y++ {
		if y >= offY && y-offY < len(contentLines) {
			cl := contentLines[y-offY]
			plainLen := len(stripANSI(cl))
			if offX > 0 {
				// left margin: rain
				result.WriteString(rainLines[y][:offX])
			}
			result.WriteString(cl)
			rightStart := offX + plainLen
			if rightStart < width {
				rl := rainLines[y]
				if rightStart < len(rl) {
					result.WriteString(rl[rightStart:])
				}
			}
		} else {
			result.WriteString(rainLines[y])
		}
		if y < height-1 {
			result.WriteByte('\n')
		}
	}
	return result.String()
}

// stripANSI removes ANSI escape sequences from a string for width calculation.
func stripANSI(s string) string {
	var out strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' {
			// skip until 'm'
			for i < len(s) && s[i] != 'm' {
				i++
			}
			i++ // skip 'm'
		} else {
			out.WriteByte(s[i])
			i++
		}
	}
	return out.String()
}