package weather

import (
	"os"
	"testing"
)

// TestParse_GoldenFixture verifies the full parse path against a real
// wttr.in ?format=j1 response captured in testdata/wttr_response.json.
func TestParse_GoldenFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/wttr_response.json")
	if err != nil {
		t.Skipf("golden fixture not available: %v", err)
	}

	r := ExportParse(data)

	if r.TempC == 0 && r.HumidityPct == 0 {
		t.Fatal("parse returned zero Reading — likely a parse failure")
	}
	if r.WeatherCode == 0 {
		t.Error("WeatherCode should be non-zero for any real response")
	}
	if r.HumidityPct < 0 || r.HumidityPct > 100 {
		t.Errorf("HumidityPct out of range: %f", r.HumidityPct)
	}
	if r.WindKmph < 0 {
		t.Errorf("WindKmph negative: %f", r.WindKmph)
	}
	if r.TempC < -90 || r.TempC > 60 {
		t.Errorf("TempC physically impossible: %f", r.TempC)
	}
	t.Logf("parsed: city=%q temp=%.0f°C humidity=%.0f%% wind=%.0f km/h code=%d desc=%q",
		r.City, r.TempC, r.HumidityPct, r.WindKmph, r.WeatherCode, r.WeatherDesc)
}

func TestParse_MalformedJSON(t *testing.T) {
	// Given completely invalid JSON
	// When parse is called
	// Then it returns an error, not a panic
	_, err := ExportParseErr([]byte("not json"))
	if err == nil {
		t.Error("expected error for malformed JSON, got nil")
	}
}

func TestParse_EmptyCurrentCondition(t *testing.T) {
	// Given valid JSON but empty current_condition array
	// When parse is called
	// Then it returns an error
	payload := []byte(`{"current_condition":[],"weather":[],"nearest_area":[]}`)
	_, err := ExportParseErr(payload)
	if err == nil {
		t.Error("expected error for empty current_condition, got nil")
	}
}

func TestWeatherCondition_AllCodesBranched(t *testing.T) {
	// Spot-check that representative codes from every branch return
	// a non-empty class and icon.
	codes := []int{113, 116, 119, 122, 143, 176, 299, 200, 227, 317, 9999}
	for _, code := range codes {
		c := ExportWeatherCondition(code)
		if c.Class == "" {
			t.Errorf("code %d: empty class", code)
		}
		if c.Icon == "" {
			t.Errorf("code %d: empty icon", code)
		}
	}
}

func TestWindArrow_AllDirections(t *testing.T) {
	dirs := []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW", "NNE", "ENE", "ESE", "SSE", "SSW", "WSW", "WNW", "NNW"}
	for _, d := range dirs {
		arrow := ExportWindArrow(d)
		if arrow == "" {
			t.Errorf("direction %q: got empty arrow", d)
		}
	}
}

func TestWindArrow_UnknownDirection(t *testing.T) {
	// Unknown direction should return a default, not panic or empty.
	if arrow := ExportWindArrow("XYZ"); arrow == "" {
		t.Error("unknown direction: expected fallback arrow, got empty")
	}
}
