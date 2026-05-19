// manager.go — SagaManager starts/stops AlertSagas on state transitions.
//
// Subscribes to event.AlertLevelChanged on the Bus. When a metric enters
// a non-green state, starts a saga. When it recovers to Green, stops it.
package saga

import (
	"context"
	"log/slog"
	"os"
	"sync"

	"akko/waybar/internal/event"
	"akko/waybar/internal/health"
)

// Manager subscribes to the event bus and drives saga lifecycles.
type Manager struct {
	bus    *event.Bus
	nm     *NotifyManager
	log    *slog.Logger

	mu    sync.Mutex
	sagas map[health.MetricID]*AlertSaga
	ctx   context.Context
}

// NewManager creates a SagaManager. Call Start() to wire bus subscriptions.
// If nm is nil, notifications are silently skipped (useful for tests).
func NewManager(bus *event.Bus, nm *NotifyManager, log *slog.Logger) *Manager {
	if log == nil {
		log = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return &Manager{
		bus:   bus,
		nm:    nm,
		log:   log,
		sagas: make(map[health.MetricID]*AlertSaga),
	}
}

// Start wires the bus subscription. ctx controls the manager's lifetime.
func (m *Manager) Start(ctx context.Context) {
	m.ctx = ctx
	m.bus.Subscribe(event.AlertLevelChanged, "saga-manager", m.onStateChanged)
}

func (m *Manager) onStateChanged(e event.Event) {
	metric := e.Metric
	newLevel := e.Level

	m.mu.Lock()
	defer m.mu.Unlock()

	existing := m.sagas[metric]

	if newLevel == health.Green {
		// Recovered — stop any running saga.
		if existing != nil {
			existing.Stop()
			delete(m.sagas, metric)
			m.log.Info("saga stopped", "metric", string(metric))
		}
		return
	}

	// Non-green: stop any old saga (level may have changed) and start fresh.
	if existing != nil {
		existing.Stop()
	}

	if m.nm == nil {
		// No notification manager — just track state, no D-Bus calls.
		m.sagas[metric] = &AlertSaga{metric: metric, level: newLevel}
		return
	}

	s := newSaga(m.ctx, metric, newLevel, e.Value, m.nm)
	m.sagas[metric] = s
	m.log.Info("saga started", "metric", string(metric), "level", newLevel.String())
}

// ActiveCount returns the number of currently running sagas.
func (m *Manager) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sagas)
}

// StopAll halts every active saga (called on daemon shutdown or sleep).
func (m *Manager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for metric, s := range m.sagas {
		s.Stop()
		delete(m.sagas, metric)
	}
}
