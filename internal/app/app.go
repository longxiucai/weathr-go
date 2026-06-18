package app

import (
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/longxiucai/weathr-go/internal/animation"
	"github.com/longxiucai/weathr-go/internal/config"
	"github.com/longxiucai/weathr-go/internal/render"
	"github.com/longxiucai/weathr-go/internal/scene"
	"github.com/longxiucai/weathr-go/internal/types"
	"github.com/longxiucai/weathr-go/internal/weather"
	"golang.org/x/term"
)

const (
	RefreshInterval = 300 * time.Second
	FrameDuration   = 1000 / 30 * time.Millisecond
)

type App struct {
	state             *AppState
	animations        *animation.AnimationManager
	scene             scene.Scene
	renderer          *render.TerminalRenderer
	weatherClient     *weather.WeatherClient
	hideHUD           bool
	rng               *rand.Rand
	simulateNight     bool
	overrideWindSpeed float64
	overrideWindDir   float64
	refreshInterval   time.Duration
}

type AppState struct {
	location       *types.WeatherLocation
	city           *string
	displayMode    config.LocationDisplay
	hideLocation   bool
	units          types.WeatherUnits
	currentWeather *types.WeatherData
	weatherCond    types.WeatherConditions
	offlineMode    bool
	cachedInfo     string
	lastUpdate     time.Time
}

func NewAppState(location *types.WeatherLocation, city *string, displayMode config.LocationDisplay, hideLocation bool, units types.WeatherUnits) *AppState {
	return &AppState{
		location:     location,
		city:         city,
		displayMode:  displayMode,
		hideLocation: hideLocation,
		units:        units,
		weatherCond:  types.WeatherConditions{},
	}
}

func (s *AppState) UpdateWeather(data *types.WeatherData) {
	s.currentWeather = data
	s.lastUpdate = time.Now()

	s.weatherCond = types.WeatherConditions{
		Condition:      data.Condition,
		IsRaining:      data.Condition.IsRaining(),
		IsSnowing:      data.Condition.IsSnowing(),
		IsThunderstorm: data.Condition.IsThunderstorm(),
		IsCloudy:       data.Condition.IsCloudy(),
		IsFoggy:        data.Condition.IsFoggy(),
		Sun:            data.Sun,
	}
}

func (s *AppState) SetOfflineMode(offline bool) {
	s.offlineMode = offline
}

func (s *AppState) UpdateCachedInfo() {
	if s.currentWeather == nil {
		s.cachedInfo = "Awaiting weather data..."
		return
	}

	tempUnit := "°C"
	if s.units.Temperature == types.Fahrenheit {
		tempUnit = "°F"
	}

	windUnit := "km/h"
	switch s.units.WindSpeed {
	case types.Mph:
		windUnit = "mph"
	case types.Kn:
		windUnit = "kn"
	case types.Ms:
		windUnit = "m/s"
	}

	var locStr string
	if s.hideLocation {
		locStr = ""
	} else {
		switch s.displayMode {
		case config.City:
			if s.city != nil {
				locStr = fmt.Sprintf(" - %s", *s.city)
			}
		case config.Mixed:
			if s.city != nil {
				locStr = fmt.Sprintf(" - %s (%.2f, %.2f)", *s.city, s.location.Latitude, s.location.Longitude)
			} else {
				locStr = fmt.Sprintf(" - (%.2f, %.2f)", s.location.Latitude, s.location.Longitude)
			}
		default:
			locStr = fmt.Sprintf(" - (%.2f, %.2f)", s.location.Latitude, s.location.Longitude)
		}
	}

	s.cachedInfo = fmt.Sprintf("%s - %.1f%s - %s: %.1f %s(%s)%s",
		s.currentWeather.Condition.Description(),
		s.currentWeather.Temperature,
		tempUnit,
		types.T("Wind"),
		s.currentWeather.WindSpeed,
		windUnit,
		s.currentWeather.GetWindDirectionString(),
		locStr,
	)

	// s.cachedInfo = fmt.Sprintf("%s - %.1f%s - Wind: %.1f %s(%s)%s",
	// 	s.currentWeather.Condition.String(),
	// 	s.currentWeather.Temperature,
	// 	tempUnit,
	// 	s.currentWeather.WindSpeed,
	// 	windUnit,
	// 	s.currentWeather.GetWindDirectionEN(),
	// 	locStr,
	// )
}

