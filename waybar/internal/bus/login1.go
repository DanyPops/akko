// Package bus provides D-Bus client wrappers for utiqa.
package bus

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	dbus "github.com/godbus/dbus/v5"
)

const (
	login1Dest      = "org.freedesktop.login1"
	login1Path      = "/org/freedesktop/login1"
	login1Iface     = "org.freedesktop.login1.Manager"
	prepareForSleep = "org.freedesktop.login1.Manager.PrepareForSleep"
)

// SleepWatcher subscribes to login1.PrepareForSleep signals.
// Send true on the channel means "going to sleep"; false means "waking up".
type SleepWatcher struct {
	conn *dbus.Conn
	ch   chan bool
	log  *slog.Logger
}

// NewSleepWatcher connects to the system bus and subscribes to PrepareForSleep.
func NewSleepWatcher(log *slog.Logger) (*SleepWatcher, error) {
	if log == nil {
		log = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, fmt.Errorf("system bus: %w", err)
	}

	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface(login1Iface),
		dbus.WithMatchMember("PrepareForSleep"),
	); err != nil {
		conn.Close()
		return nil, fmt.Errorf("AddMatchSignal: %w", err)
	}

	ch := make(chan bool, 4)
	sigCh := make(chan *dbus.Signal, 4)
	conn.Signal(sigCh)

	w := &SleepWatcher{conn: conn, ch: ch, log: log}
	go w.loop(sigCh)
	return w, nil
}

// C returns the channel that emits true (sleeping) and false (waking).
func (w *SleepWatcher) C() <-chan bool { return w.ch }

// Close releases the D-Bus connection.
func (w *SleepWatcher) Close() { w.conn.Close() }

func (w *SleepWatcher) loop(sigCh <-chan *dbus.Signal) {
	for sig := range sigCh {
		if sig.Name != prepareForSleep {
			continue
		}
		if len(sig.Body) == 0 {
			continue
		}
		sleeping, ok := sig.Body[0].(bool)
		if !ok {
			continue
		}
		if sleeping {
			w.log.Info("system going to sleep")
		} else {
			w.log.Info("system waking up")
		}
		select {
		case w.ch <- sleeping:
		default:
		}
	}
}

// RunWithSleepCycle wraps a run function with sleep/wake lifecycle management.
// onSleep is called before sleep, onWake after wake (for re-discovery).
func RunWithSleepCycle(ctx context.Context, watcher *SleepWatcher,
	onSleep func(), onWake func()) {
	for {
		select {
		case <-ctx.Done():
			return
		case sleeping := <-watcher.C():
			if sleeping {
				onSleep()
			} else {
				onWake()
			}
		}
	}
}
