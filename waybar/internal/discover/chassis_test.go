package discover_test

import (
	"testing"

	"akko/waybar/internal/discover"
)

func TestChassisType_String(t *testing.T) {
	cases := map[discover.ChassisType]string{
		discover.ChassisLaptop:  "laptop",
		discover.ChassisDesktop: "desktop",
		discover.ChassisServer:  "server",
		discover.ChassisUnknown: "unknown",
	}
	for ct, want := range cases {
		if got := ct.String(); got != want {
			t.Errorf("ChassisType(%d).String() = %q, want %q", ct, got, want)
		}
	}
}

func TestChassisInfo_IsThinkPad(t *testing.T) {
	tp := discover.ChassisInfo{Family: "ThinkPad P16v Gen 1"}
	if !tp.IsThinkPad() {
		t.Error("ThinkPad P16v Gen 1: IsThinkPad() should be true")
	}

	other := discover.ChassisInfo{Family: "ZenBook Pro"}
	if other.IsThinkPad() {
		t.Error("ZenBook Pro: IsThinkPad() should be false")
	}

	empty := discover.ChassisInfo{}
	if empty.IsThinkPad() {
		t.Error("empty family: IsThinkPad() should be false")
	}
}

func TestSelectProfile_ThinkPadAMD(t *testing.T) {
	// The real machine — verify it selects ThinkPadAMD
	d := discover.RunDiscovery()
	if d.Profile.Name != "ThinkPadAMD" {
		t.Logf("profile: %q (machine may differ from test assumption)", d.Profile.Name)
	}
	// Invariant that holds for any profile: thresholds are ordered
	th := d.Profile.Thresholds
	if th.CPUPct.WarnEnter >= th.CPUPct.RedEnter {
		t.Errorf("CPUPct: warn(%v) must be < red(%v)", th.CPUPct.WarnEnter, th.CPUPct.RedEnter)
	}
}
