// Package event is the internal Mediator bus for utiqa.
// It routes typed events between health monitors, the alert evaluator,
// the alert coordinator, and bar presenters — without any coupling between them.
package event

import (
	"time"

	"akko/waybar/internal/health"
)

// EventKind identifies the type of event flowing through the bus.
type EventKind string

const (
	// HealthReadingRecorded is emitted by a HealthMonitor on each sample.
	HealthReadingRecorded EventKind = "health.reading_recorded"

	// AlertLevelChanged is emitted by the alert evaluator when a metric's level shifts.
	AlertLevelChanged EventKind = "alert.level_changed"

	// SystemHealthChanged is emitted when the aggregate Andon level changes.
	SystemHealthChanged EventKind = "system.health_changed"

	// HardwareEvent groups D-Bus hardware signals (battery, network, profile, dock).
	HardwareEvent EventKind = "hardware.event"

	// LifecycleSleep is emitted by the login1 client before the system suspends.
	LifecycleSleep EventKind = "lifecycle.sleep"

	// LifecycleWake is emitted by the login1 client after the system resumes.
	LifecycleWake EventKind = "lifecycle.wake"
)

// Event carries a single occurrence through the bus.
type Event struct {
	Kind     EventKind
	Metric   health.MetricID
	Level    health.AlertLevel
	OldLevel health.AlertLevel
	Value    float64
	Source   string
	Meta     map[string]any
	At       time.Time
}

// NewReading constructs a HealthReadingRecorded event.
func NewReading(metric health.MetricID, value float64, source string) Event {
	return Event{
		Kind:   HealthReadingRecorded,
		Metric: metric,
		Value:  value,
		Source: source,
		At:     time.Now(),
	}
}

// NewAlertLevelChanged constructs an AlertLevelChanged event.
func NewAlertLevelChanged(metric health.MetricID, old, new health.AlertLevel) Event {
	return Event{
		Kind:     AlertLevelChanged,
		Metric:   metric,
		Level:    new,
		OldLevel: old,
		At:       time.Now(),
	}
}

// NewSystemHealthChanged constructs a SystemHealthChanged event.
func NewSystemHealthChanged(old, new health.AlertLevel) Event {
	return Event{
		Kind:     SystemHealthChanged,
		Level:    new,
		OldLevel: old,
		At:       time.Now(),
	}
}
