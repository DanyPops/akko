package power

import (
	"fmt"
	"strings"

	"akko/waybar/internal/bar"
)

// State holds the observed power domain snapshot.
type State struct {
	Profile    string // power-saver | balanced | performance
	BatteryPct int    // 0-100
	OnBattery  bool
	Charging   bool
	KbdLight   int // 0=off 1=dim 2=bright
}

type waybarOut struct {
	Text       string `json:"text"`
	Tooltip    string `json:"tooltip"`
	Class      string `json:"class"`
	Percentage int    `json:"percentage"`
}

// profileIcon returns the Nerd Font glyph for each power profile.
func profileIcon(p string) string {
	switch p {
	case "power-saver":
		return "\U000F0A1E" // nf-md-leaf
	case "performance":
		return "\U000F04C5" // nf-md-cpu_64_bit
	default:
		return "\U000F059A" // nf-md-scale-balance (balanced)
	}
}

// profileColor returns the Akko palette hex for each profile pill.
func profileColor(p string) string {
	switch p {
	case "power-saver":
		return bar.Leaf
	case "performance":
		return bar.Blossom
	default:
		return bar.Cloud // balanced
	}
}

// NextProfile returns the next profile in the cycle.
// NextProfile cycles power-saver → balanced → performance → power-saver.
// Unknown profiles default to balanced (the safe midpoint).
func NextProfile(current string) string {
	switch current {
	case "power-saver":
		return "balanced"
	case "balanced":
		return "performance"
	case "performance":
		return "power-saver"
	default:
		return "balanced"
	}
}

// BuildOutput converts a State into Waybar JSON fields.
func BuildOutput(s State) waybarOut {
	battBlock := bar.PctBlock(s.BatteryPct)
	icon := profileIcon(s.Profile)

	var text string
	if s.OnBattery {
		battIndicator := fmt.Sprintf("%s %d%%", battBlock, s.BatteryPct)
		if s.Profile != "balanced" {
			text = fmt.Sprintf("%s  %s", icon, battIndicator)
		} else {
			text = battIndicator
		}
	} else {
		if s.Charging {
			text = fmt.Sprintf("▲ %d%%", s.BatteryPct)
		} else if s.Profile != "balanced" {
			text = icon + "  " + s.Profile
		} else {
			text = ""
		}
	}

	tooltip := buildTooltip(s)
	return waybarOut{
		Text:       text,
		Tooltip:    tooltip,
		Class:      s.Profile,
		Percentage: s.BatteryPct,
	}
}

func buildTooltip(s State) string {
	var b strings.Builder

	color := profileColor(s.Profile)
	b.WriteString(bar.SpanBold(color, profileIcon(s.Profile)+"  "+s.Profile))
	b.WriteString("\n\n")

	battBar := bar.ColoredWideBar(s.BatteryPct, 12, bar.TierColor(float64(100-s.BatteryPct), 30, 70))
	status := "discharging"
	if !s.OnBattery {
		if s.Charging {
			status = "charging"
		} else {
			status = "plugged"
		}
	}
	b.WriteString(fmt.Sprintf("🔋  %s  %d%%  %s\n", battBar, s.BatteryPct, status))

	kbdLabels := []string{"off", "dim", "bright"}
	kbdLabel := "off"
	if s.KbdLight >= 0 && s.KbdLight < len(kbdLabels) {
		kbdLabel = kbdLabels[s.KbdLight]
	}
	b.WriteString(fmt.Sprintf("\U000F0335  kbd backlight: %s\n", kbdLabel)) // nf-md-keyboard

	b.WriteString("\n")
	b.WriteString(bar.Span(bar.Dim, "click to cycle profile  ·  scroll to adjust kbdlight"))
	return b.String()
}
