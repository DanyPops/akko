package connectivity_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/connectivity"
)

func TestConnectivityText_FullWifi(t *testing.T) {
	// Given wifi connected at 90% signal to "kadmon_5"
	// When the pill is built
	// Then class is "wifi" and text contains the SSID
	s := connectivity.State{
		Kind: connectivity.KindWifi, SSID: "kadmon_5",
		SignalPct: 90, IP: "192.168.1.5",
	}
	out := connectivity.BuildOutput(s)
	if out.Class != "wifi" {
		t.Errorf("class: want wifi, got %q", out.Class)
	}
	if !strings.Contains(out.Text, "kadmon_5") {
		t.Errorf("text: want SSID, got %q", out.Text)
	}
}

func TestConnectivityText_WifiBlockGlyph(t *testing.T) {
	// Given wifi at 90% signal
	// When the pill is built
	// Then text contains a block glyph representing signal strength
	s := connectivity.State{Kind: connectivity.KindWifi, SSID: "net", SignalPct: 90}
	out := connectivity.BuildOutput(s)
	if !strings.ContainsAny(out.Text, "▁▂▃▄▅▆▇█") {
		t.Errorf("text: want block glyph for signal, got %q", out.Text)
	}
}

func TestConnectivityText_Ethernet(t *testing.T) {
	// Given ethernet connection
	// When the pill is built
	// Then class is "ethernet" and text indicates wired
	s := connectivity.State{Kind: connectivity.KindEthernet, Ifname: "eth0", IP: "10.0.0.1"}
	out := connectivity.BuildOutput(s)
	if out.Class != "ethernet" {
		t.Errorf("class: want ethernet, got %q", out.Class)
	}
}

func TestConnectivityText_Disconnected(t *testing.T) {
	// Given no network connection
	// When the pill is built
	// Then class is "disconnected" and text is empty (pill hides)
	s := connectivity.State{Kind: connectivity.KindNone}
	out := connectivity.BuildOutput(s)
	if out.Class != "disconnected" {
		t.Errorf("class: want disconnected, got %q", out.Class)
	}
	if out.Text != "" {
		t.Errorf("text: want empty for disconnected, got %q", out.Text)
	}
}

func TestConnectivityText_DockAppended(t *testing.T) {
	// Given wifi connected AND Thunderbolt dock plugged in
	// When the pill is built
	// Then tooltip mentions the dock name
	s := connectivity.State{
		Kind: connectivity.KindWifi, SSID: "net", SignalPct: 80,
		DockName: "ThinkPad Thunderbolt 4 Dock",
	}
	out := connectivity.BuildOutput(s)
	if !strings.Contains(out.Tooltip, "ThinkPad") {
		t.Errorf("tooltip: want dock name, got %q", out.Tooltip)
	}
}

func TestConnectivityText_MeteredIndicator(t *testing.T) {
	// Given a metered connection (mobile hotspot)
	// When the pill is built
	// Then class includes "metered"
	s := connectivity.State{Kind: connectivity.KindWifi, SSID: "Hotspot", SignalPct: 70, Metered: true}
	out := connectivity.BuildOutput(s)
	if !strings.Contains(out.Class, "metered") {
		t.Errorf("class: want 'metered' suffix, got %q", out.Class)
	}
}
