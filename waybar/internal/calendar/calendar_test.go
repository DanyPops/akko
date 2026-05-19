package calendar_test

import (
	"testing"
	"time"

	"akko/waybar/internal/calendar"
)

// ── Event classification (ported from nextmeeting Meeting dataclass) ──────────

func TestEvent_IsAllDay(t *testing.T) {
	// Given an event whose duration is >= 24h
	// When IsAllDay is checked
	// Then it returns true
	cases := []struct {
		name  string
		dur   time.Duration
		want  bool
	}{
		{"exactly 24h", 24 * time.Hour, true},
		{"25h", 25 * time.Hour, true},
		{"23h59m", 23*time.Hour + 59*time.Minute, false},
		{"1h meeting", time.Hour, false},
	}
	now := time.Now()
	for _, c := range cases {
		e := calendar.Event{
			Title: "Test",
			Start: now,
			End:   now.Add(c.dur),
		}
		if got := e.IsAllDay(); got != c.want {
			t.Errorf("%s: IsAllDay()=%v want %v", c.name, got, c.want)
		}
	}
}

func TestEvent_IsOngoing(t *testing.T) {
	// Given an event that spans the current moment
	// When IsOngoing is checked
	// Then it returns true
	now := time.Now()
	ongoing := calendar.Event{
		Start: now.Add(-30 * time.Minute),
		End:   now.Add(30 * time.Minute),
	}
	future := calendar.Event{
		Start: now.Add(10 * time.Minute),
		End:   now.Add(70 * time.Minute),
	}
	past := calendar.Event{
		Start: now.Add(-90 * time.Minute),
		End:   now.Add(-30 * time.Minute),
	}
	if !ongoing.IsOngoing() {
		t.Error("ongoing event: IsOngoing() should be true")
	}
	if future.IsOngoing() {
		t.Error("future event: IsOngoing() should be false")
	}
	if past.IsOngoing() {
		t.Error("past event: IsOngoing() should be false")
	}
}

// ── CSS class (nextmeeting css_class logic) ────────────────────────────────────

func TestEvent_CSSClass(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name  string
		event calendar.Event
		want  string
	}{
		{
			"ongoing → current",
			calendar.Event{Start: now.Add(-10 * time.Minute), End: now.Add(20 * time.Minute)},
			"current",
		},
		{
			"< 5 min → soon",
			calendar.Event{Start: now.Add(3 * time.Minute), End: now.Add(33 * time.Minute)},
			"soon",
		},
		{
			"exactly 5 min → soon",
			calendar.Event{Start: now.Add(5 * time.Minute), End: now.Add(35 * time.Minute)},
			"soon",
		},
		{
			"6 min → empty",
			calendar.Event{Start: now.Add(6 * time.Minute), End: now.Add(36 * time.Minute)},
			"",
		},
		{
			"1h away → empty",
			calendar.Event{Start: now.Add(time.Hour), End: now.Add(2 * time.Hour)},
			"",
		},
	}
	for _, c := range cases {
		if got := c.event.CSSClass(); got != c.want {
			t.Errorf("%s: CSSClass()=%q want %q", c.name, got, c.want)
		}
	}
}

// ── Countdown formatting (nextmeeting _format_time_until) ─────────────────────

func TestCountdown_Minutes(t *testing.T) {
	// Given an event starting in < 60 minutes, same day
	// When formatted
	// Then returns "in Nm"
	// Use a fixed mid-day anchor to avoid midnight boundary issues.
	now := time.Date(2026, 1, 19, 10, 0, 0, 0, time.Local)
	cases := []struct {
		mins int
		want string
	}{
		{3, "in 3m"},
		{15, "in 15m"},
		{59, "in 59m"},
	}
	for _, c := range cases {
		start := now.Add(time.Duration(c.mins) * time.Minute)
		got := calendar.FormatCountdown(start, now)
		if got != c.want {
			t.Errorf("FormatCountdown(+%dm) = %q, want %q", c.mins, got, c.want)
		}
	}
}

func TestCountdown_Hours(t *testing.T) {
	// Given an event starting in > 60 min but same day
	// When formatted
	// Then returns the absolute start time "14H30"
	now := time.Date(2026, 1, 19, 9, 0, 0, 0, time.Local)
	start := time.Date(2026, 1, 19, 14, 30, 0, 0, time.Local)
	got := calendar.FormatCountdown(start, now)
	if got != "14H30" {
		t.Errorf("FormatCountdown(same day, 14:30 from 09:00) = %q, want 14H30", got)
	}
}

func TestCountdown_Tomorrow(t *testing.T) {
	now := time.Date(2026, 1, 19, 20, 0, 0, 0, time.Local)
	start := time.Date(2026, 1, 20, 9, 30, 0, 0, time.Local)
	got := calendar.FormatCountdown(start, now)
	if got != "Tomorrow at 09H30" {
		t.Errorf("FormatCountdown(tomorrow 09:30) = %q, want 'Tomorrow at 09H30'", got)
	}
}

