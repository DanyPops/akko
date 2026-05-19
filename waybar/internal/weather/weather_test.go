package weather_test

import (
	"strings"
	"testing"

	"akko/waybar/internal/weather"
)

// fixture returns a representative Reading for testing render logic.
func fixture() weather.Reading {
	return weather.Reading{
		TempC:        22,
		FeelsLikeC:   19,
		HumidityPct:  68,
		WindKmph:     16,
		WindDir:      "SSE",
		CloudPct:     45,
		UVIndex:      3,
		PrecipMM:     0.0,
		VisibilityKm: 10,
		WeatherCode:  116, // partly cloudy
		WeatherDesc:  "Partly Cloudy",
		Sunrise:      "05:39 AM",
		Sunset:       "08:02 PM",
		City:         "Tel Aviv, Israel",
	}
}

func TestParse_SunnyCondition(t *testing.T) {
	// Given a weatherCode for Sunny (113)
	// When the condition is resolved
	// Then the CSS class is "sunny" and the icon is non-empty
	r := fixture()
	r.WeatherCode = 113
	out := weather.ExportBuildOutput(r)
	if out.Class != "sunny" {
		t.Errorf("class: want sunny, got %q", out.Class)
	}
	if out.Text == "" {
		t.Error("text: should not be empty for sunny condition")
	}
}

func TestParse_RainyCondition(t *testing.T) {
	// Given a weatherCode for light rain (293)
	// When the condition is resolved
	// Then the CSS class is "rain"
	r := fixture()
	r.WeatherCode = 293
	out := weather.ExportBuildOutput(r)
	if out.Class != "rain" {
		t.Errorf("class: want rain, got %q", out.Class)
	}
}

func TestText_ContainsTemperature(t *testing.T) {
	// Given a Reading with TempC 22
	// When the bar text is built
	// Then it contains "22°"
	r := fixture()
	out := weather.ExportBuildOutput(r)
	if !strings.Contains(out.Text, "22°") {
		t.Errorf("text: want '22°', got %q", out.Text)
	}
}

func TestText_ContainsBlockGlyphs(t *testing.T) {
	// Given a Reading with non-zero humidity and wind
	// When the bar text is built
	// Then it contains at least one block glyph character
	r := fixture()
	out := weather.ExportBuildOutput(r)
	hasBlock := strings.ContainsAny(out.Text, "▁▂▃▄▅▆▇█")
	if !hasBlock {
		t.Errorf("text: want at least one block glyph, got %q", out.Text)
	}
}

func TestTooltip_ContainsAllVectors(t *testing.T) {
	// Given a full Reading
	// When the tooltip is built
	// Then it contains temperature, humidity, wind, cloud and UV rows
	r := fixture()
	out := weather.ExportBuildOutput(r)
	for _, want := range []string{"22", "68", "16", "45", "UV"} {
		if !strings.Contains(out.Tooltip, want) {
			t.Errorf("tooltip: want %q present, tooltip:\n%s", want, out.Tooltip)
		}
	}
}

func TestTooltip_ContainsSunriseSunset(t *testing.T) {
	// Given a Reading with astronomy data
	// When the tooltip is built
	// Then sunrise and sunset times appear
	r := fixture()
	out := weather.ExportBuildOutput(r)
	if !strings.Contains(out.Tooltip, "05:39") || !strings.Contains(out.Tooltip, "08:02") {
		t.Errorf("tooltip: want sunrise/sunset, got:\n%s", out.Tooltip)
	}
}

func TestTooltip_StaleClass(t *testing.T) {
	// Given a cached Reading when the network is unavailable
	// When a stale output is built
	// Then the class is "stale" and text is unchanged
	r := fixture()
	r.WeatherCode = 113
	stale := weather.ExportStaleOutput(r)
	if stale.Class != "stale" {
		t.Errorf("stale: class want 'stale', got %q", stale.Class)
	}
	fresh := weather.ExportBuildOutput(r)
	if stale.Text != fresh.Text {
		t.Errorf("stale: text should match fresh, got %q vs %q", stale.Text, fresh.Text)
	}
}

func TestParse_UnknownCode(t *testing.T) {
	// Given an unrecognised weatherCode
	// When the condition is resolved
	// Then it falls back gracefully to "cloudy" (no panic, no empty icon)
	r := fixture()
	r.WeatherCode = 9999
	out := weather.ExportBuildOutput(r)
	if out.Class == "" {
		t.Error("unknown code: class should not be empty")
	}
	if out.Text == "" {
		t.Error("unknown code: text should not be empty")
	}
}
