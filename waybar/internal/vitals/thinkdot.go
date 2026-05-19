// thinkdot.go — controls the ThinkPad lid logo LED (ThinkDot) as an
// ambient vitals indicator. Requires udev rule for user write access.
// Gracefully no-ops if paths are unwritable.
package vitals

import (
	"log/slog"
	"os"

	"akko/waybar/internal/event"
	"akko/waybar/internal/health"
)

const (
	dotBrightness = "/sys/class/leds/tpacpi::lid_logo_dot/brightness"
	dotTrigger    = "/sys/class/leds/tpacpi::lid_logo_dot/trigger"
)

// ThinkDot maps vitals Andon level → LED state.
type ThinkDot struct {
	available bool
	log       *slog.Logger
}

// NewThinkDot probes write access to the LED paths.
func NewThinkDot(log *slog.Logger) *ThinkDot {
	td := &ThinkDot{log: log}
	// Try opening brightness for writing.
	f, err := os.OpenFile(dotBrightness, os.O_WRONLY, 0)
	if err == nil {
		f.Close()
		td.available = true
	} else {
		log.Info("thinkdot: not writable — install udev rule for LED alerts",
			"path", dotBrightness)
	}
	return td
}

// Wire registers an AndonChanged subscription on bus.
func (td *ThinkDot) Wire(bus *event.Bus) {
	bus.Subscribe(event.SystemHealthChanged, "thinkdot", td.onAndon)
}

func (td *ThinkDot) onAndon(ev event.Event) {
	if !td.available {
		return
	}
	td.Set(ev.Level)
}

// Set applies the LED state for the given level.
func (td *ThinkDot) Set(l health.AlertLevel) {
	if !td.available {
		return
	}
	switch l {
	case health.Green:
		td.writeTrigger("none")
		td.writeBrightness("0")
	case health.Yellow:
		td.writeTrigger("none")
		td.writeBrightness("60")
	case health.Red:
		td.writeTrigger("heartbeat")
	case health.Black:
		td.writeTrigger("none")
		td.writeBrightness("255")
	}
}

// Off turns the LED off (called on shutdown/sleep).
func (td *ThinkDot) Off() {
	if !td.available {
		return
	}
	td.writeTrigger("none")
	td.writeBrightness("0")
}

func (td *ThinkDot) writeBrightness(v string) {
	if err := os.WriteFile(dotBrightness, []byte(v), 0); err != nil {
		td.log.Warn("thinkdot brightness", "err", err)
	}
}

func (td *ThinkDot) writeTrigger(v string) {
	if err := os.WriteFile(dotTrigger, []byte(v), 0); err != nil {
		td.log.Warn("thinkdot trigger", "err", err)
	}
}
