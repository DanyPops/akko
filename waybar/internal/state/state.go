// Package state evaluates per-metric alert levels with debounce and hysteresis,
// and computes the aggregate system health via the Andon worst-flag-wins rule.
package state

import "akko/waybar/internal/health"

const sustainRequired = 3

// Thresholds is a convenience alias so callers can write state.Thresholds.
type Thresholds = health.Thresholds

// MetricState tracks the debounced, hysteresis-aware AlertLevel for one metric.
type MetricState struct {
	current    health.AlertLevel
	window     [sustainRequired]float64
	windowPos  int
	windowFull bool
	thresholds health.Thresholds
}

// NewMetricState creates a MetricState starting at Green.
func NewMetricState(t health.Thresholds) *MetricState {
	return &MetricState{thresholds: t}
}

// Current returns the committed AlertLevel.
func (m *MetricState) Current() health.AlertLevel { return m.current }

// Update records a new sample. Returns (true, newLevel) on transition.
//
// Debounce: sustainRequired consecutive samples must cross the enter
// threshold before a level is committed.
//
// Hysteresis: recovery requires the value to drop below the recover
// threshold (enter minus gap), preventing oscillation at the boundary.
func (m *MetricState) Update(value float64) (changed bool, newLevel health.AlertLevel) {
	m.window[m.windowPos%sustainRequired] = value
	m.windowPos++
	if m.windowPos >= sustainRequired {
		m.windowFull = true
	}

	target := m.targetLevel(value)
	if target == m.current {
		return false, m.current
	}

	if target > m.current {
		if m.windowFull && m.allAboveEnter(target) {
			m.current = target
			return true, m.current
		}
		return false, m.current
	}

	// Recovery is immediate — hysteresis gap already guards against flutter.
	m.current = target
	return true, m.current
}

func (m *MetricState) targetLevel(value float64) health.AlertLevel {
	t := m.thresholds
	switch m.current {
	case health.Black:
		if value < t.BlackRecover {
			return m.targetLevel2(value)
		}
		return health.Black
	case health.Red:
		if value >= t.BlackEnter {
			return health.Black
		}
		if value < t.RedRecover {
			return m.targetLevel2(value)
		}
		return health.Red
	case health.Yellow:
		if value >= t.BlackEnter {
			return health.Black
		}
		if value >= t.RedEnter {
			return health.Red
		}
		if value < t.WarnRecover {
			return health.Green
		}
		return health.Yellow
	default:
		return m.targetLevel2(value)
	}
}

func (m *MetricState) targetLevel2(value float64) health.AlertLevel {
	t := m.thresholds
	switch {
	case value >= t.BlackEnter:
		return health.Black
	case value >= t.RedEnter:
		return health.Red
	case value >= t.WarnEnter:
		return health.Yellow
	default:
		return health.Green
	}
}

func (m *MetricState) allAboveEnter(target health.AlertLevel) bool {
	threshold := m.enterThreshold(target)
	for _, v := range m.window {
		if v < threshold {
			return false
		}
	}
	return true
}

func (m *MetricState) enterThreshold(l health.AlertLevel) float64 {
	switch l {
	case health.Yellow:
		return m.thresholds.WarnEnter
	case health.Red:
		return m.thresholds.RedEnter
	case health.Black:
		return m.thresholds.BlackEnter
	default:
		return 0
	}
}
