package bell

import (
	"context"
	"fmt"
	"image"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ANSI colours from the Akko palette.
const (
	ansiReset   = "\033[0m"
	ansiBold    = "\033[1m"
	ansiDim     = "\033[2m"
	ansiClear   = "\033[2J\033[H"  // clear screen + cursor home
	ansiHideCur = "\033[?25l"
	ansiShowCur = "\033[?25h"

	// Blossom #d4728a — the active accent throughout the Akko rice.
	ansiBlossom = "\033[38;2;212;114;138m"
	// Sky #74a2c0 — used for the dim fade-out.
	ansiSky = "\033[38;2;116;162;192m"
)

// BlinkCount returns how many times the bell should chime for time t.
//
// Rules (the church bell pattern):
//
//	minute % 5 != 0 → 0  (silent, not a boundary)
//	minute == 0     → hour count in 12-hour clock (1-12)
//	otherwise       → minute / 5  (:05=1 :10=2 … :55=11)
func BlinkCount(t time.Time) int {
	min := t.Minute()
	if min%5 != 0 {
		return 0
	}
	if min == 0 {
		h := t.Hour() % 12
		if h == 0 {
			h = 12
		}
		return h
	}
	return min / 5
}

// RenderTime rasterises text via the system font and converts the result
// to Braille Unicode art. Returns the multi-line string ready for stdout.
// Falls back to a hand-drawn block-character renderer if the font is absent.
func RenderTime(text string) string {
	img, err := RasteriseTime(text)
	if err != nil {
		// Font not found — fall back to built-in block digits.
		return blockRender(text)
	}
	return ImageToBraille(img, ansiBlossom)
}

// Run is the entry point for `utiqa bell`.
//
//	render=false → launcher mode: check time, spawn Alacritty if needed.
//	render=true  → renderer mode: run the blink animation to stdout.
func Run(ctx context.Context, render bool) {
	if render {
		runRender(ctx)
	} else {
		runLauncher(ctx)
	}
}

// ── Launcher ─────────────────────────────────────────────────────────────────

func runLauncher(ctx context.Context) {
	t := time.Now()
	n := BlinkCount(t)
	if n == 0 {
		return
	}

	self, err := os.Executable()
	if err != nil {
		self = os.Args[0]
	}

	cmd := exec.CommandContext(ctx,
		"alacritty",
		"--config-file", AlacrittyConfigPath(),
		"--class", "akko-bell",
		"--title", "akko-bell",
		"-e", self, "bell", "--render",
	)
	// Fire and forget — the alacritty window manages its own lifetime.
	cmd.Start() //nolint:errcheck
}

// ── Renderer (runs inside Alacritty) ─────────────────────────────────────────

func runRender(ctx context.Context) {
	t := time.Now()
	n := BlinkCount(t)
	if n == 0 {
		// Started outside a boundary — just show the time once and exit.
		n = 1
	}

	text := t.Format("15:04")
	art := RenderTime(text)

	fmt.Print(ansiHideCur)
	defer fmt.Print(ansiShowCur + ansiReset)

	for i := range n {
		select {
		case <-ctx.Done():
			return
		default:
		}

		// Fade in (dim → bold).
		printFrame(art, ansiDim+ansiBlossom)
		sleep(ctx, 120*time.Millisecond)

		printFrame(art, ansiBold+ansiBlossom)
		sleep(ctx, 380*time.Millisecond)

		// Fade out (bold → sky dim).
		printFrame(art, ansiDim+ansiSky)
		sleep(ctx, 100*time.Millisecond)

		// Dark pause between blinks (except last).
		clearScreen()
		if i < n-1 {
			sleep(ctx, 280*time.Millisecond)
		}
	}

	// Brief dim echo then exit.
	printFrame(art, ansiDim+ansiBlossom)
	sleep(ctx, 300*time.Millisecond)
	clearScreen()
}

func printFrame(art, colour string) {
	fmt.Print(ansiClear + colour + art + ansiReset)
}

func clearScreen() {
	fmt.Print(ansiClear)
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// ── Block-digit fallback ──────────────────────────────────────────────────────
// Used when the TTF is not available (e.g. in tests or CI).

var blockDigits = map[rune][5]string{
	'0': {" ███ ", "█   █", "█   █", "█   █", " ███ "},
	'1': {"  █  ", " ██  ", "  █  ", "  █  ", " ███ "},
	'2': {" ███ ", "█   █", "  ██ ", " █   ", "█████"},
	'3': {"████ ", "    █", " ███ ", "    █", "████ "},
	'4': {"█   █", "█   █", "█████", "    █", "    █"},
	'5': {"█████", "█    ", "████ ", "    █", "████ "},
	'6': {" ███ ", "█    ", "████ ", "█   █", " ███ "},
	'7': {"█████", "    █", "   █ ", "  █  ", " █   "},
	'8': {" ███ ", "█   █", " ███ ", "█   █", " ███ "},
	'9': {" ███ ", "█   █", " ████", "    █", " ███ "},
	':': {"     ", "  █  ", "     ", "  █  ", "     "},
}

func blockRender(text string) string {
	rows := [5]strings.Builder{}
	for _, ch := range text {
		d, ok := blockDigits[ch]
		if !ok {
			d = [5]string{"     ", "     ", "     ", "     ", "     "}
		}
		for i := range 5 {
			rows[i].WriteString(d[i])
			rows[i].WriteString("  ")
		}
	}
	var sb strings.Builder
	for _, r := range rows {
		sb.WriteString(ansiBlossom + ansiBold + r.String() + ansiReset + "\n")
	}
	return sb.String()
}

// imageToPreview is a test helper exposing the rasterised image dimensions.
func imageToPreview(img *image.Gray) (w, h int) {
	b := img.Bounds()
	return b.Max.X - b.Min.X, b.Max.Y - b.Min.Y
}
