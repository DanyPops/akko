package adapters_test

import (
	"testing"

	"akko/waybar/internal/adapters"
	"akko/waybar/internal/health"
)

// golden JSON matching the real `sensors -j` output on this ThinkPad.
const sensorsGoldenJSON = `{
  "thinkpad-isa-0000": {
    "Adapter": "ISA adapter",
    "fan1": { "fan1_input": 4477.0 },
    "fan2": { "fan2_input": 4573.0 },
    "CPU":  { "temp1_input": 66.0 }
  },
  "k10temp-pci-00c3": {
    "Adapter": "PCI adapter",
    "Tctl": { "temp1_input": 64.875 }
  }
}`

func TestParseSensorsJSON_FanRPM(t *testing.T) {
	// Given a sensors -j output with fan1 and fan2
	// When parsed
	// Then Fan1Speed and Fan2Speed are populated and positive
	m, err := adapters.ExportParseSensorsJSON([]byte(sensorsGoldenJSON))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if m[health.Fan1Speed] <= 0 {
		t.Errorf("Fan1Speed: want >0, got %f", m[health.Fan1Speed])
	}
	if m[health.Fan2Speed] <= 0 {
		t.Errorf("Fan2Speed: want >0, got %f", m[health.Fan2Speed])
	}
}

func TestParseSensorsJSON_NoFans(t *testing.T) {
	// Given a sensors -j output with no fan fields
	// When parsed
	// Then the result is empty (not an error)
	m, err := adapters.ExportParseSensorsJSON([]byte(`{"chip":{"Adapter":"ISA adapter","temp1":{"temp1_input":45.0}}}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m[health.Fan1Speed] != 0 {
		t.Errorf("Fan1Speed: want 0 (no fans), got %f", m[health.Fan1Speed])
	}
}

func TestParseSensorsJSON_MalformedJSON(t *testing.T) {
	// Given invalid JSON
	// When parsed
	// Then an error is returned, not a panic
	_, err := adapters.ExportParseSensorsJSON([]byte("not json"))
	if err == nil {
		t.Error("expected error for malformed JSON")
	}
}