func NewApp(cfg *config.Config, simulateCondition *string, simulateNight bool, showLeaves bool, termWidth, termHeight int, windSpeed, windDirection float64, refreshSeconds int) (*App, error) {
	location := &types.WeatherLocation{
		Latitude:  cfg.Location.Latitude,
		Longitude: cfg.Location.Longitude,
	}

	state := NewAppState(
		location,
		cfg.Location.City,
		cfg.Location.Display,
		cfg.Location.Hide,
		cfg.Units,
	)

	animations := animation.NewAnimationManager(termWidth, termHeight, showLeaves)
	worldScene := scene.NewWorldScene(termWidth, termHeight)

	var weatherClient *weather.WeatherClient

	refreshInterval := max(time.Duration(refreshSeconds)*time.Second, 30*time.Second)

	if simulateCondition == nil {
		provider := weather.NewOpenMeteoProvider()
		weatherClient = weather.NewWeatherClient(provider, refreshInterval)
	}

	renderer, err := render.NewTerminalRenderer()
	if err != nil {
		return nil, err
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	app := &App{
		state:             state,
		animations:        animations,
		scene:             worldScene,
		renderer:          renderer,
		weatherClient:     weatherClient,
		hideHUD:           cfg.HideHUD,
		rng:               rng,
		simulateNight:     simulateNight,
		overrideWindSpeed: windSpeed,
		overrideWindDir:   windDirection,
		refreshInterval:   refreshInterval,
	}

	if simulateCondition != nil {
		condition, err := types.ParseWeatherCondition(*simulateCondition)
		if err != nil {
			return nil, err
		}

		simulatedWeather := &types.WeatherData{
			Condition:     condition,
			Temperature:   20.0,
			Precipitation: 0,
			WindSpeed:     10.0,
			WindDirection: 225.0,
			Sun:           types.NewCelestialEvents(!simulateNight),
			MoonPhase:     func() *float64 { p := 0.5; return &p }(),
			Timestamp:     "simulated",
			Attribution:   "",
		}

		if condition.IsRaining() {
			simulatedWeather.Precipitation = 2.5
		}
		if condition.IsThunderstorm() {
			simulatedWeather.WindSpeed = 45.0
		}

		// CLI override wind speed/direction
		if windSpeed > 0 {
			simulatedWeather.WindSpeed = windSpeed
		}
		if windDirection > 0 {
			simulatedWeather.WindDirection = windDirection
		}

		state.UpdateWeather(simulatedWeather)
		// 使用新的 UpdateCondition 方法
		animations.UpdateCondition(condition)
		animations.UpdateWind(float32(simulatedWeather.WindSpeed), float32(simulatedWeather.WindDirection))
	}

	return app, nil
}

func (app *App) Run() error {
	if err := app.renderer.Init(); err != nil {
		return err
	}
	defer app.renderer.Cleanup()

	attribution := "Awaiting weather data"

	if app.weatherClient != nil {
		go app.fetchWeatherLoop()
	}

	stop := make(chan bool, 1)
	paused := make(chan bool, 1)
	go app.handleInput(stop, paused)

	isPaused := false

	for {
		select {
		case <-stop:
			return nil
		case isPaused = <-paused:
			if isPaused {
				app.renderer.RenderLineColored(0, 0, "Paused - Press 'p' to resume or 'q' to quit", render.ColorYellow)
				app.renderer.Flush()
			}
		default:
		}

		if isPaused {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		if app.state.currentWeather != nil {
			attribution = app.state.currentWeather.Attribution
		}

		app.renderer.Clear()

		ctx := &scene.SceneContext{
			Conditions: &app.state.weatherCond,
			Palette:    &scene.DefaultPalette,
		}

		app.scene.Render(app.renderer, ctx)

		isNight := app.simulateNight || !app.state.weatherCond.Sun.IsDay

		// 获取温度（用于萤火虫判断）
		temperature := 20.0 // 默认温度
		if app.state.currentWeather != nil {
			temperature = app.state.currentWeather.Temperature
		}

		// 获取终端尺寸
		termWidth, termHeight := app.renderer.GetSize()

		// horizonY（地面高度，用于萤火虫位置）
		horizonY := termHeight - 7
		if horizonY < 0 {
			horizonY = 0
		}

		app.animations.RenderBackground(app.renderer, &app.state.weatherCond, isNight, temperature, horizonY)

		app.animations.RenderForeground(app.renderer, &app.state.weatherCond)

		app.state.UpdateCachedInfo()

		if !app.hideHUD && app.state.cachedInfo != "" {
			app.renderer.RenderLineColored(2, 1, app.state.cachedInfo, render.ColorCyan)
		}

		attributionX := termWidth - len(attribution) - 2
		if attributionX < 0 {
			attributionX = 0
		}
		attributionY := termHeight - 1
		if attributionY < 0 {
			attributionY = 0
		}
		app.renderer.RenderLineColored(attributionX, attributionY, attribution, render.ColorDarkGrey)

		// Show keyboard hints
		hints := "Press 'q' to quit | 'p' to pause"
		hintsX := termWidth - len(hints) - 2
		if hintsX < 0 {
			hintsX = 0
		}
		app.renderer.RenderLineColored(hintsX, 0, hints, render.ColorDarkGrey)

		if err := app.renderer.Flush(); err != nil {
			return err
		}

		time.Sleep(FrameDuration)
	}
}

func (app *App) handleInput(stop chan<- bool, paused chan<- bool) {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return
	}
	defer term.Restore(fd, oldState)

	buf := make([]byte, 1)
	isPaused := false

	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return
		}

		switch buf[0] {
		case 'q', 'Q':
			stop <- true
			return
		case 'p', 'P':
			isPaused = !isPaused
			paused <- isPaused
		}
	}
}

