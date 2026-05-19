package bar_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/bar"
)

func TestSpan_WrapsWithColor(t *testing.T) {
	out := bar.Span("#d4728a", "hello")
	if !strings.HasPrefix(out, "<span color=") {
		t.Errorf("Span: want <span color=..., got %q", out)
	}
	if !strings.Contains(out, "hello") {
		t.Errorf("Span: want text preserved, got %q", out)
	}
}

func TestSpan_EmptyColorPassesThrough(t *testing.T) {
	// Empty colour — just return the text unchanged.
	if got := bar.Span("", "raw"); got != "raw" {
		t.Errorf("Span empty color: want 'raw', got %q", got)
	}
}

func TestSpan_EmptyTextPassesThrough(t *testing.T) {
	if got := bar.Span("#aaa", ""); got != "" {
		t.Errorf("Span empty text: want '', got %q", got)
	}
}

func TestBold_WrapsWithTag(t *testing.T) {
	out := bar.Bold("important")
	if out != "<b>important</b>" {
		t.Errorf("Bold: want <b>important</b>, got %q", out)
	}
}

func TestBold_EmptyString(t *testing.T) {
	if got := bar.Bold(""); got != "" {
		t.Errorf("Bold empty: want '', got %q", got)
	}
}

func TestSpanBold_Combines(t *testing.T) {
	out := bar.SpanBold("#72b89e", "ok")
	if !strings.Contains(out, "<b>") || !strings.Contains(out, "<span") {
		t.Errorf("SpanBold: want <span><b>..., got %q", out)
	}
}

func TestColoredWideBar_FullFill(t *testing.T) {
	out := bar.ColoredWideBar(100, 8, "#72b89e")
	// 8 filled, 0 empty — all within span tag
	if !strings.Contains(out, "████████") {
		t.Errorf("ColoredWideBar 100%%: want 8 filled blocks, got %q", out)
	}
}

func TestColoredWideBar_ZeroFill(t *testing.T) {
	out := bar.ColoredWideBar(0, 8, "#72b89e")
	if !strings.Contains(out, "░░░░░░░░") {
		t.Errorf("ColoredWideBar 0%%: want 8 empty blocks, got %q", out)
	}
}

func TestRangeColoredBar_MidRange(t *testing.T) {
	// Temperature 22°C in -10..40 range → ~64% fill
	out := bar.RangeColoredBar(22, -10, 40, 8, "#d09e48")
	filled := strings.Count(out, "█")
	if filled < 4 || filled > 6 {
		t.Errorf("RangeColoredBar 22°C in -10..40, width 8: want 4-6 filled, got %d (%q)", filled, out)
	}
}

func TestRangeColoredBar_MaxClamp(t *testing.T) {
	// Value above max should clamp to 100%.
	out := bar.RangeColoredBar(999, 0, 100, 8, "#d09e48")
	if !strings.Contains(out, "████████") {
		t.Errorf("RangeColoredBar clamped max: want 8 filled, got %q", out)
	}
}

func TestRangeColoredBar_MinClamp(t *testing.T) {
	out := bar.RangeColoredBar(-999, 0, 100, 8, "#d09e48")
	if !strings.Contains(out, "░░░░░░░░") {
		t.Errorf("RangeColoredBar clamped min: want 8 empty, got %q", out)
	}
}
