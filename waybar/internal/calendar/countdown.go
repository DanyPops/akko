package calendar

import (
	"fmt"
	"time"
)

// FormatCountdown returns a human description of time until start.
// Mirrors nextmeeting _format_time_until() exactly:
//   - Same day, <= 60 min away → "in Nm"
//   - Same day, > 60 min away  → "14H30"  (absolute time)
//   - Tomorrow                 → "Tomorrow at 09H30"
//   - Other day                → "Mon 22 at 14H30"
func FormatCountdown(start, now time.Time) string {
	until := start.Sub(now)

	if until < 0 {
		return "Now"
	}

	// Same calendar day?
	sameDay := start.Year() == now.Year() &&
		start.YearDay() == now.YearDay()

	tomorrow := now.AddDate(0, 0, 1)
	isTomorrow := start.Year() == tomorrow.Year() &&
		start.YearDay() == tomorrow.YearDay()

	if sameDay {
		if until <= untilOffset {
			// "in Nm"
			mins := int(until.Minutes())
			if mins == 0 {
				return "Now"
			}
			return fmt.Sprintf("in %dm", mins)
		}
		// Absolute time same day: "14H30"
		return fmt.Sprintf("%02dH%02d", start.Hour(), start.Minute())
	}

	absTime := fmt.Sprintf("%02dH%02d", start.Hour(), start.Minute())
	if isTomorrow {
		return "Tomorrow at " + absTime
	}
	// Other day: "Mon 22 at 14H30"
	return start.Format("Mon 02") + " at " + absTime
}

// FormatTimeToEnd returns how long until an ongoing meeting ends.
// Mirrors nextmeeting _format_ongoing_meeting().
func FormatTimeToEnd(end, now time.Time) string {
	remaining := end.Sub(now)
	if remaining <= 0 {
		return "ending"
	}
	h := int(remaining.Hours())
	m := int(remaining.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf("%dH%02d to go", h, m)
	}
	return fmt.Sprintf("%dm to go", m)
}
