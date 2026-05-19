package discover_test

import (
	"testing"

	"akko/waybar/internal/discover"
)

func TestRunDiscovery_Smoke(t *testing.T) {
	d := discover.RunDiscovery()

	t.Logf("Chassis:  type=%s vendor=%q family=%q model=%q",
		d.Chassis.Type, d.Chassis.Vendor, d.Chassis.Family, d.Chassis.Model)
	t.Logf("CPU:      vendor=%s cores=%d model=%q",
		d.CPU.Vendor, d.CPU.Cores, d.CPU.Model)
	t.Logf("Profile:  %s", d.Profile.Name)

	for role, s := range d.Sensors {
		val, err := s.ReadMilliC()
		if err != nil {
			t.Logf("Sensor role=%d driver=%s: read error: %v", role, s.Driver, err)
			continue
		}
		crit, hasCrit := s.ReadCritC()
		t.Logf("Sensor role=%d driver=%s label=%q path=%s temp=%.1f°C crit=%.0f hasCrit=%v",
			role, s.Driver, s.Label, s.InputPath, val, crit, hasCrit)
	}

	if d.CPU.Cores <= 0 {
		t.Error("CPU.Cores should be > 0")
	}
	if d.Profile.Name == "" {
		t.Error("Profile.Name should not be empty")
	}
}

func TestChassisIsThinkPad(t *testing.T) {
	d := discover.RunDiscovery()
	// On this machine: ThinkPad P16v Gen 1 — IsThinkPad() should be true.
	t.Logf("IsThinkPad=%v family=%q", d.Chassis.IsThinkPad(), d.Chassis.Family)
}

func TestProfileThresholds_Sane(t *testing.T) {
	d := discover.RunDiscovery()
	th := d.Profile.Thresholds

	checks := []struct {
		name        string
		warn, red, black float64
	}{
		{"cpu_pct", th.CPUPct.WarnEnter, th.CPUPct.RedEnter, th.CPUPct.BlackEnter},
		{"ram_pct", th.RAMPct.WarnEnter, th.RAMPct.RedEnter, th.RAMPct.BlackEnter},
		{"cpu_temp", th.CPUTempC.WarnEnter, th.CPUTempC.RedEnter, th.CPUTempC.BlackEnter},
		{"nvme_temp", th.NVMeTempC.WarnEnter, th.NVMeTempC.RedEnter, th.NVMeTempC.BlackEnter},
	}
	for _, c := range checks {
		if !(c.warn < c.red && c.red < c.black) {
			t.Errorf("%s: thresholds not ordered warn(%v) < red(%v) < black(%v)",
				c.name, c.warn, c.red, c.black)
		}
	}
}
