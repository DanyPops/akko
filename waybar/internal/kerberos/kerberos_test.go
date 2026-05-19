package kerberos_test

import (
	"testing"
	"time"

	"akko/waybar/internal/kerberos"
)

// ── klist output parsing ───────────────────────────────────────────────────

// Real output from dpopsuev@IPA.REDHAT.COM — DD/MM/YY HH:MM:SS format.
const klistRealOutput = `Ticket cache: KCM:4217278:90176
Default principal: dpopsuev@IPA.REDHAT.COM

Valid starting     Expires            Service principal
19/05/26 23:44:11  20/05/26 09:44:11  krbtgt/IPA.REDHAT.COM@IPA.REDHAT.COM
	renew until 26/05/26 23:44:01
`

const klistNoTicket = `klist: Credentials cache 'KCM:1000' not found
`

const klistExpired = `Ticket cache: KCM:1000
Default principal: user@EXAMPLE.COM

Valid starting     Expires            Service principal
19/05/26 08:00:00  19/05/26 18:00:00  krbtgt/EXAMPLE.COM@EXAMPLE.COM
`

const klistMultipleTickets = `Ticket cache: FILE:/tmp/krb5cc_1000
Default principal: user@CORP.EXAMPLE.COM

Valid starting     Expires            Service principal
19/05/26 09:00:00  19/05/26 19:00:00  krbtgt/CORP.EXAMPLE.COM@CORP.EXAMPLE.COM
19/05/26 09:00:00  19/05/26 19:00:00  host/server.corp.example.com@CORP.EXAMPLE.COM
`

func TestParseExpiry_RealOutput(t *testing.T) {
	// Given real klist output from IPA.REDHAT.COM
	// When parsed
	// Then expiry matches the Expires column on the krbtgt line
	exp, err := kerberos.ParseExpiry(klistRealOutput)
	if err != nil {
		t.Fatalf("ParseExpiry: %v", err)
	}
	want := time.Date(2026, 5, 20, 9, 44, 11, 0, time.Local)
	if !exp.Equal(want) {
		t.Errorf("expiry: got %v, want %v", exp, want)
	}
}

func TestParseExpiry_NoTicket(t *testing.T) {
	// Given klist output indicating no credentials cache
	// When parsed
	// Then error is returned
	_, err := kerberos.ParseExpiry(klistNoTicket)
	if err == nil {
		t.Error("expected error for no-ticket output, got nil")
	}
}

func TestParseExpiry_MultipleTickets(t *testing.T) {
	// Given a cache with multiple tickets
	// When parsed
	// Then the krbtgt line expiry is returned (not a service ticket)
	exp, err := kerberos.ParseExpiry(klistMultipleTickets)
	if err != nil {
		t.Fatalf("ParseExpiry: %v", err)
	}
	want := time.Date(2026, 5, 19, 19, 0, 0, 0, time.Local)
	if !exp.Equal(want) {
		t.Errorf("expiry: got %v, want %v", exp, want)
	}
}

// ── CSS class ──────────────────────────────────────────────────────────────

func TestCSSClass(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name   string
		expiry time.Time
		valid  bool
		want   string
	}{
		{"no ticket", time.Time{}, false, "expired"},
		{"expired ticket", now.Add(-time.Minute), true, "expired"},
		{"31 min left", now.Add(31 * time.Minute), true, ""},
		{"30 min left", now.Add(30 * time.Minute), true, "soon"},
		{"5 min left", now.Add(5 * time.Minute), true, "soon"},
		{"1 min left", now.Add(time.Minute), true, "soon"},
	}
	for _, c := range cases {
		got := kerberos.CSSClass(c.expiry, c.valid, now)
		if got != c.want {
			t.Errorf("%s: CSSClass()=%q want %q", c.name, got, c.want)
		}
	}
}

// ── Waybar text formatting ─────────────────────────────────────────────────

func TestFormatPill_HoursAway(t *testing.T) {
	// Given expiry 10h from now
	// When formatted
	// Then shows "KRB 10H00"
	now := time.Date(2026, 5, 19, 8, 0, 0, 0, time.Local)
	exp := time.Date(2026, 5, 19, 18, 0, 0, 0, time.Local)
	got := kerberos.FormatPill(exp, now)
	if got != "󰌋 10H00" {
		t.Errorf("FormatPill: got %q, want %q", got, "󰌋 10H00")
	}
}

func TestFormatPill_MinutesAway(t *testing.T) {
	// Given expiry 25 min from now
	// When formatted
	// Then shows "KRB 25m"
	now := time.Now()
	exp := now.Add(25 * time.Minute)
	got := kerberos.FormatPill(exp, now)
	if got != "󰌋 25m" {
		t.Errorf("FormatPill: got %q, want %q", got, "󰌋 25m")
	}
}

func TestFormatPill_Expired(t *testing.T) {
	now := time.Now()
	exp := now.Add(-time.Minute)
	got := kerberos.FormatPill(exp, now)
	if got != "󰌋 expired" {
		t.Errorf("FormatPill: got %q, want %q", got, "󰌋 expired")
	}
}

func TestFormatPill_OvernightExpiry(t *testing.T) {
	// Given expiry tomorrow (> 24h away shown as hours, not countdown)
	now := time.Date(2026, 5, 19, 23, 44, 11, 0, time.Local)
	exp := time.Date(2026, 5, 20, 9, 44, 11, 0, time.Local)
	got := kerberos.FormatPill(exp, now)
	if got != "󰌋 10H00" {
		t.Errorf("FormatPill: got %q, want %q", got, "󰌋 10H00")
	}
}

// ── Notify thresholds ──────────────────────────────────────────────────────

func TestShouldNotify(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name    string
		until   time.Duration
		want    bool
		wantMsg string
	}{
		{"31m away — no notify", 31 * time.Minute, false, ""},
		{"30m away — notify", 30 * time.Minute, true, "kinit expires in 30m"},
		{"29m away — no notify (already fired)", 29 * time.Minute, false, ""},
		{"10m away — notify", 10 * time.Minute, true, "kinit expires in 10m"},
		{"9m away — no notify", 9 * time.Minute, false, ""},
		{"0 — notify expired", 0, true, "kinit ticket expired"},
	}
	fired := make(map[string]bool)
	for _, c := range cases {
		exp := now.Add(c.until)
		msg, ok := kerberos.ShouldNotify(exp, now, fired)
		if ok != c.want {
			t.Errorf("%s: ShouldNotify()=%v want %v", c.name, ok, c.want)
		}
		if ok && msg != c.wantMsg {
			t.Errorf("%s: msg=%q want %q", c.name, msg, c.wantMsg)
		}
		if ok {
			fired[msg] = true
		}
	}
}
