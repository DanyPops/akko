// vitals.go — top-level wiring for `utiqa vitals`.
//
// Execution order:
//  1. RunDiscovery() — resolve sensors, chassis, profile
//  2. Build AdapterRegistry with all available adapters
//  3. Build event Bus
//  4. Build StateEngine — subscribe to MetricSampled
//  5. Build SagaManager — subscribe to StateChanged
//  6. Build Emitter + ThinkDot — subscribe to AndonChanged
//  7. Start PollerBridges (CPU 2s, memory 5s, temps 5s, disk 30s)
//  8. Block on ctx until shutdown signal
package vitals

import (
	"context"
	"log/slog"
	"os"
	"time"

	"akko/waybar/internal/adapters"
	"akko/waybar/internal/bus"      // D-Bus clients (login1 sleep watcher)
	"akko/waybar/internal/discover"
	"akko/waybar/internal/event"
	"akko/waybar/internal/health"
	"akko/waybar/internal/saga"
	"akko/waybar/internal/state"
)

// Poll intervals for each metric group.
const (
	pollCPU  = 2 * time.Second
	pollMem  = 5 * time.Second
	pollTemp = 5 * time.Second
	pollSlow = 30 * time.Second
)

// Run is the entry point for `utiqa vitals`. Blocks until ctx is done.
// emitFn receives Waybar JSON on every health state change.
// Pass nil for standalone mode (writes to stdout).
func Run(ctx context.Context, dryRun bool, emitFn ...func(string)) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	log.Info("utiqa vitals: starting discovery")
	d := discover.RunDiscovery()
	log.Info("discovery complete",
		"profile", d.Profile.Name,
		"chassis", d.Chassis.Type.String(),
		"cpu", string(d.CPU.Vendor))

	// Build adapter registry.
	all := buildAdapters(d)
	reg := adapters.NewRegistry(all, log)

	if dryRun {
		log.Info("--dry-run: resolved adapter table:")
		for m, a := range reg.ResolvedNames() {
			log.Info("  resolved", "metric", string(m), "adapter", a)
		}
		return
	}

	// Build event bus.
	eventBus := event.NewBus(log)

	// State engine.
	eng := state.NewAlertEvaluator(eventBus, d.Profile, log)
	eng.Start()

	// Saga manager (notifications).
	nm, err := saga.NewNotifyManager()
	if err != nil {
		log.Warn("D-Bus notify unavailable — running without notifications", "err", err)
	}
	mgr := saga.NewManager(eventBus, nm, log)
	mgr.Start(ctx)

	// Waybar emitter.
	var emit func(string)
	if len(emitFn) > 0 && emitFn[0] != nil {
		emit = emitFn[0]
	}
	em := NewEmitter(eventBus, emit)
	em.Start()

	// ThinkDot LED.
	dot := NewThinkDot(log)
	dot.Wire(eventBus)

	// PollerBridges — one per adapter group, shared sampler.
	fetchFn := func(metrics ...health.MetricID) event.Sampler {
		return func(ctx context.Context) (map[health.MetricID]float64, error) {
			all := reg.FetchAll(ctx)
			out := make(map[health.MetricID]float64, len(metrics))
			for _, m := range metrics {
				if v, ok := all[m]; ok {
					out[m] = v
				}
			}
			return out, nil
		}
	}

	// CPU/iowait/load: 2s
	cpuBridge := event.NewHealthMonitor("cpu-sampler", pollCPU,
		fetchFn(health.CPUUsage, health.IOWait, health.LoadAverage), eventBus, log)

	memBridge := event.NewHealthMonitor("mem-sampler", pollMem,
		fetchFn(health.MemoryUsage, health.SwapUsage), eventBus, log)

	tempBridge := event.NewHealthMonitor("temp-sampler", pollTemp,
		fetchFn(health.CPUTemp, health.GPUTemp, health.NVMeTemp,
			health.GPUUsage, health.VRAMUsage, health.GPUPowerDraw,
			health.Fan1Speed, health.Fan2Speed, health.LaptopMode), eventBus, log)

	slowBridge := event.NewHealthMonitor("slow-sampler", pollSlow,
		fetchFn(health.DiskUsage, health.BatteryHealth, health.BatteryCycles), eventBus, log)

	for _, b := range []*event.HealthMonitor{cpuBridge, memBridge, tempBridge, slowBridge} {
		b.Start(ctx)
	}

	// Sleep / wake lifecycle — must re-discover after resume.
	if watcher, err := bus.NewSleepWatcher(log); err != nil {
		log.Warn("login1 PrepareForSleep unavailable — suspend/resume will not re-discover sensors", "err", err)
	} else {
		defer watcher.Close()
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case sleeping := <-watcher.C():
					if sleeping {
						log.Warn("sleep detected: pausing all health monitors")
						for _, b := range []*event.HealthMonitor{cpuBridge, memBridge, tempBridge, slowBridge} {
							b.Stop()
						}
						mgr.StopAll()
						dot.Off()
					} else {
						log.Info("wake detected: re-discovering hardware and restarting health monitors")
						d2 := discover.RunDiscovery()
						all2 := buildAdapters(d2)
						reg = adapters.NewRegistry(all2, log)
						eng = state.NewAlertEvaluator(eventBus, d2.Profile, log)
						eng.Start()
						mgr.Start(ctx)
						for _, b := range []*event.HealthMonitor{cpuBridge, memBridge, tempBridge, slowBridge} {
							b.Start(ctx)
						}
					}
				}
			}
		}()
	}

	log.Info("utiqa vitals: running")
	<-ctx.Done()

	log.Info("utiqa vitals: shutting down")
	mgr.StopAll()
	dot.Off()
	if nm != nil {
		nm.CloseConn()
	}
}

// buildAdapters constructs all adapters for a given discovery result.
func buildAdapters(d discover.Discovery) []adapters.Adapter {
	return []adapters.Adapter{
		adapters.NewProcFsAdapter(),
		adapters.NewHwmonAdapter(d.Sensors),
		adapters.NewDrmSysfsAdapter(),
		adapters.NewStatfsAdapter("/"),
		adapters.NewThinkPadAdapter(),
		adapters.NewSensorsAdapter(),
		adapters.NewRocmSmiAdapter(),
		adapters.NewUpowerAdapter(),
	}
}
