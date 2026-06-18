package types

import "strings"

// CurrentLanguage is the global language setting, resolved from config.
// Set once at startup. "zh", "en", "ja", etc.
var CurrentLanguage = "en"

// SetLanguage sets the global language for all i18n functions.
func SetLanguage(lang string) {
	CurrentLanguage = lang
}

// T translates a key to the current language.
func T(key string) string {
	isZH := CurrentLanguage == "zh"
	if isZH {
		switch key {
		case "Wind":
			return "风"
		case "Location":
			return "位置"
		case "Temp":
			return "温度"
		case "Precip":
			return "降水"
		case "Wind Speed":
			return "风速"
		case "Wind Direction":
			return "风向"
		case "Weather":
			return "天气"
		default:
			return key
		}
	}
	return key
}

type WeatherCondition int

const (
	Clear WeatherCondition = iota
	PartlyCloudy
	Cloudy
	Overcast
	Fog
	Drizzle
	Rain
	FreezingRain
	Snow
	SnowGrains
	RainShowers
	SnowShowers
	Thunderstorm
	ThunderstormHail
)

var AllWeatherConditions = []WeatherCondition{
	Clear,
	PartlyCloudy,
	Cloudy,
	Overcast,
	Fog,
	Drizzle,
	Rain,
	FreezingRain,
	RainShowers,
	Snow,
	SnowGrains,
	SnowShowers,
	Thunderstorm,
	ThunderstormHail,
}

func (w WeatherCondition) String() string {
	switch w {
	case Clear:
		return "clear"
	case PartlyCloudy:
		return "partly-cloudy"
	case Cloudy:
		return "cloudy"
	case Overcast:
		return "overcast"
	case Fog:
		return "fog"
	case Drizzle:
		return "drizzle"
	case Rain:
		return "rain"
	case FreezingRain:
		return "freezing-rain"
	case RainShowers:
		return "rain-showers"
	case Snow:
		return "snow"
	case SnowGrains:
		return "snow-grains"
	case SnowShowers:
		return "snow-showers"
	case Thunderstorm:
		return "thunderstorm"
	case ThunderstormHail:
		return "thunderstorm-hail"
	default:
		return "unknown"
	}
}

func (w WeatherCondition) Description() string {
	isZH := CurrentLanguage == "zh"
	switch w {
	case Clear:
		if isZH {
			return "晴"
		}
		return "Clear"
	case PartlyCloudy:
		if isZH {
			return "部分多云"
		}
		return "Partly Cloudy"
	case Cloudy:
		if isZH {
			return "阴天"
		}
		return "Cloudy"
	case Overcast:
		if isZH {
			return "阴沉沉"
		}
		return "Overcast"
	case Fog:
		if isZH {
			return "雾"
		}
		return "Fog"
	case Drizzle:
		if isZH {
			return "毛毛雨"
		}
		return "Drizzle"
	case Rain:
		if isZH {
			return "雨"
		}
		return "Rain"
	case FreezingRain:
		if isZH {
			return "冻雨"
		}
		return "Freezing Rain"
	case RainShowers:
		if isZH {
			return "阵雨"
		}
		return "Rain Showers"
	case Snow:
		if isZH {
			return "雪"
		}
		return "Snow"
	case SnowGrains:
		if isZH {
			return "雪粒"
		}
		return "Snow Grains"
	case SnowShowers:
		if isZH {
			return "阵雪"
		}
		return "Snow Showers"
	case Thunderstorm:
		if isZH {
			return "雷暴"
		}
		return "Thunderstorm"
	case ThunderstormHail:
		if isZH {
			return "雷暴冰雹"
		}
		return "Thunderstorm with Hail"
	default:
		if isZH {
			return "未知"
		}
		return "Unknown"
	}
}

func (w WeatherCondition) Group() string {
	switch w {
	case Clear, PartlyCloudy, Cloudy, Overcast:
		return "Clear Skies"
	case Fog, Drizzle, Rain, FreezingRain, RainShowers:
		return "Precipitation"
	case Snow, SnowGrains, SnowShowers:
		return "Snow"
	case Thunderstorm, ThunderstormHail:
		return "Storms"
	default:
		return "Other"
	}
}

