// blocks.go — Unicode block-graph helpers.
//
//   tui/widgets/budget.go    BudgetGauge.View()   → WideBar
//   tui/widgets/coherence.go CoherenceGauge.View() → WideBar
//   tui/widgets/drift.go     renderPillarBar()    → PillarRow
//
// All functions return plain strings (no lipgloss). Waybar renders its own
// CSS; tooltips use Pango markup via pango.go.
package bar

import (
	"math"
	"strings"
)

// blocks is the ordered set of Unicode block elements, low→high.
// U+2581 (▁) through U+2588 (█).
var blocks = []rune("▁▂▃▄▅▆▇█")

// PctBlock returns a single block character representing pct (0–100).
// 0%→▁  12%→▁  13%→▂  …  88%→█  100%→█
// Ported from the single-char usage in tmux battery_graph pattern.
func PctBlock(pct int) string {
	pct = clamp(pct, 0, 100)
	idx := pct * (len(blocks) - 1) / 100
	return string(blocks[idx])
}

// RangeBlock returns a single block for value in [min, max].
// Values outside the range are clamped.
func RangeBlock(value, min, max float64) string {
	if max <= min {
		return string(blocks[0])
	}
	pct := int(math.Round((value - min) / (max - min) * 100))
	return PctBlock(pct)
}

// WideBar renders a filled/empty bar of width chars for pct (0–100).
// Filled cells use █ (U+2588); empty cells use ░ (U+2591).
//
//
//	filled := int(float64(barWidth) * ratio)
//	bar := style.Render(strings.Repeat("█", filled)) + dimStyle.Render(strings.Repeat("░", empty))
//
// Here we return plain strings; callers wrap with PangoSpan for colour.
func WideBar(pct, width int) (filled, empty string) {
	pct = clamp(pct, 0, 100)
	if width < 1 {
		width = 1
	}
	n := pct * width / 100
	return strings.Repeat("█", n), strings.Repeat("░", width-n)
}

// WideBarString returns the full bar as a single string (filled+empty).
func WideBarString(pct, width int) string {
	f, e := WideBar(pct, width)
	return f + e
}

// RangeWideBar is WideBar for a value in [min, max].
func RangeWideBar(value, min, max float64, width int) string {
	if max <= min {
		return WideBarString(0, width)
	}
	pct := int(math.Round((value - min) / (max - min) * 100))
	return WideBarString(clamp(pct, 0, 100), width)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
