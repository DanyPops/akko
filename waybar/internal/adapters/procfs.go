// procfs.go — samples CPU%, IOWait%, load, RAM%, swap% from /proc.
//
// Sources:
//   /proc/stat    — CPU time counters (delta between consecutive calls)
//   /proc/meminfo — MemTotal, MemAvailable, SwapTotal, SwapFree
//   /proc/loadavg — 1-min load average, normalised by CPU count
package adapters

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"akko/waybar/internal/health"
)

// ProcFsAdapter reads CPU, memory, and load from /proc.
// Thread-safe: the previous /proc/stat snapshot is protected by a mutex.
type ProcFsAdapter struct {
	BaseAdapter
	mu       sync.Mutex
	lastStat *cpuStat
}

// NewProcFsAdapter creates a ProcFsAdapter with priority 100 (highest FS tier).
func NewProcFsAdapter() *ProcFsAdapter {
	return &ProcFsAdapter{
		BaseAdapter: NewBase("procfs", CostFsRead, 100, 0),
	}
}

func (a *ProcFsAdapter) Available() bool {
	_, err := os.Stat("/proc/stat")
	return err == nil
}

func (a *ProcFsAdapter) Provides() []health.MetricID {
	return []health.MetricID{
		health.CPUUsage,
		health.IOWait,
		health.LoadAverage,
		health.MemoryUsage,
		health.SwapUsage,
	}
}

func (a *ProcFsAdapter) Fetch(_ context.Context) (map[health.MetricID]float64, error) {
	out := make(map[health.MetricID]float64, 5)

	if err := a.fetchCPU(out); err != nil {
		// 🟠 Orange: CPU sampling failed — vitals will show stale cpu_pct
		slog.Warn("procfs: cpu sample failed", "err", err)
		return nil, fmt.Errorf("procfs cpu: %w", err)
	}
	if err := fetchMeminfo(out); err != nil {
		slog.Warn("procfs: meminfo read failed", "err", err)
		return nil, fmt.Errorf("procfs mem: %w", err)
	}
	if err := fetchLoadavg(out); err != nil {
		slog.Warn("procfs: loadavg read failed", "err", err)
		return nil, fmt.Errorf("procfs load: %w", err)
	}
	// 🟡 Yellow: all metrics sampled successfully
	slog.Debug("procfs: sampled",
		"cpu_pct", out[health.CPUUsage],
		"ram_pct", out[health.MemoryUsage],
		"load_norm", out[health.LoadAverage])
	return out, nil
}

// ── CPU ──────────────────────────────────────────────────────────────────────

type cpuStat struct {
	total  uint64
	idle   uint64
	iowait uint64
	at     time.Time
}

func readCPUStat() (*cpuStat, error) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)
		// cpu user nice system idle iowait irq softirq steal guest guest_nice
		if len(fields) < 8 {
			return nil, fmt.Errorf("unexpected /proc/stat format")
		}
		var vals [10]uint64
		for i := 1; i < len(fields) && i <= 10; i++ {
			v, _ := strconv.ParseUint(fields[i], 10, 64)
			vals[i-1] = v
		}
		// total = sum of all fields
		var total uint64
		for _, v := range vals {
			total += v
		}
		return &cpuStat{
			total:  total,
			idle:   vals[3],         // field index 4 in the line (0-based in vals: 3)
			iowait: vals[4],         // field index 5
			at:     time.Now(),
		}, nil
	}
	return nil, fmt.Errorf("/proc/stat: cpu line not found")
}

func (a *ProcFsAdapter) fetchCPU(out map[health.MetricID]float64) error {
	curr, err := readCPUStat()
	if err != nil {
		return err
	}

	a.mu.Lock()
	prev := a.lastStat
	a.lastStat = curr
	a.mu.Unlock()

	if prev == nil {
		// First call — no delta yet. Return 0 for both metrics.
		out[health.CPUUsage] = 0
		out[health.IOWait] = 0
		return nil
	}

	deltaTotal := float64(curr.total - prev.total)
	if deltaTotal <= 0 {
		out[health.CPUUsage] = 0
		out[health.IOWait] = 0
		return nil
	}
	deltaIdle := float64(curr.idle - prev.idle)
	deltaIOwait := float64(curr.iowait - prev.iowait)

	out[health.CPUUsage] = (deltaTotal - deltaIdle) / deltaTotal * 100
	out[health.IOWait] = deltaIOwait / deltaTotal * 100
	return nil
}

// ── Memory ───────────────────────────────────────────────────────────────────

func fetchMeminfo(out map[health.MetricID]float64) error {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return err
	}
	defer f.Close()

	vals := make(map[string]uint64, 6)
	keys := map[string]bool{
		"MemTotal": true, "MemAvailable": true,
		"SwapTotal": true, "SwapFree": true,
	}

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		parts := strings.Fields(sc.Text())
		if len(parts) < 2 {
			continue
		}
		key := strings.TrimSuffix(parts[0], ":")
		if keys[key] {
			v, _ := strconv.ParseUint(parts[1], 10, 64)
			vals[key] = v
		}
		if len(vals) == 4 {
			break
		}
	}

	memTotal := vals["MemTotal"]
	memAvail := vals["MemAvailable"]
	swapTotal := vals["SwapTotal"]
	swapFree := vals["SwapFree"]

	if memTotal > 0 {
		out[health.MemoryUsage] = float64(memTotal-memAvail) / float64(memTotal) * 100
	}
	if swapTotal > 0 {
		out[health.SwapUsage] = float64(swapTotal-swapFree) / float64(swapTotal) * 100
	} else {
		out[health.SwapUsage] = 0
	}
	return nil
}

// ── Load ─────────────────────────────────────────────────────────────────────

func fetchLoadavg(out map[health.MetricID]float64) error {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return err
	}
	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return fmt.Errorf("/proc/loadavg: unexpected format")
	}
	load, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return err
	}
	ncpu := runtime.NumCPU()
	if ncpu < 1 {
		ncpu = 1
	}
	out[health.LoadAverage] = load / float64(ncpu) * 100 // normalised to 0-100+
	return nil
}
