package connectivity_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/connectivity"
)

func TestBuildEthernet_NoIP(t *testing.T) {
	// Given ethernet with no IP yet assigned
	// When output is built
	// Then class is ethernet and text is non-empty
	s := connectivity.State{Kind: connectivity.KindEthernet, Ifname: "enp0s25"}
	out := connectivity.BuildOutput(s)
	if out.Class != "ethernet" {
		t.Errorf("class: want ethernet, got %q", out.Class)
	}
	if out.Text == "" {
		t.Error("text: should not be empty for ethernet")
	}
}

func TestBuildWifi_LowSignal(t *testing.T) {
	// Given wifi at 10% signal
	// When output is built
	// Then block glyph reflects low signal (▁ or ▂)
	s := connectivity.State{Kind: connectivity.KindWifi, SSID: "weak", SignalPct: 10}
	out := connectivity.BuildOutput(s)
	// Low signal → first few blocks
	if !strings.ContainsAny(out.Text, "▁▂") {
		t.Errorf("low signal: want ▁ or ▂ glyph, got %q", out.Text)
	}
}

func TestBuildWifi_FullSignal(t *testing.T) {
	// Given wifi at 100% signal
	// When output is built
	// Then block glyph is ▇ or █
	s := connectivity.State{Kind: connectivity.KindWifi, SSID: "strong", SignalPct: 100}
	out := connectivity.BuildOutput(s)
	if !strings.ContainsAny(out.Text, "▇█") {
		t.Errorf("full signal: want ▇ or █ glyph, got %q", out.Text)
	}
}

func TestBuildOutput_Percentage(t *testing.T) {
	// Given wifi at 75% signal
	// When output is built
	// Then Percentage field matches SignalPct
	s := connectivity.State{Kind: connectivity.KindWifi, SSID: "net", SignalPct: 75}
	out := connectivity.BuildOutput(s)
	if out.Percentage != 75 {
		t.Errorf("Percentage: want 75, got %d", out.Percentage)
	}
}
