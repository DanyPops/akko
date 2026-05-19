// Package discover probes the hardware at startup to determine sensor paths,
// CPU/chassis identity, and the appropriate threshold profile.
//
// RunDiscovery() is called once on daemon start (and again after
// login1.PrepareForSleep(false) since hwmon numbers can change post-resume).
package discover

// Discovery is the output of RunDiscovery.
// It is immutable after construction and safe to read from multiple goroutines.
type Discovery struct {
	Chassis ChassisInfo
	CPU     CPUInfo
	Sensors SensorMap    // discovered hwmon sensors by role
	Profile SystemProfile // platform-specific thresholds
}

// RunDiscovery performs all probing and returns a populated Discovery.
// Errors are logged internally; partial results are returned on failure
// (e.g. DMI unreadable in a VM still returns valid CPU and hwmon data).
func RunDiscovery() Discovery {
	chassis := probeChassis()
	cpu := probeCPU()
	sensors := probeHwmon()
	profile := selectProfile(chassis, cpu, sensors)

	return Discovery{
		Chassis: chassis,
		CPU:     cpu,
		Sensors: sensors,
		Profile: profile,
	}
}
