package event_test

import (
	"sync/atomic"
	"testing"

	"akko/waybar/internal/health"
	"time"

	"akko/waybar/internal/event"
)

func TestBus_SubscribeAndPublish(t *testing.T) {
	b := event.NewBus(nil)
	var got []event.Event

	b.Subscribe(event.HealthReadingRecorded, "collector", func(e event.Event) {
		got = append(got, e)
	})

	b.Publish(event.NewReading(health.CPUUsage, 42.0, "test"))
	b.Publish(event.NewReading(health.MemoryUsage, 80.0, "test"))

	if len(got) != 2 {
		t.Fatalf("want 2 events, got %d", len(got))
	}
	if got[0].Metric != health.CPUUsage {
		t.Errorf("want cpu_pct, got %q", got[0].Metric)
	}
	if got[1].Value != 80.0 {
		t.Errorf("want 80.0, got %f", got[1].Value)
	}
}

func TestBus_KindFilter(t *testing.T) {
	b := event.NewBus(nil)
	var metricCount, stateCount int

	b.Subscribe(event.HealthReadingRecorded, "metric", func(e event.Event) { metricCount++ })
	b.Subscribe(event.AlertLevelChanged, "state", func(e event.Event) { stateCount++ })

	b.Publish(event.NewReading(health.CPUUsage, 50, "test"))
	b.Publish(event.NewAlertLevelChanged(health.CPUUsage, health.Green, health.Yellow))
	b.Publish(event.NewReading(health.MemoryUsage, 60, "test"))

	if metricCount != 2 {
		t.Errorf("metric handler: want 2, got %d", metricCount)
	}
	if stateCount != 1 {
		t.Errorf("state handler: want 1, got %d", stateCount)
	}
}

func TestBus_WildcardSubscription(t *testing.T) {
	b := event.NewBus(nil)
	var count int

	b.Subscribe("", "all", func(e event.Event) { count++ })

	b.Publish(event.NewReading(health.CPUUsage, 50, "test"))
	b.Publish(event.NewAlertLevelChanged(health.CPUUsage, health.Green, health.Yellow))
	b.Publish(event.NewSystemHealthChanged(health.Green, health.Yellow))

	if count != 3 {
		t.Errorf("want 3, got %d", count)
	}
}

func TestBus_PanicRecovery(t *testing.T) {
	b := event.NewBus(nil)
	var afterCount int

	// Handler that panics — should not crash the test or block others.
	b.Subscribe(event.HealthReadingRecorded, "panicker", func(e event.Event) {
		panic("intentional panic in handler")
	})
	// Handler after the panicker — must still be called.
	b.Subscribe(event.HealthReadingRecorded, "after", func(e event.Event) {
		afterCount++
	})

	// Must not panic.
	b.Publish(event.NewReading(health.CPUUsage, 50, "test"))

	if afterCount != 1 {
		t.Errorf("handler after panicker: want 1 call, got %d", afterCount)
	}
}

func TestBus_RingBuffer(t *testing.T) {
	b := event.NewBus(nil)
	before := time.Now()

	b.Publish(event.NewReading(health.CPUUsage, 10, "test"))
	b.Publish(event.NewReading(health.MemoryUsage, 20, "test"))

	events := b.Since(before)
	if len(events) != 2 {
		t.Errorf("Since: want 2, got %d", len(events))
	}
}

func TestBus_ConcurrentPublish(t *testing.T) {
	b := event.NewBus(nil)
	var count atomic.Int64

	b.Subscribe(event.HealthReadingRecorded, "counter", func(e event.Event) {
		count.Add(1)
	})

	const goroutines = 50
	const eventsEach = 100
	done := make(chan struct{})

	for i := 0; i < goroutines; i++ {
		go func() {
			for j := 0; j < eventsEach; j++ {
				b.Publish(event.NewReading(health.CPUUsage, float64(j), "concurrent"))
			}
			done <- struct{}{}
		}()
	}
	for i := 0; i < goroutines; i++ {
		<-done
	}

	want := int64(goroutines * eventsEach)
	if got := count.Load(); got != want {
		t.Errorf("concurrent publish: want %d events, got %d", want, got)
	}
}