func ParseWeatherCondition(s string) (WeatherCondition, error) {
	normalized := strings.ToLower(strings.ReplaceAll(s, "_", "-"))
	for _, cond := range AllWeatherConditions {
		if cond.String() == normalized {
			return cond, nil
		}
	}
	return Clear, &UnknownWeatherConditionError{Value: s}
}

type UnknownWeatherConditionError struct {
	Value string
}

func (e *UnknownWeatherConditionError) Error() string {
	return "Unknown weather condition: '" + e.Value + "'"
}

// ========================
// 🌧 Intensities
// ========================

type RainIntensity int

const (
	RainNone    RainIntensity = iota // 无雨
	RainDrizzle                      // 毛毛雨
	RainLight                        // 小雨
	RainHeavy                        // 大雨
	RainStorm                        // 暴风雨
)

type SnowIntensity int

const (
	SnowNone   SnowIntensity = iota // 无雪
	SnowLight                       // 小雪
	SnowMedium                      // 中雪
	SnowHeavy                       // 大雪
)

type FogIntensity int

const (
	FogNone   FogIntensity = iota // 无雾
	FogLight                      // 轻雾
	FogMedium                     // 中雾
	FogHeavy                      // 浓雾
)

// ========================
// ☁️ Cloud Coverage
// ========================

type CloudCoverage int

const (
	CloudNone      CloudCoverage = iota
	CloudFew                     // 少量云 (1-2朵)
	CloudScattered               // 疏云 (3-5朵)
	CloudBroken                  // 碎云 (6-8朵)
	CloudOvercast                // 阴天 (满天云)
)

// CloudDensity 返回云的密度百分比 (0.0-1.0)
func (c CloudCoverage) Density() float64 {
	switch c {
	case CloudNone:
		return 0.0
	case CloudFew:
		return 0.15
	case CloudScattered:
		return 0.35
	case CloudBroken:
		return 0.65
	case CloudOvercast:
		return 0.95
	default:
		return 0.0
	}
}

// ========================
// 🌤 Weather Properties
// ========================

func (w WeatherCondition) RainIntensity() RainIntensity {
	switch w {
	case Drizzle:
		return RainDrizzle
	case Rain, RainShowers:
		return RainLight
	case FreezingRain, Thunderstorm:
		return RainHeavy
	case ThunderstormHail:
		return RainStorm
	default:
		return RainNone
	}
}

func (w WeatherCondition) SnowIntensity() SnowIntensity {
	switch w {
	case SnowGrains:
		return SnowLight
	case SnowShowers:
		return SnowMedium
	case Snow:
		return SnowHeavy
	default:
		return SnowNone
	}
}

func (w WeatherCondition) FogIntensity() FogIntensity {
	switch w {
	case Fog:
		return FogHeavy
	case Drizzle:
		return FogLight
	default:
		return FogNone
	}
}

// CloudCoverage 返回云量等级
func (w WeatherCondition) CloudCoverage() CloudCoverage {
	switch w {
	case Clear:
		return CloudNone
	case PartlyCloudy:
		return CloudFew
	case Cloudy:
		return CloudScattered
	case Overcast:
		return CloudOvercast
	case Fog:
		return CloudOvercast
	case Drizzle, Rain, FreezingRain, RainShowers:
		return CloudBroken
	case Snow, SnowGrains, SnowShowers:
		return CloudBroken
	case Thunderstorm, ThunderstormHail:
		return CloudOvercast
	default:
		return CloudNone
	}
}

// SunVisibility 返回太阳可见度 (0.0-1.0)
func (w WeatherCondition) SunVisibility() float64 {
	switch w {
	case Clear:
		return 1.0 // 完全可见
	case PartlyCloudy:
		return 0.7 // 部分遮挡
	case Cloudy:
		return 0.4 // 大部分遮挡
	case Overcast, Fog:
		return 0.1 // 几乎不可见
	default:
		return 0.0 // 完全不可见
	}
}

