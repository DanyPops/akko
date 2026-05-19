package saga_test

import (
	"context"
	"testing"
	"time"

	"akko/waybar/internal/event"
	"akko/waybar/internal/health"
	"akko/waybar/internal/saga"
)

func TestManager_StartsAndStopsSaga(t *testing.T) {
	bus := event.NewBus(nil)
	// nm=nil → no D-Bus calls, sagas tracked in memory only.
	mgr := saga.NewManager(bus, nil, nil)
	mgr.Start(context.Background())

	// Publish a StateChanged: Green → Yellow.
	bus.Publish(event.NewAlertLevelChanged(health.CPUUsage, health.Green, health.Yellow))
	time.Sleep(10 * time.Millisecond) // let handler run

	if mgr.ActiveCount() != 1 {
		t.Errorf("want 1 active saga, got %d", mgr.ActiveCount())
	}

	// Recover to Green.
	bus.Publish(event.NewAlertLevelChanged(health.CPUUsage, health.Yellow, health.Green))
	time.Sleep(10 * time.Millisecond)

	if mgr.ActiveCount() != 0 {
		t.Errorf("want 0 active sagas after recovery, got %d", mgr.ActiveCount())
	}
}

func TestManager_ReplacesOnLevelChange(t *testing.T) {
	bus := event.NewBus(nil)
	mgr := saga.NewManager(bus, nil, nil)
	mgr.Start(context.Background())

	bus.Publish(event.NewAlertLevelChanged(health.MemoryUsage, health.Green, health.Yellow))
	time.Sleep(10 * time.Millisecond)
	if mgr.ActiveCount() != 1 {
		t.Fatalf("setup: want 1 saga")
	}

	// Escalate Yellow → Red — saga should be replaced, not doubled.
	bus.Publish(event.NewAlertLevelChanged(health.MemoryUsage, health.Yellow, health.Red))
	time.Sleep(10 * time.Millisecond)
	if mgr.ActiveCount() != 1 {
		t.Errorf("escalation: want 1 saga (replaced), got %d", mgr.ActiveCount())
	}
}

func TestManager_MultipleMetrics(t *testing.T) {
	bus := event.NewBus(nil)
	mgr := saga.NewManager(bus, nil, nil)
	mgr.Start(context.Background())

	bus.Publish(event.NewAlertLevelChanged(health.CPUUsage, health.Green, health.Red))
	bus.Publish(event.NewAlertLevelChanged(health.MemoryUsage, health.Green, health.Yellow))
	bus.Publish(event.NewAlertLevelChanged(health.DiskUsage, health.Green, health.Black))
	time.Sleep(20 * time.Millisecond)

	if mgr.ActiveCount() != 3 {
		t.Errorf("want 3 sagas for 3 metrics, got %d", mgr.ActiveCount())
	}

	mgr.StopAll()
	if mgr.ActiveCount() != 0 {
		t.Errorf("want 0 after StopAll, got %d", mgr.ActiveCount())
	}
}
