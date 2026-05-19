package event

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"time"

	"akko/waybar/internal/health"
)

// Sampler reads the current values for a set of health metrics.
type Sampler func(ctx context.Context) (map[health.MetricID]float64, error)

// HealthMonitor polls a Sampler on a fixed interval and publishes
// HealthReadingRecorded events to the Bus for each metric returned.
type HealthMonitor struct {
	name     string
	sampler  Sampler
	interval time.Duration
	bus      *Bus
	log      *slog.Logger

	mu     sync.Mutex
	cancel context.CancelFunc
}

// NewHealthMonitor creates a monitor. name appears in Event.Source and logs.
func NewHealthMonitor(name string, interval time.Duration, sampler Sampler, bus *Bus, log *slog.Logger) *HealthMonitor {
	if log == nil {
		log = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return &HealthMonitor{
		name:     name,
		sampler:  sampler,
		interval: interval,
		bus:      bus,
		log:      log,
	}
}

// Start begins polling in a goroutine. Safe to call after Stop.
func (m *HealthMonitor) Start(ctx context.Context) {
	m.mu.Lock()
	if m.cancel != nil {
		m.cancel()
	}
	ctx, m.cancel = context.WithCancel(ctx)
	m.mu.Unlock()

	go m.loop(ctx)
}

// Stop halts the polling loop.
func (m *HealthMonitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
}

// Running reports whether the monitor is active.
func (m *HealthMonitor) Running() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cancel != nil
}

func (m *HealthMonitor) loop(ctx context.Context) {
	m.sample(ctx)
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.sample(ctx)
		}
	}
}

func (m *HealthMonitor) sample(ctx context.Context) {
	values, err := m.sampler(ctx)
	if err != nil {
		m.log.Warn("health monitor: sampler error", "monitor", m.name, "err", err)
		return
	}
	for metric, value := range values {
		m.bus.Publish(NewReading(metric, value, m.name))
	}
}
