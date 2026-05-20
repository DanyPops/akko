// Package media is the Media Status Bar Operator.
// Wraps playerctl to surface the current track in the Waybar pill.
// Polls every 5s; emits empty text when no player is active
// (Waybar hide-empty-text removes the module entirely).
package media

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"time"
)

// PlayStatus represents the playerctl playback state.
type PlayStatus int

const (
	StatusStopped PlayStatus = iota
	StatusPaused
	StatusPlaying
)

// Track holds one poll's worth of player state.
type Track struct {
	Artist string
	Title  string
	Status PlayStatus
	Player string // playerctl --player identity
}

const (
	iconPlaying = "" // nf-fa-play
	iconPaused  = "" // nf-fa-pause
	maxPillRune = 45
)

type waybarOut struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class,omitempty"`
}

// Run is the entry point for `utiqa media`.
func Run(ctx context.Context, emit func(string)) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	poll := func() {
		tr := fetch(log)
		out := BuildOutput(tr)
		data, _ := json.Marshal(out)
		emit(string(data))
	}

	poll()
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			poll()
		}
	}
}

func fetch(log *slog.Logger) Track {
	status := playerctlOut("status")
	artist := playerctlOut("metadata", "--format", "{{artist}}")
	title := playerctlOut("metadata", "--format", "{{title}}")
	player := playerctlOut("metadata", "--format", "{{playerName}}")
	log.Info("media: polled", "status", status, "title", title)
	return ParseTrack(artist, title, status, player)
}

// ParseTrack constructs a Track from raw playerctl string output.
// Exported for tests — tests pass raw strings, no exec dependency.
func ParseTrack(artist, title, statusStr string, player ...string) Track {
	p := ""
	if len(player) > 0 {
		p = player[0]
	}
	return Track{
		Artist: strings.TrimSpace(artist),
		Title:  strings.TrimSpace(title),
		Status: parseStatus(statusStr),
		Player: p,
	}
}

func parseStatus(s string) PlayStatus {
	switch strings.TrimSpace(s) {
	case "Playing":
		return StatusPlaying
	case "Paused":
		return StatusPaused
	default:
		return StatusStopped
	}
}

// FormatPill returns the bar text for a track.
func FormatPill(tr Track) string {
	if tr.Status == StatusStopped {
		return ""
	}
	icon := iconPaused
	if tr.Status == StatusPlaying {
		icon = iconPlaying
	}
	var label string
	switch {
	case tr.Artist != "" && tr.Title != "":
		label = tr.Artist + " – " + tr.Title
	case tr.Title != "":
		label = tr.Title
	case tr.Artist != "":
		label = tr.Artist
	default:
		return ""
	}
	runes := []rune(label)
	if len(runes) > maxPillRune {
		label = string(runes[:maxPillRune-1]) + "…"
	}
	return icon + " " + label
}

// CSSClass returns the Waybar CSS class.
func CSSClass(tr Track) string {
	switch tr.Status {
	case StatusPlaying:
		return "playing"
	case StatusPaused:
		return "paused"
	default:
		return ""
	}
}

// BuildOutput constructs the full Waybar JSON output.
func BuildOutput(tr Track) waybarOut {
	text := FormatPill(tr)
	if text == "" {
		return waybarOut{}
	}
	tooltip := buildTooltip(tr)
	return waybarOut{Text: text, Tooltip: tooltip, Class: CSSClass(tr)}
}

func buildTooltip(tr Track) string {
	lines := []string{}
	if tr.Title != "" {
		lines = append(lines, "🎵  "+tr.Title)
	}
	if tr.Artist != "" {
		lines = append(lines, "👤  "+tr.Artist)
	}
	if tr.Player != "" {
		lines = append(lines, "▶   "+tr.Player)
	}
	lines = append(lines, "")
	lines = append(lines, "click · play-pause    right · next    middle · prev")
	return strings.Join(lines, "\n")
}

// Action dispatches a playerctl command. Called by the broker Node.
func Action(cmd string) error {
	var args []string
	switch cmd {
	case "play-pause":
		args = []string{"play-pause"}
	case "next":
		args = []string{"next"}
	case "prev", "previous":
		args = []string{"previous"}
	case "stop":
		args = []string{"stop"}
	default:
		return fmt.Errorf("media: unknown action %q", cmd)
	}
	return exec.Command("playerctl", args...).Run()
}

func playerctlOut(args ...string) string {
	out, err := exec.Command("playerctl", args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
