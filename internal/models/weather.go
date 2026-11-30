package models

// WeatherResponse wraps weather data for API responses.
type WeatherResponse struct {
	Data map[string]any `json:"data"`
}
