package cli

import (
	"fmt"
	"os"

	"github.com/longxiucai/weathr-go/pkg/types"
	"github.com/spf13/pflag"
)

const (
	LongVersion = `%s

Weather data provided by Open-Meteo.com (https://open-meteo.com/)
Data licensed under CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/)

Geocoding powered by Nominatim/OpenStreetMap (https://nominatim.openstreetmap.org/)
Data © OpenStreetMap contributors, ODbL (https://www.openstreetmap.org/copyright)`

	About = `Terminal-based ASCII weather application

Weather data provided by Open-Meteo.com (https://open-meteo.com/)
Data licensed under CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/)

Geocoding powered by Nominatim/OpenStreetMap (https://nominatim.openstreetmap.org/)
Data © OpenStreetMap contributors, ODbL (https://www.openstreetmap.org/copyright)`
)

type Shell string

const (
	Bash       Shell = "bash"
	Fish       Shell = "fish"
	Zsh        Shell = "zsh"
	PowerShell Shell = "powershell"
	Elvish     Shell = "elvish"
)

type Cli struct {
	Simulate       string
	RandomWeather  bool
	Night          bool
	Leaves         bool
	AutoLocation   bool
	HideLocation   bool
	HideHUD        bool
	Imperial       bool
	Metric         bool
	Silent         bool
	Completions    *Shell
	Version        bool
	WindSpeed      float64
	WindDirection  float64
	RefreshSeconds int
	Language       string
}

func Parse() (*Cli, error) {
	flags := pflag.NewFlagSet("weathr-go", pflag.ExitOnError)

	cli := &Cli{}

	flags.StringVarP(&cli.Simulate, "simulate", "s", "", "Simulate weather condition (clear, rain, drizzle, snow, etc.)")
	flags.BoolVar(&cli.RandomWeather, "random-weather", false, "Use random weather for testing (cycles through all conditions)")
	flags.BoolVarP(&cli.Night, "night", "n", false, "Simulate night time (for testing moon, stars, fireflies)")
	flags.BoolVarP(&cli.Leaves, "leaves", "l", false, "Enable falling autumn leaves")
	flags.BoolVar(&cli.AutoLocation, "auto-location", false, "Auto-detect location via IP (uses ipinfo.io or ip9.com.cn for Chinese)")
	flags.BoolVar(&cli.HideLocation, "hide-location", false, "Hide location coordinates in UI")
	flags.BoolVar(&cli.HideHUD, "hide-hud", false, "Hide HUD (status line)")
	flags.BoolVar(&cli.Imperial, "imperial", false, "Use imperial units (°F, mph, inch)")
	flags.BoolVar(&cli.Metric, "metric", false, "Use metric units (°C, km/h, mm)")
	flags.BoolVar(&cli.Silent, "silent", false, "Run silently (suppress non-error output)")
	flags.Float64Var(&cli.WindSpeed, "wind-speed", -1, "Override wind speed in km/h (-1 = use weather data)")
	flags.Float64Var(&cli.WindDirection, "wind-direction", -1, "Override wind direction in degrees (0 = North, 90 = East, 180 = South, 270 = West. -1 = use weather data)")
	flags.IntVar(&cli.RefreshSeconds, "refresh", 300, "Weather data refresh interval in seconds")
	flags.StringVar(&cli.Language, "language", "", "Display language: auto, zh, en, etc. (default: auto, follows system LANG)")

	var completions string
	flags.StringVar(&completions, "completions", "", "Generate completions, specify shell type: bash, fish, zsh, powershell, elvish")

	flags.BoolVarP(&cli.Version, "version", "v", false, "Print version information")

	flags.SortFlags = false

	if err := flags.Parse(os.Args[1:]); err != nil {
		return nil, err
	}

	if completions != "" {
		shell := Shell(completions)
		cli.Completions = &shell
	}

	if cli.Imperial && cli.Metric {
		return nil, fmt.Errorf("cannot use both --imperial and --metric")
	}

	if cli.RandomWeather && cli.Simulate != "" {
		return nil, fmt.Errorf("cannot use both --random-weather and --simulate")
	}

	if cli.Simulate != "" {
		if _, err := types.ParseWeatherCondition(cli.Simulate); err != nil {
			PrintSimulateHelp()
			return nil, err
		}
	}

	return cli, nil
}

func PrintSimulateHelp() {
	currentGroup := ""
	fmt.Fprintln(os.Stderr, "\nAvailable weather conditions:")

	for _, condition := range types.AllWeatherConditions {
		group := condition.Group()
		if group != currentGroup {
			fmt.Fprintln(os.Stderr)
			fmt.Fprintf(os.Stderr, "  %s:\n", group)
			currentGroup = group
		}
		fmt.Fprintf(os.Stderr, "    %-18s - %s\n", condition.String(), condition.Description())
	}

	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "Examples:")
	fmt.Fprintln(os.Stderr, "  weathr --simulate rain")
	fmt.Fprintln(os.Stderr, "  weathr --simulate snow --night")
	fmt.Fprintln(os.Stderr, "  weathr -s thunderstorm -n")
}

func GenerateCompletions(shell Shell) {
	switch shell {
	case Bash:
		generateBashCompletions()
	case Fish:
		generateFishCompletions()
	case Zsh:
		generateZshCompletions()
	case PowerShell:
		generatePowerShellCompletions()
	case Elvish:
		generateElvishCompletions()
	}
}

