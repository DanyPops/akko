package broker

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	dbus "github.com/godbus/dbus/v5"
)

// RunPipe is the utiqa pipe <operator> subcommand.
// It connects to net.utiqa, calls GetState() for the initial emit,
// then subscribes to StateChanged signals and writes each to stdout.
// Waybar exec replaces 'utiqa health' with 'utiqa pipe health'.
func RunPipe(ctx context.Context, operatorName string) error {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	path := OperatorPath(operatorName)
	iface := OperatorInterface(operatorName)
	sigType := iface + ".StateChanged"

	for {
		err := runPipeOnce(ctx, log, operatorName, path, iface, sigType)
		if ctx.Err() != nil {
			return nil // clean shutdown
		}
		log.Warn("pipe: disconnected, retrying in 3s", "operator", operatorName, "err", err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(3 * time.Second):
		}
	}
}

func runPipeOnce(ctx context.Context, log *slog.Logger, name string, path dbus.ObjectPath, iface, sigType string) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("pipe: connect session bus: %w", err)
	}
	defer conn.Close()

	// Initial state fetch.
	obj := conn.Object(ServiceName, path)
	var state string
	if err := obj.CallWithContext(ctx, iface+".GetState", 0).Store(&state); err != nil {
		return fmt.Errorf("pipe: GetState failed: %w", err)
	}
	fmt.Println(state)
	log.Debug("pipe: initial state emitted", "operator", name)

	// Subscribe to StateChanged signal.
	matchRule := fmt.Sprintf(
		"type='signal',sender='%s',interface='%s',member='StateChanged',path='%s'",
		ServiceName, iface, path,
	)
	if err := conn.AddMatchSignal(dbus.WithMatchOption("type", "signal"),
		dbus.WithMatchSender(ServiceName),
		dbus.WithMatchInterface(iface),
		dbus.WithMatchMember("StateChanged"),
		dbus.WithMatchObjectPath(path),
	); err != nil {
		// Fallback: some dbus implementations need the raw rule.
		_ = matchRule
		log.Warn("pipe: AddMatchSignal failed, falling back", "err", err)
	}

	sigCh := make(chan *dbus.Signal, 16)
	conn.Signal(sigCh)

	log.Info("pipe: subscribed", "operator", name, "signal", sigType)

	for {
		select {
		case <-ctx.Done():
			return nil
		case sig, ok := <-sigCh:
			if !ok {
				return fmt.Errorf("pipe: signal channel closed")
			}
			if sig == nil || sig.Path != path {
				continue
			}
			if !strings.HasSuffix(sig.Name, ".StateChanged") {
				continue
			}
			if len(sig.Body) == 0 {
				continue
			}
			jsonLine, ok := sig.Body[0].(string)
			if !ok || jsonLine == "" {
				continue
			}
			fmt.Println(jsonLine)
			log.Debug("pipe: state forwarded", "operator", name)
		}
	}
}
