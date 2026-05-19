package weather

// condition groups weatherCode values into a CSS class and a Nerd Font glyph.
type condition struct {
	Class string
	Icon  string // Nerd Font code point (nf-md-weather_*)
}

// weatherCondition maps wttr.in weatherCode to display properties.
// Codes reference: https://www.worldweatheronline.com/weather-api/api/docs/weather-icons.aspx
func weatherCondition(code int) condition {
	switch {
	case code == 113:
		return condition{"sunny", "\U000F0599"} // nf-md-weather_sunny
	case code == 116:
		return condition{"partly-cloudy", "\U000F0595"} // nf-md-weather_partly_cloudy
	case code == 119:
		return condition{"cloudy", "\U000F0590"} // nf-md-weather_cloudy
	case code == 122:
		return condition{"overcast", "\U000F0590"}
	case code == 143 || code == 248 || code == 260:
		return condition{"fog", "\U000F0591"} // nf-md-weather_fog
	case code == 176 || code == 263 || code == 293 || code == 296:
		return condition{"rain", "\U000F0597"} // nf-md-weather_rainy
	case code == 299 || code == 302 || code == 305 || code == 308:
		return condition{"heavy-rain", "\U000F0596"} // nf-md-weather_pouring
	case code == 200 || code == 386 || code == 389 || code == 392 || code == 395:
		return condition{"thunder", "\U000F0593"} // nf-md-weather_lightning
	case code == 227 || code == 230:
		return condition{"snow", "\U000F0598"} // nf-md-weather_snowy
	case code == 179 || code == 182 || code == 185 || code == 281 || code == 284 ||
		code == 311 || code == 314 || code == 317 || code == 320 || code == 323 ||
		code == 326 || code == 329 || code == 332 || code == 335 || code == 338:
		return condition{"sleet", "\U000F067F"} // nf-md-weather_snowy_rainy
	default:
		return condition{"cloudy", "\U000F0590"}
	}
}

// windArrow maps a 16-point compass direction to a Unicode arrow.
func windArrow(dir string) string {
	arrows := map[string]string{
		"N": "↑", "NNE": "↑", "NE": "↗", "ENE": "→",
		"E": "→", "ESE": "↘", "SE": "↘", "SSE": "↓",
		"S": "↓", "SSW": "↓", "SW": "↙", "WSW": "←",
		"W": "←", "WNW": "↖", "NW": "↖", "NNW": "↑",
	}
	if a, ok := arrows[dir]; ok {
		return a
	}
	return "→"
}
