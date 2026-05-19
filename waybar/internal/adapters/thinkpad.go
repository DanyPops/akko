// thinkpad.go — ThinkPad-specific adapter via /proc/acpi/ibm.
//
// Provides fan RPM (higher priority than lm-sensors for ThinkPads) and
// lap-mode detection (dytc_lapmode) for adaptive threshold adjustment.
// Available only when /proc/acpi/ibm/driver exists.
package adapters

import (
	"context"
	"os"
	"strconv"
	"strings"

	"akko/waybar/internal/health"
)

const ibmPath = "/proc/acpi/ibm"

// ThinkPadAdapter reads ThinkPad EC data from /proc/acpi/ibm.
// Priority 95 for fan metrics (beats lm-sensors 80).
type ThinkPadAdapter struct {
	BaseAdapter
}

func NewThinkPadAdapter() *ThinkPadAdapter {
	return &ThinkPadAdapter{
		BaseAdapter: NewBase("thinkpad-ec", CostFsRead, 95, 0),
	}
}

func (a *ThinkPadAdapter) Available() bool {
	_, err := os.Stat(ibmPath + "/driver")
	return err == nil
}

func (a *ThinkPadAdapter) Provides() []health.MetricID {
	return []health.MetricID{
		health.Fan1Speed,
		health.Fan2Speed,
		health.LaptopMode,
	}
}

func (a *ThinkPadAdapter) Fetch(_ context.Context) (map[health.MetricID]float64, error) {
	out := make(map[health.MetricID]float64, 3)

	// Fan speed from /proc/acpi/ibm/fan
	// Format: "speed:\t4478\nlevel:\tauto\n..."
	if fanData, err := os.ReadFile(ibmPath + "/fan"); err == nil {
		for _, line := range strings.Split(string(fanData), "\n") {
			if strings.HasPrefix(line, "speed:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					if v, err := strconv.ParseFloat(fields[1], 64); err == nil {
						out[health.Fan1Speed] = v
					}
				}
				break
			}
		}
	}

	// Fan2 from hwmon thinkpad fan2_input (if available).
	if fan2, err := readIntFile("/sys/class/hwmon/hwmon8/fan2_input"); err == nil {
		out[health.Fan2Speed] = float64(fan2)
	}

	// Lap mode: 0=desk, 1=lap.
	if data, err := os.ReadFile("/sys/devices/platform/thinkpad_acpi/dytc_lapmode"); err == nil {
		if v, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64); err == nil {
			out[health.LaptopMode] = v
		}
	}

	return out, nil
}
