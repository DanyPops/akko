package event_test

import (
	"bytes"
	"strings"
	"testing"

	"akko/waybar/internal/health"

	"akko/waybar/internal/event"
)

// ── Level ─────────────────────────────────────────────────────────────────────

func TestLevel_String(t *testing.T) {
	cases := []struct {
		l    health.AlertLevel
		want string
	}{
		{health.Green, "green"},
		{health.Yellow, "yellow"},
		{health.Red, "red"},
		{health.Black, "black"},
		{health.AlertLevel(99), "unknown"},
	}
	for _, c := range cases {
		if got := c.l.String(); got != c.want {
			t.Errorf("Level(%d).String() = %q, want %q", c.l, got, c.want)
		}
	}
}

func TestLevel_CSSClass(t *testing.T) {
	// CSSClass should match String() — same values used as Waybar CSS selectors.
	for _, l := range []health.AlertLevel{health.Green, health.Yellow, health.Red, health.Black} {
		if l.CSSClass() != l.String() {
			t.Errorf("Level(%d): CSSClass=%q != String=%q", l, l.CSSClass(), l.String())
		}
	}
}

func TestLevel_Ordering(t *testing.T) {
	// Severity must be strictly ordered Green < Yellow < Red < Black.
	if !(health.Green < health.Yellow && health.Yellow < health.Red && health.Red < health.Black) {
		t.Error("Level ordering violated: must be Green < Yellow < Red < Black")
	}
}

// ── Event constructors ────────────────────────────────────────────────────────

func TestMetricEvent_Fields(t *testing.T) {
	e := event.NewReading(health.CPUUsage, 42.5, "procfs")
	if e.Kind != event.HealthReadingRecorded {
		t.Errorf("Kind: want MetricSampled, got %q", e.Kind)
	}
	if e.Metric != health.CPUUsage {
		t.Errorf("Metric: want cpu_pct, got %q", e.Metric)
	}
	if e.Value != 42.5 {
		t.Errorf("Value: want 42.5, got %f", e.Value)
	}
	if e.Source != "procfs" {
		t.Errorf("Source: want procfs, got %q", e.Source)
	}
	if e.At.IsZero() {
		t.Error("At should be set")
	}
}

func TestStateEvent_Fields(t *testing.T) {
	e := event.NewAlertLevelChanged(health.MemoryUsage, health.Yellow, health.Red)
	if e.Kind != event.AlertLevelChanged {
		t.Errorf("Kind: want StateChanged, got %q", e.Kind)
	}
	if e.Level != health.Red {
		t.Errorf("Level: want Red, got %s", e.Level)
	}
	if e.OldLevel != health.Yellow {
		t.Errorf("OldLevel: want Yellow, got %s", e.OldLevel)
	}
}

func TestAndonEvent_Fields(t *testing.T) {
	e := event.NewSystemHealthChanged(health.Green, health.Black)
	if e.Kind != event.SystemHealthChanged {
		t.Errorf("Kind: want AndonChanged, got %q", e.Kind)
	}
	if e.Level != health.Black {
		t.Errorf("Level: want Black, got %s", e.Level)
	}
	if e.OldLevel != health.Green {
		t.Errorf("OldLevel: want Green, got %s", e.OldLevel)
	}
}

// ── Bus extras ────────────────────────────────────────────────────────────────

func TestBus_DumpRing_WritesEvents(t *testing.T) {
	b := event.NewBus(nil)
	b.Publish(event.NewReading(health.CPUUsage, 55, "procfs"))
	b.Publish(event.NewAlertLevelChanged(health.CPUUsage, health.Green, health.Yellow))

	var buf bytes.Buffer
	b.DumpRing(&buf)

	out := buf.String()
	if !strings.Contains(out, "health.reading_recorded") {
		t.Errorf("DumpRing: want health.reading_recorded in output, got:\n%s", out)
	}
	if !strings.Contains(out, "alert.level_changed") {
		t.Errorf("DumpRing: want alert.level_changed in output, got:\n%s", out)
	}
}
