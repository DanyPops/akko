package calendar

import (
	"fmt"
	"strings"
	"time"
)

const (
	timelineStart = 8  // 08:00
	timelineEnd   = 20 // 20:00
	timelineCols  = 48 // terminal columns for the bar

	// Akko palette ANSI codes
	ansiReset   = "\033[0m"
	ansiBlossom = "\033[38;2;212;114;138m" // #d4728a — active/soon
	ansiSky     = "\033[38;2;116;162;192m" // #74a2c0 — ongoing/current
	ansiGold    = "\033[38;2;208;158;72m"  // #d09e48 — all-day
	ansiDim     = "\033[38;2;142;104;120m" // #8e6878 — free time
	ansiBold    = "\033[1m"
)

// RenderTimeline renders today's schedule as a horizontal timeline.
// Each row is one event; free time is shown as dim dots.
// Format:
//
//	─── Monday, 19 May ───────────────────────
//	09:00  ████░░░░░░░░░░░░░░░░░░░░░░  Standup (30m)
//	14:00  ░░░░░░░░░░░░░████████████░  1:1 Alex (1h)
//	       ▶ Next: Standup in 8m
func RenderTimeline(events []Event, now time.Time) string {
	var sb strings.Builder

	// Header.
	header := now.Format("Monday, 2 January")
	sb.WriteString(ansiBlossom + ansiBold)
	sb.WriteString("─── " + header + " ")
	sb.WriteString(strings.Repeat("─", max(0, 44-len(header))))
	sb.WriteString(ansiReset + "\n")

	// Event rows.
	dayEvents := todayEvents(events, now)
	if len(dayEvents) == 0 {
		sb.WriteString(ansiDim + "  No meetings today 🏖" + ansiReset + "\n")
	} else {
		for _, e := range dayEvents {
			sb.WriteString(renderEventRow(e, now))
		}
	}

	// Footer: next meeting.
	sb.WriteString("\n")
	if next := nextNonAllDay(dayEvents, now); next != nil {
		if next.IsOngoing() {
			sb.WriteString(ansiSky + "  ▶ Ongoing: " + next.Title + " · " + FormatTimeToEnd(next.End, now) + ansiReset + "\n")
		} else {
			sb.WriteString(ansiBlossom + "  ▶ Next: " + next.Title + " · " + FormatCountdown(next.Start, now) + ansiReset + "\n")
		}
	}

	return sb.String()
}

func renderEventRow(e Event, now time.Time) string {
	label := e.Start.Format("15:04") + " "

	// Timeline bar: map event [start, end] onto [timelineStart, timelineEnd].
	totalMins := float64((timelineEnd - timelineStart) * 60)
	startMins := float64(clampMins(e.Start, timelineStart, timelineEnd))
	endMins := float64(clampMins(e.End, timelineStart, timelineEnd))

	startCol := int(startMins / totalMins * timelineCols)
	endCol := int(endMins / totalMins * timelineCols)
	if endCol <= startCol {
		endCol = startCol + 1
	}

	bar := strings.Repeat("░", startCol) +
		strings.Repeat("█", endCol-startCol) +
		strings.Repeat("░", timelineCols-endCol)

	var color string
	switch {
	case e.IsAllDay():
		color = ansiGold
	case e.CSSClass() == ClassSoon, e.CSSClass() == ClassCurrent:
		color = ansiBlossom
	default:
		color = ansiSky
	}

	dur := e.End.Sub(e.Start)
	durStr := formatDuration(dur)
	title := truncate(e.Title, 24)

	return "  " + ansiDim + label + color + bar + ansiReset +
		"  " + title + " " + ansiDim + "(" + durStr + ")" + ansiReset + "\n"
}

func clampMins(t time.Time, startH, endH int) int {
	mins := (t.Hour()-startH)*60 + t.Minute()
	if mins < 0 {
		return 0
	}
	max := (endH - startH) * 60
	if mins > max {
		return max
	}
	return mins
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h > 0 && m > 0 {
		return fmt.Sprintf("%dh%dm", h, m)
	}
	if h > 0 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dm", m)
}

func todayEvents(events []Event, now time.Time) []Event {
	var out []Event
	for _, e := range events {
		if e.Start.Year() == now.Year() && e.Start.YearDay() == now.YearDay() {
			out = append(out, e)
		}
		// Include ongoing events that started yesterday.
		if e.IsOngoing() {
			already := false
			for _, o := range out {
				if o.Start == e.Start {
					already = true
					break
				}
			}
			if !already {
				out = append(out, e)
			}
		}
	}
	return out
}

func nextNonAllDay(events []Event, now time.Time) *Event {
	for i := range events {
		e := &events[i]
		if !e.IsAllDay() && (e.IsOngoing() || e.Start.After(now)) {
			return e
		}
	}
	return nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
