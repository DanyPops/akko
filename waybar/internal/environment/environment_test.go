package environment_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/environment"
)

func TestNightLightText_WhenEnabled(t *testing.T) {
	// Given NightLight enabled at 3500K
	// When the pill is built
	// Then class is "warm" and text contains the temperature
	s := environment.State{Enabled: true, TempK: 3500}
	out := environment.BuildOutput(s)
	if out.Class != "warm" {
		t.Errorf("class: want warm, got %q", out.Class)
	}
	if !strings.Contains(out.Text, "3500") {
		t.Errorf("text: want temperature, got %q", out.Text)
	}
}

func TestNightLightText_WhenDisabled(t *testing.T) {
	// Given NightLight disabled (neutral 6500K)
	// When the pill is built
	// Then class is "off" and text says "off"
	s := environment.State{Enabled: false, TempK: 6500}
	out := environment.BuildOutput(s)
	if out.Class != "off" {
		t.Errorf("class: want off, got %q", out.Class)
	}
	if !strings.Contains(out.Text, "off") {
		t.Errorf("text: want 'off', got %q", out.Text)
	}
}

func TestNightLightText_WhenInhibited(t *testing.T) {
	// Given NightLight running but inhibited by another app
	// When the pill is built
	// Then class is "inhibited"
	s := environment.State{Enabled: true, Inhibited: true, TempK: 4000}
	out := environment.BuildOutput(s)
	if out.Class != "inhibited" {
		t.Errorf("class: want inhibited, got %q", out.Class)
	}
}

func TestNightLightTooltip_ContainsTempAndMode(t *testing.T) {
	// Given any NightLight state
	// When the tooltip is built
	// Then it mentions temperature and click action
	s := environment.State{Enabled: true, TempK: 3200}
	out := environment.BuildOutput(s)
	if !strings.Contains(out.Tooltip, "3200") {
		t.Errorf("tooltip: want temp, got %q", out.Tooltip)
	}
	if !strings.Contains(out.Tooltip, "click") {
		t.Errorf("tooltip: want click hint, got %q", out.Tooltip)
	}
}

func TestNightLightTemp_WarmClassBoundary(t *testing.T) {
	// Given NightLight at exactly 5000K (boundary between warm and neutral)
	// When the pill is built
	// Then class reflects warm (below 5500K threshold)
	s := environment.State{Enabled: true, TempK: 5000}
	out := environment.BuildOutput(s)
	if out.Class != "warm" {
		t.Errorf("5000K should be warm, got %q", out.Class)
	}
}
