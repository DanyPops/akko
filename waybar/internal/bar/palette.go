// Package bar provides rendering primitives for Waybar JSON output.
//
// All color constants mirror the Akko palette from tmux.conf and style.css
// exactly — one source of truth enforced by comment references.
package bar

// Akko palette — hex strings for Pango <span color='...'> markup.
// Mirrored from: ~/.config/tmux/tmux.conf and ~/.config/waybar/style.css
const (
	Leaf    = "#72b89e" // vitals ok · battery good   (H≈155)
	Frond   = "#9dc4b8" // battery charging            (H≈155 lighter)
	Gold    = "#d09e48" // warn · date · brightness    (H≈38)
	Sienna  = "#d4693e" // battery critical · high     (H≈12)
	Err     = "#c22848" // critical blink              (H≈352 dark)
	Blossom = "#d4728a" // active · clock · black-state(H≈352)
	Sky     = "#74a2c0" // spatial · network · dock    (H≈207)
	Cloud   = "#9eb8ca" // audio · bluetooth · weather (H≈207 lighter)
	Gold2   = "#d09e48" // alias for clarity in weather
	Bg0     = "#120c10" // deepest bg — text on pills
	Bg2     = "#261a20" // inactive pill bg
	Bg3     = "#342428" // hover / dim fill
	Dim     = "#8e6878" // muted text
	Txt1    = "#d4c4cc" // normal text
)

// TierColor returns the Akko palette hex for a value against two thresholds.
// Below warn → Leaf (good). Warn≤v<bad → Gold (caution). ≥bad → Sienna (alert).
// Matches djinn pillarStyle(score) / budgetStyle(ratio) pattern.
func TierColor(value, warn, bad float64) string {
	switch {
	case value >= bad:
		return Sienna
	case value >= warn:
		return Gold
	default:
		return Leaf
	}
}

// TierColorTemp is TierColor tuned for temperatures (warn/bad in °C).
func TierColorTemp(tempC, warn, bad float64) string {
	return TierColor(tempC, warn, bad)
}
