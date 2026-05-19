// Package environment is the Environment Status Bar Operator.
// Observes KDE NightLight state via the KWin session D-Bus.
// Signal-driven: reacts to PropertiesChanged, emits JSON to stdout.
// Click toggles night light via D-Bus Set.
package environment

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	dbus "github.com/godbus/dbus/v5"
)

const (
	nlDest  = "org.kde.KWin.NightLight"
	nlPath  = "/org/kde/KWin/NightLight"
	nlIface = "org.kde.KWin.NightLight"
)

// Run starts the environment operator daemon. Blocks until ctx is cancelled.
func Run(ctx context.Context) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	sess, err := dbus.ConnectSessionBus()
	if err != nil {
		log.Error("environment: session bus unavailable", "err", err)
		<-ctx.Done()
		return
	}
	defer sess.Close()

	state := readState(sess, log)
	emit(BuildOutput(state))
	log.Info("environment: online", "enabled", state.Enabled, "temp_k", state.TempK)

	sess.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
		dbus.WithMatchObjectPath(dbus.ObjectPath(nlPath)),
	)
	sigCh := make(chan *dbus.Signal, 8)
	sess.Signal(sigCh)

	for {
		select {
		case <-ctx.Done():
			return
		case sig := <-sigCh:
			if sig == nil {
				continue
			}
			if sig.Path != nlPath {
				continue
			}
			props, _ := sig.Body[1].(map[string]dbus.Variant)
			changed := false
			if v, ok := props["enabled"]; ok {
				if b, ok := v.Value().(bool); ok {
					state.Enabled = b
					changed = true
				}
			}
			if v, ok := props["currentTemperature"]; ok {
				if t, ok := v.Value().(uint32); ok {
					state.TempK = t
					changed = true
				}
			}
			if v, ok := props["inhibited"]; ok {
				if b, ok := v.Value().(bool); ok {
					state.Inhibited = b
					changed = true
				}
			}
			if changed {
				log.Info("environment: state changed",
					"enabled", state.Enabled, "temp_k", state.TempK, "inhibited", state.Inhibited)
				emit(BuildOutput(state))
			}
		}
	}
}

func readState(conn *dbus.Conn, log *slog.Logger) State {
	obj := conn.Object(nlDest, dbus.ObjectPath(nlPath))
	props, err := obj.GetProperty("org.kde.KWin.NightLight.enabled")
	s := State{TempK: 6500}
	if err != nil {
		log.Warn("environment: NightLight not available", "err", err)
		return s
	}
	if b, ok := props.Value().(bool); ok {
		s.Enabled = b
	}
	if v, err := obj.GetProperty("org.kde.KWin.NightLight.currentTemperature"); err == nil {
		if t, ok := v.Value().(uint32); ok {
			s.TempK = t
		}
	}
	if v, err := obj.GetProperty("org.kde.KWin.NightLight.inhibited"); err == nil {
		if b, ok := v.Value().(bool); ok {
			s.Inhibited = b
		}
	}
	return s
}

func emit(out waybarOut) {
	data, _ := json.Marshal(out)
	fmt.Printf("%s\n", data)
}
