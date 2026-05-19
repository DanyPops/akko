// saga.go — AlertSaga manages the full lifecycle for one non-green metric.
//
// Lifecycle per state:
//   Yellow → single notify (5s), no ticker
//   Red    → notify (30s) + 60s ticker that updates the same notification
//   Black  → persistent notify (t=0) + 30s ticker + sleep inhibit
//
// The saga is started when a metric enters a non-green state and stopped
// when it recovers to Green.
package saga

import (
	"context"
	"fmt"
	"time"

	"akko/waybar/internal/health"
)

const appName = "akko-vitals"

// tickIntervals per level.
var tickInterval = map[health.AlertLevel]time.Duration{
	health.Yellow: 0,              // no ticker
	health.Red:    60 * time.Second,
	health.Black:  30 * time.Second,
}

// timeouts (ms) per level. 0 = persistent.
var notifyTimeout = map[health.AlertLevel]int32{
	health.Yellow: 5_000,
	health.Red:    30_000,
	health.Black:  0,
}

// AlertSaga manages one metric's alert state.
type AlertSaga struct {
	metric   health.MetricID
	level    health.AlertLevel
	notifID  uint32
	notify   *NotifyManager
	cancel   context.CancelFunc
}

// newSaga creates and starts an AlertSaga for the given metric and level.
func newSaga(ctx context.Context, metric health.MetricID, level health.AlertLevel,
	value float64, nm *NotifyManager) *AlertSaga {

	s := &AlertSaga{metric: metric, level: level, notify: nm}
	ctx, s.cancel = context.WithCancel(ctx)

	summary, body := formatAlert(metric, level, value)
	urgency := urgencyFor(level)
	s.notifID = nm.Notify(appName, summary, body, urgency, notifyTimeout[level])

	interval := tickInterval[level]
	if interval > 0 {
		go s.tick(ctx, interval)
	}
	return s
}

// Stop cancels the ticker goroutine and closes the notification.
func (s *AlertSaga) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.notify.Close(s.notifID)
}

func (s *AlertSaga) tick(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			summary, body := formatAlert(s.metric, s.level, -1)
			urgency := urgencyFor(s.level)
			s.notifID = s.notify.Update(s.notifID, appName, summary+" [still high]",
				body, urgency, notifyTimeout[s.level])
		}
	}
}

func urgencyFor(l health.AlertLevel) byte {
	if l == health.Black {
		return UrgencyCritical
	}
	return UrgencyNormal
}

func formatAlert(metric health.MetricID, level health.AlertLevel, value float64) (summary, body string) {
	icon := map[health.AlertLevel]string{
		health.Yellow: "⚠",
		health.Red:    "🔴",
		health.Black:  "⬛",
	}[level]

	label := metricLabel(metric)
	summary = fmt.Sprintf("%s %s", icon, label)

	if value >= 0 {
		body = fmt.Sprintf("%s: %.1f", label, value)
	} else {
		body = label
	}
	return
}

func metricLabel(m health.MetricID) string {
	labels := map[health.MetricID]string{
		health.CPUUsage:   "CPU",
		health.IOWait:   "Disk I/O wait",
		health.LoadAverage:     "System load",
		health.MemoryUsage:   "RAM",
		health.SwapUsage:  "Swap",
		health.GPUUsage:   "GPU",
		health.VRAMUsage:  "VRAM",
		health.CPUTemp: "CPU temp",
		health.GPUTemp: "GPU temp",
		health.NVMeTemp:"NVMe temp",
		health.DiskUsage:  "Disk",
	}
	if l, ok := labels[m]; ok {
		return l
	}
	return string(m)
}

// ExportFormatAlert is a test export.
func ExportFormatAlert(metric health.MetricID, level health.AlertLevel, value float64) (string, string) {
	return formatAlert(metric, level, value)
}

// ExportUrgencyFor is a test export.
func ExportUrgencyFor(l health.AlertLevel) byte { return urgencyFor(l) }

// ExportMetricLabel is a test export.
func ExportMetricLabel(m health.MetricID) string { return metricLabel(m) }
