package broker

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	dbus "github.com/godbus/dbus/v5"
)

// Run starts the utiqa broker: acquires net.utiqa on the D-Bus session bus,
// exports all operator objects, starts each operator as a goroutine, and
// blocks until ctx is cancelled.
func Run(ctx context.Context, nodes []Node) error {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("broker: connect session bus: %w", err)
	}
	defer conn.Close()

	// Acquire the well-known service name.
	reply, err := conn.RequestName(ServiceName, dbus.NameFlagDoNotQueue)
	if err != nil {
		return fmt.Errorf("broker: request name %s: %w", ServiceName, err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return fmt.Errorf("broker: %s already owned by another process", ServiceName)
	}
	log.Info("broker: acquired D-Bus name", "service", ServiceName)

	store := NewStateStore()

	// Export each operator's D-Bus object and start its goroutine.
	for _, node := range nodes {
		emit, err := exportNode(conn, node, store, log)
		if err != nil {
			return err
		}
		log.Info("broker: operator registered",
			"name", node.Name(),
			"path", node.DBusPath(),
			"interface", node.DBusInterface(),
		)
		go node.Run(ctx, emit)
	}

	log.Info("broker: all operators running", "count", len(nodes))
	<-ctx.Done()
	log.Info("broker: shutting down")
	return nil
}
