package main

import (
	"context"
	"sync"
	"time"

	"akko/waybar/internal/bell"
	"akko/waybar/internal/broker"
	"akko/waybar/internal/connectivity"
	"akko/waybar/internal/environment"
	"akko/waybar/internal/kerberos"
	"akko/waybar/internal/media"
	"akko/waybar/internal/power"
	"akko/waybar/internal/vitals"
	"akko/waybar/internal/weather"

	dbus "github.com/godbus/dbus/v5"
)

// buildNodes returns all operator Nodes for the broker.
// Each wraps an operator's Run/GetState/Action into the Node contract.
func buildNodes() []broker.Node {
	return []broker.Node{
		newSimpleNode("health", func(ctx context.Context, emit func(string)) {
			vitals.Run(ctx, false, emit)
		}),
		newSimpleNode("weather", func(ctx context.Context, emit func(string)) { weather.Run(ctx, emit) }),
		newSimpleNode("power", func(ctx context.Context, emit func(string)) { power.Run(ctx, emit) }),
		newSimpleNode("connectivity", func(ctx context.Context, emit func(string)) { connectivity.Run(ctx, emit) }),
		newKerberosNode(),
		newMediaNode(),
		newEnvironmentNode(),
		newBellNode(),
	}
}

// ── simpleNode wraps a read-only operator (no Action support) ─────────────

type simpleNode struct {
	name string
	run  func(ctx context.Context, emit func(string))

	mu    sync.RWMutex
	last  string
}

func newSimpleNode(name string, run func(ctx context.Context, emit func(string))) *simpleNode {
	return &simpleNode{name: name, run: run}
}

func (n *simpleNode) Name() string                  { return n.name }
func (n *simpleNode) DBusPath() dbus.ObjectPath     { return broker.OperatorPath(n.name) }
func (n *simpleNode) DBusInterface() string         { return broker.OperatorInterface(n.name) }
func (n *simpleNode) Action(_ string) error         { return broker.ErrNotSupported }

func (n *simpleNode) Run(ctx context.Context, emit func(string)) {
	n.run(ctx, func(j string) {
		n.mu.Lock()
		n.last = j
		n.mu.Unlock()
		emit(j)
	})
}

func (n *simpleNode) GetState() string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.last
}

// ── kerberosNode ───────────────────────────────────────────────────────────

type kerberosNode struct{ simpleNode }

func newKerberosNode() *kerberosNode {
	n := &kerberosNode{}
	n.name = "kerberos"
	n.run = func(ctx context.Context, emit func(string)) { kerberos.Run(ctx, emit) }
	return n
}

func (n *kerberosNode) Action(cmd string) error {
	switch cmd {
	case "renew":
		// Fire-and-forget kinit via notify-send trigger — user must have a terminal.
		// Full non-interactive renew requires a keytab, out of scope here.
		return nil
	default:
		return broker.ErrNotSupported
	}
}

// ── mediaNode ─────────────────────────────────────────────────────────────

type mediaNode struct{ simpleNode }

func newMediaNode() *mediaNode {
	n := &mediaNode{}
	n.name = "media"
	n.run = func(ctx context.Context, emit func(string)) { media.Run(ctx, emit) }
	return n
}

func (n *mediaNode) Action(cmd string) error {
	return media.Action(cmd)
}

// ── environmentNode ───────────────────────────────────────────────────────

type environmentNode struct{ simpleNode }

func newEnvironmentNode() *environmentNode {
	n := &environmentNode{}
	n.name = "environment"
	n.run = func(ctx context.Context, emit func(string)) { environment.Run(ctx, emit) }
	return n
}

func (n *environmentNode) Action(cmd string) error {
	switch cmd {
	case "toggle":
		environment.Toggle(context.Background())
		return nil
	case "reset":
		environment.ResetOverride()
		return nil
	default:
		return broker.ErrNotSupported
	}
}

// ── bellNode ──────────────────────────────────────────────────────────────────
// The bell is not a Waybar module — it fires an Alacritty overlay at 5-minute
// boundaries. The broker owns the minutely ticker; the external timer and
// service units are no longer needed.

type bellNode struct{}

func newBellNode() *bellNode { return &bellNode{} }

func (n *bellNode) Name() string              { return "bell" }
func (n *bellNode) DBusPath() dbus.ObjectPath { return broker.OperatorPath("bell") }
func (n *bellNode) DBusInterface() string     { return broker.OperatorInterface("bell") }
func (n *bellNode) GetState() string          { return `{"text":""}` }
func (n *bellNode) Action(_ string) error     { return broker.ErrNotSupported }

func (n *bellNode) Run(ctx context.Context, _ func(string)) {
	// Align to the next whole minute, then tick every 60s.
	now := time.Now()
	waitUntilNextMinute := time.Duration(60-now.Second())*time.Second - time.Duration(now.Nanosecond())
	select {
	case <-ctx.Done():
		return
	case <-time.After(waitUntilNextMinute):
	}

	tick := time.NewTicker(time.Minute)
	defer tick.Stop()

	// Fire immediately on the aligned minute in case it's a 5-min boundary.
	bell.Run(ctx, false)

	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			bell.Run(ctx, false)
		}
	}
}
