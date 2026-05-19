package calendar

import (
	"context"
	"fmt"
	"time"

	gcal "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

// FetchToday fetches all non-declined events for today + the next 24h.
// Mirrors nextmeeting's gcalcli --agenda today --nodeclined window.
func FetchToday(ctx context.Context) ([]Event, error) {
	client, err := newHTTPClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("calendar auth: %w", err)
	}

	svc, err := gcal.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("calendar service: %w", err)
	}

	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dayEnd := dayStart.Add(48 * time.Hour) // 48h lookahead like nextmeeting

	call := svc.Events.List("primary").
		ShowDeleted(false).
		SingleEvents(true).
		TimeMin(dayStart.Format(time.RFC3339)).
		TimeMax(dayEnd.Format(time.RFC3339)).
		OrderBy("startTime")

	items, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("events.list: %w", err)
	}

	var events []Event
	for _, item := range items.Items {
		// Skip declined events (mirrors nextmeeting --nodeclined).
		if isDeclined(item) {
			continue
		}

		e := eventFromGCal(item)
		// Skip events that have already ended.
		if e.End.Before(now) {
			continue
		}
		events = append(events, e)
	}
	return events, nil
}

func eventFromGCal(item *gcal.Event) Event {
	e := Event{
		Title:  item.Summary,
		CalURL: item.HtmlLink,
	}

	// Parse start time: DateTime (with time) or Date (all-day).
	if item.Start.DateTime != "" {
		t, _ := time.Parse(time.RFC3339, item.Start.DateTime)
		e.Start = t.Local()
	} else if item.Start.Date != "" {
		t, _ := time.Parse("2006-01-02", item.Start.Date)
		e.Start = t.Local()
		e.AllDay = true
	}

	if item.End.DateTime != "" {
		t, _ := time.Parse(time.RFC3339, item.End.DateTime)
		e.End = t.Local()
	} else if item.End.Date != "" {
		t, _ := time.Parse("2006-01-02", item.End.Date)
		e.End = t.Local()
	}

	// Extract conference URL from hangoutLink or entryPoints.
	if item.HangoutLink != "" {
		e.MeetURL = item.HangoutLink
	} else if item.ConferenceData != nil {
		for _, ep := range item.ConferenceData.EntryPoints {
			if ep.EntryPointType == "video" && ep.Uri != "" {
				e.MeetURL = ep.Uri
				break
			}
		}
	}

	// Also scan description for conference links (Zoom, Teams, Jitsi).
	if e.MeetURL == "" && item.Description != "" {
		e.MeetURL = extractConfLink(item.Description)
	}

	return e
}

// isDeclined returns true if the authenticated user declined the event.
func isDeclined(item *gcal.Event) bool {
	for _, att := range item.Attendees {
		if att.Self && att.ResponseStatus == "declined" {
			return true
		}
	}
	return false
}

// extractConfLink scans a description string for known conference URLs.
func extractConfLink(desc string) string {
	for _, prefix := range []string{
		"https://zoom.us/j/",
		"https://zoom.us/join",
		"https://meet.google.com/",
		"https://teams.microsoft.com/l/meetup-join/",
		"https://meet.jit.si/",
	} {
		if idx := indexStr(desc, prefix); idx >= 0 {
			end := idx
			for end < len(desc) && desc[end] != ' ' && desc[end] != '\n' && desc[end] != '"' {
				end++
			}
			return desc[idx:end]
		}
	}
	return ""
}

func indexStr(s, sub string) int {
	for i := range s {
		if i+len(sub) <= len(s) && s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
