package bar_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/bar"
)

func TestPctBlock(t *testing.T) {
	cases := []struct {
		pct  int
		want string
	}{
		{0, "▁"},
		{100, "█"},
		{50, "▄"},
		{-5, "▁"},  // clamp low
		{105, "█"}, // clamp high
	}
	for _, c := range cases {
		if got := bar.PctBlock(c.pct); got != c.want {
			t.Errorf("PctBlock(%d) = %q, want %q", c.pct, got, c.want)
		}
	}
}

func TestWideBar_ZeroPercent(t *testing.T) {
	f, e := bar.WideBar(0, 8)
	if f != "" {
		t.Errorf("filled: want empty, got %q", f)
	}
	if e != strings.Repeat("░", 8) {
		t.Errorf("empty: want 8×░, got %q", e)
	}
}

func TestWideBar_FullPercent(t *testing.T) {
	f, e := bar.WideBar(100, 8)
	if f != strings.Repeat("█", 8) {
		t.Errorf("filled: want 8×█, got %q", f)
	}
	if e != "" {
		t.Errorf("empty: want empty, got %q", e)
	}
}

func TestWideBar_HalfPercent(t *testing.T) {
	f, e := bar.WideBar(50, 8)
	if len([]rune(f)) != 4 {
		t.Errorf("filled runes: want 4, got %d (%q)", len([]rune(f)), f)
	}
	if len([]rune(e)) != 4 {
		t.Errorf("empty runes: want 4, got %d (%q)", len([]rune(e)), e)
	}
}

func TestWideBarString_Length(t *testing.T) {
	for _, width := range []int{1, 4, 8, 16} {
		s := bar.WideBarString(60, width)
		if got := len([]rune(s)); got != width {
			t.Errorf("WideBarString(60, %d): rune length %d, want %d", width, got, width)
		}
	}
}

func TestTierColor(t *testing.T) {
	if c := bar.TierColor(10, 70, 90); c != bar.Leaf {
		t.Errorf("below warn: want Leaf, got %s", c)
	}
	if c := bar.TierColor(75, 70, 90); c != bar.Gold {
		t.Errorf("warn zone: want Gold, got %s", c)
	}
	if c := bar.TierColor(95, 70, 90); c != bar.Sienna {
		t.Errorf("bad zone: want Sienna, got %s", c)
	}
}

func TestPillarRow_Format(t *testing.T) {
	row := bar.PillarRow("🌡", 50, 22.0, "°C", "cpu", bar.Gold, 8)
	if !strings.Contains(row, "22°C") {
		t.Errorf("missing value: %q", row)
	}
	if !strings.Contains(row, "cpu") {
		t.Errorf("missing label: %q", row)
	}
}
