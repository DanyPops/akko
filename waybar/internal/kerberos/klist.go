// Package kerberos is the Kerberos ticket Status Bar Operator.
// Parses klist output to surface kinit expiry in the Waybar pill —
// the one enterprise gap KDE doesn't cover well either.
package kerberos

import (
	"fmt"
	"strings"
	"time"
)

// klistDateFormats are tried in order. FreeIPA / MIT Kerberos on RHEL uses
// DD/MM/YY HH:MM:SS (confirmed on dpopsuev@IPA.REDHAT.COM).
// Some older deployments use MM/DD/YY; both are tried.
var klistDateFormats = []string{
	"02/01/06 15:04:05", // DD/MM/YY — RHEL FreeIPA
	"01/02/06 15:04:05", // MM/DD/YY — MIT default on some distros
	"01/02/2006 15:04:05",
	"2006-01-02 15:04:05",
}

// ParseExpiry extracts the TGT expiry time from klist stdout.
// It looks for the line containing "krbtgt/" and parses its Expires column.
func ParseExpiry(output string) (time.Time, error) {
	for _, line := range strings.Split(output, "\n") {
		if !strings.Contains(line, "krbtgt/") {
			continue
		}
		// Format: "DD/MM/YY HH:MM:SS  DD/MM/YY HH:MM:SS  krbtgt/..."
		// Fields after trimming: [date, time, date, time, service...]
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		// Expiry is fields[2] + " " + fields[3]
		raw := fields[2] + " " + fields[3]
		for _, layout := range klistDateFormats {
			t, err := time.ParseInLocation(layout, raw, time.Local)
			if err == nil {
				return t, nil
			}
		}
		return time.Time{}, fmt.Errorf("kerberos: unrecognised date format %q in line %q", raw, line)
	}
	return time.Time{}, fmt.Errorf("kerberos: no krbtgt line found in klist output")
}
