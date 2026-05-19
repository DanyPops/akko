// hwmon.go — reads temperature sensors resolved by discover.HwmonScanner.
package adapters

import (
	"context"
	"fmt"
	"log/slog"

	"akko/waybar/internal/discover"
	"akko/waybar/internal/health"
)

// roleToMetric maps a sensor role to the MetricID it supplies.
var roleToMetric = map[discover.SensorRole]health.MetricID{
	discover.RoleCPUTemp:  health.CPUTemp,
	discover.RoleGPUTemp:  health.GPUTemp,
	discover.RoleNVMeTemp: health.NVMeTemp,
}

// HwmonAdapter reads hardware temperatures from paths resolved by discovery.
// Priority 90 — below DrmSysfsAdapter (95) for GPU but primary for CPU/NVMe.
type HwmonAdapter struct {
	BaseAdapter
	sensors discover.SensorMap
}

// NewHwmonAdapter creates an adapter using the discovered sensor map.
func NewHwmonAdapter(sensors discover.SensorMap) *HwmonAdapter {
	return &HwmonAdapter{
		BaseAdapter: NewBase("hwmon", CostFsRead, 90, 0),
		sensors:     sensors,
	}
}

func (a *HwmonAdapter) Available() bool {
	for role := range roleToMetric {
		if a.sensors[role] != nil {
			return true
		}
	}
	return false
}

func (a *HwmonAdapter) Provides() []health.MetricID {
	var out []health.MetricID
	for role, metric := range roleToMetric {
		if a.sensors[role] != nil {
			out = append(out, metric)
		}
	}
	return out
}

func (a *HwmonAdapter) Fetch(_ context.Context) (map[health.MetricID]float64, error) {
	out := make(map[health.MetricID]float64, len(roleToMetric))
	var errs []error

	for role, metric := range roleToMetric {
		s := a.sensors[role]
		if s == nil {
			continue
		}
		val, err := s.ReadMilliC()
		if err != nil {
			// 🟠 Orange: sensor read failed — common after suspend/resume (ENODEV)
			// Caller triggers re-discovery; do not treat as fatal.
			slog.Warn("hwmon: sensor read failed",
				"driver", s.Driver,
				"metric", string(metric),
				"path", s.InputPath,
				"err", err)
			errs = append(errs, fmt.Errorf("%s: %w", s.Driver, err))
			continue
		}
		out[metric] = val
	}

	if len(errs) > 0 && len(out) == 0 {
		return nil, errs[0]
	}
	return out, nil
}
