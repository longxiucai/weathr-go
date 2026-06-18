package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/longxiucai/weathr-go/internal/types"
)

const (
	EnvLatitude  = "WEATHR_LATITUDE"
	EnvLongitude = "WEATHR_LONGITUDE"
	DefaultTheme = "default"
)

func DefaultLatitude() float64 {
	return 52.52
}

func DefaultLongitude() float64 {
	return 13.41
}

type LocationDisplay int

const (
	Coordinates LocationDisplay = iota
	City
	Mixed
)

func (l LocationDisplay) String() string {
	switch l {
	case Coordinates:
		return "coordinates"
	case City:
		return "city"
	case Mixed:
		return "mixed"
	default:
		return "coordinates"
	}
}

func ParseLocationDisplay(s string) LocationDisplay {
	switch s {
	case "city":
		return City
	case "mixed":
		return Mixed
	default:
		return Coordinates
	}
}

type Provider int

const (
	OpenMeteo Provider = iota
	MetOffice
)

func (p Provider) String() string {
	switch p {
	case OpenMeteo:
		return "open_meteo"
	case MetOffice:
		return "met_office"
	default:
		return "open_meteo"
	}
}

type Location struct {
	Latitude         float64
	Longitude        float64
	Auto             bool
	Hide             bool
	City             *string
	Display          LocationDisplay
	CityNameLanguage string
}

type Config struct {
	Location Location
	HideHUD  bool
	Units    types.WeatherUnits
	Silent   bool
	Provider map[string]interface{}
	Theme    string
	Language string
}

func (c *Config) ApplyEnvOverrides() error {
	if val := os.Getenv(EnvLatitude); val != "" {
		var lat float64
		if _, err := fmt.Sscanf(val, "%f", &lat); err != nil {
			return &ConfigError{Kind: "InvalidEnvVar", Message: fmt.Sprintf("Invalid %s: %s", EnvLatitude, val)}
		}
		c.Location.Latitude = lat
		c.Location.Auto = false
	}

	if val := os.Getenv(EnvLongitude); val != "" {
		var lon float64
		if _, err := fmt.Sscanf(val, "%f", &lon); err != nil {
			return &ConfigError{Kind: "InvalidEnvVar", Message: fmt.Sprintf("Invalid %s: %s", EnvLongitude, val)}
		}
		c.Location.Longitude = lon
		c.Location.Auto = false
	}

	return nil
}

func (c *Config) Validate() error {
	if c.Location.Latitude < -90.0 || c.Location.Latitude > 90.0 {
		return &ConfigError{Kind: "InvalidLatitude", Message: fmt.Sprintf("Latitude must be between -90 and 90: %f", c.Location.Latitude)}
	}
	if c.Location.Longitude < -180.0 || c.Location.Longitude > 180.0 {
		return &ConfigError{Kind: "InvalidLongitude", Message: fmt.Sprintf("Longitude must be between -180 and 180: %f", c.Location.Longitude)}
	}
	return nil
}

func (c *Config) NormalizedTheme() string {
	theme := c.Theme
	if len(theme) == 0 {
		return DefaultTheme
	}
	return theme
}

// ResolveLanguage resolves "auto" to a concrete language code based on system LANG.
// Returns the resolved language code (e.g. "zh", "en", "ja").
// If language is not "auto", returns it as-is.
func (c *Config) ResolveLanguage() string {
	if c.Language != "auto" {
		return c.Language
	}
	return DetectSystemLanguage()
}

// DetectSystemLanguage detects the system language from LANG, LC_ALL, LC_MESSAGES env vars.
// Returns a BCP-47 style language code (e.g. "zh", "en", "ja").
func DetectSystemLanguage() string {
	// Check LANG, LC_ALL, LC_MESSAGES in order
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if lang := os.Getenv(env); lang != "" {
			return parseLangEnv(lang)
		}
	}
	return "en"
}

// parseLangEnv parses a locale string like "zh_CN.UTF-8" into "zh"
func parseLangEnv(lang string) string {
	// Remove encoding suffix: zh_CN.UTF-8 -> zh_CN
	if idx := strings.Index(lang, "."); idx > 0 {
		lang = lang[:idx]
	}
	// Remove variant: zh_CN -> zh
	if idx := strings.Index(lang, "_"); idx > 0 {
		lang = lang[:idx]
	}
	// Remove @ modifier: ca@valencia -> ca
	if idx := strings.Index(lang, "@"); idx > 0 {
		lang = lang[:idx]
	}
	return lang
}

