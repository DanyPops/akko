package broker

import (
	"context"
	"errors"

	dbus "github.com/godbus/dbus/v5"
)

// Node is the contract every operator implements to participate in the broker.
//
// The broker calls Run() as a goroutine, injects the emit function, and wires
// the D-Bus object for the node. Operators do not import this package — the
// broker imports operators and wraps them in adapter structs that satisfy Node.
type Node interface {
	// Name returns the canonical operator name: "health", "media", etc.
	Name() string

	// DBusPath returns the D-Bus object path: "/net/utiqa/Health"
	DBusPath() dbus.ObjectPath

	// DBusInterface returns the D-Bus interface name: "net.utiqa.Health"
	DBusInterface() string

	// Run starts the operator loop. It must call emit on every state change.
	// Run blocks until ctx is cancelled.
	// emit is func(string) — operators need not import this package.
	Run(ctx context.Context, emit func(string))

	// GetState returns the last-emitted JSON snapshot synchronously.
	// Called by the D-Bus GetState() method handler.
	GetState() string

	// Action dispatches a command to the operator and returns any error.
	// Not all operators support commands; those return ErrNotSupported.
	Action(cmd string) error
}

// ErrNotSupported is returned by Node.Action() for read-only operators.
var ErrNotSupported = errors.New("action not supported by this operator")
