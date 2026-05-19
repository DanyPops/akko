// Package adapters defines the Adapter interface and registry for metric sampling.
//
// Each Adapter knows how to fetch a set of MetricIDs from one source:
// a /proc file, a /sys path, a subprocess, or a D-Bus call.
//
// The AdapterRegistry resolves the best available adapter per metric at
// startup and calls FetchAll() on each poll cycle.
package adapters

import (
	"context"
	"time"

	"akko/waybar/internal/health"
)

// AdapterCost represents the relative expense of one fetch call.
// Lower is cheaper. Used to break priority ties.
type AdapterCost int

const (
	CostFsRead     AdapterCost = 1   // /proc or /sys — microseconds
	CostDrmSysfs   AdapterCost = 2   // /sys/class/drm — same tier, different tree
	CostSubprocess AdapterCost = 100 // exec a binary — ~50-200ms
	CostDBus       AdapterCost = 80  // D-Bus round-trip — ~20-50ms
	CostRoot       AdapterCost = 999 // requires CAP_SYS_RAWIO or sudo
)

// Adapter fetches one or more metrics from a single source.
// Implementations must be safe for concurrent calls.
type Adapter interface {
	// Name returns a short human label used in logs and Event.Source.
	Name() string

	// Cost returns the relative expense of one Fetch call.
	Cost() AdapterCost

	// Priority returns the preference rank for this adapter.
	// When two adapters both provide the same MetricID, the one with
	// the higher priority is used. On equal priority, lower cost wins.
	Priority() int

	// Provides returns the set of MetricIDs this adapter can supply.
	// Called once at registry resolution time; must be side-effect-free.
	Provides() []health.MetricID

	// Available probes whether the adapter can actually run right now
	// (binary in PATH, file exists, permission granted, etc.).
	// Called once at registry resolution time.
	Available() bool

	// CacheTTL returns how long a subprocess result can be reused.
	// Return 0 for FS adapters that are always fresh.
	CacheTTL() time.Duration

	// Fetch samples all provided metrics and returns their current values.
	// The returned map need only contain metrics the adapter successfully read;
	// missing entries are skipped (not treated as zero).
	Fetch(ctx context.Context) (map[health.MetricID]float64, error)
}
