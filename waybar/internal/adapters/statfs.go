// statfs.go — disk usage via syscall.Statfs.
package adapters

import (
	"context"
	"syscall"
	"time"

	"akko/waybar/internal/health"
)

// StatfsAdapter reads disk usage for a mount point using syscall.Statfs.
type StatfsAdapter struct {
	BaseAdapter
	path string
}

// NewStatfsAdapter monitors the given path (default "/").
func NewStatfsAdapter(path string) *StatfsAdapter {
	if path == "" {
		path = "/"
	}
	return &StatfsAdapter{
		BaseAdapter: NewBase("statfs:"+path, CostFsRead, 100, 10*time.Second),
		path:        path,
	}
}

func (a *StatfsAdapter) Available() bool {
	var st syscall.Statfs_t
	return syscall.Statfs(a.path, &st) == nil
}

func (a *StatfsAdapter) Provides() []health.MetricID {
	return []health.MetricID{health.DiskUsage}
}

func (a *StatfsAdapter) Fetch(_ context.Context) (map[health.MetricID]float64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(a.path, &st); err != nil {
		return nil, err
	}
	total := st.Blocks
	avail := st.Bavail // blocks available to unprivileged user
	if total == 0 {
		return map[health.MetricID]float64{health.DiskUsage: 0}, nil
	}
	used := total - avail
	pct := float64(used) / float64(total) * 100
	return map[health.MetricID]float64{health.DiskUsage: pct}, nil
}
