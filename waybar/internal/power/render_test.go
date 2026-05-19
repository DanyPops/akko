package power_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/power"
)

func TestBuildOutput_OnBatteryNoProfile(t *testing.T) {
	// Given balanced profile (default) and on battery
	// When output is built
	// Then text shows only battery block — no profile icon (balanced is implicit)
	s := power.State{Profile: "balanced", BatteryPct: 60, OnBattery: true}
	out := power.BuildOutput(s)
	if strings.Contains(out.Text, "balanced") {
		t.Errorf("balanced on battery: text should not show profile label, got %q", out.Text)
	}
	if !strings.Contains(out.Text, "60%") {
		t.Errorf("on battery: text should show battery pct, got %q", out.Text)
	}
}

func TestBuildOutput_Charging(t *testing.T) {
	// Given charging state
	// When output is built
	// Then text contains ▲ (charging indicator)
	s := power.State{Profile: "balanced", BatteryPct: 55, OnBattery: false, Charging: true}
	out := power.BuildOutput(s)
	if !strings.Contains(out.Text, "▲") {
		t.Errorf("charging: want ▲, got %q", out.Text)
	}
}

func TestBuildOutput_ACBalanced_Hidden(t *testing.T) {
	// Given balanced profile plugged in (most common state)
	// When output is built
	// Then text is empty — pill hides (nothing actionable)
	s := power.State{Profile: "balanced", BatteryPct: 100, OnBattery: false, Charging: false}
	out := power.BuildOutput(s)
	if out.Text != "" {
		t.Errorf("AC balanced: text should be empty (pill hides), got %q", out.Text)
	}
}

func TestBuildOutput_ACPerformance_Shown(t *testing.T) {
	// Given performance profile plugged in (non-default, user set it deliberately)
	// When output is built
	// Then text shows the profile icon
	s := power.State{Profile: "performance", BatteryPct: 100, OnBattery: false}
	out := power.BuildOutput(s)
	if out.Text == "" {
		t.Error("AC performance: text should not be empty (non-default profile)")
	}
}

func TestTooltip_ContainsKbdSection(t *testing.T) {
	// Given kbdlight at level 1 (dim)
	// When output is built
	// Then tooltip contains kbd and "dim"
	s := power.State{Profile: "balanced", BatteryPct: 80, OnBattery: true, KbdLight: 1}
	out := power.BuildOutput(s)
	if !strings.Contains(out.Tooltip, "kbd") {
		t.Errorf("tooltip: want 'kbd', got %q", out.Tooltip)
	}
	if !strings.Contains(out.Tooltip, "dim") {
		t.Errorf("tooltip: kbdlight level 1 should say 'dim', got %q", out.Tooltip)
	}
}

func TestTooltip_ContainsClickHint(t *testing.T) {
	// Given any state
	// When output is built
	// Then tooltip mentions how to interact
	s := power.State{Profile: "power-saver", BatteryPct: 40, OnBattery: true}
	out := power.BuildOutput(s)
	if !strings.Contains(out.Tooltip, "click") {
		t.Errorf("tooltip: want interaction hint, got %q", out.Tooltip)
	}
}
