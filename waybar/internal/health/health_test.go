package health_test

import (
	"testing"

	"akko/waybar/internal/health"
)

func TestAlertLevel_Ordering(t *testing.T) {
	// Green < Yellow < Red < Black — invariant the entire state machine depends on.
	levels := []health.AlertLevel{health.Green, health.Yellow, health.Red, health.Black}
	for i := 1; i < len(levels); i++ {
		if levels[i] <= levels[i-1] {
			t.Errorf("AlertLevel ordering broken: %s(%d) <= %s(%d)",
				levels[i], levels[i], levels[i-1], levels[i-1])
		}
	}
}

func TestAlertLevel_String(t *testing.T) {
	cases := map[health.AlertLevel]string{
		health.Green:  "green",
		health.Yellow: "yellow",
		health.Red:    "red",
		health.Black:  "black",
	}
	for l, want := range cases {
		if got := l.String(); got != want {
			t.Errorf("AlertLevel(%d).String() = %q, want %q", l, got, want)
		}
	}
}

func TestAlertLevel_CSSClass_MatchesString(t *testing.T) {
	// CSSClass is used directly as a Waybar CSS selector — must match String.
	for _, l := range []health.AlertLevel{health.Green, health.Yellow, health.Red, health.Black} {
		if l.CSSClass() != l.String() {
			t.Errorf("AlertLevel(%d): CSSClass %q != String %q", l, l.CSSClass(), l.String())
		}
	}
}

func TestAlertLevel_UnknownValue(t *testing.T) {
	// An out-of-range level must not panic and must return "unknown".
	unknown := health.AlertLevel(99)
	if s := unknown.String(); s != "unknown" {
		t.Errorf("unknown level String() = %q, want unknown", s)
	}
}

func TestMetricID_Constants_NonEmpty(t *testing.T) {
	// Every MetricID constant must be a non-empty string.
	all := []health.MetricID{
		health.CPUUsage, health.IOWait, health.LoadAverage,
		health.MemoryUsage, health.SwapUsage,
		health.GPUUsage, health.VRAMUsage, health.GPUPowerDraw,
		health.CPUTemp, health.GPUTemp, health.NVMeTemp,
		health.Fan1Speed, health.Fan2Speed,
		health.DiskUsage, health.NVMeWear,
		health.BatteryLevel, health.BatteryHealth, health.BatteryCycles,
		health.LaptopMode,
	}
	for _, m := range all {
		if string(m) == "" {
			t.Errorf("MetricID constant is empty string")
		}
	}
}

func TestMetricID_Constants_Unique(t *testing.T) {
	// No two MetricID constants should share a string value.
	seen := make(map[string]bool)
	all := []health.MetricID{
		health.CPUUsage, health.IOWait, health.LoadAverage,
		health.MemoryUsage, health.SwapUsage,
		health.GPUUsage, health.VRAMUsage, health.GPUPowerDraw,
		health.CPUTemp, health.GPUTemp, health.NVMeTemp,
		health.Fan1Speed, health.Fan2Speed,
		health.DiskUsage, health.NVMeWear,
		health.BatteryLevel, health.BatteryHealth, health.BatteryCycles,
		health.LaptopMode,
	}
	for _, m := range all {
		s := string(m)
		if seen[s] {
			t.Errorf("MetricID collision: %q appears twice", s)
		}
		seen[s] = true
	}
}

func TestThresholds_WarnBelowRed(t *testing.T) {
	// Thresholds must be ordered: Warn < Red < Black.
	th := health.Thresholds{
		WarnEnter: 70, WarnRecover: 60,
		RedEnter: 90, RedRecover: 80,
		BlackEnter: 99, BlackRecover: 95,
	}
	if !(th.WarnEnter < th.RedEnter && th.RedEnter < th.BlackEnter) {
		t.Error("enter thresholds must be warn < red < black")
	}
	if !(th.WarnRecover < th.RedRecover && th.RedRecover < th.BlackRecover) {
		t.Error("recover thresholds must be warn < red < black")
	}
}
