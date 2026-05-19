// pillar.go — multi-metric tooltip row renderer.
//
//
//	"Func ████████████████░░░░ 80%  4/5 specs"
//
// Here we produce Pango-coloured rows for Waybar tooltips:
//
//	"🌡  <span color='#d09e48'>███████████░░░░░</span>  68°C  cpu"
//
// One PillarRow per metric in the vitals tooltip and weather tooltip.
package bar

import "fmt"

// PillarRow renders one tooltip line for a metric.
//
//	icon  [coloured wide bar]  value unit  label
//
// Parameters:
//
//	icon      — Nerd Font glyph or emoji (e.g. "󰓅", "🌡")
//	pct       — 0-100 percentage (for bar fill)
//	value     — display value (e.g. 22.0 for 22°C)
//	unit      — display unit (e.g. "°C", "%", "km/h", "RPM")
//	label     — metric name (e.g. "cpu", "humidity")
//	fillColor — hex colour for the filled portion of the bar
//	barWidth  — number of bar characters (8 = compact, 16 = detailed)
func PillarRow(icon string, pct int, value float64, unit, label, fillColor string, barWidth int) string {
	bar := ColoredWideBar(pct, barWidth, fillColor)
	return fmt.Sprintf("%s  %s  %.4g%s  %s", icon, bar, value, unit, label)
}

// PillarRowRange is PillarRow for a value in [min, max] instead of a percentage.
func PillarRowRange(icon string, value, min, max float64, unit, label, fillColor string, barWidth int) string {
	if max <= min {
		return PillarRow(icon, 0, value, unit, label, fillColor, barWidth)
	}
	pct := int((value-min)/(max-min)*100 + 0.5)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return PillarRow(icon, pct, value, unit, label, fillColor, barWidth)
}
