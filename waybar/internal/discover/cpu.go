// cpu.go — identifies CPU vendor and core count from /proc/cpuinfo.
package discover

import (
	"bufio"
	"os"
	"runtime"
	"strings"
)

// CPUVendor identifies the CPU manufacturer.
type CPUVendor string

const (
	VendorAMD     CPUVendor = "amd"
	VendorIntel   CPUVendor = "intel"
	VendorUnknown CPUVendor = "unknown"
)

// CPUInfo holds processor identification.
type CPUInfo struct {
	Vendor CPUVendor
	Model  string // e.g. "AMD Ryzen 9 PRO 7940HS"
	Cores  int    // logical CPU count
}

func probeCPU() CPUInfo {
	info := CPUInfo{
		Vendor: VendorUnknown,
		Cores:  runtime.NumCPU(),
	}

	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return info
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)

		switch k {
		case "vendor_id":
			switch {
			case strings.Contains(v, "AMD"):
				info.Vendor = VendorAMD
			case strings.Contains(v, "Intel"):
				info.Vendor = VendorIntel
			}
		case "model name":
			if info.Model == "" {
				info.Model = v
			}
		}
		// Stop after first processor entry — all we need for profiling.
		if info.Vendor != VendorUnknown && info.Model != "" {
			break
		}
	}
	return info
}