// MoonVisibility 返回月亮可见度 (0.0-1.0)
func (w WeatherCondition) MoonVisibility() float64 {
	switch w {
	case Clear:
		return 1.0
	case PartlyCloudy:
		return 0.8
	case Cloudy:
		return 0.5
	case Overcast, Fog:
		return 0.2
	default:
		return 0.0
	}
}

// IsRaining 是否下雨
func (w WeatherCondition) IsRaining() bool {
	switch w {
	case Drizzle, Rain, RainShowers, FreezingRain, Thunderstorm, ThunderstormHail:
		return true
	default:
		return false
	}
}

// IsSnowing 是否下雪
func (w WeatherCondition) IsSnowing() bool {
	switch w {
	case Snow, SnowGrains, SnowShowers:
		return true
	default:
		return false
	}
}

// IsThunderstorm 是否雷暴
func (w WeatherCondition) IsThunderstorm() bool {
	return w == Thunderstorm || w == ThunderstormHail
}

// IsCloudy 是否多云
func (w WeatherCondition) IsCloudy() bool {
	switch w {
	case PartlyCloudy, Cloudy, Overcast:
		return true
	default:
		return false
	}
}

// IsFoggy 是否有雾
func (w WeatherCondition) IsFoggy() bool {
	return w == Fog
}

// ShouldShowCelestial 是否显示天体（太阳/月亮/星星）
func (w WeatherCondition) ShouldShowCelestial() bool {
	return !w.IsRaining() && !w.IsSnowing() && !w.IsThunderstorm() && !w.IsFoggy()
}

// ========================
// 🌡️ Units
// ========================

type TemperatureUnit int

const (
	Celsius TemperatureUnit = iota
	Fahrenheit
)

func (t TemperatureUnit) String() string {
	switch t {
	case Celsius:
		return "celsius"
	case Fahrenheit:
		return "fahrenheit"
	default:
		return "celsius"
	}
}

type WindSpeedUnit int

const (
	Kmh WindSpeedUnit = iota
	Ms
	Mph
	Kn
)

func (u WindSpeedUnit) String() string {
	switch u {
	case Kmh:
		return "km/h"
	case Ms:
		return "m/s"
	case Mph:
		return "mph"
	case Kn:
		return "kn"
	default:
		return "km/h"
	}
}

type PrecipitationUnit int

const (
	Mm PrecipitationUnit = iota
	Inch
)

func (p PrecipitationUnit) String() string {
	switch p {
	case Mm:
		return "mm"
	case Inch:
		return "inch"
	default:
		return "mm"
	}
}

// ParseTemperatureUnit 解析温度单位
func ParseTemperatureUnit(s string) TemperatureUnit {
	switch s {
	case "fahrenheit", "f":
		return Fahrenheit
	default:
		return Celsius
	}
}

// ParseWindSpeedUnit 解析风速单位
func ParseWindSpeedUnit(s string) WindSpeedUnit {
	switch s {
	case "ms", "m/s":
		return Ms
	case "mph":
		return Mph
	case "kn":
		return Kn
	default:
		return Kmh
	}
}

// ParsePrecipitationUnit 解析降水量单位
func ParsePrecipitationUnit(s string) PrecipitationUnit {
	switch s {
	case "inch":
		return Inch
	default:
		return Mm
	}
}

// WeatherUnits 天气单位配置
type WeatherUnits struct {
	Temperature   TemperatureUnit
	WindSpeed     WindSpeedUnit
	Precipitation PrecipitationUnit
}

// ========================
// 🌤 Weather Data
// ========================

type CelestialEvents struct {
	IsDay       bool
	Sunrise     string
	Sunset      string
	SolarNoon   string
	DayLength   int
	NightLength int
}

func NewCelestialEvents(isDay bool) CelestialEvents {
	return CelestialEvents{
		IsDay:       isDay,
		Sunrise:     "06:00",
		Sunset:      "18:00",
		SolarNoon:   "12:00",
		DayLength:   12 * 60,
		NightLength: 12 * 60,
	}
}

