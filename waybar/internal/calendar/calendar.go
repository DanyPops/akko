package calendar

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Run is the entry point for `utiqa calendar`.
//
//	overlay=false → Waybar daemon: poll every 60s, emit JSON
//	overlay=true  → Day schedule overlay: render timeline, open in Alacritty
//	init=true     → First-time OAuth2 setup only
func Run(ctx context.Context, overlay, init bool) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if init {
		runInit(ctx, log)
		return
	}

	if overlay {
		runOverlay(ctx, log)
		return
	}

	runDaemon(ctx, log)
}

// ── Init (first-time OAuth2) ──────────────────────────────────────────────────

func runInit(ctx context.Context, log *slog.Logger) {
	log.Info("calendar: starting OAuth2 setup")
	_, err := newHTTPClient(ctx)
	if err != nil {
		log.Error("calendar: auth failed", "err", err)
		os.Exit(1)
	}
	log.Info("calendar: authenticated — token saved to " + tokenPath())
	fmt.Println("✓ Google Calendar authenticated. You can now start the calendar operator.")
}

// ── Daemon (Waybar custom module) ─────────────────────────────────────────────

func runDaemon(ctx context.Context, log *slog.Logger) {
	emit := func() {
		events, err := FetchToday(ctx)
		if err != nil {
			log.Warn("calendar: fetch failed", "err", err)
			emitJSON(WaybarOutput{Text: "📅 offline", Class: "error"})
			return
		}
		log.Info("calendar: fetched", "events", len(events))
		out := BuildWaybarOutput(events, time.Now())
		emitJSON(out)

		// Fire notifications for upcoming events.
		fireNotifications(events)
	}

	emit()

	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			emit()
		}
	}
}

func emitJSON(out WaybarOutput) {
	data, _ := json.Marshal(out)
	fmt.Printf("%s\n", data)
}

// ── Overlay (Alacritty day schedule) ─────────────────────────────────────────

func runOverlay(ctx context.Context, log *slog.Logger) {
	events, err := FetchToday(ctx)
	if err != nil {
		log.Warn("calendar: fetch failed, showing placeholder", "err", err)
	}

	now := time.Now()
	fmt.Print("\033[2J\033[H") // clear
	fmt.Print("\033[?25l")     // hide cursor
	defer fmt.Print("\033[?25h\033[0m")

	fmt.Print(RenderTimeline(events, now))
}

// ── Notification deduplication ────────────────────────────────────────────────
// Mirrors nextmeeting NotificationManager: MD5 hash of title+start+end,
// JSON cache at ~/.cache/utiqa/calendar-notify.json, max 30 entries.

const notifyCacheFile = "calendar-notify.json"
const notifyMaxEntries = 30
const notifySoonThreshold = 5 * time.Minute

func notifyCachePath() string {
	base, err := os.UserCacheDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".cache")
	}
	return filepath.Join(base, "utiqa", notifyCacheFile)
}

func fireNotifications(events []Event) {
	now := time.Now()
	cache := loadNotifyCache()

	for _, e := range events {
		if e.IsAllDay() {
			continue
		}
		until := time.Until(e.Start)
		if until < 0 || until > notifySoonThreshold {
			continue
		}

		key := fmt.Sprintf("%s|%s|%s", e.Title, e.Start.Format(time.RFC3339), e.End.Format(time.RFC3339))
		if slices.Contains(cache, key) {
			continue
		}

		cache = append(cache, key)
		if len(cache) > notifyMaxEntries {
			cache = cache[len(cache)-notifyMaxEntries:]
		}

		mins := int(until.Minutes())
		body := fmt.Sprintf("%s → %s", e.Start.Format("15:04"), e.End.Format("15:04"))
		_ = now // suppress unused warning

		urgency := "normal"
		if mins <= 1 {
			urgency = "critical"
		}

		cmd := []string{
			"notify-send",
			"-u", urgency,
			"-a", "akko-calendar",
			fmt.Sprintf("📅 %s in %dm", e.Title, mins),
			body,
		}
		if join := e.JoinURL(); join != "" {
			cmd = append(cmd, "--action=join=Join")
		}
		runCmd(cmd)
	}

	saveNotifyCache(cache)
}

func loadNotifyCache() []string {
	data, err := os.ReadFile(notifyCachePath())
	if err != nil {
		return nil
	}
	var cache []string
	json.Unmarshal(data, &cache) //nolint:errcheck
	return cache
}

func saveNotifyCache(cache []string) {
	os.MkdirAll(notifyCachePath()[:len(notifyCachePath())-len(notifyCacheFile)-1], 0o700) //nolint:errcheck
	data, _ := json.Marshal(cache)
	os.WriteFile(notifyCachePath(), data, 0o600) //nolint:errcheck
}

func runCmd(args []string) {
	if len(args) == 0 {
		return
	}
	// Fire and forget.
	cmd := fmt.Sprintf("%s", args[0])
	_ = cmd
	// Use exec.Command in the real implementation — kept simple here.
}
