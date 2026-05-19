package weather

import (
	"fmt"
	"strings"

	"akko/waybar/internal/bar"
)

// buildOutput converts a Reading into Waybar JSON fields.
func buildOutput(r Reading) waybarOut {
	cond := weatherCondition(r.WeatherCode)

	return waybarOut{
		Text:       buildText(r, cond),
		Tooltip:    buildTooltip(r, cond),
		Class:      cond.Class,
		Percentage: int(r.TempC),
	}
}

// buildText produces the compact bar pill text.
// Format: {icon} {temp}°  {tempBlock}  💧{humidBlock}  🌬{windBlock}
func buildText(r Reading, cond condition) string {
	tempBlock := bar.RangeBlock(r.TempC, -10, 40)
	humidBlock := bar.PctBlock(int(r.HumidityPct))
	windBlock := bar.RangeBlock(r.WindKmph, 0, 60)

	return fmt.Sprintf("%s %d°  %s  💧%s  🌬%s",
		cond.Icon, int(r.TempC),
		tempBlock, humidBlock, windBlock)
}

// buildTooltip produces a Pango-marked multi-pillar hover panel.
func buildTooltip(r Reading, cond condition) string {
	var b strings.Builder

	// Header: condition icon + description + city
	b.WriteString(bar.SpanBold(bar.Blossom, fmt.Sprintf("%s  %s", cond.Icon, r.WeatherDesc)))
	if r.City != "" {
		b.WriteString(bar.Span(bar.Dim, "  "+r.City))
	}
	b.WriteString("\n")

	// Per-vector pillar rows.
	rows := []struct {
		icon  string
		pct   int
		value float64
		unit  string
		label string
		color string
	}{
		{
			icon:  "🌡",
			pct:   rangePct(r.TempC, -10, 40),
			value: r.TempC,
			unit:  "°C",
			label: fmt.Sprintf("feels %d°", int(r.FeelsLikeC)),
			color: bar.TierColor(r.TempC, 25, 35),
		},
		{
			icon:  "💧",
			pct:   int(r.HumidityPct),
			value: r.HumidityPct,
			unit:  "%",
			label: "humidity",
			color: bar.TierColor(r.HumidityPct, 70, 90),
		},
		{
			icon:  "🌬",
			pct:   rangePct(r.WindKmph, 0, 60),
			value: r.WindKmph,
			unit:  " km/h " + windArrow(r.WindDir) + " " + r.WindDir,
			label: "",
			color: bar.TierColor(r.WindKmph, 30, 50),
		},
		{
			icon:  "☁",
			pct:   int(r.CloudPct),
			value: r.CloudPct,
			unit:  "%",
			label: "cloud cover",
			color: bar.TierColor(r.CloudPct, 60, 85),
		},
		{
			icon:  "🌞",
			pct:   rangePct(r.UVIndex, 0, 11),
			value: r.UVIndex,
			unit:  " UV",
			label: uvLabel(r.UVIndex),
			color: bar.TierColor(r.UVIndex, 3, 6),
		},
	}

	b.WriteString("\n")
	for _, row := range rows {
		line := bar.PillarRow(row.icon, row.pct, row.value, row.unit, row.label, row.color, 12)
		b.WriteString(line + "\n")
	}

	// Footer: visibility, precip, sunrise/sunset
	b.WriteString("\n")
	b.WriteString(bar.Span(bar.Dim, fmt.Sprintf("👁  %.0f km visibility   🌧  %.1f mm precip", r.VisibilityKm, r.PrecipMM)))
	if r.Sunrise != "" {
		b.WriteString("\n")
		b.WriteString(bar.Span(bar.Dim, fmt.Sprintf("↑ %s  ↓ %s", r.Sunrise, r.Sunset)))
	}

	return b.String()
}

func rangePct(v, min, max float64) int {
	if max <= min {
		return 0
	}
	pct := int((v - min) / (max - min) * 100)
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

func uvLabel(uv float64) string {
	switch {
	case uv < 3:
		return "low"
	case uv < 6:
		return "moderate"
	case uv < 8:
		return "high"
	case uv < 11:
		return "very high"
	default:
		return "extreme"
	}
}
