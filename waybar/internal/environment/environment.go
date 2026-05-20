// Package environment is the Environment Status Bar Operator.
//
// v2: Manages hyprsunset (Hyprland colour temperature daemon) instead of
// the KWin NightLight D-Bus service. Poll-based (60s). Time-aware schedule.
//
// Auto-schedule: 18:00–07:00 → start hyprsunset at nightTemp.
// User override: on-click (Waybar config) runs `utiqa environment --toggle`,
// which creates/removes ~/.cache/akko-bar/env-override to flip the behaviour.
package environment

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	nightTemp uint32 = 3500
	dayTemp   uint32 = 6500

	overrideFile = "env-override"
)

// cacheDir returns $XDG_CACHE_HOME/utiqa (defaults to ~/.cache/utiqa).
func cacheDir() string {
	base, err := os.UserCacheDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".cache")
	}
	return filepath.Join(base, "utiqa")
}

func overridePath() string { return filepath.Join(cacheDir(), overrideFile) }

// Run is the entry point for `utiqa environment`.
// Emits Waybar JSON via emit on every poll cycle.
func Run(ctx context.Context, emit func(string)) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	os.MkdirAll(cacheDir(), 0o700) //nolint:errcheck

	poll_ := func() {
		s := poll(log)
		data, _ := json.Marshal(BuildOutput(s))
		emit(string(data))
	}

	poll_()
	tick := time.NewTicker(60 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			poll_()
		}
	}
}

// Toggle flips the override file and immediately reconciles hyprsunset.
// Called by `utiqa environment --toggle` and by the broker Action("toggle").
func Toggle(_ context.Context) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	os.MkdirAll(cacheDir(), 0o700) //nolint:errcheck
	if overrideActive() {
		os.Remove(overridePath()) //nolint:errcheck
		log.Info("environment: override cleared")
	} else {
		os.WriteFile(overridePath(), []byte("1"), 0o600) //nolint:errcheck
		log.Info("environment: override set")
	}
	reconcile(poll(log), log)
}

// ResetOverride removes the override file, returning to the auto-schedule.
func ResetOverride() {
	os.Remove(overridePath()) //nolint:errcheck
}

// poll reads hyprsunset process state + schedule + override.
func poll(log *slog.Logger) State {
	now := time.Now()
	inSched := IsNightWindow(now)
	overridden := overrideActive()

	active, tempK, args := hyprsunsetState()
	if args != "" {
		tempK = ParseTempFromArgs(args)
	}

	want := inSched != overridden // XOR: schedule flips on override
	reconcile(State{Active: active, TempK: tempK, Overridden: overridden, InSchedule: inSched}, log)

	active2, tempK2, args2 := hyprsunsetState()
	if args2 != "" {
		tempK2 = ParseTempFromArgs(args2)
	}
	if !active2 {
		tempK2 = dayTemp
	}

	_ = want
	return State{
		Active:     active2,
		TempK:      tempK2,
		Overridden: overridden,
		InSchedule: inSched,
	}
}

// reconcile starts or stops hyprsunset to match desired state.
func reconcile(s State, log *slog.Logger) {
	want := s.InSchedule != s.Overridden
	if want && !s.Active {
		log.Info("environment: starting hyprsunset", "temp", nightTemp)
		exec.Command("hyprsunset", "-t", fmt.Sprintf("%d", nightTemp)).Start() //nolint:errcheck
	} else if !want && s.Active {
		log.Info("environment: stopping hyprsunset")
		exec.Command("pkill", "-x", "hyprsunset").Run() //nolint:errcheck
	}
}

// hyprsunsetState returns running status, default temp, and process cmdline.
func hyprsunsetState() (active bool, tempK uint32, args string) {
	out, err := exec.Command("pgrep", "-ax", "hyprsunset").Output()
	if err != nil {
		return false, dayTemp, ""
	}
	line := strings.TrimSpace(string(out))
	if line == "" {
		return false, dayTemp, ""
	}
	// pgrep -ax output: "<pid> hyprsunset -t 3500"
	parts := strings.SplitN(line, " ", 2)
	if len(parts) == 2 {
		return true, nightTemp, parts[1]
	}
	return true, nightTemp, ""
}

// overrideActive returns true if the user override file exists.
func overrideActive() bool {
	_, err := os.Stat(overridePath())
	return err == nil
}
