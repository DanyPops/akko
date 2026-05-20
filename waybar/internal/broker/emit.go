// Package broker is the utiqa Status Bar Operator broker.
// It collapses the process model: all operators run as goroutines inside
// a single process that owns the net.utiqa D-Bus session service.
//
// EmitFunc is the single seam between an operator and its output channel.
// In standalone mode (utiqa health) it writes to stdout.
// In broker mode (utiqa broker) it notifies the broker to emit a D-Bus signal.
package broker

import (
	"encoding/json"
	"fmt"
)

// EmitFunc is called by an operator whenever its state changes.
// The argument is a newline-ready Waybar JSON string (already marshalled).
// Defined as a type alias so operators accept func(string) without importing this package.
type EmitFunc = func(jsonLine string)

// StdoutEmitter returns an EmitFunc that writes to stdout — the legacy
// standalone-process behaviour preserved for `utiqa health` etc.
func StdoutEmitter() EmitFunc {
	return func(line string) {
		fmt.Println(line)
	}
}

// MarshalEmit marshals v to JSON and calls emit. Mirrors the pattern in
// every operator: data, _ := json.Marshal(out); emit(string(data)).
func MarshalEmit(emit EmitFunc, v any) {
	data, _ := json.Marshal(v)
	emit(string(data))
}
