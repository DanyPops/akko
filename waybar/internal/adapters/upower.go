// upower.go — battery health% and charge cycle count via upower CLI.
//
// upower provides capacity (health%) and charge-cycles which are not easily
// available from raw /sys/class/power_supply without calculation.
// CacheTTL=60s — battery health changes rarely.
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
	reCapacity = regexp.MustCompile(`capacity:\s*([\d.]+)%`)
	reCycles   = regexp.MustCompile(`charge-cycles:\s*(\d+)`)
)

// UpowerAdapter reads battery health and cycle count from `upower -i`.
type UpowerAdapter struct {
	BaseAdapter
}

func NewUpowerAdapter() *UpowerAdapter {
	return &UpowerAdapter{
		BaseAdapter: NewBase("upower", CostSubprocess, 90, 60*time.Second),
	}
}

func (a *UpowerAdapter) Available() bool { return InPath("upower") }

func (a *UpowerAdapter) Provides() []health.MetricID {
	return []health.MetricID{health.BatteryHealth, health.BatteryCycles}
}

func (a *UpowerAdapter) Fetch(ctx context.Context) (map[health.MetricID]float64, error) {
	// Find battery device path.
	listOut, err := RunCmd(ctx, "upower", "-e")
	if err != nil {
		return nil, fmt.Errorf("upower -e: %w", err)
	}
	batPath := findBattery(string(listOut))
	if batPath == "" {
		return nil, fmt.Errorf("upower: no battery device found")
	}

	infoOut, err := RunCmd(ctx, "upower", "-i", batPath)
	if err != nil {
		return nil, fmt.Errorf("upower -i %s: %w", batPath, err)
	}
	return parseUpower(string(infoOut))
}

func findBattery(list string) string {
	for _, line := range strings.Split(list, "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(strings.ToLower(line), "bat") {
			return line
		}
	}
	return ""
}

func parseUpower(text string) (map[health.MetricID]float64, error) {
	out := make(map[health.MetricID]float64, 2)

	if m := reCapacity.FindStringSubmatch(text); m != nil {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil {
			out[health.BatteryHealth] = v
		}
	}
	if m := reCycles.FindStringSubmatch(text); m != nil {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil {
			out[health.BatteryCycles] = v
		}
	}
	return out, nil
}
