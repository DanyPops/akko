// Package power is the Power Status Bar Operator.
// Observes power profile, battery charge state, and keyboard backlight
// via D-Bus. All updates are signal-driven — no polling.
package power

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"time"

	dbus "github.com/godbus/dbus/v5"
)

const (
	ppDest   = "net.hadess.PowerProfiles"
	ppPath   = "/net/hadess/PowerProfiles"
	ppIface  = "net.hadess.PowerProfiles"
	upDest   = "org.freedesktop.UPower"
	upPath   = "/org/freedesktop/UPower"
	upIface  = "org.freedesktop.UPower"
	kbdPath  = "/org/freedesktop/UPower/KbdBacklight"
	kbdIface = "org.freedesktop.UPower.KbdBacklight"
	batPath  = "/org/freedesktop/UPower/devices/battery_BAT0"
	batIface = "org.freedesktop.UPower.Device"
)

// Run starts the power operator daemon. Blocks until ctx is cancelled.
func Run(ctx context.Context, emit func(string)) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	sys, err := dbus.ConnectSystemBus()
	if err != nil {
		log.Error("power: system bus unavailable", "err", err)
		<-ctx.Done()
		return
	}
	defer sys.Close()

	state := State{Profile: ProfileBalanced}

	// Seed initial values.
	state.Profile = readProfile(sys)
	state.BatteryPct, state.OnBattery, state.Charging = readBattery(sys)
	state.KbdLight = readKbdLight(sys)

	writeOut := func(out waybarOut) {
		data, _ := json.Marshal(out)
		emit(string(data))
	}

	writeOut(BuildOutput(state))
	log.Info("power: online", "profile", state.Profile, "battery", state.BatteryPct)

	// Subscribe to signals.
	subscribeSignals(sys)
	sigCh := make(chan *dbus.Signal, 16)
	sys.Signal(sigCh)

	// Debounce rapid-fire signals (profile + battery can fire together).
	debounce := time.NewTimer(0)
	<-debounce.C

	for {
		select {
		case <-ctx.Done():
			return
		case sig := <-sigCh:
			if sig == nil {
				continue
			}
			handleSignal(sig, &state, log)
			// Coalesce bursts into one render.
			debounce.Reset(80 * time.Millisecond)
		case <-debounce.C:
			writeOut(BuildOutput(state))
		}
	}
}

func handleSignal(sig *dbus.Signal, s *State, log *slog.Logger) {
	switch {
	case sig.Path == ppPath:
		// PowerProfiles PropertiesChanged.
		props, _ := sig.Body[1].(map[string]dbus.Variant)
		if v, ok := props["ActiveProfile"]; ok {
			if p, ok := v.Value().(string); ok {
				s.Profile = Profile(p)
				log.Info("power: profile changed", "profile", p)
			}
		}
	case sig.Path == dbus.ObjectPath(batPath):
		props, _ := sig.Body[1].(map[string]dbus.Variant)
		if v, ok := props["Percentage"]; ok {
			if pct, ok := v.Value().(float64); ok {
				s.BatteryPct = int(pct)
			}
		}
		if v, ok := props["State"]; ok {
			// UPower battery state: 1=charging 2=discharging 4=fully-charged
			if st, ok := v.Value().(uint32); ok {
				s.OnBattery = st == 2
				s.Charging = st == 1
			}
		}
	case sig.Name == kbdIface+".BrightnessChangedWithSource":
		if len(sig.Body) >= 1 {
			if v, ok := sig.Body[0].(int32); ok {
				s.KbdLight = int(v)
				log.Info("power: kbdlight changed", "level", v)
			}
		}
	}
}

func subscribeSignals(conn *dbus.Conn) {
	conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
		dbus.WithMatchObjectPath(ppPath),
	)
	conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
		dbus.WithMatchObjectPath(dbus.ObjectPath(batPath)),
	)
	conn.AddMatchSignal(
		dbus.WithMatchInterface(kbdIface),
		dbus.WithMatchMember("BrightnessChangedWithSource"),
	)
}

func readProfile(conn *dbus.Conn) Profile {
	obj := conn.Object(ppDest, dbus.ObjectPath(ppPath))
	v, err := obj.GetProperty(ppIface + ".ActiveProfile")
	if err != nil {
		return ProfileBalanced
	}
	if s, ok := v.Value().(string); ok {
		return Profile(s)
	}
	return ProfileBalanced
}

func readBattery(conn *dbus.Conn) (pct int, onBattery, charging bool) {
	obj := conn.Object(upDest, dbus.ObjectPath(batPath))
	if v, err := obj.GetProperty(batIface + ".Percentage"); err == nil {
		if f, ok := v.Value().(float64); ok {
			pct = int(f)
		}
	}
	if v, err := obj.GetProperty(batIface + ".State"); err == nil {
		if st, ok := v.Value().(uint32); ok {
			onBattery = st == 2
			charging = st == 1
		}
	}
	return
}

func readKbdLight(conn *dbus.Conn) int {
	obj := conn.Object(upDest, dbus.ObjectPath(kbdPath))
	var v int32
	if err := obj.Call(kbdIface+".GetBrightness", 0).Store(&v); err == nil {
		return int(v)
	}
	return 0
}