type WeatherData struct {
	Condition     WeatherCondition
	Temperature   float64
	Precipitation float64
	WindSpeed     float64
	WindDirection float64
	Sun           CelestialEvents
	MoonPhase     *float64
	Timestamp     string
	Attribution   string
}

type WeatherConditions struct {
	Condition      WeatherCondition
	IsRaining      bool
	IsSnowing      bool
	IsThunderstorm bool
	IsCloudy       bool
	IsFoggy        bool
	Sun            CelestialEvents
}

// GetWindDirectionString 返回中文风向（北、东北、东...）
func (wd *WeatherData) GetWindDirectionString() string {
	angle := wd.WindDirection
	angle = modulo(angle, 360)
	isZH := CurrentLanguage == "zh"

	if isZH {
		switch {
		case angle >= 337.5 || angle < 22.5:
			return "北风"
		case angle >= 22.5 && angle < 67.5:
			return "东北风"
		case angle >= 67.5 && angle < 112.5:
			return "东风"
		case angle >= 112.5 && angle < 157.5:
			return "东南风"
		case angle >= 157.5 && angle < 202.5:
			return "南风"
		case angle >= 202.5 && angle < 247.5:
			return "西南风"
		case angle >= 247.5 && angle < 292.5:
			return "西风"
		case angle >= 292.5 && angle < 337.5:
			return "西北风"
		default:
			return "未知风向"
		}
	}
	return wd.GetWindDirectionEN()
}

// GetWindDirectionEN 返回英文简写 N/NE/E/SE/S/SW/W/NW
func (wd *WeatherData) GetWindDirectionEN() string {
	angle := modulo(wd.WindDirection, 360)
	switch {
	case angle >= 337.5 || angle < 22.5:
		return "N"
	case angle >= 22.5 && angle < 67.5:
		return "NE"
	case angle >= 67.5 && angle < 112.5:
		return "E"
	case angle >= 112.5 && angle < 157.5:
		return "SE"
	case angle >= 157.5 && angle < 202.5:
		return "S"
	case angle >= 202.5 && angle < 247.5:
		return "SW"
	case angle >= 247.5 && angle < 292.5:
		return "W"
	case angle >= 292.5 && angle < 337.5:
		return "NW"
	default:
		return "UNKNOWN"
	}
}

// modulo 浮点取模，保证角度落在 [0,360)
func modulo(x, mod float64) float64 {
	res := x - mod*float64(int(x/mod))
	if res < 0 {
		res += mod
	}
	return res
}

func (w *WeatherConditions) ShouldShowCelestial() bool {
	return !w.IsRaining && !w.IsSnowing && !w.IsThunderstorm && !w.IsFoggy
}

// ShouldShowFireflies 根据天气条件判断是否显示萤火虫
// 条件：
// 1. 必须是晚上（非白天）
// 2. 温度 > 15°C（温暖夜晚）
// 3. 天气晴朗或少云（Clear 或 PartlyCloudy）
// 4. 不下雨、不打雷、不下雪
func (w *WeatherConditions) ShouldShowFireflies(temperature float64, isDay bool) bool {
	// 必须是晚上
	if isDay {
		return false
	}

	// 温度必须 > 15°C
	isWarm := temperature > 15.0

	// 天气必须晴朗或少云
	isClearNight := w.Condition == Clear || w.Condition == PartlyCloudy

	// 不下雨、不打雷、不下雪
	return isWarm && isClearNight && !w.IsRaining && !w.IsThunderstorm && !w.IsSnowing
}

func FromWeatherData(data *WeatherData) *WeatherConditions {
	return &WeatherConditions{
		Condition:      data.Condition,
		IsRaining:      data.Condition.IsRaining(),
		IsSnowing:      data.Condition.IsSnowing(),
		IsThunderstorm: data.Condition.IsThunderstorm(),
		IsCloudy:       data.Condition.IsCloudy(),
		IsFoggy:        data.Condition.IsFoggy(),
		Sun:            data.Sun,
	}
}

type WeatherLocation struct {
	Latitude  float64
	Longitude float64
	Elevation *float64
}
