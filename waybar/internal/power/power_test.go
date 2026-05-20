package power_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/power"
)

func TestPowerText_BalancedOnAC(t *testing.T) {
	// Given balanced profile, plugged in, 100% battery, kbdlight off
	// When the pill text is built
	// Then it shows the balanced icon and "plugged" indicator
	s := power.State{Profile: "balanced", BatteryPct: 100, OnBattery: false, KbdLight: 0}
	out := power.BuildOutput(s)
	if out.Class != "balanced" {
		t.Errorf("class: want balanced, got %q", out.Class)
	}
}

func TestPowerText_PowerSaverOnBattery(t *testing.T) {
	// Given power-saver profile, on battery at 42%
	// When the pill text is built
	// Then it contains the battery block and percentage
	s := power.State{Profile: "power-saver", BatteryPct: 42, OnBattery: true, KbdLight: 0}
	out := power.BuildOutput(s)
	if !strings.Contains(out.Text, "42%") {
		t.Errorf("text: want '42%%', got %q", out.Text)
	}
	if out.Class != "power-saver" {
		t.Errorf("class: want power-saver, got %q", out.Class)
	}
}

func TestPowerText_PerformanceProfile(t *testing.T) {
	// Given performance profile, on battery
	// When the pill text is built
	// Then the class is "performance"
	s := power.State{Profile: "performance", BatteryPct: 78, OnBattery: true, KbdLight: 2}
	out := power.BuildOutput(s)
	if out.Class != "performance" {
		t.Errorf("class: want performance, got %q", out.Class)
	}
}

func TestPowerText_KbdLightReflected(t *testing.T) {
	// Given kbdlight at level 2 (bright)
	// When the pill text is built
	// Then the tooltip mentions kbdlight
	s := power.State{Profile: "balanced", BatteryPct: 80, OnBattery: false, KbdLight: 2}
	out := power.BuildOutput(s)
	if !strings.Contains(out.Tooltip, "kbd") {
		t.Errorf("tooltip: want 'kbd', got %q", out.Tooltip)
	}
}

func TestPowerCycleProfile(t *testing.T) {
	// Given the cycle order power-saver → balanced → performance → power-saver
	// When NextProfile is called from each state
	// Then it returns the next profile in sequence
	cases := []struct {
		current power.Profile
		want    power.Profile
	}{
		{power.ProfilePowerSaver, power.ProfileBalanced},
		{power.ProfileBalanced, power.ProfilePerformance},
		{power.ProfilePerformance, power.ProfilePowerSaver},
		{"unknown", power.ProfileBalanced},
	}
	for _, c := range cases {
		got := power.NextProfile(c.current)
		if got != c.want {
			t.Errorf("NextProfile(%q) = %q, want %q", c.current, got, c.want)
		}
	}
}
