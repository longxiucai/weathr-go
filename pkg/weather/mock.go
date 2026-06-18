package weather

import (
	"math/rand"
	"time"

	"github.com/longxiucai/weathr-go/pkg/types"
)

type MockProvider struct {
	conditions []types.WeatherCondition
}

func NewMockProvider() *MockProvider {
	return &MockProvider{
		conditions: types.AllWeatherConditions,
	}
}

func (p *MockProvider) GetCurrentWeather(location *types.WeatherLocation, units *types.WeatherUnits) (*types.WeatherData, error) {
	condition := p.conditions[rand.Intn(len(p.conditions))]

	temp := 5 + rand.Float64()*30
	precip := 0.0
	if condition.IsRaining() {
		precip = 0.5 + rand.Float64()*10
	} else if condition.IsSnowing() {
		precip = 1 + rand.Float64()*5
	}

	windSpeed := 5 + rand.Float64()*40
	windDir := rand.Float64() * 360

	now := time.Now()
	isDay := now.Hour() >= 6 && now.Hour() < 18

	return &types.WeatherData{
		Condition:     condition,
		Temperature:   temp,
		Precipitation: precip,
		WindSpeed:     windSpeed,
		WindDirection: windDir,
		Sun:           types.NewCelestialEvents(isDay),
		MoonPhase:     nil,
		Timestamp:     now.Format("2006-01-02T15:04"),
		Attribution:   "Mock weather data for testing",
	}, nil
}
