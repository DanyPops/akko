// utiqa — Status Bar Operator suite for the Akko Hyprland rice.
//
// Five domain operators, each a long-running Waybar custom module daemon:
//
//	health        system vitals andon (CPU, RAM, temps, disk, GPU)
//	weather       atmospheric conditions (wttr.in, multi-vector)
//	power         power profile + battery + keyboard backlight (D-Bus)
//	connectivity  wifi signal + Thunderbolt dock (D-Bus, signal-driven)
//	environment   night light temperature (KWin D-Bus, click-to-toggle)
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
	"akko/waybar/internal/calendar"
	"akko/waybar/internal/connectivity"
	"akko/waybar/internal/kerberos"
	"akko/waybar/internal/media"
	"akko/waybar/internal/environment"
	"akko/waybar/internal/power"
	"akko/waybar/internal/vitals"
	"akko/waybar/internal/weather"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: utiqa <operator>")
		fmt.Fprintln(os.Stderr, "operators: health  weather  power  connectivity  environment  calendar  bell")
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	render := slices.Contains(os.Args[2:], "--render")

	switch os.Args[1] {
	case "health":
		dryRun := slices.Contains(os.Args[2:], "--dry-run")
		vitals.Run(ctx, dryRun)
	case "weather":
		weather.Run(ctx)
	case "power":
		power.Run(ctx)
	case "connectivity":
		connectivity.Run(ctx)
	case "environment":
		if slices.Contains(os.Args[2:], "--toggle") {
			environment.Toggle(ctx)
		} else {
			environment.Run(ctx)
		}
	case "media":
		media.Run(ctx)
	case "bell":
		bell.Run(ctx, render)
	case "kerberos":
		kerberos.Run(ctx)
	case "calendar":
		overlay := slices.Contains(os.Args[2:], "--overlay")
		initAuth := slices.Contains(os.Args[2:], "--init")
		calendar.Run(ctx, overlay, initAuth)
	default:
		fmt.Fprintf(os.Stderr, "unknown operator: %s\n", os.Args[1])
		os.Exit(1)
	}
}
