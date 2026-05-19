package state_test

import (
	"testing"

	"akko/waybar/internal/health"
	"akko/waybar/internal/state"
)

// Exhaustively covers the targetLevel / targetLevel2 branches not hit by existing tests.

func testThresholds() state.Thresholds {
	return state.Thresholds{
		WarnEnter: 70, WarnRecover: 60,
		RedEnter: 90, RedRecover: 80,
		BlackEnter: 99, BlackRecover: 95,
	}
}

func TestTargetLevel_GreenToBlack_Skip(t *testing.T) {
	// Given Green state and a value above BlackEnter
	// When debounce window fills with black-level values
	// Then directly enters Black (skips Yellow and Red)
	m := state.NewMetricState(testThresholds())
	m.Update(99)
	m.Update(99)
	changed, level := m.Update(99)
	if !changed || level != health.Black {
		t.Errorf("Green→Black skip: want Black changed=true, got %s changed=%v", level, changed)
	}
}

func TestTargetLevel_BlackRecoverToRed(t *testing.T) {
	// Given Black state, value drops to 92 (below BlackRecover but above RedEnter)
	// When updated
	// Then recovers to Red immediately (no debounce on downward transition)
	m := state.NewMetricState(testThresholds())
	m.Update(99); m.Update(99); m.Update(99) // enter Black
	changed, level := m.Update(92)
	if !changed || level != health.Red {
		t.Errorf("Black→Red recovery: want Red changed=true, got %s changed=%v", level, changed)
	}
}

func TestTargetLevel_RedRecoverToYellow(t *testing.T) {
	// Given Red state, value drops to 75 (below RedRecover=80, above WarnEnter=70)
	// When updated
	// Then recovers to Yellow immediately (no debounce on recovery)
	m := state.NewMetricState(testThresholds())
	m.Update(92); m.Update(92); m.Update(92) // enter Red
	changed, level := m.Update(75) // 75 < RedRecover(80) → Yellow
	if !changed || level != health.Yellow {
		t.Errorf("Red→Yellow recovery: want Yellow changed=true, got %s changed=%v", level, changed)
	}
}

func TestTargetLevel_YellowEscalateToBlack(t *testing.T) {
	// Given Yellow state, value jumps to 99 (BlackEnter)
	// When debounce window fills
	// Then escalates directly to Black (bypasses Red)
	m := state.NewMetricState(testThresholds())
	m.Update(75); m.Update(75); m.Update(75) // enter Yellow
	m.Update(99); m.Update(99)
	changed, level := m.Update(99)
	if !changed || level != health.Black {
		t.Errorf("Yellow→Black escalation: want Black changed=true, got %s changed=%v", level, changed)
	}
}

func TestTargetLevel_YellowHysteresis_StaysYellow(t *testing.T) {
	// Given Yellow state, value drops to 65 (between WarnEnter and WarnRecover)
	// When updated
	// Then remains Yellow — hysteresis gap prevents recovery
	m := state.NewMetricState(testThresholds())
	m.Update(75); m.Update(75); m.Update(75) // enter Yellow
	changed, _ := m.Update(65)
	if changed || m.Current() != health.Yellow {
		t.Errorf("hysteresis: 65 should stay Yellow, got %s changed=%v", m.Current(), changed)
	}
}

func TestTargetLevel_RedHysteresis_StaysRed(t *testing.T) {
	// Given Red state, value at 85 (between RedEnter and RedRecover)
	// When updated
	// Then remains Red
	m := state.NewMetricState(testThresholds())
	m.Update(92); m.Update(92); m.Update(92)
	changed, _ := m.Update(85)
	if changed || m.Current() != health.Red {
		t.Errorf("red hysteresis: 85 should stay Red, got %s changed=%v", m.Current(), changed)
	}
}

func TestTargetLevel_BlackHysteresis_StaysBlack(t *testing.T) {
	// Given Black state, value at 97 (between BlackEnter and BlackRecover)
	// When updated
	// Then remains Black
	m := state.NewMetricState(testThresholds())
	m.Update(99); m.Update(99); m.Update(99)
	changed, _ := m.Update(97)
	if changed || m.Current() != health.Black {
		t.Errorf("black hysteresis: 97 should stay Black, got %s changed=%v", m.Current(), changed)
	}
}
