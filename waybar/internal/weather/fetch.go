package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	wttrURL        = "https://wttr.in/?format=j1"
	fetchTimeout   = 8 * time.Second
)

// Fetch retrieves a fresh Reading from wttr.in.
// Returns an error when the network is unavailable — callers use the cached result.
func Fetch(ctx context.Context) (Reading, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wttrURL, nil)
	if err != nil {
		return Reading{}, err
	}
	req.Header.Set("User-Agent", "utiqa/1.0 (waybar weather widget)")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Reading{}, fmt.Errorf("wttr.in fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Reading{}, fmt.Errorf("wttr.in: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Reading{}, fmt.Errorf("wttr.in read: %w", err)
	}

	return parse(body)
}

func parse(data []byte) (Reading, error) {
	var r response
	if err := json.Unmarshal(data, &r); err != nil {
		return Reading{}, fmt.Errorf("wttr.in parse: %w", err)
	}
	if len(r.CurrentCondition) == 0 {
		return Reading{}, fmt.Errorf("wttr.in: empty current_condition")
	}

	c := r.CurrentCondition[0]
	rd := Reading{
		TempC:       parseFloat(c.TempC),
		FeelsLikeC:  parseFloat(c.FeelsLikeC),
		HumidityPct: parseFloat(c.Humidity),
		WindKmph:    parseFloat(c.WindspeedKmph),
		WindDir:     c.Winddir16Point,
		CloudPct:    parseFloat(c.CloudCover),
		UVIndex:     parseFloat(c.UVIndex),
		PrecipMM:    parseFloat(c.PrecipMM),
		VisibilityKm: parseFloat(c.Visibility),
		WeatherCode: int(parseFloat(c.WeatherCode)),
	}
	if len(c.WeatherDesc) > 0 {
		rd.WeatherDesc = c.WeatherDesc[0].Value
	}
	if len(r.Weather) > 0 && len(r.Weather[0].Astronomy) > 0 {
		a := r.Weather[0].Astronomy[0]
		rd.Sunrise = a.Sunrise
		rd.Sunset = a.Sunset
	}
	if len(r.NearestArea) > 0 {
		parts := []string{}
		if len(r.NearestArea[0].AreaName) > 0 {
			parts = append(parts, r.NearestArea[0].AreaName[0].Value)
		}
		if len(r.NearestArea[0].Country) > 0 {
			parts = append(parts, r.NearestArea[0].Country[0].Value)
		}
		rd.City = strings.Join(parts, ", ")
	}
	return rd, nil
}

func parseFloat(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}
