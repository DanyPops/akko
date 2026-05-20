package power

import (
	"fmt"
	"strings"

	"akko/waybar/internal/bar"
)

// Profile is the power profile identifier type. Named type prevents
// raw-string confusion across callers (Rule 1 — named types).
type Profile string

const (
	ProfilePowerSaver  Profile = "power-saver"
	ProfileBalanced    Profile = "balanced"
	ProfilePerformance Profile = "performance"

	// kbdLightOff/Dim/Bright match the three KbdLight index values.
	kbdLightOff   = "off"
	kbdLightDim   = "dim"
	kbdLightBright = "bright"
)

// kbdLabels maps KbdLight index → display string.
var kbdLabels = [3]string{kbdLightOff, kbdLightDim, kbdLightBright}

// State holds the observed power domain snapshot.
type State struct {
	Profile    Profile // power-saver | balanced | performance
	BatteryPct int     // 0-100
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
func profileIcon(p Profile) string {
	switch p {
	case ProfilePowerSaver:
		return "\U000F0A1E" // nf-md-leaf
	case ProfilePerformance:
		return "\U000F04C5" // nf-md-cpu_64_bit
	default:
		return "\U000F059A" // nf-md-scale-balance (balanced)
	}
}

// profileColor returns the Akko palette hex for each profile pill.
func profileColor(p Profile) string {
	switch p {
	case ProfilePowerSaver:
		return bar.Leaf
	case ProfilePerformance:
		return bar.Blossom
	default:
		return bar.Cloud // balanced
	}
}

// NextProfile cycles: power-saver → balanced → performance → power-saver.
// Unknown profiles default to balanced (safe midpoint).
func NextProfile(current Profile) Profile {
	switch current {
	case ProfilePowerSaver:
		return ProfileBalanced
	case ProfileBalanced:
		return ProfilePerformance
	case ProfilePerformance:
		return ProfilePowerSaver
	default:
		return ProfileBalanced
	}
}

// BuildOutput converts a State into Waybar JSON fields.
func BuildOutput(s State) waybarOut {
	battBlock := bar.PctBlock(s.BatteryPct)
	icon := profileIcon(s.Profile)

	var text string
	switch {
	case s.OnBattery:
		battIndicator := fmt.Sprintf("%s %d%%", battBlock, s.BatteryPct)
		if s.Profile != ProfileBalanced {
			text = fmt.Sprintf("%s  %s", icon, battIndicator)
		} else {
			text = battIndicator
		}
	case s.Charging:
		text = fmt.Sprintf("▲ %d%%", s.BatteryPct)
	case s.Profile != ProfileBalanced:
		text = icon + "  " + string(s.Profile)
	}

	return waybarOut{
		Text:       text,
		Tooltip:    buildTooltip(s),
		Class:      string(s.Profile),
		Percentage: s.BatteryPct,
	}
}

func buildTooltip(s State) string {
	var b strings.Builder

	color := profileColor(s.Profile)
	b.WriteString(bar.SpanBold(color, profileIcon(s.Profile)+"  "+string(s.Profile)))
	b.WriteString("\n\n")

	battBar := bar.ColoredWideBar(s.BatteryPct, 12, bar.TierColor(float64(100-s.BatteryPct), 30, 70))
	var status string
	switch {
	case s.Charging:
		status = "charging"
	case !s.OnBattery:
		status = "plugged"
	default:
		status = "discharging"
	}
	b.WriteString(fmt.Sprintf("🔋  %s  %d%%  %s\n", battBar, s.BatteryPct, status))

	kbdLabel := kbdLightOff
	if s.KbdLight >= 0 && s.KbdLight < len(kbdLabels) {
		kbdLabel = kbdLabels[s.KbdLight]
	}
	b.WriteString(fmt.Sprintf("\U000F0335  kbd backlight: %s\n", kbdLabel)) // nf-md-keyboard

	b.WriteString("\n")
	b.WriteString(bar.Span(bar.Dim, "click to cycle profile  ·  scroll to adjust kbdlight"))
	return b.String()
}
