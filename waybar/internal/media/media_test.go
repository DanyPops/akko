package media_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/media"
)

// ── Track parsing ──────────────────────────────────────────────────────────

func TestParseTrack_Full(t *testing.T) {
	// Given playerctl metadata with both artist and title
	// When parsed
	// Then both fields are populated
	tr := media.ParseTrack("Radiohead", "Weird Fishes / Arpeggi", "Playing")
	if tr.Artist != "Radiohead" {
		t.Errorf("artist: got %q", tr.Artist)
	}
	if tr.Title != "Weird Fishes / Arpeggi" {
		t.Errorf("title: got %q", tr.Title)
	}
	if tr.Status != media.StatusPlaying {
		t.Errorf("status: got %v", tr.Status)
	}
}

func TestParseTrack_NoArtist(t *testing.T) {
	// Given a track with no artist (podcast, soundcloud, etc.)
	// When parsed
	// Then pill shows title only
	tr := media.ParseTrack("", "Some Podcast Episode", "Playing")
	pill := media.FormatPill(tr)
	if !strings.Contains(pill, "Some Podcast Episode") {
		t.Errorf("pill: want title, got %q", pill)
	}
	if strings.Contains(pill, " – ") {
		t.Errorf("pill: should not have separator when no artist, got %q", pill)
	}
}

func TestParseTrack_NoPlayer(t *testing.T) {
	// Given no active player
	// When parsed
	// Then status is Stopped
	tr := media.ParseTrack("", "", "No players found")
	if tr.Status != media.StatusStopped {
		t.Errorf("status: want Stopped, got %v", tr.Status)
	}
}

// ── Pill formatting ────────────────────────────────────────────────────────

func TestFormatPill_Playing(t *testing.T) {
	tr := media.ParseTrack("Massive Attack", "Teardrop", "Playing")
	pill := media.FormatPill(tr)
	// Should contain play icon + artist + title
	if !strings.Contains(pill, "Massive Attack") {
		t.Errorf("pill: want artist, got %q", pill)
	}
	if !strings.Contains(pill, "Teardrop") {
		t.Errorf("pill: want title, got %q", pill)
	}
}

func TestFormatPill_Paused(t *testing.T) {
	tr := media.ParseTrack("Arca", "Nonbinary", "Paused")
	pill := media.FormatPill(tr)
	if pill == "" {
		t.Error("paused: pill should not be empty")
	}
}

func TestFormatPill_Stopped(t *testing.T) {
	// No player → empty pill (module hidden via hide-empty-text)
	tr := media.ParseTrack("", "", "No players found")
	pill := media.FormatPill(tr)
	if pill != "" {
		t.Errorf("stopped: pill should be empty for hide-empty-text, got %q", pill)
	}
}

func TestFormatPill_Truncation(t *testing.T) {
	// Given a very long title
	// When formatted
	// Then the pill is capped at a readable length
	long := strings.Repeat("A", 80)
	tr := media.ParseTrack("Artist", long, "Playing")
	pill := media.FormatPill(tr)
	if len([]rune(pill)) > 60 {
		t.Errorf("pill too long (%d runes): %q", len([]rune(pill)), pill)
	}
}

// ── CSS class ──────────────────────────────────────────────────────────────

func TestCSSClass(t *testing.T) {
	cases := []struct {
		status media.PlayStatus
		want   string
	}{
		{media.StatusPlaying, "playing"},
		{media.StatusPaused, "paused"},
		{media.StatusStopped, ""},
	}
	for _, c := range cases {
		tr := media.Track{Status: c.status}
		got := media.CSSClass(tr)
		if got != c.want {
			t.Errorf("status %v: CSSClass=%q want %q", c.status, got, c.want)
		}
	}
}

// ── Waybar output ─────────────────────────────────────────────────────────

func TestBuildOutput_Playing(t *testing.T) {
	tr := media.ParseTrack("Portishead", "Glory Box", "Playing")
	out := media.BuildOutput(tr)
	if out.Class != "playing" {
		t.Errorf("class: want playing, got %q", out.Class)
	}
	if !strings.Contains(out.Text, "Glory Box") {
		t.Errorf("text: want title, got %q", out.Text)
	}
	if out.Tooltip == "" {
		t.Error("tooltip: should not be empty when playing")
	}
}

func TestBuildOutput_Stopped(t *testing.T) {
	tr := media.ParseTrack("", "", "No players found")
	out := media.BuildOutput(tr)
	if out.Text != "" {
		t.Errorf("stopped: text should be empty for hide-empty-text, got %q", out.Text)
	}
}