func TestCountdown_Ongoing(t *testing.T) {
	// Given an ongoing event
	// When formatted with the end time
	// Then returns "Nm to go"
	now := time.Now()
	end := now.Add(20 * time.Minute)
	got := calendar.FormatTimeToEnd(end, now)
	if got != "20m to go" {
		t.Errorf("FormatTimeToEnd(+20m) = %q, want '20m to go'", got)
	}
}

// ── URL normalisation (nextmeeting sanitize_meeting_link) ─────────────────────

func TestNormalizeURL_GoogleMeet(t *testing.T) {
	url := "https://meet.google.com/abc-defg-hij"
	got := calendar.NormalizeURL(url)
	if got != url {
		t.Errorf("Meet URL unchanged: got %q, want %q", got, url)
	}
}

func TestNormalizeURL_ZoomJoinConfno(t *testing.T) {
	// Zoom /join?confno= should become /j/<id>
	url := "https://zoom.us/join?confno=123456789&pwd=secret"
	got := calendar.NormalizeURL(url)
	want := "https://zoom.us/j/123456789?pwd=secret"
	if got != want {
		t.Errorf("Zoom confno→j: got %q, want %q", got, want)
	}
}

func TestNormalizeURL_OutlookSafelink(t *testing.T) {
	inner := "https://meet.google.com/abc-defg-hij"
	safe := "https://nam04.safelinks.protection.outlook.com/?url=https%3A%2F%2Fmeet.google.com%2Fabc-defg-hij&data=xyz"
	got := calendar.NormalizeURL(safe)
	if got != inner {
		t.Errorf("SafeLink unwrap: got %q, want %q", got, inner)
	}
}

func TestNormalizeURL_Unknown(t *testing.T) {
	url := "https://example.com/meeting/12345"
	if got := calendar.NormalizeURL(url); got != url {
		t.Errorf("Unknown URL should pass through unchanged: got %q", got)
	}
}

// ── Waybar JSON output ────────────────────────────────────────────────────────

func TestWaybarOutput_NoMeetings(t *testing.T) {
	// Given no meetings
	// When Waybar output is built
	// Then text indicates no meeting
	out := calendar.BuildWaybarOutput(nil, time.Now())
	if out.Text == "" {
		t.Error("no-meeting text must not be empty")
	}
	if out.Class != "" {
		t.Errorf("no-meeting class should be empty, got %q", out.Class)
	}
}

func TestWaybarOutput_SoonMeeting(t *testing.T) {
	// Given a meeting starting in 3 minutes
	// When Waybar output is built
	// Then class is "soon" and text mentions the title
	now := time.Now()
	events := []calendar.Event{{
		Title: "Standup",
		Start: now.Add(3 * time.Minute),
		End:   now.Add(33 * time.Minute),
	}}
	out := calendar.BuildWaybarOutput(events, now)
	if out.Class != "soon" {
		t.Errorf("class: want soon, got %q", out.Class)
	}
	if out.Text == "" {
		t.Error("text must not be empty")
	}
}

func TestWaybarOutput_OngoingMeeting(t *testing.T) {
	now := time.Now()
	events := []calendar.Event{{
		Title: "1:1 Alex",
		Start: now.Add(-15 * time.Minute),
		End:   now.Add(45 * time.Minute),
	}}
	out := calendar.BuildWaybarOutput(events, now)
	if out.Class != "current" {
		t.Errorf("class: want current, got %q", out.Class)
	}
}

// ── Timeline renderer ─────────────────────────────────────────────────────────

func TestTimeline_NonEmpty(t *testing.T) {
	// Given events spanning the working day
	// When the timeline is rendered
	// Then output has multiple lines and contains block chars
	now := time.Date(2026, 1, 19, 10, 0, 0, 0, time.Local)
	events := []calendar.Event{
		{
			Title: "Standup",
			Start: time.Date(2026, 1, 19, 9, 0, 0, 0, time.Local),
			End:   time.Date(2026, 1, 19, 9, 30, 0, 0, time.Local),
		},
		{
			Title: "1:1 Alex",
			Start: time.Date(2026, 1, 19, 14, 0, 0, 0, time.Local),
			End:   time.Date(2026, 1, 19, 15, 0, 0, 0, time.Local),
		},
	}
	out := calendar.RenderTimeline(events, now)
	if out == "" {
		t.Error("RenderTimeline: got empty string")
	}
	// Should contain at least a header line
	if len(out) < 20 {
		t.Errorf("RenderTimeline: output too short (%d chars)", len(out))
	}
}
