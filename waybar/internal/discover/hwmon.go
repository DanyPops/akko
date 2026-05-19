// hwmon.go — discovers temperature sensor paths from /sys/class/hwmon.
//
// hwmonN numbers are NOT stable across reboots or suspend/resume.
// We discover by matching the driver `name` file against a priority table,
// then find the best tempM_input within the winner by label hint.
package discover

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// SensorRole identifies what a sensor measures.
type SensorRole int

const (
	RoleCPUTemp  SensorRole = iota
	RoleGPUTemp
	RoleNVMeTemp
	RoleMBTemp   // motherboard SuperIO (desktop only)
)

// DiscoveredSensor is one resolved temperature sensor.
type DiscoveredSensor struct {
	Role      SensorRole
	Driver    string // hwmon driver name (e.g. "k10temp")
	Label     string // sensor label (e.g. "Tctl", "edge")
	InputPath string // full path to tempM_input
	CritPath  string // full path to tempM_crit, or "" if absent
	MaxPath   string // full path to tempM_max, or "" if absent
}

// ReadMilliC reads a sensor file and returns the value in °C.
func (s *DiscoveredSensor) ReadMilliC() (float64, error) {
	data, err := os.ReadFile(s.InputPath)
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return 0, err
	}
	return float64(v) / 1000, nil
}

// ReadCritC reads the kernel-reported critical threshold in °C.
// Returns 0, false if the path is not set.
func (s *DiscoveredSensor) ReadCritC() (float64, bool) {
	if s.CritPath == "" {
		return 0, false
	}
	data, err := os.ReadFile(s.CritPath)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return 0, false
	}
	return float64(v) / 1000, true
}

// SensorMap holds one discovered sensor per role.
type SensorMap map[SensorRole]*DiscoveredSensor

// candidateRule describes how to match a hwmon driver to a sensor role.
type candidateRule struct {
	driverName string // exact match against hwmonN/name
	labelHint  string // preferred tempM label; "" = use temp1
	labelFuzzy bool   // true = substring match on label
	priority   int    // higher wins
}

var cpuRules = []candidateRule{
	{driverName: "k10temp", labelHint: "Tctl", priority: 100},
	{driverName: "coretemp", labelHint: "Package id 0", labelFuzzy: true, priority: 100},
	{driverName: "zenpower", labelHint: "", priority: 90},
	{driverName: "thinkpad", labelHint: "CPU", priority: 70},
	{driverName: "acpitz", labelHint: "", priority: 50},
}

var gpuRules = []candidateRule{
	{driverName: "amdgpu", labelHint: "edge", priority: 100},
	{driverName: "radeon", labelHint: "", priority: 90},
	{driverName: "nouveau", labelHint: "", priority: 80},
	{driverName: "thinkpad", labelHint: "GPU", priority: 60},
}

var nvmeRules = []candidateRule{
	{driverName: "nvme", labelHint: "Composite", priority: 100},
	{driverName: "drivetemp", labelHint: "", priority: 90},
}

var mbRules = []candidateRule{
	{driverName: "nct6775", priority: 100},
	{driverName: "nct6776", priority: 100},
	{driverName: "nct6779", priority: 100},
	{driverName: "it87", priority: 90},
	{driverName: "w83795", priority: 80},
}

func probeHwmon() SensorMap {
	dirs, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	sm := make(SensorMap)

	type roleRules struct {
		role  SensorRole
		rules []candidateRule
	}
	allRoles := []roleRules{
		{RoleCPUTemp, cpuRules},
		{RoleGPUTemp, gpuRules},
		{RoleNVMeTemp, nvmeRules},
		{RoleMBTemp, mbRules},
	}

	for _, rr := range allRoles {
		if s := findSensor(dirs, rr.rules, rr.role); s != nil {
			sm[rr.role] = s
		}
	}
	return sm
}

// findSensor scans all hwmon dirs and returns the best matching sensor.
func findSensor(dirs []string, rules []candidateRule, role SensorRole) *DiscoveredSensor {
	type candidate struct {
		rule candidateRule
		dir  string
		name string
	}

	var best *candidate

	for _, dir := range dirs {
		nameBytes, err := os.ReadFile(filepath.Join(dir, "name"))
		if err != nil {
			continue
		}
		driverName := strings.TrimSpace(string(nameBytes))

		for i := range rules {
			r := &rules[i]
			if r.driverName != driverName {
				continue
			}
			if best == nil || r.priority > best.rule.priority {
				best = &candidate{rule: *r, dir: dir, name: driverName}
			}
		}
	}

	if best == nil {
		return nil
	}
	return resolveTempInput(best.dir, best.name, best.rule, role)
}

// resolveTempInput finds the best tempM_input within a hwmon dir.
func resolveTempInput(dir, driver string, rule candidateRule, role SensorRole) *DiscoveredSensor {
	// Glob all tempN_input files.
	inputs, _ := filepath.Glob(filepath.Join(dir, "temp*_input"))
	if len(inputs) == 0 {
		return nil
	}

	chosen := inputs[0] // fallback: first available

	if rule.labelHint != "" {
		for _, inp := range inputs {
			// Derive the label path from the input path.
			labelPath := strings.Replace(inp, "_input", "_label", 1)
			labelBytes, err := os.ReadFile(labelPath)
			if err != nil {
				continue
			}
			label := strings.TrimSpace(string(labelBytes))
			var match bool
			if rule.labelFuzzy {
				match = strings.Contains(label, rule.labelHint)
			} else {
				match = label == rule.labelHint
			}
			if match {
				chosen = inp
				break
			}
		}
	}

	// Resolve label for the chosen file.
	label := ""
	labelPath := strings.Replace(chosen, "_input", "_label", 1)
	if lb, err := os.ReadFile(labelPath); err == nil {
		label = strings.TrimSpace(string(lb))
	}

	s := &DiscoveredSensor{
		Role:      role,
		Driver:    driver,
		Label:     label,
		InputPath: chosen,
	}

	// Check for kernel-provided thresholds.
	critPath := strings.Replace(chosen, "_input", "_crit", 1)
	if _, err := os.Stat(critPath); err == nil {
		s.CritPath = critPath
	}
	maxPath := strings.Replace(chosen, "_input", "_max", 1)
	if _, err := os.Stat(maxPath); err == nil {
		s.MaxPath = maxPath
	}

	return s
}
