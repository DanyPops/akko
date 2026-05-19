// registry.go — resolves the best adapter per metric and fans out FetchAll.
package adapters

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"time"

	"akko/waybar/internal/health"
)

// resolution is the chosen adapter for one MetricID.
type resolution struct {
	adapter  Adapter
	priority int
	cost     AdapterCost
}

// cacheEntry holds a subprocess result within its TTL.
type cacheEntry struct {
	data map[health.MetricID]float64
	at   time.Time
}

// Registry resolves and calls adapters.
type Registry struct {
	all      []Adapter
	resolved map[health.MetricID]Adapter // best adapter per metric

	mu    sync.Mutex
	cache map[string]*cacheEntry // keyed by Adapter.Name()

	log *slog.Logger
}

// NewRegistry builds a registry from the provided adapters, probes
// availability, and resolves the best adapter per metric.
func NewRegistry(adapters []Adapter, log *slog.Logger) *Registry {
	if log == nil {
		log = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	r := &Registry{
		all:      adapters,
		resolved: make(map[health.MetricID]Adapter),
		cache:    make(map[string]*cacheEntry),
		log:      log,
	}
	r.resolve()
	return r
}

// resolve picks the best available adapter per metric.
// Rule: highest Priority() wins. On tie, lower Cost() wins.
func (r *Registry) resolve() {
	best := make(map[health.MetricID]resolution)

	for _, a := range r.all {
		if !a.Available() {
			r.log.Debug("adapter unavailable", "adapter", a.Name())
			continue
		}
		for _, m := range a.Provides() {
			curr, exists := best[m]
			if !exists || a.Priority() > curr.priority ||
				(a.Priority() == curr.priority && a.Cost() < curr.cost) {
				best[m] = resolution{adapter: a, priority: a.Priority(), cost: a.Cost()}
			}
		}
	}

	for m, res := range best {
		r.resolved[m] = res.adapter
		r.log.Info("resolved", "metric", string(m), "adapter", res.adapter.Name(),
			"priority", res.priority, "cost", int(res.cost))
	}
}

// Resolved returns the resolved adapter for a metric, or nil if none.
func (r *Registry) Resolved(m health.MetricID) Adapter {
	return r.resolved[m]
}

// ResolvedNames returns a map of metric → adapter name for diagnostics.
func (r *Registry) ResolvedNames() map[health.MetricID]string {
	out := make(map[health.MetricID]string, len(r.resolved))
	for m, a := range r.resolved {
		out[m] = a.Name()
	}
	return out
}

// FetchAll calls each resolved adapter exactly once (deduplicated by adapter),
// merges results, and returns the full metric map.
// Subprocess adapters use their CacheTTL; stale cache triggers a real call.
func (r *Registry) FetchAll(ctx context.Context) map[health.MetricID]float64 {
	// Collect unique adapters that need to be called.
	needed := make(map[string]Adapter)
	for _, a := range r.resolved {
		needed[a.Name()] = a
	}

	out := make(map[health.MetricID]float64, len(r.resolved))

	for _, a := range needed {
		values, err := r.fetch(ctx, a)
		if err != nil {
			// 🟠 Orange: adapter failed — metrics it owns will be absent this cycle
			r.log.Warn("adapter fetch error",
				"adapter", a.Name(),
				"cost", int(a.Cost()),
				"err", err)
			continue
		}
		for m, v := range values {
			// Only keep values for metrics this adapter is resolved for.
			if r.resolved[m] == a {
				out[m] = v
			}
		}
	}
	return out
}

// fetch calls an adapter, using the cache for subprocess adapters.
func (r *Registry) fetch(ctx context.Context, a Adapter) (map[health.MetricID]float64, error) {
	ttl := a.CacheTTL()
	if ttl <= 0 {
		return a.Fetch(ctx)
	}

	r.mu.Lock()
	entry := r.cache[a.Name()]
	if entry != nil && time.Since(entry.at) < ttl {
		data := entry.data
		r.mu.Unlock()
		return data, nil
	}
	r.mu.Unlock()

	data, err := a.Fetch(ctx)
	if err != nil {
		return nil, err
	}

	r.mu.Lock()
	r.cache[a.Name()] = &cacheEntry{data: data, at: time.Now()}
	r.mu.Unlock()

	return data, nil
}
