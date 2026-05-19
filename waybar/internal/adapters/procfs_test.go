package adapters_test

import (
	"context"
	"testing"

	"akko/waybar/internal/health"
	"time"

	"akko/waybar/internal/adapters"
)

func TestProcFsAdapter_Available(t *testing.T) {
	a := adapters.NewProcFsAdapter()
	if !a.Available() {
		t.Skip("/proc/stat not available (not Linux?)")
	}
}

func TestProcFsAdapter_FirstFetch_ZeroCPU(t *testing.T) {
	a := adapters.NewProcFsAdapter()
	if !a.Available() {
		t.Skip()
	}
	got, err := a.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	// First call returns 0 for CPU (no delta yet).
	if got[health.CPUUsage] != 0 {
		t.Errorf("first call cpu_pct: want 0, got %f", got[health.CPUUsage])
	}
	// RAM and swap should be >0 on a real system.
	if got[health.MemoryUsage] <= 0 {
		t.Errorf("ram_pct: want >0, got %f", got[health.MemoryUsage])
	}
}

func TestProcFsAdapter_SecondFetch_HasCPU(t *testing.T) {
	a := adapters.NewProcFsAdapter()
	if !a.Available() {
		t.Skip()
	}
	a.Fetch(context.Background()) // prime the snapshot
	time.Sleep(100 * time.Millisecond)
	got, err := a.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	// After delta, cpu_pct should be >= 0 and <= 100.
	if got[health.CPUUsage] < 0 || got[health.CPUUsage] > 100 {
		t.Errorf("cpu_pct out of range: %f", got[health.CPUUsage])
	}
	if got[health.LoadAverage] < 0 {
		t.Errorf("load_norm: want >= 0, got %f", got[health.LoadAverage])
	}
}

func TestStatfsAdapter_Root(t *testing.T) {
	a := adapters.NewStatfsAdapter("/")
	if !a.Available() {
		t.Skip("/ not accessible")
	}
	got, err := a.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	pct := got[health.DiskUsage]
	if pct < 0 || pct > 100 {
		t.Errorf("disk_pct out of range: %f", pct)
	}
	t.Logf("/ disk usage: %.1f%%", pct)
}

func TestDrmSysfsAdapter_AMD(t *testing.T) {
	a := adapters.NewDrmSysfsAdapter()
	if !a.Available() {
		t.Skip("no AMD DRM gpu_busy_percent found")
	}
	got, err := a.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	pct := got[health.GPUUsage]
	if pct < 0 || pct > 100 {
		t.Errorf("gpu_pct out of range: %f", pct)
	}
	t.Logf("AMD GPU busy: %.0f%%, power: %.1fW", pct, got[health.GPUPowerDraw])
}
