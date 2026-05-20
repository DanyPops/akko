// utiqa — Status Bar Operator suite for the Akko Hyprland rice.
//
// Run modes:
//   utiqa broker               — unified D-Bus daemon (net.utiqa), all operators as goroutines
//   utiqa pipe <operator>      — subscribe to broker via D-Bus, stream JSON to stdout (Waybar exec)
//   utiqa <operator>           — standalone operator (legacy/debug, writes to stdout directly)
//
// cmd/utiqa is the Crown: it classifies the subcommand and routes
// to the correct operator. It does not compute, transform, or hold state.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"syscall"

	"akko/waybar/internal/bell"
	"akko/waybar/internal/broker"
	"akko/waybar/internal/calendar"
	"akko/waybar/internal/connectivity"
	"akko/waybar/internal/environment"
	"akko/waybar/internal/kerberos"
	"akko/waybar/internal/media"
	"akko/waybar/internal/power"
	"akko/waybar/internal/vitals"
	"akko/waybar/internal/weather"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: utiqa <operator>")
		fmt.Fprintln(os.Stderr, "operators: broker  pipe  health  weather  power  connectivity  environment  kerberos  media  calendar  bell")
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	stdout := broker.StdoutEmitter()
	render := slices.Contains(os.Args[2:], "--render")

	switch os.Args[1] {

	// ── Broker mode: all operators as goroutines + net.utiqa D-Bus service ─
	case "broker":
		nodes := buildNodes()
		if err := broker.Run(ctx, nodes); err != nil {
			fmt.Fprintln(os.Stderr, "broker:", err)
			os.Exit(1)
		}

	// ── Pipe mode: D-Bus subscriber → stdout JSON for Waybar exec ───────────
	case "pipe":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: utiqa pipe <operator>")
			os.Exit(1)
		}
		if err := broker.RunPipe(ctx, os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, "pipe:", err)
			os.Exit(1)
		}

	// ── Standalone operators (legacy/debug — write directly to stdout) ──────
	case "health":
		dryRun := slices.Contains(os.Args[2:], "--dry-run")
		vitals.Run(ctx, dryRun)
	case "weather":
		weather.Run(ctx, stdout)
	case "power":
		power.Run(ctx, stdout)
	case "connectivity":
		connectivity.Run(ctx, stdout)
	case "environment":
		if slices.Contains(os.Args[2:], "--toggle") {
			environment.Toggle(ctx)
		} else {
			environment.Run(ctx, stdout)
		}
	case "kerberos":
		kerberos.Run(ctx, stdout)
	case "media":
		media.Run(ctx, stdout)
	case "bell":
		bell.Run(ctx, render)
	case "calendar":
		overlay := slices.Contains(os.Args[2:], "--overlay")
		initAuth := slices.Contains(os.Args[2:], "--init")
		calendar.Run(ctx, overlay, initAuth)
	default:
		fmt.Fprintf(os.Stderr, "unknown operator: %s\n", os.Args[1])
		os.Exit(1)
	}
}
