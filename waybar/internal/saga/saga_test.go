package saga_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/health"
	"akko/waybar/internal/saga"
)

func TestFormatAlert_Yellow(t *testing.T) {
	// Given a Yellow alert for CPU usage
	// When the notification text is formatted
	// Then summary contains ⚠ and body mentions CPU
	summary, body := saga.ExportFormatAlert(health.CPUUsage, health.Yellow, 75.5)
	if !strings.Contains(summary, "⚠") {
		t.Errorf("Yellow summary: want '⚠', got %q", summary)
	}
	if !strings.Contains(body, "75.5") {
		t.Errorf("Yellow body: want value, got %q", body)
	}
}

func TestFormatAlert_Red(t *testing.T) {
	// Given a Red alert
	// When formatted
	// Then summary contains 🔴
	summary, _ := saga.ExportFormatAlert(health.MemoryUsage, health.Red, 92.0)
	if !strings.Contains(summary, "🔴") {
		t.Errorf("Red summary: want '🔴', got %q", summary)
	}
}

func TestFormatAlert_Black(t *testing.T) {
	// Given a Black alert
	// When formatted
	// Then summary contains ⬛
	summary, _ := saga.ExportFormatAlert(health.CPUTemp, health.Black, 95.0)
	if !strings.Contains(summary, "⬛") {
		t.Errorf("Black summary: want '⬛', got %q", summary)
	}
}

func TestUrgencyFor_Levels(t *testing.T) {
	// Given each alert level
	// When urgency is computed
	// Then Black is critical (2), others are normal (1)
	if saga.ExportUrgencyFor(health.Black) != saga.UrgencyCritical {
		t.Error("Black: want UrgencyCritical")
	}
	if saga.ExportUrgencyFor(health.Red) != saga.UrgencyNormal {
		t.Error("Red: want UrgencyNormal")
	}
	if saga.ExportUrgencyFor(health.Yellow) != saga.UrgencyNormal {
		t.Error("Yellow: want UrgencyNormal")
	}
}

func TestMetricLabel_KnownMetrics(t *testing.T) {
	// Given known MetricIDs
	// When the label is looked up
	// Then a human-readable (non-empty, non-code) label is returned
	cases := []struct {
		id   health.MetricID
		want string
	}{
		{health.CPUUsage, "CPU"},
		{health.MemoryUsage, "RAM"},
		{health.CPUTemp, "CPU temp"},
		{health.DiskUsage, "Disk"},
	}
	for _, c := range cases {
		got := saga.ExportMetricLabel(c.id)
		if got != c.want {
			t.Errorf("MetricLabel(%s) = %q, want %q", c.id, got, c.want)
		}
	}
}

func TestMetricLabel_UnknownFallback(t *testing.T) {
	// Given an unknown MetricID
	// When the label is looked up
	// Then the raw string is returned (safe fallback, not empty)
	unknown := health.MetricID("obscure_metric")
	got := saga.ExportMetricLabel(unknown)
	if got == "" {
		t.Error("unknown MetricID: label should not be empty")
	}
}