func generateBashCompletions() {
	fmt.Println(`# bash completion for weathr-go

_weathr_go() {
    local cur prev opts
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"

    opts="-s --simulate --random-weather -n --night -l --leaves --auto-location --hide-location --hide-hud --imperial --metric --silent --completions -v --version"

    if [[ ${prev} == "--simulate" || ${prev} == "-s" ]]; then
        COMPREPLY=( $(compgen -W "clear partly-cloudy cloudy overcast fog drizzle rain freezing-rain rain-showers snow snow-grains snow-showers thunderstorm thunderstorm-hail" -- ${cur}) )
        return 0
    fi

    if [[ ${prev} == "--completions" ]]; then
        COMPREPLY=( $(compgen -W "bash fish zsh powershell elvish" -- ${cur}) )
        return 0
    fi

    COMPREPLY=( $(compgen -W "${opts}" -- ${cur}) )
    return 0
}

complete -F _weathr_go weathr-go`)
}

func generateFishCompletions() {
	fmt.Println(`# fish completion for weathr-go

complete -c weathr-go -s s -l simulate -d "Simulate weather condition" -a "clear partly-cloudy cloudy overcast fog drizzle rain freezing-rain rain-showers snow snow-grains snow-showers thunderstorm thunderstorm-hail"
complete -c weathr-go -l random-weather -d "Use random weather for testing"
complete -c weathr-go -s n -l night -d "Simulate night time"
complete -c weathr-go -s l -l leaves -d "Enable falling autumn leaves"
complete -c weathr-go -l auto-location -d "Auto-detect location via IP"
complete -c weathr-go -l hide-location -d "Hide location coordinates"
complete -c weathr-go -l hide-hud -d "Hide HUD (status line)"
complete -c weathr-go -l imperial -d "Use imperial units"
complete -c weathr-go -l metric -d "Use metric units"
complete -c weathr-go -l silent -d "Run silently"
complete -c weathr-go -l completions -d "Generate shell completions" -a "bash fish zsh powershell elvish"
complete -c weathr-go -s v -l version -d "Print version"`)
}

func generateZshCompletions() {
	fmt.Println(`# zsh completion for weathr

#compdef weathr-go

local arguments

arguments=(
    '-s[Simulate weather condition]:condition:(clear partly-cloudy cloudy overcast fog drizzle rain freezing-rain rain-showers snow snow-grains snow-showers thunderstorm thunderstorm-hail)'
    '--simulate[Simulate weather condition]:condition:(clear partly-cloudy cloudy overcast fog drizzle rain freezing-rain rain-showers snow snow-grains snow-showers thunderstorm thunderstorm-hail)'
    '--random-weather[Use random weather for testing]'
    '-n[Simulate night time]'
    '--night[Simulate night time]'
    '-l[Enable falling autumn leaves]'
    '--leaves[Enable falling autumn leaves]'
    '--auto-location[Auto-detect location via IP]'
    '--hide-location[Hide location coordinates]'
    '--hide-hud[Hide HUD (status line)]'
    '--imperial[Use imperial units]'
    '--metric[Use metric units]'
    '--silent[Run silently]'
    '--completions[Generate shell completions]:shell:(bash fish zsh powershell elvish)'
    '-v[Print version]'
    '--version[Print version]'
)

_arguments $arguments`)
}

func generatePowerShellCompletions() {
	fmt.Println(`<#
.SYNOPSIS
weathr completion script for PowerShell
#>

Register-ArgumentCompleter -CommandName weathr-go -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)

    $options = @(
        '-s', '--simulate',
        '--random-weather',
        '-n', '--night',
        '-l', '--leaves',
        '--auto-location',
        '--hide-location',
        '--hide-hud',
        '--imperial',
        '--metric',
        '--silent',
        '--completions',
        '-v', '--version'
    )

    $completions = @()

    $lastArg = $commandAst.CommandElements[-1].Value

    if ($lastArg -eq '--simulate' -or $lastArg -eq '-s') {
        $conditions = @(
            'clear', 'partly-cloudy', 'cloudy', 'overcast', 'fog',
            'drizzle', 'rain', 'freezing-rain', 'rain-showers',
            'snow', 'snow-grains', 'snow-showers', 'thunderstorm', 'thunderstorm-hail'
        )
        $completions = $conditions | Where-Object { $_ -like "$wordToComplete*" }
    }
    elseif ($lastArg -eq '--completions') {
        $shells = @('bash', 'fish', 'zsh', 'powershell', 'elvish')
        $completions = $shells | Where-Object { $_ -like "$wordToComplete*" }
    }
    else {
        $completions = $options | Where-Object { $_ -like "$wordToComplete*" }
    }

    return $completions
}`)
}

func generateElvishCompletions() {
	fmt.Println(`# elvish completion for weathr

set edit:completion:arg-completer[weathr-go] = {|@args|
    var completions = []

    if (count $args) > 0 {
        set prev = $args[-1]
        if $prev == "--simulate" || $prev == "-s" {
            set completions = [
                clear partly-cloudy cloudy overcast fog
                drizzle rain freezing-rain rain-showers
                snow snow-grains snow-showers thunderstorm thunderstorm-hail
            ]
        } elif $prev == "--completions" {
            set completions = [bash fish zsh powershell elvish]
        }
    }

    if (count $completions) == 0 {
        set completions = [
            -s --simulate --random-weather -n --night -l --leaves
            --auto-location --hide-location --hide-hud
            --imperial --metric --silent --completions
            -v --version
        ]
    }

    echo $completions
}`)
}
