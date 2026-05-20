package kerberos

import (
	"fmt"
	"time"
)

const (
	// icon is the Nerd Font key glyph (󰌋 = nf-md-key_variant).
	icon = "󰌋"

	// soonThreshold: blossom pulse below this.
	soonThreshold = 30 * time.Minute

	// Notify dedup keys — also used as notification message bodies.
	notifyAt30m   = "kinit expires in 30m"
	notifyAt10m   = "kinit expires in 10m"
	notifyExpired  = "kinit ticket expired"

	// CSS classes — constants prevent typos across kerberos.go and tests.
	classExpired = "expired"
	classSoon    = "soon"
)

// CSSClass returns the Waybar CSS class for the current ticket state.
//   - "expired" — no valid ticket or expiry in the past
//   - "soon"    — ≤ 30 min remaining
//   - ""        — healthy, > 30 min remaining
func CSSClass(expiry time.Time, valid bool, now time.Time) string {
	if !valid || expiry.IsZero() || !now.Before(expiry) {
		return classExpired
	}
	if expiry.Sub(now) <= soonThreshold {
		return classSoon
	}
	return ""
}

// FormatPill returns the bar text: icon + countdown.
//   - expired            → "󰌋 expired"
//   - < 60 min           → "󰌋 25m"
//   - ≥ 60 min           → "󰌋 10H00"
func FormatPill(expiry, now time.Time) string {
	remaining := expiry.Sub(now)
	if remaining <= 0 {
		return icon + " expired"
	}
	if remaining < 60*time.Minute {
		return fmt.Sprintf("%s %dm", icon, int(remaining.Minutes()))
	}
	h := int(remaining.Hours())
	m := int(remaining.Minutes()) % 60
	return fmt.Sprintf("%s %dH%02d", icon, h, m)
}

// ShouldNotify returns a notification message and true if a threshold
// has just been crossed. fired is a caller-managed dedup map (key → sent).
func ShouldNotify(expiry, now time.Time, fired map[string]bool) (string, bool) {
	remaining := expiry.Sub(now)

	thresholds := []struct {
		window time.Duration
		msg    string
	}{
		{30*time.Minute + 59*time.Second, notifyAt30m},
		{10*time.Minute + 59*time.Second, notifyAt10m},
	}

	for _, th := range thresholds {
		if remaining <= th.window && remaining > th.window-time.Minute {
			if !fired[th.msg] {
				return th.msg, true
			}
		}
	}

	if remaining <= 0 && !fired[notifyExpired] {
		return notifyExpired, true
	}

	return "", false
}
