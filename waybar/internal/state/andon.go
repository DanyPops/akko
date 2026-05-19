package state

import "akko/waybar/internal/health"

// ComputeSystemHealth returns the worst AlertLevel across all metrics.
// An empty map returns Green — silence means health.
func ComputeSystemHealth(levels map[health.MetricID]health.AlertLevel) health.AlertLevel {
	worst := health.Green
	for _, l := range levels {
		if l > worst {
			worst = l
		}
	}
	return worst
}
