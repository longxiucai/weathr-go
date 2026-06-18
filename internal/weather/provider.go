package weather

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/longxiucai/weathr-go/internal/types"
)

type WeatherProvider interface {
	GetCurrentWeather(location *types.WeatherLocation, units *types.WeatherUnits) (*types.WeatherData, error)
}

type OpenMeteoProvider struct{}

func NewOpenMeteoProvider() *OpenMeteoProvider {
	return &OpenMeteoProvider{}
}

type openMeteoResponse struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Current   struct {
		Temperature   float64 `json:"temperature_2m"`
		Precipitation float64 `json:"precipitation"`
		WindSpeed     float64 `json:"windspeed_10m"`
		WindDirection float64 `json:"winddirection_10m"`
		WeatherCode   int     `json:"weathercode"`
		Time          string  `json:"time"`
	} `json:"current"`
	Hourly struct {
		Time        []string  `json:"time"`
		Temperature []float64 `json:"temperature_2m"`
		WeatherCode []int     `json:"weathercode"`
	} `json:"hourly"`
	Daily struct {
		Time    []string `json:"time"`
		Sunrise []string `json:"sunrise"`
		Sunset  []string `json:"sunset"`
	} `json:"daily"`
}

func (p *OpenMeteoProvider) GetCurrentWeather(location *types.WeatherLocation, units *types.WeatherUnits) (*types.WeatherData, error) {
	baseURL := "https://api.open-meteo.com/v1/forecast"

	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%f", location.Latitude))
	params.Set("longitude", fmt.Sprintf("%f", location.Longitude))
	params.Set("current", "temperature_2m,precipitation,windspeed_10m,winddirection_10m,weathercode")
	params.Set("hourly", "temperature_2m,weathercode")
	params.Add("daily", "sunrise")
	params.Add("daily", "sunset")
	params.Set("timezone", "auto")

	if units.Temperature == types.Fahrenheit {
		params.Set("temperature_unit", "fahrenheit")
	} else {
		params.Set("temperature_unit", "celsius")
	}

	switch units.WindSpeed {
	case types.Mph:
		params.Set("windspeed_unit", "mph")
	case types.Kn:
		params.Set("windspeed_unit", "kn")
	case types.Ms:
		params.Set("windspeed_unit", "ms")
	default:
		params.Set("windspeed_unit", "kmh")
	}

	if units.Precipitation == types.Inch {
		params.Set("precipitation_unit", "inch")
	} else {
		params.Set("precipitation_unit", "mm")
	}

	url := baseURL + "?" + params.Encode()

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, &WeatherError{Kind: "Network", Message: fmt.Sprintf("Failed to fetch weather: %v", err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &WeatherError{Kind: "Network", Message: fmt.Sprintf("API returned status %d: %s", resp.StatusCode, string(body))}
	}

	var data openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, &WeatherError{Kind: "Parse", Message: fmt.Sprintf("Failed to parse response: %v", err)}
	}

	return normalizeOpenMeteoResponse(&data), nil
}

func normalizeOpenMeteoResponse(data *openMeteoResponse) *types.WeatherData {
	condition := weatherCodeToCondition(data.Current.WeatherCode)

	isDay := isDaytime(data)
	return &types.WeatherData{
		Condition:     condition,
		Temperature:   data.Current.Temperature,
		Precipitation: data.Current.Precipitation,
		WindSpeed:     data.Current.WindSpeed,
		WindDirection: data.Current.WindDirection,
		Sun:           types.NewCelestialEvents(isDay),
		MoonPhase:     nil,
		Timestamp:     data.Current.Time,
		Attribution:   "Weather data by Open-Meteo.com",
	}
}

func weatherCodeToCondition(code int) types.WeatherCondition {
	switch code {
	case 0:
		return types.Clear
	case 1, 2, 3:
		return types.PartlyCloudy
	case 45, 48:
		return types.Fog
	case 51, 53, 55:
		return types.Drizzle
	case 56, 57:
		return types.FreezingRain
	case 61, 63, 65:
		return types.Rain
	case 66, 67:
		return types.FreezingRain
	case 71, 73, 75:
		return types.Snow
	case 77:
		return types.SnowGrains
	case 80, 81, 82:
		return types.RainShowers
	case 85, 86:
		return types.SnowShowers
	case 95:
		return types.Thunderstorm
	case 96, 99:
		return types.ThunderstormHail
	default:
		return types.Clear
	}
}

func isDaytime(data *openMeteoResponse) bool {
	if len(data.Daily.Sunrise) == 0 || len(data.Daily.Sunset) == 0 {
		return true
	}

	sunrise := parseTime(data.Daily.Sunrise[0])
	sunset := parseTime(data.Daily.Sunset[0])
	current := parseTime(data.Current.Time)

	if sunrise == nil || sunset == nil || current == nil {
		return true
	}

	return current.After(*sunrise) && current.Before(*sunset)
}

func parseTime(timeStr string) *time.Time {
	t, err := time.Parse("2006-01-02T15:04", timeStr)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05", timeStr)
		if err != nil {
			t, err = time.Parse("2006-01-02T15:04-07:00", timeStr)
			if err != nil {
				t, err = time.Parse("2006-01-02T15:04:05-07:00", timeStr)
				if err != nil {
					return nil
				}
			}
		}
	}
	return &t
}

type WeatherError struct {
	Kind    string
	Message string
}

func (e *WeatherError) Error() string {
	return fmt.Sprintf("%s: %s", e.Kind, e.Message)
}

func (e *WeatherError) UserFriendlyMessage() string {
	switch e.Kind {
	case "Network":
		return fmt.Sprintf("Network error: %s", e.Message)
	case "Parse":
		return fmt.Sprintf("Failed to parse weather data: %s", e.Message)
	default:
		return e.Message
	}
}
