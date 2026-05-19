package state_test

import (
	"testing"

	"akko/waybar/internal/health"

	"akko/waybar/internal/state"
)

func thresholds() state.Thresholds {
	return state.Thresholds{
		WarnEnter: 70, WarnRecover: 60,
		RedEnter: 90, RedRecover: 80,
		BlackEnter: 99, BlackRecover: 95,
	}
}

func TestMetricState_StartsGreen(t *testing.T) {
	m := state.NewMetricState(thresholds())
	if m.Current() != health.Green {
		t.Errorf("want Green, got %s", m.Current())
	}
}

func TestMetricState_Debounce_RequiresSustain(t *testing.T) {
	m := state.NewMetricState(thresholds())

	// Two samples above warn threshold — not enough for transition.
	m.Update(75)
	m.Update(75)
	if m.Current() != health.Green {
		t.Errorf("after 2 samples: want Green (debounce), got %s", m.Current())
	}

	// Third sample — should now transition.
	changed, level := m.Update(75)
	if !changed || level != health.Yellow {
		t.Errorf("after 3 samples: want Yellow changed=true, got %s changed=%v", level, changed)
	}
}

func TestMetricState_Debounce_ResetOnDrop(t *testing.T) {
	m := state.NewMetricState(thresholds())

	m.Update(75) // warn sample 1
	m.Update(75) // warn sample 2
	m.Update(50) // drops below warn — resets window
	m.Update(75) // warn sample 1 again
	m.Update(75) // warn sample 2
	// Only 2 in a row since the drop — still Green.
	if m.Current() != health.Green {
		t.Errorf("window reset: want Green, got %s", m.Current())
	}
}

func TestMetricState_Hysteresis_PreventFlutter(t *testing.T) {
	m := state.NewMetricState(thresholds())

	// Enter Yellow via debounce.
	m.Update(75)
	m.Update(75)
	m.Update(75)
	if m.Current() != health.Yellow {
		t.Fatalf("setup: want Yellow, got %s", m.Current())
	}

	// Value drops to 65 — below WarnEnter(70) but above WarnRecover(60).
	// Should stay Yellow.
	changed, _ := m.Update(65)
	if changed || m.Current() != health.Yellow {
		t.Errorf("hysteresis: value 65 should stay Yellow, got %s changed=%v", m.Current(), changed)
	}

	// Value drops to 55 — below WarnRecover(60). Should recover to Green.
	changed, level := m.Update(55)
	if !changed || level != health.Green {
		t.Errorf("recovery: want Green changed=true, got %s changed=%v", level, changed)
	}
}

func TestMetricState_DirectSkipToBlack(t *testing.T) {
	m := state.NewMetricState(thresholds())

	// Three consecutive black-level samples should skip straight to Black.
	m.Update(99)
	m.Update(99)
	changed, level := m.Update(99)
	if !changed || level != health.Black {
		t.Errorf("skip to Black: want Black changed=true, got %s changed=%v", level, changed)
	}
}

func TestMetricState_RecoveryFromBlack(t *testing.T) {
	m := state.NewMetricState(thresholds())

	// Enter Black.
	m.Update(99)
	m.Update(99)
	m.Update(99)
	if m.Current() != health.Black {
		t.Fatalf("setup Black failed: %s", m.Current())
	}

	// Drop to 50 — far below all thresholds, should recover to Green immediately.
	changed, level := m.Update(50)
	if !changed || level != health.Green {
		t.Errorf("recover from Black: want Green, got %s changed=%v", level, changed)
	}
}

func TestMetricState_NoChangeReturnsFalse(t *testing.T) {
	m := state.NewMetricState(thresholds())

	// Samples that stay in Green — no transition.
	for range 10 {
		changed, _ := m.Update(30)
		if changed {
			t.Error("stable Green: changed should be false")
		}
	}
}

func TestComputeAndon_WorstWins(t *testing.T) {
	levels := map[health.MetricID]health.AlertLevel{
		health.CPUUsage:   health.Green,
		health.MemoryUsage:   health.Yellow,
		health.CPUTemp: health.Red,
	}
	if got := state.ComputeSystemHealth(levels); got != health.Red {
		t.Errorf("worst-wins: want Red, got %s", got)
	}
}

func TestComputeAndon_Empty(t *testing.T) {
	if got := state.ComputeSystemHealth(nil); got != health.Green {
		t.Errorf("empty: want Green, got %s", got)
	}
}

func TestComputeAndon_AllGreen(t *testing.T) {
	levels := map[health.MetricID]health.AlertLevel{
		health.CPUUsage: health.Green,
		health.MemoryUsage: health.Green,
	}
	if got := state.ComputeSystemHealth(levels); got != health.Green {
		t.Errorf("all green: want Green, got %s", got)
	}
}
