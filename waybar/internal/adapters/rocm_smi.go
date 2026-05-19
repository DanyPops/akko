// rocm_smi.go — AMD GPU VRAM%, utilisation, temp, power via rocm-smi.
//
// rocm-smi does not support --json for these queries; we parse text.
// Priority 85 — below DrmSysfsAdapter(95) for gpu_pct/power (which are
// zero-cost sysfs reads), but exclusive for vram_pct.
package adapters

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"akko/waybar/internal/health"
)

var (
	reGPUUse    = regexp.MustCompile(`GPU use \(%\):\s*([\d.]+)`)
	reVRAM      = regexp.MustCompile(`GPU Memory Allocated \(VRAM%\):\s*([\d.]+)`)
	reGPUTemp   = regexp.MustCompile(`Temperature.*?\(C\):\s*([\d.]+)`)
	reGPUPower  = regexp.MustCompile(`Graphics Package Power \(W\):\s*([\d.]+)`)
)

// RocmSmiAdapter reads AMD GPU metrics from rocm-smi text output.
type RocmSmiAdapter struct {
	BaseAdapter
}

func NewRocmSmiAdapter() *RocmSmiAdapter {
	return &RocmSmiAdapter{
		BaseAdapter: NewBase("rocm-smi", CostSubprocess, 85, 5*time.Second),
	}
}

func (a *RocmSmiAdapter) Available() bool { return InPath("rocm-smi") }

func (a *RocmSmiAdapter) Provides() []health.MetricID {
	return []health.MetricID{
		health.VRAMUsage,
		health.GPUUsage,    // lower priority than DrmSysfsAdapter
		health.GPUTemp,  // lower priority than HwmonAdapter
		health.GPUPowerDraw, // lower priority than DrmSysfsAdapter
	}
}

func (a *RocmSmiAdapter) Fetch(ctx context.Context) (map[health.MetricID]float64, error) {
	// Single invocation fetches all four metrics.
	raw, err := RunCmd(ctx, "rocm-smi", "--showtemp", "--showuse", "--showmemuse", "--showpower")
	if err != nil {
		return nil, fmt.Errorf("rocm-smi: %w", err)
	}
	return parseRocmSmi(string(raw))
}

func parseRocmSmi(text string) (map[health.MetricID]float64, error) {
	out := make(map[health.MetricID]float64, 4)
	parseMatch(text, reGPUUse, func(v float64) { out[health.GPUUsage] = v })
	parseMatch(text, reVRAM, func(v float64) { out[health.VRAMUsage] = v })
	parseMatch(text, reGPUTemp, func(v float64) { out[health.GPUTemp] = v })
	parseMatch(text, reGPUPower, func(v float64) { out[health.GPUPowerDraw] = v })
	return out, nil
}

func parseMatch(text string, re *regexp.Regexp, set func(float64)) {
	m := re.FindStringSubmatch(text)
	if m == nil {
		return
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(m[1]), 64)
	if err == nil {
		set(v)
	}
}