func LoadConfig() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Warning: Config file not found. Create one at %s to customize settings.\n", configPath)
		defaultConfig := DefaultConfig()
		if defaultConfig.Location.Auto {
			fmt.Fprintln(os.Stderr, "Tip: Set latitude and longitude in config.toml for more accurate weather.")
		}
		err := defaultConfig.ApplyEnvOverrides()
		return &defaultConfig, err
	}

	config, err := LoadConfigFromPath(configPath)
	if err != nil {
		return nil, err
	}

	err = config.ApplyEnvOverrides()
	if err != nil {
		return nil, err
	}

	err = config.Validate()
	if err != nil {
		return nil, err
	}

	return config, nil
}

func DefaultConfig() Config {
	return Config{
		Location: Location{
			Latitude:         DefaultLatitude(),
			Longitude:        DefaultLongitude(),
			Auto:             true,
			Hide:             false,
			City:             nil,
			Display:          Mixed,
			CityNameLanguage: "auto",
		},
		HideHUD: false,
		Units: types.WeatherUnits{
			Temperature:   types.Celsius,
			WindSpeed:     types.Kmh,
			Precipitation: types.Mm,
		},
		Silent:   false,
		Provider: make(map[string]interface{}),
		Theme:    DefaultTheme,
		Language: "auto",
	}
}

func GetConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", &ConfigError{Kind: "NoConfigDir", Message: "Cannot find config directory"}
		}
		configDir = filepath.Join(homeDir, ".config")
	}
	return filepath.Join(configDir, "weathr", "config.toml"), nil
}

func LoadConfigFromPath(path string) (*Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, &ConfigError{Kind: "ReadError", Message: fmt.Sprintf("Cannot read config file: %s", err)}
	}

	var raw map[string]interface{}
	if err := toml.Unmarshal(content, &raw); err != nil {
		return nil, &ConfigError{Kind: "ParseError", Message: fmt.Sprintf("Invalid TOML: %s", err)}
	}

	config := DefaultConfig()

	if loc, ok := raw["location"].(map[string]interface{}); ok {
		if lat, ok := loc["latitude"].(float64); ok {
			config.Location.Latitude = lat
		}
		if lon, ok := loc["longitude"].(float64); ok {
			config.Location.Longitude = lon
		}
		if auto, ok := loc["auto"].(bool); ok {
			config.Location.Auto = auto
		}
		if hide, ok := loc["hide"].(bool); ok {
			config.Location.Hide = hide
		}
		if city, ok := loc["city"].(string); ok && city != "" {
			config.Location.City = &city
		}
		if display, ok := loc["display"].(string); ok {
			config.Location.Display = ParseLocationDisplay(display)
		}
		if lang, ok := loc["city_name_language"].(string); ok {
			config.Location.CityNameLanguage = lang
		}
	}

	if hideHUD, ok := raw["hide_hud"].(bool); ok {
		config.HideHUD = hideHUD
	}

	if units, ok := raw["units"].(map[string]interface{}); ok {
		if temp, ok := units["temperature"].(string); ok {
			config.Units.Temperature = types.ParseTemperatureUnit(temp)
		}
		if wind, ok := units["wind_speed"].(string); ok {
			config.Units.WindSpeed = types.ParseWindSpeedUnit(wind)
		}
		if precip, ok := units["precipitation"].(string); ok {
			config.Units.Precipitation = types.ParsePrecipitationUnit(precip)
		}
	}

	if silent, ok := raw["silent"].(bool); ok {
		config.Silent = silent
	}

	if provider, ok := raw["provider"].(map[string]interface{}); ok {
		config.Provider = provider
	}

	if theme, ok := raw["theme"].(string); ok {
		config.Theme = theme
	}

	if lang, ok := raw["language"].(string); ok {
		config.Language = lang
	}

	return &config, nil
}

type ConfigError struct {
	Kind    string
	Message string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("%s: %s", e.Kind, e.Message)
}

func (e *ConfigError) UserFriendlyMessage() string {
	switch e.Kind {
	case "NoConfigDir":
		return "Cannot find config directory"
	case "ReadError":
		return fmt.Sprintf("Cannot read config file: %s", e.Message)
	case "ParseError":
		return fmt.Sprintf("Invalid config file format: %s", e.Message)
	case "InvalidLatitude":
		return "Invalid latitude: must be between -90 and 90"
	case "InvalidLongitude":
		return "Invalid longitude: must be between -180 and 180"
	case "InvalidEnvVar":
		return fmt.Sprintf("Invalid environment variable: %s", e.Message)
	default:
		return e.Message
	}
}

func (e *ConfigError) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind    string `json:"kind"`
		Message string `json:"message"`
	}{
		Kind:    e.Kind,
		Message: e.Message,
	})
}
