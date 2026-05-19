// drm.go — AMD GPU utilisation and power from /sys/class/drm.
//
// AMD exposes GPU busy% directly without needing rocm-smi:
//   /sys/class/drm/card*/device/gpu_busy_percent
//   /sys/class/drm/card*/device/hwmon/hwmon*/power1_average  (µW → W)
package adapters

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"akko/waybar/internal/health"
)

// DrmSysfsAdapter reads AMD GPU metrics from the DRM sysfs tree.
// Priority 95 — below NvidiaSmiAdapter (exclusive for NVIDIA) but above
// RocmSmiAdapter (subprocess) for gpu_pct and gpu_power_w.
type DrmSysfsAdapter struct {
	BaseAdapter
	busyPath  string // .../gpu_busy_percent
	powerPath string // .../power1_average (optional)
}

// NewDrmSysfsAdapter discovers the first AMD DRM card and its sysfs paths.
func NewDrmSysfsAdapter() *DrmSysfsAdapter {
	a := &DrmSysfsAdapter{
		BaseAdapter: NewBase("drm-sysfs", CostDrmSysfs, 95, 0),
	}
	a.busyPath, a.powerPath = discoverDrm()
	return a
}

// discoverDrm returns the gpu_busy_percent path and optional power path
// for the first AMD DRM card found.
func discoverDrm() (busy, power string) {
	cards, _ := filepath.Glob("/sys/class/drm/card*/device/gpu_busy_percent")
	for _, p := range cards {
		if _, err := os.ReadFile(p); err == nil {
			busy = p
			// Look for power1_average in the hwmon sub-tree of the same card dir.
			cardDir := filepath.Dir(p)
			powers, _ := filepath.Glob(cardDir + "/hwmon/hwmon*/power1_average")
			if len(powers) > 0 {
				power = powers[0]
			}
			return
		}
	}
	return "", ""
}

func (a *DrmSysfsAdapter) Available() bool {
	return a.busyPath != ""
}

func (a *DrmSysfsAdapter) Provides() []health.MetricID {
	p := []health.MetricID{health.GPUUsage}
	if a.powerPath != "" {
		p = append(p, health.GPUPowerDraw)
	}
	return p
}

func (a *DrmSysfsAdapter) Fetch(_ context.Context) (map[health.MetricID]float64, error) {
	out := make(map[health.MetricID]float64, 2)

	pct, err := readIntFile(a.busyPath)
	if err != nil {
		return nil, fmt.Errorf("drm gpu_busy_percent: %w", err)
	}
	out[health.GPUUsage] = float64(pct)

	if a.powerPath != "" {
		uw, err := readIntFile(a.powerPath)
		if err == nil {
			out[health.GPUPowerDraw] = float64(uw) / 1_000_000 // µW → W
		}
	}
	return out, nil
}

// readIntFile reads a single integer from a sysfs file.
func readIntFile(path string) (int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
}
