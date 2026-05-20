// Package connectivity is the Connectivity Status Bar Operator.
// Observes wifi signal + Thunderbolt dock presence via D-Bus signals.
// Zero polling — reacts to NetworkManager StateChanged and bolt DeviceAdded/Removed.
package connectivity

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"time"

	dbus "github.com/godbus/dbus/v5"
)

const (
	nmDest  = "org.freedesktop.NetworkManager"
	nmPath  = "/org/freedesktop/NetworkManager"
	nmIface = "org.freedesktop.NetworkManager"

	boltDest  = "org.freedesktop.bolt"
	boltPath  = "/org/freedesktop/bolt"
	boltIface = "org.freedesktop.bolt1.Manager"
)

// Run starts the connectivity operator daemon. Blocks until ctx is cancelled.
func Run(ctx context.Context, emit func(string)) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	sys, err := dbus.ConnectSystemBus()
	if err != nil {
		log.Error("connectivity: system bus unavailable", "err", err)
		<-ctx.Done()
		return
	}
	defer sys.Close()

	writeOut := func(out waybarOut) {
		data, _ := json.Marshal(out)
		emit(string(data))
	}

	state := State{}
	refreshState(sys, &state, log)
	writeOut(BuildOutput(state))

	log.Info("connectivity: online", "kind", state.Kind, "ssid", state.SSID)

	subscribeSignals(sys)
	sigCh := make(chan *dbus.Signal, 16)
	sys.Signal(sigCh)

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
			needsRefresh := handleSignal(sig, &state, log)
			if needsRefresh {
				debounce.Reset(150 * time.Millisecond)
			}
		case <-debounce.C:
			refreshState(sys, &state, log)
			writeOut(BuildOutput(state))
		}
	}
}

func handleSignal(sig *dbus.Signal, s *State, log *slog.Logger) bool {
	switch {
	case sig.Path == nmPath && sig.Name == nmIface+".StateChanged":
		log.Info("connectivity: NM state changed")
		return true
	case sig.Path == boltPath:
		if sig.Name == boltIface+".DeviceAdded" {
			log.Info("connectivity: dock added")
		} else if sig.Name == boltIface+".DeviceRemoved" {
			log.Info("connectivity: dock removed")
			s.DockName = ""
		}
		return true
	}
	// Also refresh on NM PropertiesChanged (Metered, Connectivity).
	if sig.Name == "org.freedesktop.DBus.Properties.PropertiesChanged" &&
		sig.Path == nmPath {
		return true
	}
	return false
}

func subscribeSignals(conn *dbus.Conn) {
	conn.AddMatchSignal(
		dbus.WithMatchInterface(nmIface),
		dbus.WithMatchMember("StateChanged"),
	)
	conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
		dbus.WithMatchObjectPath(dbus.ObjectPath(nmPath)),
	)
	conn.AddMatchSignal(
		dbus.WithMatchInterface(boltIface),
		dbus.WithMatchObjectPath(dbus.ObjectPath(boltPath)),
	)
}

func refreshState(conn *dbus.Conn, s *State, log *slog.Logger) {
	*s = State{}

	// Active wifi device via nmcli-equivalent D-Bus queries.
	nm := conn.Object(nmDest, dbus.ObjectPath(nmPath))

	// Get connectivity (4 = full).
	connV, err := nm.GetProperty(nmIface + ".Connectivity")
	if err == nil {
		if c, ok := connV.Value().(uint32); ok && c < 3 {
			s.Kind = KindNone
			return
		}
	}

	// Get metered state (1=yes, 3=guess-yes).
	metV, _ := nm.GetProperty(nmIface + ".Metered")
	if m, ok := metV.Value().(uint32); ok {
		s.Metered = m == 1 || m == 3
	}

	// Enumerate active connections to find wifi or ethernet.
	var activeConns []dbus.ObjectPath
	acV, err := nm.GetProperty(nmIface + ".ActiveConnections")
	if err == nil {
		activeConns, _ = acV.Value().([]dbus.ObjectPath)
	}

	for _, acPath := range activeConns {
		ac := conn.Object(nmDest, acPath)
		typeV, err := ac.GetProperty("org.freedesktop.NetworkManager.Connection.Active.Type")
		if err != nil {
			continue
		}
		connType, _ := typeV.Value().(string)

		switch connType {
		case "802-11-wireless":
			s.Kind = KindWifi
			// Get SSID and signal from the specific device.
			devPathsV, _ := ac.GetProperty("org.freedesktop.NetworkManager.Connection.Active.Devices")
			if devPaths, ok := devPathsV.Value().([]dbus.ObjectPath); ok && len(devPaths) > 0 {
				dev := conn.Object(nmDest, devPaths[0])
				wap, _ := dev.GetProperty("org.freedesktop.NetworkManager.Device.Wireless.ActiveAccessPoint")
				if apPath, ok := wap.Value().(dbus.ObjectPath); ok && apPath != "/" {
					ap := conn.Object(nmDest, apPath)
					ssidV, _ := ap.GetProperty("org.freedesktop.NetworkManager.AccessPoint.Ssid")
					sigV, _ := ap.GetProperty("org.freedesktop.NetworkManager.AccessPoint.Strength")
					if ssidBytes, ok := ssidV.Value().([]byte); ok {
						s.SSID = string(ssidBytes)
					}
					if strength, ok := sigV.Value().(uint8); ok {
						s.SignalPct = int(strength)
					}
				}
			}
			// IP address.
			ipV, _ := ac.GetProperty("org.freedesktop.NetworkManager.Connection.Active.Ip4Config")
			if ipPath, ok := ipV.Value().(dbus.ObjectPath); ok && ipPath != "/" {
				ipCfg := conn.Object(nmDest, ipPath)
				addrV, _ := ipCfg.GetProperty("org.freedesktop.NetworkManager.IP4Config.AddressData")
				if addrs, ok := addrV.Value().([]map[string]dbus.Variant); ok && len(addrs) > 0 {
					if a, ok := addrs[0]["address"]; ok {
						s.IP, _ = a.Value().(string)
					}
				}
			}
		case "802-3-ethernet":
			if s.Kind == KindNone {
				s.Kind = KindEthernet
			}
		}
	}

	// Check for Thunderbolt dock via bolt.
	bolt := conn.Object(boltDest, dbus.ObjectPath(boltPath))
	var devices []dbus.ObjectPath
	if err := bolt.Call("org.freedesktop.bolt1.Manager.ListDevices", 0).Store(&devices); err == nil {
		for _, dp := range devices {
			d := conn.Object(boltDest, dp)
			authV, _ := d.GetProperty("org.freedesktop.bolt1.Device.Authorized")
			nameV, _ := d.GetProperty("org.freedesktop.bolt1.Device.Name")
			if auth, ok := authV.Value().(string); ok && auth != "false" {
				if name, ok := nameV.Value().(string); ok && name != "" {
					s.DockName = name
					break
				}
			}
		}
	}

	log.Info("connectivity: refreshed",
		"kind", s.Kind, "ssid", s.SSID,
		"signal", s.SignalPct, "metered", s.Metered, "dock", s.DockName)
}


