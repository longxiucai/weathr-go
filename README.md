# weathr - Go Version

A terminal weather application with ASCII animations driven by real-time weather data.

This is a Go port of the original Rust project: https://github.com/Veirt/weathr

## ✨ Features

- **Real-time weather data** from Open-Meteo API
- **Enhanced ASCII art animations** with weather-specific visual effects
  - ☀️ Dynamic sun size and brightness based on cloud coverage
  - 🌙 Moon phases with visibility affected by weather
  - ☁️ Intelligent cloud system (density, color, movement)
  - 🌧️ Rain intensity visualization (drizzle → storm)
  - ❄️ **Preserved snow particle wind field effect!**
  - 🌫️ Fog density layers
  - ⚡ Lightning and thunder effects
  - 🌟 Twinkling stars at night
  - ✨ Fireflies for night scenes
  - 🍂 Falling leaves animation
- **Day/night cycle** with sun and moon
- **Auto-location detection** via IP
- **Configurable units** (metric/imperial)
- **Multiple visual themes** support
- **Terminal-based UI** (TUI)

## 🌤️ Weather Conditions

### Clear Skies
- `clear` - Clear sky, bright sun
- `partly-cloudy` - Partially cloudy with moderate sun
- `cloudy` - Overcast with dim sun
- `overcast` - Heavy clouds, almost no sun

### Precipitation
- `fog` - Foggy conditions
- `drizzle` - Light rain
- `rain` - Normal rain
- `freezing-rain` - Freezing rain
- `rain-showers` - Showers

### Snow
- `snow` - Heavy snow (with wind field!)
- `snow-grains` - Snow grains
- `snow-showers` - Snow showers

### Storms
- `thunderstorm` - Thunderstorm with lightning
- `thunderstorm-hail` - Thunderstorm with hail

## Installation

### Build from Source

```bash
go build -o weathr ./cmd
```

### Install Dependencies

```bash
go mod download
```

## Configuration

The config file location depends on your platform:

- **Linux**: `~/.config/weathr/config.toml` (or `$XDG_CONFIG_HOME/weathr/config.toml`)
- **macOS**: `~/Library/Application Support/weathr/config.toml`
- **Windows**: `%APPDATA%\weathr\config.toml`

### Example config.toml

```toml
# Hide the HUD (Heads Up Display) with weather details
hide_hud = false

# Run silently without startup messages (errors still shown)
silent = false

[location]
# Location coordinates (overridden if auto = true)
latitude = 52.5200
longitude = 13.4050

# Auto-detect location via IP (defaults to true if config missing)
auto = false

# Hide the location name in the UI
hide = false

# How to display the location in the HUD: "coordinates" | "city" | "mixed"
display = "mixed"

[units]
# Temperature unit: "celsius" or "fahrenheit"
temperature = "celsius"

# Wind speed unit: "kmh", "ms", "mph", or "kn"
wind_speed = "kmh"

# Precipitation unit: "mm" or "inch"
precipitation = "mm"
```

## Usage

Run with real-time weather:

```bash
./weathr
```

### CLI Options

Simulate weather conditions for testing:

```bash
# ☀️ Clear sky with bright sun
./weathr -s clear

# ⛅ Partly cloudy
./weathr -s partly-cloudy

# ☁️ Overcast sky
./weathr -s overcast

# 🌧️ Rain (intensity based on condition)
./weathr -s drizzle     # Light rain
./weathr -s rain        # Normal rain
./weathr -s rain-showers # Showers

# ❄️ Snow (wind field effect preserved!)
./weathr -s snow        # Heavy snow
./weathr -s snow-grains # Snow grains

# 🌫️ Fog
./weathr -s fog

# ⛈️ Thunderstorm with lightning
./weathr -s thunderstorm
./weathr -s thunderstorm-hail

# 🌙 Night mode
./weathr -s clear -n    # Clear night with moon and stars
./weathr -s snow -n     # Snowy night
./weathr -s overcast -n # Cloudy night

# 🍂 Additional effects
./weathr -s clear -l    # Falling leaves
./weathr -s rain -n -l  # Rainy night with leaves

# 🎯 Combined options
./weathr -s thunderstorm -n --hide-hud
```

Available weather conditions:

- **Clear Skies**: `clear`, `partly-cloudy`, `cloudy`, `overcast`
- **Precipitation**: `fog`, `drizzle`, `rain`, `freezing-rain`, `rain-showers`
- **Snow**: `snow`, `snow-grains`, `snow-showers`
- **Storms**: `thunderstorm`, `thunderstorm-hail`

Override configuration:

```bash
# Use imperial units (°F, mph, inch)
./weathr --imperial

# Use metric units (°C, km/h, mm) - default
./weathr --metric

# Auto-detect location via IP
./weathr --auto-location

# Hide location coordinates
./weathr --hide-location

# Hide status HUD
./weathr --hide-hud

# Run silently (suppress non-error output)
./weathr --silent

# Combine flags
./weathr --imperial --auto-location
```

### Keyboard Controls

- `q` or `Q` - Quit
- `Ctrl+C` - Exit
- `ESC` - Exit

## Architecture

The Go version maintains the same architecture as the original Rust project:

```
.
├── cmd/weathr/main.go       # Application entry point
├── internal/
│   ├── app/                 # Main application logic
│   ├── config/              # Configuration management
│   ├── weather/             # Weather data types and providers
│   ├── geolocation/         # Location detection and geocoding
│   ├── render/              # Terminal rendering engine
│   ├── animation/           # Animation system
│   ├── scene/               # Scene rendering
│   └── theme/               # Theme system
├── go.mod                   # Go module definition
└── README.md               # This file
```

## Dependencies

- [cobra](https://github.com/spf13/cobra) - CLI framework
- [viper](https://github.com/spf13/viper) - Configuration management
- [tcell](https://github.com/gdamore/tcell) - Terminal UI library
- [resty](https://github.com/go-resty/resty) - HTTP client
- [toml](https://github.com/BurntSushi/toml) - TOML parsing

## Differences from Rust Version

1. **Concurrency**: Uses goroutines and channels instead of Tokio
2. **Rendering**: Uses tcell instead of crossterm
3. **CLI**: Uses cobra instead of clap
4. **Error Handling**: Uses Go's error interface instead of thiserror

## License

GPL-3.0-or-later

## Credits

### Weather Data
Weather data provided by [Open-Meteo.com](https://open-meteo.com/) under the [CC BY 4.0 license](https://creativecommons.org/licenses/by/4.0/).

### Geocoding
City name resolution powered by [Nominatim](https://nominatim.openstreetmap.org/) (OpenStreetMap). Data © [OpenStreetMap contributors](https://www.openstreetmap.org/copyright), licensed under [ODbL](https://opendatacommons.org/licenses/odbl/).

### ASCII Art
- **Source**: https://www.asciiart.eu/
- **House**: Joan G. Stark
- **Airplane**: Joan G. Stark
- **Sun**: Hayley Jane Wakenshaw (Flump)
- **Moon**: Joan G. Stark

*Note: If any ASCII art is uncredited or misattributed, it belongs to the original owner.*
