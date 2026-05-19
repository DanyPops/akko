// sensors.go — lm-sensors JSON facade for fan RPM.
//
// `sensors -j` outputs a JSON object keyed by chip name.
// We extract fanN_input values for fan1/fan2 RPM — exclusive data not
// available from raw hwmon without knowing chip-specific field positions.
package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"akko/waybar/internal/health"
)

// SensorsAdapter reads fan RPM (and temps as low-priority fallback)
// from `sensors -j`. Priority 80 — below HwmonAdapter(90) for temps
// but exclusive(80) for fan metrics.
type SensorsAdapter struct {
	BaseAdapter
}

func NewSensorsAdapter() *SensorsAdapter {
	return &SensorsAdapter{
		BaseAdapter: NewBase("lm-sensors", CostSubprocess, 80, 5*time.Second),
	}
}

func (a *SensorsAdapter) Available() bool { return InPath("sensors") }

func (a *SensorsAdapter) Provides() []health.MetricID {
	return []health.MetricID{health.Fan1Speed, health.Fan2Speed}
}

func (a *SensorsAdapter) Fetch(ctx context.Context) (map[health.MetricID]float64, error) {
	out, err := RunCmd(ctx, "sensors", "-j")
	if err != nil {
		return nil, fmt.Errorf("sensors -j: %w", err)
	}
	return parseSensorsJSON(out)
}

// parseSensorsJSON extracts all fanN_input values from sensors -j output.
// The JSON structure is: { "chip-name": { "fan1": { "fan1_input": 4477 } } }
func parseSensorsJSON(data []byte) (map[health.MetricID]float64, error) {
	// Top-level: map[chip]map[field]any
	var raw map[string]map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse sensors JSON: %w", err)
	}

	var fans []float64
	for _, chip := range raw {
		for fieldName, fieldVal := range chip {
			if !strings.HasPrefix(fieldName, "fan") {
				continue
			}
			// fieldVal is a map like { "fan1_input": 4477.0 }
			inner, ok := fieldVal.(map[string]any)
			if !ok {
				continue
			}
			for k, v := range inner {
				if strings.HasSuffix(k, "_input") {
					if rpm, ok := v.(float64); ok && rpm > 0 {
						fans = append(fans, rpm)
					}
				}
			}
		}
	}

	out := make(map[health.MetricID]float64, 2)
	if len(fans) >= 1 {
		out[health.Fan1Speed] = fans[0]
	}
	if len(fans) >= 2 {
		out[health.Fan2Speed] = fans[1]
	}
	return out, nil
}

// ExportParseSensorsJSON is a test export for white-box testing of the parse logic.
func ExportParseSensorsJSON(data []byte) (map[health.MetricID]float64, error) {
	return parseSensorsJSON(data)
}
