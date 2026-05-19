package connectivity

import (
	"fmt"

	"akko/waybar/internal/bar"
)

// Kind is the type of active network connection.
type Kind int

const (
	KindNone     Kind = iota
	KindWifi
	KindEthernet
)

// State holds the observed connectivity domain snapshot.
type State struct {
	Kind      Kind
	SSID      string // wifi only
	Ifname    string // ethernet only
	SignalPct int    // 0-100, wifi only
	IP        string
	Metered   bool
	DockName  string // non-empty when Thunderbolt dock present
}

type waybarOut struct {
	Text       string `json:"text"`
	Tooltip    string `json:"tooltip"`
	Class      string `json:"class"`
	Percentage int    `json:"percentage"`
}

// BuildOutput converts a State into Waybar JSON fields.
func BuildOutput(s State) waybarOut {
	switch s.Kind {
	case KindWifi:
		return buildWifi(s)
	case KindEthernet:
		return buildEthernet(s)
	default:
		return waybarOut{Text: "", Class: "disconnected"}
	}
}

func buildWifi(s State) waybarOut {
	block := bar.PctBlock(s.SignalPct)
	text := fmt.Sprintf("%s %s", block, s.SSID)

	class := "wifi"
	if s.Metered {
		class = "wifi metered"
	}

	tooltip := fmt.Sprintf("%s\n%d%%  signal\n%s", s.SSID, s.SignalPct, s.IP)
	if s.DockName != "" {
		tooltip += fmt.Sprintf("\n\n\U000F049E  %s", s.DockName) // nf-md-dock_window
	}
	if s.Metered {
		tooltip += "\n" + bar.Span(bar.Gold, "⚠ metered connection")
	}

	return waybarOut{
		Text:       text,
		Tooltip:    tooltip,
		Class:      class,
		Percentage: s.SignalPct,
	}
}

func buildEthernet(s State) waybarOut {
	tooltip := fmt.Sprintf("Ethernet  %s\n%s", s.Ifname, s.IP)
	if s.DockName != "" {
		tooltip += fmt.Sprintf("\n\n\U000F049E  %s", s.DockName)
	}
	return waybarOut{
		Text:    "▪ " + s.Ifname,
		Tooltip: tooltip,
		Class:   "ethernet",
	}
}
