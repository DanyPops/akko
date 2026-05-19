// Package saga manages the alert lifecycle: enter → notify → ticker → recover.
//
// NotifyManager calls org.freedesktop.Notifications.Notify() directly via
// godbus, tracking the returned uint32 notification ID. Subsequent calls
// pass that ID as replaces_id, so mako updates the existing notification
// in-place rather than stacking new ones.
package saga

import (
	"fmt"

	dbus "github.com/godbus/dbus/v5"
)

const (
	notifyDest   = "org.freedesktop.Notifications"
	notifyPath   = "/org/freedesktop/Notifications"
	notifyIface  = "org.freedesktop.Notifications"
	notifyMethod = "org.freedesktop.Notifications.Notify"
	closeMethod  = "org.freedesktop.Notifications.CloseNotification"
)

// Urgency values for the hints map.
const (
	UrgencyLow      = byte(0)
	UrgencyNormal   = byte(1)
	UrgencyCritical = byte(2)
)

// NotifyManager sends and updates desktop notifications via D-Bus.
type NotifyManager struct {
	conn *dbus.Conn
}

// NewNotifyManager connects to the session bus and returns a NotifyManager.
func NewNotifyManager() (*NotifyManager, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("session bus: %w", err)
	}
	return &NotifyManager{conn: conn}, nil
}

// Notify sends a new notification and returns its ID.
// urgency: UrgencyLow / UrgencyNormal / UrgencyCritical
// timeoutMs: -1 = server default, 0 = never expire, >0 = ms.
func (n *NotifyManager) Notify(appName, summary, body string, urgency byte, timeoutMs int32) uint32 {
	return n.notify(appName, 0, summary, body, urgency, timeoutMs)
}

// Update replaces an existing notification identified by id.
// Returns the (possibly new) notification ID.
func (n *NotifyManager) Update(id uint32, appName, summary, body string, urgency byte, timeoutMs int32) uint32 {
	return n.notify(appName, id, summary, body, urgency, timeoutMs)
}

// Close dismisses a notification by ID. Ignores errors (notification may
// have already been dismissed by the user).
func (n *NotifyManager) Close(id uint32) {
	if id == 0 {
		return
	}
	obj := n.conn.Object(notifyDest, notifyPath)
	obj.Call(closeMethod, 0, id) //nolint:errcheck
}

// Close releases the D-Bus connection.
func (n *NotifyManager) CloseConn() {
	n.conn.Close()
}

func (n *NotifyManager) notify(appName string, replacesID uint32,
	summary, body string, urgency byte, timeoutMs int32) uint32 {

	hints := map[string]dbus.Variant{
		"urgency": dbus.MakeVariant(urgency),
	}

	obj := n.conn.Object(notifyDest, notifyPath)
	call := obj.Call(notifyMethod, 0,
		appName,           // app_name
		replacesID,        // replaces_id (0 = new)
		"",                // app_icon
		summary,           // summary
		body,              // body
		[]string{},        // actions
		hints,             // hints
		timeoutMs,         // expire_timeout
	)
	if call.Err != nil {
		return 0
	}
	var id uint32
	if err := call.Store(&id); err != nil {
		return 0
	}
	return id
}
