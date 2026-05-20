package kerberos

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

// Run is the entry point for `utiqa kerberos`.
// Emits Waybar JSON on stdout every 60s.
// Emits nothing (empty line) when no Kerberos realm is configured.
func Run(ctx context.Context, emit func(string)) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if !realmConfigured() {
		log.Info("kerberos: no realm configured — operator silent")
		return
	}

	fired := make(map[string]bool)
	poll_ := func() {
		out := poll(fired, log)
		data, _ := json.Marshal(out)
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

type waybarOutput struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class,omitempty"`
}

func poll(fired map[string]bool, log *slog.Logger) waybarOutput {
	now := time.Now()

	// Fast path: klist -s returns 0 if a valid TGT exists.
	valid := klistValid()

	if !valid {
		log.Info("kerberos: no valid TGT")
		notify("Kerberos", "kinit ticket expired — run kinit", "critical")
		fired[notifyExpired] = true
		return waybarOutput{
			Text:    icon + " expired",
			Tooltip: "No valid Kerberos ticket — click to kinit",
			Class:   "expired",
		}
	}

	// Full parse for expiry time.
	output, err := klistOutput()
	if err != nil {
		log.Warn("kerberos: klist failed", "err", err)
		return waybarOutput{Text: icon + " ?", Class: "expired"}
	}

	expiry, err := ParseExpiry(output)
	if err != nil {
		log.Warn("kerberos: parse failed", "err", err)
		return waybarOutput{Text: icon + " ?", Class: "expired"}
	}

	class := CSSClass(expiry, valid, now)
	text := FormatPill(expiry, now)
	tooltip := fmt.Sprintf("Kerberos TGT expires %s", expiry.Format("Mon 02 Jan 15:04"))

	// Fire notifications at thresholds.
	if msg, ok := ShouldNotify(expiry, now, fired); ok {
		fired[msg] = true
		urgency := "normal"
		if strings.Contains(msg, "10m") || strings.Contains(msg, "expired") {
			urgency = "critical"
		}
		notify("󰌋 Kerberos", msg, urgency)
	}

	log.Info("kerberos: polled", "expiry", expiry.Format(time.RFC3339), "class", class)
	return waybarOutput{Text: text, Tooltip: tooltip, Class: class}
}

// realmConfigured returns true if Kerberos is present on this host.
//
// FreeIPA / RHEL SSSD deployments discover the realm via DNS and SSSD
// rather than a static default_realm in krb5.conf, so we cannot rely on
// that stanza being set. Instead we check:
//   1. /etc/krb5.conf exists (Kerberos is installed)
//   2. klist binary is executable
//   3. /etc/sssd/sssd.conf exists OR /etc/krb5.conf has any [realms] section
func realmConfigured() bool {
	// klist must be on PATH
	if _, err := exec.LookPath("klist"); err != nil {
		return false
	}
	// krb5.conf must exist
	if _, err := os.Stat("/etc/krb5.conf"); err != nil {
		return false
	}
	// SSSD-managed realm (FreeIPA / RHEL)
	if _, err := os.Stat("/etc/sssd/sssd.conf"); err == nil {
		return true
	}
	// Static realm in krb5.conf
	data, _ := os.ReadFile("/etc/krb5.conf")
	return strings.Contains(string(data), "[realms]")
}

// klistValid runs klist -s (exit 0 = valid TGT exists).
func klistValid() bool {
	return exec.Command("klist", "-s").Run() == nil
}

// klistOutput returns the full stdout of klist.
func klistOutput() (string, error) {
	out, err := exec.Command("klist").Output()
	return string(out), err
}

// notify fires a non-blocking notify-send.
func notify(title, body, urgency string) {
	exec.Command("notify-send",
		"-a", "utiqa-kerberos",
		"-u", urgency,
		"-t", "8000",
		title, body,
	).Start() //nolint:errcheck
}
