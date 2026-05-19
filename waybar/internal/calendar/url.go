package calendar

import (
	"net/url"
	"strings"
)

// NormalizeURL returns the best join URL for a conference link.
// Mirrors nextmeeting sanitize_meeting_link():
//   - Unwrap Outlook SafeLinks
//   - Normalize Zoom /join?confno= → /j/<id>?pwd=<pwd>
//   - Strip tracking params from Meet and Jitsi
//   - Pass Teams links through unchanged (they are signed)
func NormalizeURL(raw string) string {
	if raw == "" {
		return ""
	}

	// Unwrap Outlook SafeLinks first.
	raw = unwrapSafeLink(raw)

	low := strings.ToLower(raw)
	switch {
	case strings.Contains(low, "zoom.us/") || strings.Contains(low, "zoomgov.com/"):
		return normalizeZoom(raw)
	case strings.Contains(low, "meet.google.com"):
		return normalizeMeet(raw)
	case strings.Contains(low, "meet.jit.si"):
		return normalizeJitsi(raw)
	default:
		return raw
	}
}

func unwrapSafeLink(raw string) string {
	// Outlook SafeLinks: https://*.safelinks.protection.outlook.com/?url=<encoded>
	if !strings.Contains(strings.ToLower(raw), "safelinks.protection.outlook.com") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if inner := u.Query().Get("url"); inner != "" {
		decoded, err := url.QueryUnescape(inner)
		if err == nil {
			return decoded
		}
	}
	return raw
}

func normalizeZoom(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := u.Query()

	// Convert /join?confno=<id> → /j/<id>
	if strings.Contains(u.Path, "/join") {
		if confno := q.Get("confno"); confno != "" {
			u.Path = "/j/" + confno
			q.Del("confno")
		}
	}

	// Keep only pwd / passcode tracking params.
	newQ := url.Values{}
	for _, k := range []string{"pwd", "passcode"} {
		if v := q.Get(k); v != "" {
			newQ.Set(k, v)
		}
	}
	u.RawQuery = newQ.Encode()
	u.Fragment = ""
	return u.String()
}

func normalizeMeet(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

func normalizeJitsi(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}
