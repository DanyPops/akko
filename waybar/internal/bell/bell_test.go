package bell_test

import (
	"strings"
	"testing"
	"time"

	"akko/waybar/internal/bell"
)

// ── Blink count ───────────────────────────────────────────────────────────────

func TestBlinkCount_FiveMinuteBoundaries(t *testing.T) {
	cases := []struct {
		hh, mm int
		want   int
	}{
		{12, 1, 0}, {12, 3, 0}, {12, 7, 0}, {12, 59, 0},
		{12, 5, 1}, {12, 10, 2}, {12, 15, 3}, {12, 20, 4},
		{12, 25, 5}, {12, 30, 6}, {12, 35, 7}, {12, 40, 8},
		{12, 45, 9}, {12, 50, 10}, {12, 55, 11},
		{1, 0, 1}, {6, 0, 6}, {12, 0, 12},
		{13, 0, 1},  // 13:00 = 1 o'clock
		{0, 0, 12},  // midnight = 12
	}
	for _, c := range cases {
		ts := time.Date(2026, 1, 1, c.hh, c.mm, 0, 0, time.UTC)
		got := bell.BlinkCount(ts)
		if got != c.want {
			t.Errorf("BlinkCount(%02d:%02d) = %d, want %d", c.hh, c.mm, got, c.want)
		}
	}
}

// ── Renderer (TTF → Braille, or block fallback) ───────────────────────────────

// stripANSI removes escape sequences so we can measure visible width.
func stripANSI(s string) string {
	var out strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			i++
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func TestRenderTime_HasMultipleRows(t *testing.T) {
	// Given any valid HH:MM
	// When rendered via TTF (Braille) or block fallback
	// Then output has at least 5 rows
	out := bell.RenderTime("20:30")
	rows := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(rows) < 5 {
		t.Errorf("RenderTime: want ≥5 rows, got %d", len(rows))
	}
}

func TestRenderTime_RowsEqualWidth(t *testing.T) {
	// All non-blank rows must have the same visible width (ANSI stripped).
	out := bell.RenderTime("08:45")
	clean := stripANSI(out)
	rows := strings.Split(strings.TrimRight(clean, "\n"), "\n")

	refW := -1
	for _, r := range rows {
		if w := len([]rune(r)); w > 0 {
			refW = w
			break
		}
	}
	if refW < 0 {
		t.Fatal("all rows blank")
	}
	for i, r := range rows {
		w := len([]rune(r))
		if w != refW && w != 0 {
			t.Errorf("row %d width %d != reference %d", i, w, refW)
		}
	}
}

func TestRenderTime_ContainsBrailleOrBlock(t *testing.T) {
	// TTF path → Braille (U+2800–U+28FF).  Fallback → █.
	out := bell.RenderTime("12:00")
	hasBraille := strings.ContainsFunc(out, func(r rune) bool {
		return r >= 0x2800 && r <= 0x28FF
	})
	hasBlock := strings.ContainsRune(out, '█')
	if !hasBraille && !hasBlock {
		t.Error("RenderTime: expected Braille or block chars, got neither")
	}
}

func TestRenderTime_AllTimeFormats(t *testing.T) {
	// Every valid HH:MM must render without panic or empty output.
	for _, ts := range []string{"00:00", "11:11", "09:59", "23:30"} {
		out := bell.RenderTime(ts)
		if strings.TrimSpace(stripANSI(out)) == "" {
			t.Errorf("RenderTime(%q): got blank output", ts)
		}
	}
}

// ── Config path ───────────────────────────────────────────────────────────────

func TestBellConfigPath_NonEmpty(t *testing.T) {
	p := bell.AlacrittyConfigPath()
	if p == "" {
		t.Error("AlacrittyConfigPath: must not be empty")
	}
	if !strings.HasSuffix(p, ".toml") {
		t.Errorf("AlacrittyConfigPath: expected .toml suffix, got %q", p)
	}
}

// ── Rasterise ─────────────────────────────────────────────────────────────────

func TestRasteriseTime_ProducesNonEmptyImage(t *testing.T) {
	// Given the system font is available
	// When RasteriseTime is called
	// Then the returned image has non-zero dimensions
	img, err := bell.RasteriseTime("20:30")
	if err != nil {
		t.Skipf("font not available: %v", err)
	}
	b := img.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		t.Errorf("rasterised image has zero dimension: %v", b)
	}
	t.Logf("rasterised %q → %dx%d pixels", "20:30", b.Dx(), b.Dy())
}
