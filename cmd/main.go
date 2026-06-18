package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/longxiucai/weathr-go/internal/app"
	"github.com/longxiucai/weathr-go/internal/cli"
	"github.com/longxiucai/weathr-go/internal/config"
	"github.com/longxiucai/weathr-go/internal/geolocation"
	"github.com/longxiucai/weathr-go/internal/render"
	"github.com/longxiucai/weathr-go/internal/types"
	"github.com/longxiucai/weathr-go/internal/weather"
)

const Version = "1.4.0"

func info(silent bool, msg string) {
	if !silent {
		fmt.Println(msg)
	}
}

func main() {
	cliArgs, err := cli.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing arguments: %v\n", err)
		os.Exit(1)
	}

	if cliArgs.Version {
		fmt.Printf("weathr %s\n", Version)
		fmt.Println()
		fmt.Println("Weather data provided by Open-Meteo.com (https://open-meteo.com/)")
		fmt.Println("Data licensed under CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/)")
		fmt.Println()
		fmt.Println("Geocoding powered by Nominatim/OpenStreetMap (https://nominatim.openstreetmap.org/)")
		fmt.Println("Data © OpenStreetMap contributors, ODbL (https://www.openstreetmap.org/copyright)")
		os.Exit(0)
	}

	if cliArgs.Completions != nil {
		cli.GenerateCompletions(*cliArgs.Completions)
		os.Exit(0)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, "Fix or recreate it at:")
		fmt.Fprintln(os.Stderr, "  Linux: ~/.config/weathr/config.toml")
		fmt.Fprintln(os.Stderr, "  macOS: ~/Library/Application Support/weathr/config.toml")
		fmt.Fprintln(os.Stderr, "  Windows: %APPDATA%\\weathr\\config.toml")
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, "Example config.toml:")
		fmt.Fprintln(os.Stderr, "  [location]")
		fmt.Fprintln(os.Stderr, "  latitude = 52.52")
		fmt.Fprintln(os.Stderr, "  longitude = 13.41")
		fmt.Fprintln(os.Stderr, "  auto = false  # Set to true to auto-detect location")
		fmt.Fprintln(os.Stderr)
		defaultCfg := config.DefaultConfig()
		cfg = &defaultCfg
	}

	if cliArgs.AutoLocation {
		cfg.Location.Auto = true
	}
	if cliArgs.HideLocation {
		cfg.Location.Hide = true
	}
	if cliArgs.HideHUD {
		cfg.HideHUD = true
	}
	if cliArgs.Imperial {
		cfg.Units = weather.ImperialUnits()
	}
	if cliArgs.Metric {
		cfg.Units = weather.MetricUnits()
	}
	if cliArgs.Silent {
		cfg.Silent = true
	}

	// Apply language override from CLI
	if cliArgs.Language != "" {
		cfg.Language = cliArgs.Language
	}
	// Resolve language: "auto" -> system LANG
	resolvedLang := cfg.ResolveLanguage()
	types.SetLanguage(resolvedLang)
	// Also sync city_name_language if it's "auto"
	if cfg.Location.CityNameLanguage == "auto" {
		cfg.Location.CityNameLanguage = resolvedLang
	}

	latFromEnv := os.Getenv(config.EnvLatitude) != ""
	lonFromEnv := os.Getenv(config.EnvLongitude) != ""
	if latFromEnv || lonFromEnv {
		info(cfg.Silent, fmt.Sprintf("Location overridden via environment: (%.4f, %.4f)", cfg.Location.Latitude, cfg.Location.Longitude))
	}

	if !cfg.Location.Auto &&
		cfg.Location.Latitude == config.DefaultLatitude() &&
		cfg.Location.Longitude == config.DefaultLongitude() &&
		!latFromEnv &&
		!lonFromEnv {
		fmt.Fprintf(os.Stderr, "Warning: No location set, defaulting to Berlin (52.52, 13.41).\n")
	}

	if cfg.Location.Auto {
		info(cfg.Silent, "Auto-detecting location...")
		geoLoc, err := geolocation.DetectLocation(cfg.Location.CityNameLanguage)
		if err != nil {
			if geErr, ok := err.(*geolocation.GeolocationError); ok {
				fmt.Fprintf(os.Stderr, "%v\n", geErr.UserFriendlyMessage())
			} else {
				fmt.Fprintf(os.Stderr, "%v\n", err)
			}
		} else {
			if geoLoc.City != nil {
				info(cfg.Silent, fmt.Sprintf("Location detected: %s (%.4f, %.4f)", *geoLoc.City, geoLoc.Latitude, geoLoc.Longitude))
			} else {
				info(cfg.Silent, fmt.Sprintf("Location detected: %.4f, %.4f", geoLoc.Latitude, geoLoc.Longitude))
			}
			cfg.Location.Latitude = geoLoc.Latitude
			cfg.Location.Longitude = geoLoc.Longitude
			cfg.Location.City = geoLoc.City
		}
	}

	if cfg.Location.City == nil &&
		!cfg.Location.Hide &&
		(cfg.Location.Display == config.City || cfg.Location.Display == config.Mixed) {
		info(cfg.Silent, "Resolving city name...")
		city, err := geolocation.ReverseGeocode(cfg.Location.Latitude, cfg.Location.Longitude, cfg.Location.CityNameLanguage)
		if err == nil && city != nil {
			info(cfg.Silent, fmt.Sprintf("City resolved: %s", *city))
			cfg.Location.City = city
		}
	}

	renderer, err := render.NewTerminalRenderer()
	if err != nil {
		if reErr, ok := err.(*render.TerminalError); ok {
			fmt.Fprintf(os.Stderr, "\n%s\n", reErr.UserFriendlyMessage())
		} else {
			fmt.Fprintf(os.Stderr, "\n%s\n", err)
		}
		os.Exit(1)
	}

	if err := renderer.Init(); err != nil {
		if reErr, ok := err.(*render.TerminalError); ok {
			fmt.Fprintf(os.Stderr, "\n%s\n", reErr.UserFriendlyMessage())
		} else {
			fmt.Fprintf(os.Stderr, "\n%s\n", err)
		}
		os.Exit(1)
	}
	defer renderer.Cleanup()

	termWidth, termHeight := renderer.GetSize()

	var simulateCondition *string
	if cliArgs.Simulate != "" {
		simulateCondition = &cliArgs.Simulate
	}

	application, err := app.NewApp(cfg, simulateCondition, cliArgs.Night, cliArgs.Leaves, termWidth, termHeight, cliArgs.WindSpeed, cliArgs.WindDirection, cliArgs.RefreshSeconds)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating app: %v\n", err)
		os.Exit(1)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		renderer.Cleanup()
		os.Exit(0)
	}()

	if err := application.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Application error: %v\n", err)
		os.Exit(1)
	}
}
