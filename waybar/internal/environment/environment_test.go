package environment_test

import (
	"strings"
	"testing"
	"time"

	"akko/waybar/internal/environment"
)

// ── State classification ───────────────────────────────────────────────────

func TestBuildOutput_Active(t *testing.T) {
	// Given hyprsunset running at 3500K
	// When the pill is built
	// Then class is "warm" and text contains the temperature
	s := environment.State{Active: true, TempK: 3500}
	out := environment.BuildOutput(s)
	if out.Class != "warm" {
		t.Errorf("class: want warm, got %q", out.Class)
	}
	if !strings.Contains(out.Text, "3500") {
		t.Errorf("text: want temperature, got %q", out.Text)
	}
}

func TestBuildOutput_Inactive(t *testing.T) {
	// Given hyprsunset not running
	// When the pill is built
	// Then class is "off"
	s := environment.State{Active: false, TempK: 6500}
	out := environment.BuildOutput(s)
	if out.Class != "off" {
		t.Errorf("class: want off, got %q", out.Class)
	}
	if !strings.Contains(out.Text, "off") {
		t.Errorf("text: want 'off', got %q", out.Text)
	}
}

func TestBuildOutput_Overridden(t *testing.T) {
	// Given user manually toggled against the auto schedule
	// When the pill is built
	// Then class is "overridden"
	s := environment.State{Active: true, TempK: 4000, Overridden: true}
	out := environment.BuildOutput(s)
	if out.Class != "overridden" {
		t.Errorf("class: want overridden, got %q", out.Class)
	}
}

func TestBuildOutput_WarmBoundary(t *testing.T) {
	// Given exactly 5000K (below 5500K warm threshold)
	// When the pill is built
	// Then class is "warm"
	s := environment.State{Active: true, TempK: 5000}
	out := environment.BuildOutput(s)
	if out.Class != "warm" {
		t.Errorf("5000K should be warm, got %q", out.Class)
	}
}

func TestBuildOutput_Neutral(t *testing.T) {
	// Given 5800K (above 5500K threshold but active)
	// When the pill is built
	// Then class is "neutral"
	s := environment.State{Active: true, TempK: 5800}
	out := environment.BuildOutput(s)
	if out.Class != "neutral" {
		t.Errorf("5800K active should be neutral, got %q", out.Class)
	}
}

func TestBuildOutput_TooltipContainsClickHint(t *testing.T) {
	s := environment.State{Active: true, TempK: 3200}
	out := environment.BuildOutput(s)
	if !strings.Contains(out.Tooltip, "3200") {
		t.Errorf("tooltip: want temp, got %q", out.Tooltip)
	}
	if !strings.Contains(out.Tooltip, "click") {
		t.Errorf("tooltip: want click hint, got %q", out.Tooltip)
	}
}

// ── Schedule: is it night? ────────────────────────────────────────────────

func TestIsNightWindow(t *testing.T) {
	// Night window: 18:00–07:00
	cases := []struct {
		hour int
		want bool
	}{
		{0, true},
		{6, true},
		{7, false},
		{12, false},
		{17, false},
		{18, true},
		{23, true},
	}
	for _, c := range cases {
		t := t
		c := c
		t.Run("", func(t *testing.T) {
			now := time.Date(2026, 1, 1, c.hour, 0, 0, 0, time.Local)
			got := environment.IsNightWindow(now)
			if got != c.want {
				t.Errorf("hour %d: IsNightWindow=%v want %v", c.hour, got, c.want)
			}
		})
	}
}

// ── hyprsunset argument parsing ───────────────────────────────────────────

func TestParseTempFromArgs(t *testing.T) {
	cases := []struct {
		args string
		want uint32
	}{
		{"hyprsunset -t 3500", 3500},
		{"hyprsunset -t 4200 -g 0.9", 4200},
		{"hyprsunset", 3500}, // default when no -t flag
		{"", 3500},
	}
	for _, c := range cases {
		got := environment.ParseTempFromArgs(c.args)
		if got != c.want {
			t.Errorf("args=%q: ParseTempFromArgs=%d want %d", c.args, got, c.want)
		}
	}
}
