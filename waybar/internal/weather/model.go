// Package weather fetches atmospheric conditions from wttr.in and renders
// them as a Waybar JSON output with a Nerd Font condition icon, per-vector
// block bars, and a Pango multi-pillar tooltip.
package weather

// response is the wttr.in ?format=j1 JSON envelope.
type response struct {
	CurrentCondition []currentCondition `json:"current_condition"`
	Weather          []day              `json:"weather"`
	NearestArea      []nearestArea      `json:"nearest_area"`
}

type currentCondition struct {
	TempC          string        `json:"temp_C"`
	FeelsLikeC     string        `json:"FeelsLikeC"`
	Humidity       string        `json:"humidity"`
	WindspeedKmph  string        `json:"windspeedKmph"`
	Winddir16Point string        `json:"winddir16Point"`
	CloudCover     string        `json:"cloudcover"`
	UVIndex        string        `json:"uvIndex"`
	PrecipMM       string        `json:"precipMM"`
	Visibility     string        `json:"visibility"`
	Pressure       string        `json:"pressure"`
	WeatherCode    string        `json:"weatherCode"`
	WeatherDesc    []description `json:"weatherDesc"`
}

type description struct {
	Value string `json:"value"`
}

type day struct {
	Astronomy []astronomy `json:"astronomy"`
}

type astronomy struct {
	Sunrise string `json:"sunrise"`
	Sunset  string `json:"sunset"`
}

type nearestArea struct {
	AreaName []description `json:"areaName"`
	Country  []description `json:"country"`
}

// Reading is the parsed, typed form of a wttr.in snapshot.
type Reading struct {
	TempC          float64
	FeelsLikeC     float64
	HumidityPct    float64
	WindKmph       float64
	WindDir        string
	CloudPct       float64
	UVIndex        float64
	PrecipMM       float64
	VisibilityKm   float64
	WeatherCode    int
	WeatherDesc    string
	Sunrise        string
	Sunset         string
	City           string
}
