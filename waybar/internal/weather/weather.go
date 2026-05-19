// Package weather is the Weather Status Bar Operator.
// Observes atmospheric conditions from wttr.in every 30 minutes.
// Reconciles into a Waybar pill: Nerd Font condition icon + compact
// per-vector block bars. Tooltip shows a full Pango pillar breakdown.
// Gates fetches when the network is metered (NetworkManager).
package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const refreshInterval = 30 * time.Minute

// isMetered returns true when NetworkManager reports a metered connection.
// Blocks weather fetches to avoid burning mobile data.
func isMetered() bool {
	out, err := exec.Command("nmcli", "-t", "-f", "GENERAL.METERED", "dev", "show").Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "GENERAL.METERED:") {
			// Values: yes, no, unknown, yes (guessed), no (guessed)
			return strings.Contains(strings.ToLower(line), "yes")
		}
	}
	return false
}

// Run is the entry point for `utiqa weather`. Blocks until ctx is cancelled.
func Run(ctx context.Context) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// Signal 2 (SIGRTMIN+2) triggers a forced refresh from Waybar.
	forceCh := make(chan struct{}, 1)
	sigCh := make(chan os.Signal, 1)
	sigRTMIN := syscall.Signal(34) // SIGRTMIN on Linux
	signal.Notify(sigCh, sigRTMIN+2)
	go func() {
		for range sigCh {
			select {
			case forceCh <- struct{}{}:
			default:
			}
		}
	}()

	var cached *Reading
	refresh := func() {
		r, err := Fetch(ctx)
		if err != nil {
			log.Warn("weather: fetch failed", "err", err)
			if cached != nil {
				emit(staleOutput(*cached))
			} else {
				emitUnavailable()
			}
			return
		}
		log.Info("weather: fetched", "city", r.City, "temp_c", r.TempC, "code", r.WeatherCode)
		cached = &r
		emit(buildOutput(r))
	}

	refresh()

	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if isMetered() {
				log.Info("weather: metered connection — skipping fetch")
				if cached != nil {
					emit(staleOutput(*cached))
				}
			} else {
				refresh()
			}
		case <-forceCh:
			log.Info("weather: force refresh requested")
			refresh()
		}
	}
}

// waybarOut is the JSON envelope Waybar reads from a custom module.
type waybarOut struct {
	Text       string `json:"text"`
	Tooltip    string `json:"tooltip"`
	Class      string `json:"class"`
	Percentage int    `json:"percentage"`
}

func emit(out waybarOut) {
	data, _ := json.Marshal(out)
	fmt.Printf("%s\n", data)
}

func emitUnavailable() {
	emit(waybarOut{Text: "? weather", Class: "unavailable"})
}

func staleOutput(r Reading) waybarOut {
	out := buildOutput(r)
	out.Class = "stale"
	return out
}
