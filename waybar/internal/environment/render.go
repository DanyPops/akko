package environment

import (
	"fmt"

	"akko/waybar/internal/bar"
)

const nightLightIcon = "\U000F0594" // nf-md-weather_night

// State holds the observed environment domain snapshot.
type State struct {
	Enabled   bool
	Inhibited bool
	TempK     uint32 // colour temperature in Kelvin
}

type waybarOut struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class"`
}

// BuildOutput converts a State into Waybar JSON fields.
func BuildOutput(s State) waybarOut {
	class, text := classify(s)
	return waybarOut{
		Text:    text,
		Tooltip: buildTooltip(s),
		Class:   class,
	}
}

func classify(s State) (class, text string) {
	switch {
	case s.Inhibited:
		return "inhibited", fmt.Sprintf("%s ⏸ %dK", nightLightIcon, s.TempK)
	case s.Enabled && s.TempK < 5500:
		return "warm", fmt.Sprintf("%s %dK", nightLightIcon, s.TempK)
	case s.Enabled:
		return "neutral", fmt.Sprintf("%s %dK", nightLightIcon, s.TempK)
	default:
		return "off", nightLightIcon + " off"
	}
}

func buildTooltip(s State) string {
	status := "disabled"
	if s.Inhibited {
		status = "inhibited by another app"
	} else if s.Enabled {
		status = "active"
	}
	col := bar.Gold
	if !s.Enabled {
		col = bar.Dim
	}
	return fmt.Sprintf("%s\n%s  %dK\n%s\n\n%s",
		bar.SpanBold(col, "Night Light"),
		nightLightIcon, s.TempK,
		status,
		bar.Span(bar.Dim, "click to toggle"),
	)
}
