// Package health is the bounded context for system health monitoring.
//
// All domain types live here. Every other package imports health;
// health imports nothing from this codebase.
package health

// AlertLevel is the severity of a system health condition.
// Four levels match the manufacturing Andon system: stop-and-fix, not work-around.
type AlertLevel int

const (
	Green  AlertLevel = iota // healthy — bar pill hidden
	Yellow                   // degraded — show, short notification
	Red                      // failing  — show, long notification, reminder ticker
	Black                    // critical — show, persistent notification, inhibit sleep
)

func (l AlertLevel) String() string {
	switch l {
	case Green:
		return "green"
	case Yellow:
		return "yellow"
	case Red:
		return "red"
	case Black:
		return "black"
	default:
		return "unknown"
	}
}

// CSSClass returns the Waybar CSS selector string for this level.
func (l AlertLevel) CSSClass() string { return l.String() }

// MetricID names a specific measured quantity.
type MetricID string

const (
	CPUUsage     MetricID = "cpu_pct"
	IOWait       MetricID = "iowait_pct"
	LoadAverage  MetricID = "load_norm"
	MemoryUsage  MetricID = "ram_pct"
	SwapUsage    MetricID = "swap_pct"
	GPUUsage     MetricID = "gpu_pct"
	VRAMUsage    MetricID = "vram_pct"
	GPUPowerDraw MetricID = "gpu_power_w"
	CPUTemp      MetricID = "cpu_temp_c"
	GPUTemp      MetricID = "gpu_temp_c"
	NVMeTemp     MetricID = "nvme_temp_c"
	Fan1Speed    MetricID = "fan1_rpm"
	Fan2Speed    MetricID = "fan2_rpm"
	DiskUsage    MetricID = "disk_pct"
	NVMeWear     MetricID = "nvme_wear_pct"
	BatteryLevel MetricID = "batt_pct"
	BatteryHealth MetricID = "batt_health_pct"
	BatteryCycles MetricID = "batt_cycles"
	LaptopMode   MetricID = "lapmode"
)

// Thresholds defines when a metric enters and recovers from each alert level.
// Recover thresholds sit below enter thresholds (hysteresis) to prevent flutter.
type Thresholds struct {
	WarnEnter    float64
	WarnRecover  float64
	RedEnter     float64
	RedRecover   float64
	BlackEnter   float64
	BlackRecover float64
}

// SystemHealth is the aggregate health picture at one point in time.
type SystemHealth struct {
	Levels map[MetricID]AlertLevel
	Andon  AlertLevel // worst level across all metrics
}
