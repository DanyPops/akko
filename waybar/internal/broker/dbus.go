package broker

import (
	"fmt"
	"log/slog"
	"strings"

	dbus "github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	ServiceName = "net.utiqa"
)

// dbusObject is the D-Bus object exported for one operator.
// It holds a reference to the broker so GetState/Action route correctly.
type dbusObject struct {
	node    Node
	store   *StateStore
	conn    *dbus.Conn
	log     *slog.Logger
}

// GetState is the D-Bus method net.utiqa.<Operator>.GetState() → string.
func (o *dbusObject) GetState() (string, *dbus.Error) {
	state := o.store.Get(o.node.Name())
	if state == "" {
		state = "{}"
	}
	return state, nil
}

// Action is the D-Bus method net.utiqa.<Operator>.Action(cmd string) → string.
func (o *dbusObject) Action(cmd string) (string, *dbus.Error) {
	if err := o.node.Action(cmd); err != nil {
		return "", dbus.MakeFailedError(err)
	}
	return "ok", nil
}

// exportNode registers the node's D-Bus object on conn and returns an
// EmitFunc that emits the StateChanged signal and updates the state cache.
func exportNode(conn *dbus.Conn, node Node, store *StateStore, log *slog.Logger) (EmitFunc, error) {
	obj := &dbusObject{node: node, store: store, conn: conn, log: log}

	iface := node.DBusInterface()
	path := node.DBusPath()

	// Export the object under its interface.
	if err := conn.ExportAll(obj, path, iface); err != nil {
		return nil, fmt.Errorf("broker: export %s: %w", path, err)
	}

	// Minimal introspection so dbus-send and d-feet can discover methods.
	node_ := &introspect.Node{
		Name: string(path),
		Interfaces: []introspect.Interface{
			{
				Name: iface,
				Methods: []introspect.Method{
					{
						Name: "GetState",
						Args: []introspect.Arg{{Name: "state", Type: "s", Direction: "out"}},
					},
					{
						Name: "Action",
						Args: []introspect.Arg{
							{Name: "cmd", Type: "s", Direction: "in"},
							{Name: "result", Type: "s", Direction: "out"},
						},
					},
				},
				Signals: []introspect.Signal{
					{
						Name: "StateChanged",
						Args: []introspect.Arg{{Name: "json", Type: "s"}},
					},
				},
			},
			introspect.IntrospectData,
		},
	}
	conn.Export(introspect.NewIntrospectable(node_), path, "org.freedesktop.DBus.Introspectable")

	// Minimal properties interface (empty — state is via GetState method).
	propsSpec := prop.Map{iface: {}}
	if _, err := prop.Export(conn, path, propsSpec); err != nil {
		log.Warn("broker: prop export failed (non-fatal)", "path", path, "err", err)
	}

	emit := func(jsonLine string) {
		store.Set(node.Name(), jsonLine)
		// Emit StateChanged(json string) signal.
		if err := conn.Emit(path, iface+".StateChanged", jsonLine); err != nil {
			log.Warn("broker: signal emit failed", "path", path, "err", err)
		}
		log.Debug("broker: signal emitted", "operator", node.Name())
	}

	return emit, nil
}

// capitalise returns a copy of s with the first rune uppercased.
func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// OperatorPath builds the D-Bus path for an operator name.
// "health" → "/net/utiqa/Health"
func OperatorPath(name string) dbus.ObjectPath {
	return dbus.ObjectPath("/net/utiqa/" + capitalise(name))
}

// OperatorInterface builds the D-Bus interface for an operator name.
// "health" → "net.utiqa.Health"
func OperatorInterface(name string) string {
	return "net.utiqa." + capitalise(name)
}
