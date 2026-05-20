package environment

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"akko/waybar/internal/bar"
)

const (
	nightIcon = "\U000F0594" // nf-md-weather_night
	dayIcon   = "\U000F059C" // nf-md-weather_sunny

	// nightStart / nightEnd define the auto-schedule window (18:00•07:00).
	nightStart = 18
	nightEnd   = 7

	// defaultNightTemp is used when hyprsunset is running without a -t flag.
	defaultNightTemp uint32 = 3500
	warmThreshold    uint32 = 5500

	// CSS class constants — single source of truth for Waybar class strings.
	classOverridden = "overridden"
	classWarm       = "warm"
	classNeutral    = "neutral"
	classOff        = "off"
)

// State holds the environment domain snapshot for one poll cycle.
type State struct {
	Active     bool   // hyprsunset process is running
	TempK      uint32 // colour temperature in Kelvin
	Overridden bool   // user manually toggled against the auto schedule
	InSchedule bool   // current time falls inside the night window
}

type waybarOut struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class,omitempty"`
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
	icon := dayIcon
	if s.Active {
		icon = nightIcon
	}
	switch {
	case s.Overridden:
		return classOverridden, fmt.Sprintf("%s ⏸ %dK", icon, s.TempK)
	case s.Active && s.TempK < warmThreshold:
		return classWarm, fmt.Sprintf("%s %dK", icon, s.TempK)
	case s.Active:
		return classNeutral, fmt.Sprintf("%s %dK", icon, s.TempK)
	default:
		return classOff, icon + " off"
	}
}

func buildTooltip(s State) string {
	var status string
	switch {
	case s.Overridden:
		status = "manually overridden"
	case s.Active:
		status = "active"
	default:
		status = classOff
	}
	sched := "outside night window"
	if s.InSchedule {
		sched = fmt.Sprintf("night window (%02d:00–%02d:00)", nightStart, nightEnd)
	}
	col := bar.Gold
	if !s.Active {
		col = bar.Dim
	}
	return fmt.Sprintf("%s\n%s  %dK  ·  %s\nSchedule: %s\n\n%s",
		bar.SpanBold(col, "Colour Temperature"),
		nightIcon, s.TempK,
		status,
		sched,
		bar.Span(bar.Dim, "click to toggle  ·  right-click to reset schedule"),
	)
}

// IsNightWindow returns true when t falls inside the auto-schedule night window.
func IsNightWindow(t time.Time) bool {
	h := t.Hour()
	return h >= nightStart || h < nightEnd
}

// ParseTempFromArgs extracts the -t <kelvin> value from a hyprsunset command line.
// Returns defaultNightTemp if not found.
func ParseTempFromArgs(args string) uint32 {
	fields := strings.Fields(args)
	for i, f := range fields {
		if f == "-t" && i+1 < len(fields) {
			if v, err := strconv.ParseUint(fields[i+1], 10, 32); err == nil {
				return uint32(v)
			}
		}
	}
	return defaultNightTemp
}
