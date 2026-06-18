package weather

import (
    "sync"
    "time"

    "github.com/longxiucai/weathr-go/internal/types"
)

func ImperialUnits() types.WeatherUnits {
    return types.WeatherUnits{
        Temperature:   types.Fahrenheit,
        WindSpeed:     types.Mph,
        Precipitation: types.Inch,
    }
}

func MetricUnits() types.WeatherUnits {
    return types.WeatherUnits{
        Temperature:   types.Celsius,
        WindSpeed:     types.Kmh,
        Precipitation: types.Mm,
    }
}

type WeatherClient struct {
    provider      WeatherProvider
    cache         *cachedWeather
    cacheDuration time.Duration
    mu            sync.RWMutex
}

type cachedWeather struct {
    data       *types.WeatherData
    fetchedAt  time.Time
}

func NewWeatherClient(provider WeatherProvider, cacheDuration time.Duration) *WeatherClient {
    return &WeatherClient{
        provider:      provider,
        cacheDuration: cacheDuration,
    }
}

func (c *WeatherClient) GetCurrentWeather(location *types.WeatherLocation, units *types.WeatherUnits) (*types.WeatherData, error) {
    c.mu.RLock()
    if c.cache != nil && time.Since(c.cache.fetchedAt) < c.cacheDuration {
        cached := c.cache.data
        c.mu.RUnlock()
        return cached, nil
    }
    c.mu.RUnlock()

    c.mu.Lock()
    defer c.mu.Unlock()

    if c.cache != nil && time.Since(c.cache.fetchedAt) < c.cacheDuration {
        return c.cache.data, nil
    }

    data, err := c.provider.GetCurrentWeather(location, units)
    if err != nil {
        return nil, err
    }

    c.cache = &cachedWeather{
        data:      data,
        fetchedAt: time.Now(),
    }

    return data, nil
}

func (c *WeatherClient) InvalidateCache() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.cache = nil
}
