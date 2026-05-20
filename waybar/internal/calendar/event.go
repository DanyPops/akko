// Package calendar is the Google Calendar Status Bar Operator.
// Prior art studied: github.com/chmouel/nextmeeting (Python) and
// github.com/insanum/gcalcli (Python). Design ported to Go with direct
// Calendar API (no gcalcli subprocess) and Akko visual language.
package calendar

import (
	"strings"
	"time"
)

const (
	// soonThreshold mirrors nextmeeting NOTIFY_MIN_BEFORE_EVENTS = 5.
	soonThreshold = 5 * time.Minute

	// allDayMinDuration mirrors nextmeeting ALL_DAYS_MEETING_HOURS = 24.
	allDayMinDuration = 24 * time.Hour

	// untilOffset: show absolute time (not countdown) when > 60 min away.
	// nextmeeting UNTIL_OFFSET = 60.
	untilOffset = 60 * time.Minute

	// CSS class constants.
	ClassSoon    = "soon"
	ClassCurrent = "current"
)

// Event is a single calendar occurrence. Mirrors nextmeeting's Meeting dataclass.
type Event struct {
	Title    string
	Start    time.Time
	End      time.Time
	CalURL   string // calendar URL (used for filtering)
	MeetURL  string // conference join URL (Google Meet, Zoom, etc.)
	AllDay   bool   // set by Calendar API (dateOnly events)
}

// IsAllDay returns true when the event duration covers a full day or more.
// Mirrors nextmeeting: duration.total_seconds()/3600 >= 24.
func (e Event) IsAllDay() bool {
	if e.AllDay {
		return true
	}
	return e.End.Sub(e.Start) >= allDayMinDuration
}

// IsOngoing returns true when now falls inside [Start, End).
func (e Event) IsOngoing() bool {
	now := time.Now()
	return !now.Before(e.Start) && now.Before(e.End)
}

// MinutesUntil returns minutes until the event starts (negative if past).
func (e Event) MinutesUntil() int {
	return int(time.Until(e.Start).Minutes())
}

// CSSClass returns the Waybar CSS class for this event at the current moment.
// Mirrors nextmeeting: "current" (ongoing), "soon" (<= 5 min), "" (default).
func (e Event) CSSClass() string {
	if e.IsOngoing() {
		return ClassCurrent
	}
	until := time.Until(e.Start)
	if until >= 0 && until <= soonThreshold {
		return ClassSoon
	}
	return ""
}

// JoinURL returns the best conference URL, normalised.
// Mirrors nextmeeting sanitize_meeting_link().
func (e Event) JoinURL() string {
	if e.MeetURL != "" {
		return NormalizeURL(e.MeetURL)
	}
	return e.CalURL
}

// WaybarOutput is the JSON shape Waybar reads from a custom module.
type WaybarOutput struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class,omitempty"`
}

// BuildWaybarOutput constructs the Waybar JSON for the next upcoming event.
// Mirrors nextmeeting format_for_waybar().
func BuildWaybarOutput(events []Event, now time.Time) WaybarOutput {
	if len(events) == 0 {
		return WaybarOutput{Text: "🏖 No meetings"}
	}

	// Find the next non-all-day event (all-day events shown in tooltip only).
	var next *Event
	for i := range events {
		if !events[i].IsAllDay() || events[i].IsOngoing() {
			next = &events[i]
			break
		}
	}
	if next == nil {
		next = &events[0]
	}

	text := formatPill(*next, now)
	class := next.CSSClass()
	tooltip := buildTooltip(events, now)

	return WaybarOutput{Text: text, Tooltip: tooltip, Class: class}
}

func formatPill(e Event, now time.Time) string {
	var when string
	if e.IsOngoing() {
		when = FormatTimeToEnd(e.End, now)
	} else {
		when = FormatCountdown(e.Start, now)
	}
	title := truncate(e.Title, 30)
	return when + " · " + title
}

func buildTooltip(events []Event, now time.Time) string {
	var lines []string
	for _, e := range events {
		var when string
		if e.IsOngoing() {
			when = FormatTimeToEnd(e.End, now)
		} else {
			when = FormatCountdown(e.Start, now)
		}
		lines = append(lines, "• "+e.Start.Format("15:04")+"–"+e.End.Format("15:04")+" "+e.Title+" ("+when+")")
	}
	return strings.Join(lines, "\n")
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "…"
}
