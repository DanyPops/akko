// chassis.go — reads DMI/SMBIOS to identify chassis type and vendor.
package discover

import (
	"os"
	"strconv"
	"strings"
)

// ChassisType classifies the system form factor.
type ChassisType int

const (
	ChassisUnknown ChassisType = iota
	ChassisLaptop              // SMBIOS types 8,9,10,11 (Portable,Laptop,Notebook,Sub-Notebook)
	ChassisDesktop             // types 3,4,5,6,7 (Desktop,Low-Profile,Pizza,Mini,Tower)
	ChassisServer              // types 17,23 (Rack,Blade)
)

func (c ChassisType) String() string {
	switch c {
	case ChassisLaptop:
		return "laptop"
	case ChassisDesktop:
		return "desktop"
	case ChassisServer:
		return "server"
	default:
		return "unknown"
	}
}

// ChassisInfo holds system identification from DMI.
type ChassisInfo struct {
	Type    ChassisType
	Vendor  string // e.g. "LENOVO"
	Family  string // e.g. "ThinkPad"
	Model   string // e.g. "ThinkPad P16v Gen 1"
}

// IsThinkPad returns true when Family contains "ThinkPad".
func (c ChassisInfo) IsThinkPad() bool {
	return strings.Contains(c.Family, "ThinkPad")
}

func probeChassis() ChassisInfo {
	return ChassisInfo{
		Type:   readChassisType(),
		Vendor: readDMI("sys_vendor"),
		Family: readDMI("product_family"),
		Model:  readDMI("product_name"),
	}
}

func readDMI(field string) string {
	data, err := os.ReadFile("/sys/class/dmi/id/" + field)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func readChassisType() ChassisType {
	raw := readDMI("chassis_type")
	n, err := strconv.Atoi(raw)
	if err != nil {
		return ChassisUnknown
	}
	switch n {
	case 8, 9, 10, 11: // Portable, Laptop, Notebook, Sub-Notebook
		return ChassisLaptop
	case 3, 4, 5, 6, 7: // Desktop variants
		return ChassisDesktop
	case 17, 23: // Rack, Blade
		return ChassisServer
	default:
		return ChassisUnknown
	}
}
