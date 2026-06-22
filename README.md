# weathr-go

A terminal weather application with ASCII animations driven by real-time weather data. This is a **Go rewrite** of the original Rust project [Veirt/weathr](https://github.com/Veirt/weathr).

## Demo

<p align="center">
  <a href="https://github.com/longxiucai/weathr-go/blob/main/docs/demo.mp4">
    <img src="docs/output.gif" alt="weathr-go demo" width="600">
  </a>
</p>

> Click the image above to watch the demo video.

## Features

- **Real-time weather data** from Open-Meteo API
- **Enhanced ASCII art animations** with weather-specific visual effects
  - Dynamic sun size and brightness based on cloud coverage
  - Intelligent cloud system (density, color, movement)
  - Rain intensity visualization (drizzle → storm)
  - Snow particle wind field effect
  - Fog density layers
  - Lightning and thunder effects
  - Twinkling stars at night
  - Fireflies for night scenes
  - Falling leaves animation (suppressed during rain/snow/thunder)
  - Procedural ground texture with grass, flowers, and soil (day/night variation)
- **Day/night cycle** with sun and moon
- **Terminal resize support** — dynamically adapts to window size changes
- **Auto-location detection** via IP
- **Configurable units** (metric/imperial)
- **Language support** - Switch between languages via config or CLI
- **Wind speed & direction override** - Configure via command line parameters
- **Terminal-based UI** (TUI)

## Weather Conditions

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
- `snow` - Heavy snow
- `snow-grains` - Snow grains
- `snow-showers` - Snow showers

### Storms
- `thunderstorm` - Thunderstorm with lightning
- `thunderstorm-hail` - Thunderstorm with hail

## Installation

### Build from Source

```bash
git clone https://github.com/longxiucai/weathr-go.git
cd weathr-go
make build        # or: go build -o weathr-go .
```

### Install Dependencies

```bash
go mod download
```

## Configuration

The config file location depends on your platform:

- **Linux**: `~/.config/weathr-go/config.toml` (or `$XDG_CONFIG_HOME/weathr-go/config.toml`)
- **macOS**: `~/Library/Application Support/weathr-go/config.toml`
- **Windows**: `%APPDATA%\weathr-go\config.toml`

### Example config.toml

```toml
# Hide the HUD (Heads Up Display) with weather details
hide_hud = false

# Run silently without startup messages (errors still shown)
silent = false

# Display language: "auto", "zh", "en", etc.
language = "auto"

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

# Language for city name resolution
city_name_language = "auto"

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
./weathr-go
```

### CLI Options

Simulate weather conditions for testing:

```bash
# Clear sky with bright sun
./weathr-go -s clear

# Partly cloudy
./weathr-go -s partly-cloudy

# Overcast sky
./weathr-go -s overcast

# Rain (intensity based on condition)
./weathr-go -s drizzle     # Light rain
./weathr-go -s rain        # Normal rain
./weathr-go -s rain-showers # Showers

# Snow (wind field effect preserved!)
./weathr-go -s snow        # Heavy snow
./weathr-go -s snow-grains # Snow grains

# Fog
./weathr-go -s fog

# Thunderstorm with lightning
./weathr-go -s thunderstorm
./weathr-go -s thunderstorm-hail

# Night mode
./weathr-go -s clear -n    # Clear night with moon and stars
./weathr-go -s snow -n     # Snowy night
./weathr-go -s overcast -n # Cloudy night

# Additional effects
./weathr-go -s clear -l    # Falling leaves (hidden during rain/snow/thunder)
./weathr-go -s cloudy -n -l # Cloudy night with leaves

# Combined options
./weathr-go -s thunderstorm -n --hide-hud
```

### Random Weather

Cycle through random weather conditions for testing:

```bash
./weathr-go --random-weather
```

### Refresh Interval

Set a custom weather data refresh interval:

```bash
# Refresh every 60 seconds
./weathr-go --refresh 60

# Default: 300 seconds (5 minutes)
./weathr-go --refresh 300
```

### Override Configuration

```bash
# Use imperial units (°F, mph, inch)
./weathr-go --imperial

# Use metric units (°C, km/h, mm) - default
./weathr-go --metric

# Auto-detect location via IP
./weathr-go --auto-location

# Hide location coordinates
./weathr-go --hide-location

# Hide status HUD
./weathr-go --hide-hud

# Run silently (suppress non-error output)
./weathr-go --silent

# Combine flags
./weathr-go --imperial --auto-location
```

### Wind Speed & Direction Override

Override wind speed and direction via command line (useful for testing animations):

```bash
# Override wind speed (km/h)
./weathr-go --wind-speed 25.5

# Override wind direction (degrees: 0=North, 90=East, 180=South, 270=West)
./weathr-go --wind-direction 180

# Combine both
./weathr-go --wind-speed 30 --wind-direction 225

# Use weather data for wind (default, set -1)
./weathr-go --wind-speed -1 --wind-direction -1
```

### Language Switch

Switch display language via command line or config file:

```bash
# Set language via CLI
./weathr-go --language zh    # Chinese
./weathr-go --language en    # English
./weathr-go --language auto  # Follow system LANG

# Or set in config.toml
language = "zh"
```

### Keyboard Controls

- `q` or `Q` - Quit
- `p` or `P` - Pause / Resume
- `r` or `R` - Refresh weather data

### Shell Completions

Generate shell completions for bash, zsh, fish, powershell, or elvish:

```bash
weathr-go --completions bash
weathr-go --completions zsh
weathr-go --completions fish
weathr-go --completions powershell
weathr-go --completions elvish
```

## Architecture

```
.
├── weathr-go.go            # Application entry point
├── Makefile                # Build automation
├── pkg/
│   ├── app/                # Main application logic (run loop, resize, input)
│   ├── cli/                # CLI argument parsing (pflag)
│   ├── config/             # Configuration management
│   ├── weather/            # Weather data providers and caching
│   │   ├── client.go       # API client with caching
│   │   ├── provider.go     # Provider interface (Open-Meteo)
│   │   └── mock.go         # Mock provider for testing
│   ├── geolocation/        # Location detection and geocoding
│   ├── render/             # Terminal rendering engine (double-buffered)
│   ├── animation/          # Animation system
│   │   ├── manager.go      # Animation orchestrator
│   │   ├── rain.go         # Rain with intensity + splashes
│   │   ├── snow.go         # Snowflakes with wind field
│   │   ├── thunderstorm.go # Lightning state machine + screen flash
│   │   ├── cloud.go        # Clouds (5 shapes, wind-driven)
│   │   ├── celestial.go    # Stars, moon, sun, shooting stars
│   │   ├── fireflies.go    # Fireflies (warm nights)
│   │   ├── fog.go          # Fog wisps
│   │   ├── leaves.go       # Falling autumn leaves
│   │   ├── wind.go         # Perlin-like wind field
│   │   └── types.go        # Particle struct definitions
│   ├── scene/              # Scene rendering (sky, ground, buildings, trees)
│   └── types/              # Shared types, weather conditions, i18n
├── go.mod                  # Go module definition
└── README.md               # This file
```

## Dependencies

- [pflag](https://github.com/spf13/pflag) - CLI flag parsing
- [toml](https://github.com/BurntSushi/toml) - TOML config parsing
- [term](https://golang.org/x/term) - Terminal utilities

## Privacy

### Location Detection

When using `auto = true` in config or the `--auto-location` flag, the application makes a request to `ipinfo.io` to detect your approximate location based on your IP address.

This is optional. You can disable auto-location and manually specify coordinates in your config file to avoid external API calls.

## License

GPL-3.0-or-later

## Credits

### Original Project

This project is a Go rewrite of [Veirt/weathr](https://github.com/Veirt/weathr), a Rust-based terminal weather application.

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
