package discover

import "akko/waybar/internal/health"

// MetricThresholds holds per-metric alert thresholds for a platform profile.
type MetricThresholds struct {
	CPUPct    health.Thresholds
	IOWait    health.Thresholds
	Load      health.Thresholds
	RAMPct    health.Thresholds
	SwapPct   health.Thresholds
	CPUTempC  health.Thresholds
	GPUTempC  health.Thresholds
	NVMeTempC health.Thresholds
	DiskPct   health.Thresholds
	VRAMPct   health.Thresholds
}

// SystemProfile bundles thresholds with a display name.
type SystemProfile struct {
	Name       string
	Thresholds MetricThresholds
}

const (
	pctGap  = 10.0
	tempGap = 5.0
)

func pct(warn, red, black float64) health.Thresholds {
	return health.Thresholds{
		WarnEnter: warn, WarnRecover: warn - pctGap,
		RedEnter: red, RedRecover: red - pctGap,
		BlackEnter: black, BlackRecover: black - pctGap,
	}
}

func temp(warn, red, black float64) health.Thresholds {
	return health.Thresholds{
		WarnEnter: warn, WarnRecover: warn - tempGap,
		RedEnter: red, RedRecover: red - tempGap,
		BlackEnter: black, BlackRecover: black - tempGap,
	}
}

var profileThinkPadAMD = MetricThresholds{
	CPUPct: pct(70, 90, 99), IOWait: pct(30, 60, 90), Load: pct(70, 90, 120),
	RAMPct: pct(75, 90, 95), SwapPct: pct(20, 60, 90),
	CPUTempC: temp(70, 82, 90), GPUTempC: temp(72, 84, 92), NVMeTempC: temp(55, 68, 78),
	DiskPct: pct(80, 90, 95), VRAMPct: pct(85, 95, 99),
}

var profileLaptopAMD = MetricThresholds{
	CPUPct: pct(70, 90, 99), IOWait: pct(30, 60, 90), Load: pct(70, 90, 120),
	RAMPct: pct(75, 90, 95), SwapPct: pct(20, 60, 90),
	CPUTempC: temp(72, 84, 92), GPUTempC: temp(72, 84, 92), NVMeTempC: temp(55, 68, 78),
	DiskPct: pct(80, 90, 95), VRAMPct: pct(85, 95, 99),
}

var profileLaptopIntel = MetricThresholds{
	CPUPct: pct(70, 90, 99), IOWait: pct(30, 60, 90), Load: pct(70, 90, 120),
	RAMPct: pct(75, 90, 95), SwapPct: pct(20, 60, 90),
	CPUTempC: temp(75, 85, 95), GPUTempC: temp(72, 84, 92), NVMeTempC: temp(55, 68, 78),
	DiskPct: pct(80, 90, 95), VRAMPct: pct(85, 95, 99),
}

var profileDesktopAMD = MetricThresholds{
	CPUPct: pct(70, 90, 99), IOWait: pct(30, 60, 90), Load: pct(70, 90, 120),
	RAMPct: pct(75, 90, 95), SwapPct: pct(20, 60, 90),
	CPUTempC: temp(75, 85, 95), GPUTempC: temp(75, 87, 95), NVMeTempC: temp(55, 68, 78),
	DiskPct: pct(80, 90, 95), VRAMPct: pct(85, 95, 99),
}

var profileDesktopIntel = MetricThresholds{
	CPUPct: pct(70, 90, 99), IOWait: pct(30, 60, 90), Load: pct(70, 90, 120),
	RAMPct: pct(75, 90, 95), SwapPct: pct(20, 60, 90),
	CPUTempC: temp(75, 85, 95), GPUTempC: temp(75, 87, 95), NVMeTempC: temp(55, 68, 78),
	DiskPct: pct(80, 90, 95), VRAMPct: pct(85, 95, 99),
}

var profileConservative = MetricThresholds{
	CPUPct: pct(65, 80, 95), IOWait: pct(20, 50, 80), Load: pct(60, 80, 110),
	RAMPct: pct(70, 85, 93), SwapPct: pct(10, 50, 80),
	CPUTempC: temp(65, 78, 88), GPUTempC: temp(65, 78, 88), NVMeTempC: temp(50, 65, 75),
	DiskPct: pct(75, 88, 93), VRAMPct: pct(80, 93, 98),
}

func selectProfile(chassis ChassisInfo, cpu CPUInfo, sensors SensorMap) SystemProfile {
	var name string
	var t MetricThresholds

	switch {
	case chassis.IsThinkPad() && cpu.Vendor == VendorAMD:
		name, t = "ThinkPadAMD", profileThinkPadAMD
	case chassis.Type == ChassisLaptop && cpu.Vendor == VendorAMD:
		name, t = "LaptopAMD", profileLaptopAMD
	case chassis.Type == ChassisLaptop && cpu.Vendor == VendorIntel:
		name, t = "LaptopIntel", profileLaptopIntel
	case chassis.Type == ChassisDesktop && cpu.Vendor == VendorAMD:
		name, t = "DesktopAMD", profileDesktopAMD
	case chassis.Type == ChassisDesktop && cpu.Vendor == VendorIntel:
		name, t = "DesktopIntel", profileDesktopIntel
	default:
		name, t = "Conservative", profileConservative
	}

	// The kernel knows its own hardware limits better than any table.
	// Use tempM_crit directly when the driver exposes it.
	if s := sensors[RoleCPUTemp]; s != nil {
		if crit, ok := s.ReadCritC(); ok && crit > 0 {
			t.CPUTempC = temp(crit-20, crit-10, crit)
		}
	}
	if s := sensors[RoleNVMeTemp]; s != nil {
		if crit, ok := s.ReadCritC(); ok && crit > 0 {
			t.NVMeTempC = temp(crit-25, crit-14, crit)
		}
	}

	return SystemProfile{Name: name, Thresholds: t}
}
