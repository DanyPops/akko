package event

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"
)

const ringCap = 1024

// Handler is a callback invoked on matching events.
type Handler func(Event)

type subscription struct {
	kind    EventKind
	name    string
	handler Handler
}

// Bus routes events between health monitors, the alert evaluator,
// the alert coordinator, and bar presenters. Components know the bus;
// they do not know each other. This is the Mediator.
type Bus struct {
	mu   sync.RWMutex
	subs []subscription

	ringMu sync.Mutex
	ring   []Event
	ringW  int

	log *slog.Logger
}

// NewBus creates a Bus. Pass nil for log to use stderr at Info level.
func NewBus(log *slog.Logger) *Bus {
	if log == nil {
		log = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	}
	return &Bus{
		ring: make([]Event, ringCap),
		log:  log,
	}
}

// Subscribe registers a handler for events of the given kind.
// Pass "" to receive all events. name appears in logs.
func (b *Bus) Subscribe(kind EventKind, name string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = append(b.subs, subscription{kind: kind, name: name, handler: h})
}

// Publish sends an event to all matching subscribers.
// A panicking handler is recovered and logged; others still run.
func (b *Bus) Publish(e Event) {
	if e.At.IsZero() {
		e.At = time.Now()
	}
	b.appendRing(e)

	b.mu.RLock()
	subs := make([]subscription, len(b.subs))
	copy(subs, b.subs)
	b.mu.RUnlock()

	for i := range subs {
		s := &subs[i]
		if s.kind != "" && s.kind != e.Kind {
			continue
		}
		b.dispatch(s, e)
	}
}

// Since returns all ring-buffered events recorded after t.
func (b *Bus) Since(t time.Time) []Event {
	b.ringMu.Lock()
	defer b.ringMu.Unlock()
	var out []Event
	for _, e := range b.ring {
		if !e.At.IsZero() && e.At.After(t) {
			out = append(out, e)
		}
	}
	return out
}

// SubscriberCount returns the number of registered subscriptions.
func (b *Bus) SubscriberCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.subs)
}

// DumpRing writes all ring events to w in human-readable form.
func (b *Bus) DumpRing(w io.Writer) {
	b.ringMu.Lock()
	defer b.ringMu.Unlock()
	for _, e := range b.ring {
		if e.At.IsZero() {
			continue
		}
		fmt.Fprintf(w, "%s  %-30s  %-20s  level=%-6s  val=%.2f  src=%s\n",
			e.At.Format(time.RFC3339),
			string(e.Kind),
			string(e.Metric),
			e.Level.String(),
			e.Value,
			e.Source,
		)
	}
}

func (b *Bus) dispatch(s *subscription, e Event) {
	defer func() {
		if r := recover(); r != nil {
			b.log.Error("bus: handler panic",
				"handler", s.name,
				"kind", string(e.Kind),
				"panic", fmt.Sprint(r),
			)
		}
	}()
	s.handler(e)
}

func (b *Bus) appendRing(e Event) {
	b.ringMu.Lock()
	b.ring[b.ringW%ringCap] = e
	b.ringW++
	b.ringMu.Unlock()
}