func (app *App) fetchWeatherLoop() {
	ticker := time.NewTicker(app.refreshInterval)

	defer ticker.Stop()

	for {
		app.fetchWeather()
		<-ticker.C
	}
}

func (app *App) fetchWeather() {
	data, err := app.weatherClient.GetCurrentWeather(app.state.location, &app.state.units)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Weather fetch error: %v\n", err)

		if app.state.currentWeather == nil {
			offlineWeather := app.generateOfflineWeather()
			app.state.UpdateWeather(offlineWeather)
			app.state.SetOfflineMode(true)
			app.updateAnimations(offlineWeather)
		} else {
			app.state.SetOfflineMode(true)
		}
		return
	}

	app.state.SetOfflineMode(false)
	app.state.UpdateWeather(data)
	app.updateAnimations(data)
}

func (app *App) generateOfflineWeather() *types.WeatherData {
	now := time.Now()
	hour := now.Hour()
	isDay := hour >= 6 && hour < 18

	conditions := []types.WeatherCondition{
		types.Clear,
		types.PartlyCloudy,
		types.Cloudy,
		types.Rain,
	}

	condition := conditions[app.rng.Intn(len(conditions))]

	return &types.WeatherData{
		Condition:   condition,
		Temperature: 10 + app.rng.Float64()*15,
		Precipitation: func() float64 {
			if condition.IsRaining() {
				return 1 + app.rng.Float64()*4
			}
			return 0
		}(),
		WindSpeed:     5 + app.rng.Float64()*10,
		WindDirection: app.rng.Float64() * 360,
		Sun:           types.NewCelestialEvents(isDay),
		MoonPhase:     func() *float64 { p := app.rng.Float64(); return &p }(),
		Timestamp:     now.Format("2006-01-02T15:04:05"),
		Attribution:   "Simulated",
	}
}

func (app *App) updateAnimations(data *types.WeatherData) {
	// 使用新的 UpdateCondition 方法来统一更新所有天气相关效果
	app.animations.UpdateCondition(data.Condition)

	// Apply CLI wind override if set
	windSpeed := data.WindSpeed
	windDir := data.WindDirection
	if app.overrideWindSpeed > -1 {
		windSpeed = app.overrideWindSpeed
	}
	if app.overrideWindDir > -1 {
		windDir = app.overrideWindDir
	}

	app.animations.UpdateWind(float32(windSpeed), float32(windDir))

	if data.MoonPhase != nil {
		app.animations.UpdateMoonPhase(*data.MoonPhase)
	}
}
