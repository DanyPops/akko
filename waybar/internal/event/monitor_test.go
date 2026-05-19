package event_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"akko/waybar/internal/event"
	"akko/waybar/internal/health"
)

func TestHealthMonitor_EmitsOnStart(t *testing.T) {
	// Given a HealthMonitor wrapping a sampler that returns a known value
	// When started
	// Then a HealthReadingRecorded event is emitted within one interval
	b := event.NewBus(nil)
	var mu sync.Mutex
	var got []event.Event

	b.Subscribe(event.HealthReadingRecorded, "collector", func(e event.Event) {
		mu.Lock()
		got = append(got, e)
		mu.Unlock()
	})

	sampler := func(_ context.Context) (map[health.MetricID]float64, error) {
		return map[health.MetricID]float64{health.CPUUsage: 42.0}, nil
	}

	m := event.NewHealthMonitor("test", 100*time.Millisecond, sampler, b, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	m.Start(ctx)
	<-ctx.Done()
	m.Stop()

	mu.Lock()
	n := len(got)
	mu.Unlock()

	if n < 2 {
		t.Errorf("want ≥2 readings (immediate + ≥1 tick), got %d", n)
	}
}

func TestHealthMonitor_StopsCleanly(t *testing.T) {
	// Given a running HealthMonitor
	// When Stop is called
	// Then no further events are emitted
	b := event.NewBus(nil)
	var mu sync.Mutex
	var count int

	b.Subscribe(event.HealthReadingRecorded, "counter", func(e event.Event) {
		mu.Lock()
		count++
		mu.Unlock()
	})

	sampler := func(_ context.Context) (map[health.MetricID]float64, error) {
		return map[health.MetricID]float64{health.MemoryUsage: 60.0}, nil
	}

	m := event.NewHealthMonitor("stopper", 50*time.Millisecond, sampler, b, nil)
	m.Start(context.Background())
	time.Sleep(130 * time.Millisecond)
	m.Stop()

	mu.Lock()
	before := count
	mu.Unlock()

	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	after := count
	mu.Unlock()

	if after != before {
		t.Errorf("HealthMonitor still emitting after Stop: %d → %d", before, after)
	}
}

func TestHealthMonitor_Running(t *testing.T) {
	// Given a new HealthMonitor
	// When started and stopped
	// Then Running() reflects the lifecycle state
	b := event.NewBus(nil)
	sampler := func(_ context.Context) (map[health.MetricID]float64, error) {
		return nil, nil
	}
	m := event.NewHealthMonitor("lifecycle", 10*time.Second, sampler, b, nil)

	if m.Running() {
		t.Error("new monitor: Running() should be false before Start")
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.Start(ctx)
	time.Sleep(20 * time.Millisecond)

	if !m.Running() {
		t.Error("after Start: Running() should be true")
	}

	cancel()
	m.Stop()
	time.Sleep(20 * time.Millisecond)

	if m.Running() {
		t.Error("after Stop: Running() should be false")
	}
}

func TestHealthMonitor_SamplerError_Skipped(t *testing.T) {
	// Given a sampler that always returns an error
	// When the monitor runs
	// Then no events are emitted and the monitor does not crash
	b := event.NewBus(nil)
	var mu sync.Mutex
	var count int
	b.Subscribe(event.HealthReadingRecorded, "counter", func(e event.Event) {
		mu.Lock()
		count++
		mu.Unlock()
	})

	sampler := func(_ context.Context) (map[health.MetricID]float64, error) {
		return nil, context.DeadlineExceeded
	}

	m := event.NewHealthMonitor("faulty", 50*time.Millisecond, sampler, b, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	m.Start(ctx)
	<-ctx.Done()
	m.Stop()

	mu.Lock()
	n := count
	mu.Unlock()

	if n != 0 {
		t.Errorf("faulty sampler: want 0 events emitted, got %d", n)
	}
}
