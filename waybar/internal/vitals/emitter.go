// Package vitals wires the EDA pipeline for the `utiqa vitals` subcommand.
package vitals

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"akko/waybar/internal/bar"
	"akko/waybar/internal/event"
	"akko/waybar/internal/health"
)

// waybarOut is the JSON structure Waybar expects from a custom module.
type waybarOut struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class"`
}

// Emitter subscribes to AndonChanged and StateChanged events, then writes
// JSON via the injected emit function (stdout in standalone, D-Bus signal in broker).
type Emitter struct {
	bus    *event.Bus
	levels map[health.MetricID]health.AlertLevel
	emitFn func(string)
}

// NewEmitter creates an Emitter. Call Start() to wire subscriptions.
// emitFn is called with Waybar JSON on every system health change.
func NewEmitter(bus *event.Bus, emitFn func(string)) *Emitter {
	if emitFn == nil {
		emitFn = func(j string) { fmt.Fprintf(os.Stdout, "%s\n", j) }
	}
	return &Emitter{
		bus:    bus,
		levels: make(map[health.MetricID]health.AlertLevel),
		emitFn: emitFn,
	}
}

// Start registers bus subscriptions.
func (e *Emitter) Start() {
	e.bus.Subscribe(event.AlertLevelChanged, "waybar-emitter", e.onStateChanged)
	e.bus.Subscribe(event.SystemHealthChanged, "waybar-emitter-andon", e.onAndonChanged)
}

func (e *Emitter) onStateChanged(ev event.Event) {
	e.levels[ev.Metric] = ev.Level
	// AndonChanged fires separately; emit is driven from there.
}

func (e *Emitter) onAndonChanged(ev event.Event) {
	e.emit(ev.Level)
}

func (e *Emitter) emit(andon health.AlertLevel) {
	text := e.buildText()
	tooltip := e.buildTooltip()

	out := waybarOut{
		Text:    text,
		Tooltip: tooltip,
		Class:   andon.CSSClass(),
	}

	data, _ := json.Marshal(out)
	e.emitFn(string(data))
}

// buildText produces the compact bar pill text.
// Shows only non-green metrics, sorted worst-first.
// Empty string when all-green → Waybar hides the pill.
func (e *Emitter) buildText() string {
	type entry struct {
		metric health.MetricID
		level  health.AlertLevel
	}
	var active []entry
	for m, l := range e.levels {
		if l > health.Green {
			active = append(active, entry{m, l})
		}
	}
	if len(active) == 0 {
		return ""
	}
	// Sort worst first, then alphabetically for stability.
	sort.Slice(active, func(i, j int) bool {
		if active[i].level != active[j].level {
			return active[i].level > active[j].level
		}
		return active[i].metric < active[j].metric
	})

	var parts []string
	for _, a := range active {
		icon := metricIcon(a.metric)
		// Single block char representing severity, not raw value.
		block := severityBlock(a.level)
		parts = append(parts, icon+" "+block)
	}
	return strings.Join(parts, "  ")
}

// buildTooltip produces a multi-line Pango tooltip showing all metrics.
func (e *Emitter) buildTooltip() string {
	order := []health.MetricID{
		health.CPUUsage, health.LoadAverage, health.IOWait,
		health.MemoryUsage, health.SwapUsage,
		health.GPUUsage, health.VRAMUsage,
		health.CPUTemp, health.GPUTemp, health.NVMeTemp,
		health.DiskUsage,
	}
	var lines []string
	for _, m := range order {
		l, ok := e.levels[m]
		if !ok {
			continue
		}
		color := bar.TierColor(float64(l), float64(health.Yellow), float64(health.Red))
		icon := metricIcon(m)
		block := severityBlock(l)
		label := metricShortLabel(m)
		line := bar.Span(color, fmt.Sprintf("%s  %s  %s", icon, block, label))
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// severityBlock returns a single block char representing severity.
func severityBlock(l health.AlertLevel) string {
	switch l {
	case health.Yellow:
		return "▄"
	case health.Red:
		return "▆"
	case health.Black:
		return "█"
	default:
		return "▁"
	}
}

func metricIcon(m health.MetricID) string {
	// Nerd Font glyphs encoded as proper Unicode code points (U+F0000 PUA range).
	// Use 8-digit \U escapes — NOT surrogate pairs.
	icons := map[health.MetricID]string{
		health.CPUUsage:    "\U000F04C5", // nf-md-cpu_64_bit
		health.IOWait:    "\U000F01BC", // nf-md-database_clock
		health.LoadAverage:      "\U000F020B", // nf-md-gauge
		health.MemoryUsage:    "\U000F035B", // nf-md-memory
		health.SwapUsage:   "\U000F0EF4", // nf-md-swap_horizontal
		health.GPUUsage:    "\U000F04C5", // nf-md-gpu (reuse cpu icon)
		health.VRAMUsage:   "\U000F04C5",
		health.CPUTemp:  "\U000F050F", // nf-md-thermometer
		health.GPUTemp:  "\U000F050F",
		health.NVMeTemp: "\U000F115B", // nf-md-harddisk_plus
		health.DiskUsage:   "\U000F01BC", // nf-md-harddisk
	}
	if i, ok := icons[m]; ok {
		return i
	}
	return "▪"
}

func metricShortLabel(m health.MetricID) string {
	labels := map[health.MetricID]string{
		health.CPUUsage:    "cpu",
		health.IOWait:    "iowait",
		health.LoadAverage:      "load",
		health.MemoryUsage:    "ram",
		health.SwapUsage:   "swap",
		health.GPUUsage:    "gpu",
		health.VRAMUsage:   "vram",
		health.CPUTemp:  "cpu °C",
		health.GPUTemp:  "gpu °C",
		health.NVMeTemp: "nvme °C",
		health.DiskUsage:   "disk",
	}
	if l, ok := labels[m]; ok {
		return l
	}
	return string(m)
}
