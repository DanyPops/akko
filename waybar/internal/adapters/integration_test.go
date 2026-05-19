package adapters_test

import (
	"context"
	"fmt"
	"testing"

	"akko/waybar/internal/adapters"
	"akko/waybar/internal/discover"
)

func TestIntegration_LiveRegistry(t *testing.T) {
	d := discover.RunDiscovery()
	t.Logf("Profile=%s chassis=%s cpu=%s", d.Profile.Name, d.Chassis.Type, d.CPU.Vendor)

	all := []adapters.Adapter{
		adapters.NewProcFsAdapter(),
		adapters.NewHwmonAdapter(d.Sensors),
		adapters.NewDrmSysfsAdapter(),
		adapters.NewStatfsAdapter("/"),
		adapters.NewThinkPadAdapter(),
		adapters.NewSensorsAdapter(),
		adapters.NewRocmSmiAdapter(),
		adapters.NewUpowerAdapter(),
	}

	reg := adapters.NewRegistry(all, nil)
	for m, a := range reg.ResolvedNames() {
		t.Logf("  %-20s → %s", m, a)
	}

	// Prime CPU delta then fetch real values.
	reg.FetchAll(context.Background())
	vals := reg.FetchAll(context.Background())

	for m, v := range vals {
		t.Logf("  %-20s = %.2f", m, v)
		if v < 0 {
			t.Errorf("metric %s has negative value: %f", m, v)
		}
	}
	fmt.Println() // separator in verbose output
}
