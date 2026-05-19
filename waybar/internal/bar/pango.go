// pango.go — Pango markup helpers for Waybar tooltips.
//
// Waybar tooltips are rendered as GTK labels with Pango markup.
// These helpers produce <span> tags with colour and weight attributes.
// Plain bar text (stdout JSON "text" field) does NOT use Pango.
package bar

import "fmt"

// Span wraps text in a Pango <span color='hex'> tag.
func Span(color, text string) string {
	if color == "" || text == "" {
		return text
	}
	return fmt.Sprintf("<span color='%s'>%s</span>", color, text)
}

// Bold wraps text in <b>.
func Bold(text string) string {
	if text == "" {
		return ""
	}
	return "<b>" + text + "</b>"
}

// SpanBold wraps text in a coloured bold span.
func SpanBold(color, text string) string {
	return Span(color, Bold(text))
}

// ColoredWideBar returns the wide bar string with filled part coloured.
// empty part uses Dim colour.
func ColoredWideBar(pct, width int, fillColor string) string {
	filled, empty := WideBar(pct, width)
	return Span(fillColor, filled) + Span(Dim, empty)
}

// RangeColoredBar is ColoredWideBar for a value in [min,max].
func RangeColoredBar(value, min, max float64, width int, fillColor string) string {
	if max <= min {
		return ColoredWideBar(0, width, fillColor)
	}
	pct := int((value-min)/(max-min)*100 + 0.5)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return ColoredWideBar(pct, width, fillColor)
}
