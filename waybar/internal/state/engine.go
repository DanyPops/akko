package state

import (
	"log/slog"
	"os"
	"sync"

	"akko/waybar/internal/discover"
	"akko/waybar/internal/event"
	"akko/waybar/internal/health"
)

// AlertEvaluator subscribes to HealthReadingRecorded events, evaluates
// per-metric alert levels with debounce and hysteresis, and publishes
// AlertLevelChanged and SystemHealthChanged events when levels shift.
type AlertEvaluator struct {
	bus     *event.Bus
	log     *slog.Logger
	profile discover.SystemProfile

	mu      sync.Mutex
	metrics map[health.MetricID]*MetricState
	andon   health.AlertLevel
}

// NewAlertEvaluator creates an evaluator using thresholds from the discovered profile.
func NewAlertEvaluator(bus *event.Bus, profile discover.SystemProfile, log *slog.Logger) *AlertEvaluator {
	if log == nil {
		log = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	e := &AlertEvaluator{
		bus:     bus,
		log:     log,
		profile: profile,
		metrics: make(map[health.MetricID]*MetricState),
	}
	e.initMetrics()
	return e
}

// Start wires the bus subscription.
func (e *AlertEvaluator) Start() {
	e.bus.Subscribe(event.HealthReadingRecorded, "alert-evaluator", e.onReading)
}

// SystemHealth returns the current aggregate AlertLevel.
func (e *AlertEvaluator) SystemHealth() health.AlertLevel {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.andon
}

func (e *AlertEvaluator) onReading(ev event.Event) {
	e.mu.Lock()
	ms := e.metrics[ev.Metric]
	if ms == nil {
		e.mu.Unlock()
		return
	}
	oldLevel := ms.Current()
	changed, newLevel := ms.Update(ev.Value)
	oldAndon := e.andon
	e.mu.Unlock()

	if !changed {
		return
	}

	if newLevel > oldLevel {
		e.log.Warn("alert level raised",
			"metric", string(ev.Metric),
			"from", oldLevel.String(),
			"to", newLevel.String(),
			"value", ev.Value)
	} else {
		e.log.Info("alert level recovered",
			"metric", string(ev.Metric),
			"from", oldLevel.String(),
			"to", newLevel.String(),
			"value", ev.Value)
	}

	e.bus.Publish(event.NewAlertLevelChanged(ev.Metric, oldLevel, newLevel))

	e.mu.Lock()
	levels := make(map[health.MetricID]health.AlertLevel, len(e.metrics))
	for m, s := range e.metrics {
		levels[m] = s.Current()
	}
	newAndon := ComputeSystemHealth(levels)
	e.andon = newAndon
	e.mu.Unlock()

	if newAndon != oldAndon {
		e.bus.Publish(event.NewSystemHealthChanged(oldAndon, newAndon))
	}
}

func (e *AlertEvaluator) initMetrics() {
	t := e.profile.Thresholds
	defs := map[health.MetricID]health.Thresholds{
		health.CPUUsage:    t.CPUPct,
		health.IOWait:      t.IOWait,
		health.LoadAverage: t.Load,
		health.MemoryUsage: t.RAMPct,
		health.SwapUsage:   t.SwapPct,
		health.GPUUsage:    t.VRAMPct,
		health.VRAMUsage:   t.VRAMPct,
		health.CPUTemp:     t.CPUTempC,
		health.GPUTemp:     t.GPUTempC,
		health.NVMeTemp:    t.NVMeTempC,
		health.DiskUsage:   t.DiskPct,
	}
	for m, th := range defs {
		e.metrics[m] = NewMetricState(th)
	}
}
