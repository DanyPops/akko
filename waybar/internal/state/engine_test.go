package state_test

import (
	"testing"

	"akko/waybar/internal/health"
	"time"

	"akko/waybar/internal/discover"
	"akko/waybar/internal/event"
	"akko/waybar/internal/state"
)

func testProfile() discover.SystemProfile {
	return discover.SystemProfile{
		Name: "test",
		Thresholds: discover.MetricThresholds{
			CPUPct: state.Thresholds{
				WarnEnter: 70, WarnRecover: 60,
				RedEnter: 90, RedRecover: 80,
				BlackEnter: 99, BlackRecover: 95,
			},
			RAMPct: state.Thresholds{
				WarnEnter: 75, WarnRecover: 65,
				RedEnter: 90, RedRecover: 80,
				BlackEnter: 95, BlackRecover: 90,
			},
		},
	}
}

func feedN(bus *event.Bus, metric health.MetricID, value float64, n int) {
	for i := 0; i < n; i++ {
		bus.Publish(event.NewReading(metric, value, "test"))
	}
	time.Sleep(5 * time.Millisecond) // let handlers run
}

func TestEngine_DebounceBeforeStateChange(t *testing.T) {
	bus := event.NewBus(nil)
	profile := testProfile()
	// Fill missing thresholds with zeros (engine skips unknown metrics).
	eng := state.NewAlertEvaluator(bus, profile, nil)
	eng.Start()

	var got []event.Event
	bus.Subscribe(event.AlertLevelChanged, "collector", func(e event.Event) {
		got = append(got, e)
	})

	// Two samples at 75% — not enough to enter Yellow (need 3).
	feedN(bus, health.CPUUsage, 75, 2)
	if len(got) != 0 {
		t.Errorf("after 2 samples: want 0 StateChanged, got %d", len(got))
	}

	// Third sample — should fire.
	feedN(bus, health.CPUUsage, 75, 1)
	if len(got) != 1 {
		t.Errorf("after 3 samples: want 1 StateChanged, got %d", len(got))
	}
	if got[0].Level != health.Yellow {
		t.Errorf("want Yellow, got %s", got[0].Level)
	}
}

func TestEngine_AndonAggregation(t *testing.T) {
	bus := event.NewBus(nil)
	eng := state.NewAlertEvaluator(bus, testProfile(), nil)
	eng.Start()

	var andonEvents []event.Event
	bus.Subscribe(event.SystemHealthChanged, "andon", func(e event.Event) {
		andonEvents = append(andonEvents, e)
	})

	// Push CPU to Red (3 samples at 92%).
	feedN(bus, health.CPUUsage, 92, 3)

	if eng.SystemHealth() != health.Red {
		t.Errorf("want Andon=Red, got %s", eng.SystemHealth())
	}
	if len(andonEvents) == 0 {
		t.Error("want at least one AndonChanged event")
	}
}
