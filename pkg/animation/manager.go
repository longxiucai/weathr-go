package animation

import (
	"math/rand"
	"time"

	"github.com/longxiucai/weathr-go/pkg/render"
	"github.com/longxiucai/weathr-go/pkg/types"
)

type AnimationManager struct {
	width  int
	height int

	condition     types.WeatherCondition
	rainIntensity types.RainIntensity
	snowIntensity types.SnowIntensity
	fogIntensity  types.FogIntensity
	cloudCoverage types.CloudCoverage

	windSpeed     float32
	windDirection float32
	moonPhase     float64
	showLeaves    bool

	windField *WindField
	rng       *rand.Rand

	raindrops       []raindrop
	splashes        []splash
	snowflakes      []snowflake
	fogWisps        []fogWisp
	stars           []star
	shootingStar    *shootingStar
	fireflies       []firefly
	leaves           []leaf
	leafSpawnCounter int
	clouds          []cloud
	lightningBolts  []lightningBolt
	lightningState  lightningState
	lightningTimer  int
	nextLightningIn int
	lightningFlash  bool

	sunVisibility  float64
	moonVisibility float64
}

func NewAnimationManager(width, height int, showLeaves bool) *AnimationManager {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	stars := make([]star, 100)
	for i := range stars {
		stars[i] = star{
			x:       rng.Intn(width),
			y:       rng.Intn(height / 2),
			twinkle: rng.Float64(),
			bright:  rng.Float64() > 0.5,
		}
	}

	return &AnimationManager{
		width:          width,
		height:         height,
		showLeaves:     showLeaves,
		rng:            rng,
		windField:      NewWindField(),
		stars:          stars,
		sunVisibility:  1.0,
		moonVisibility: 1.0,
		cloudCoverage:  types.CloudNone,
	}
}

func (m *AnimationManager) UpdateCondition(condition types.WeatherCondition) {
	prevCondition := m.condition

	m.condition = condition
	m.rainIntensity = condition.RainIntensity()
	m.snowIntensity = condition.SnowIntensity()
	m.fogIntensity = condition.FogIntensity()
	m.cloudCoverage = condition.CloudCoverage()
	m.sunVisibility = condition.SunVisibility()
	m.moonVisibility = condition.MoonVisibility()

	// --- 天气转换处理：清理不再需要的粒子 ---

	// 雨停了：清除雨滴和水花
	wasRaining := prevCondition.IsRaining()
	nowRaining := condition.IsRaining()
	if wasRaining && !nowRaining {
		m.raindrops = nil
		m.splashes = nil
	}

	// 雪停了：清除雪花
	wasSnowing := prevCondition.IsSnowing()
	nowSnowing := condition.IsSnowing()
	if wasSnowing && !nowSnowing {
		m.snowflakes = nil
	}

	// 雾散了：清除雾气
	wasFoggy := prevCondition.IsFoggy()
	nowFoggy := condition.IsFoggy()
	if wasFoggy && !nowFoggy {
		m.fogWisps = nil
	}

	// 雷暴结束：清除闪电并重置状态机
	wasThunder := prevCondition.IsThunderstorm()
	nowThunder := condition.IsThunderstorm()
	if wasThunder && !nowThunder {
		m.lightningBolts = nil
		m.lightningFlash = false
		m.lightningState = lightningIdle
		m.lightningTimer = 0
	}

	// --- 新天气条件初始化 ---

	if nowRaining {
		count := m.getRainCount()
		if len(m.raindrops) != count {
			m.raindrops = make([]raindrop, count)
			for i := range m.raindrops {
				m.raindrops[i] = m.newRaindrop()
			}
		}
	}

	if nowSnowing {
		count := m.getSnowCount()
		if len(m.snowflakes) != count {
			m.snowflakes = make([]snowflake, count)
			for i := range m.snowflakes {
				m.snowflakes[i] = m.newSnowflake()
			}
		}
	}

	m.updateCloudCount()
}

func (m *AnimationManager) getRainCount() int {
	switch m.rainIntensity {
	case types.RainNone:
		return 0
	case types.RainDrizzle:
		return 30
	case types.RainLight:
		return 80
	case types.RainHeavy:
		return 150
	case types.RainStorm:
		return 250
	default:
		return 50
	}
}

func (m *AnimationManager) getSnowCount() int {
	switch m.snowIntensity {
	case types.SnowNone:
		return 0
	case types.SnowLight:
		return 30
	case types.SnowMedium:
		return 70
	case types.SnowHeavy:
		return 120
	default:
		return 50
	}
}

func (m *AnimationManager) updateCloudCount() {
	targetCount := 0
	switch m.cloudCoverage {
	case types.CloudNone:
		targetCount = 0
	case types.CloudFew:
		targetCount = 2
	case types.CloudScattered:
		targetCount = 4
	case types.CloudBroken:
		targetCount = 6
	case types.CloudOvercast:
		targetCount = m.width / 25
	}

	if len(m.clouds) < targetCount {
		needAdd := targetCount - len(m.clouds)
		for i := 0; i < needAdd; i++ {
			m.clouds = append(m.clouds, m.newCloud(
				m.rng.Float64()*float64(m.width),
				m.getCloudColor(),
				0,
			))
		}
	} else if len(m.clouds) > targetCount {
		keepCount := targetCount
		if keepCount > 0 {
			m.clouds = m.clouds[:keepCount]
		} else {
			m.clouds = nil
		}
	}
}

func (m *AnimationManager) getCloudColor() render.Color {
	switch m.condition {
	case types.Clear, types.PartlyCloudy:
		return render.ColorWhite
	case types.Cloudy:
		return render.ColorLightGrey
	case types.Overcast:
		return render.ColorDarkGrey
	case types.Rain, types.RainShowers, types.Drizzle, types.Thunderstorm, types.ThunderstormHail:
		return render.NewColor(120, 120, 130)
	case types.Snow, types.SnowShowers, types.SnowGrains:
		return render.NewColor(200, 210, 220)
	default:
		return render.ColorLightGrey
	}
}

func (m *AnimationManager) UpdateSnowIntensity(intensity types.SnowIntensity) {
	m.snowIntensity = intensity

	count := 0
	switch intensity {
	case types.SnowLight:
		count = 20
	case types.SnowMedium:
		count = 50
	case types.SnowHeavy:
		count = 100
	}

	m.snowflakes = make([]snowflake, count)
	for i := range m.snowflakes {
		m.snowflakes[i] = m.newSnowflake()
	}
}

func (m *AnimationManager) UpdateWind(speed, direction float32) {
	m.windSpeed = speed
	m.windDirection = direction
}

func (m *AnimationManager) UpdateFogIntensity(i types.FogIntensity) {
	m.fogIntensity = i
}

func (m *AnimationManager) UpdateMoonPhase(p float64) {
	m.moonPhase = p
}

func (m *AnimationManager) OnResize(w, h int) {
	m.width = w
	m.height = h

	// 移除窗口缩小后越界的叶子
	n := 0
	for _, l := range m.leaves {
		if l.y < float64(h) && l.x > -10.0 && l.x < float64(w)+10.0 {
			m.leaves[n] = l
			n++
		}
	}
	m.leaves = m.leaves[:n]
}

func (m *AnimationManager) RenderBackground(
	r *render.TerminalRenderer,
	conditions *types.WeatherConditions,
	isNight bool,
	temperature float64,
	horizonY int,
) {
	m.updateClouds()
	m.renderClouds(r)

	if conditions.ShouldShowCelestial() {
		if isNight {
			m.renderStars(r)
			if m.moonVisibility > 0.1 {
				m.renderMoon(r)
			}
		} else {
			if m.sunVisibility > 0.1 {
				m.renderSun(r)
			}
		}
	}

	if conditions.ShouldShowFireflies(temperature, !isNight) {
		targetCount := m.width / 15
		if targetCount < 3 {
			targetCount = 3
		}

		if len(m.fireflies) < targetCount {
			m.fireflies = append(m.fireflies, m.newFirefly(horizonY))
		}
		m.renderFireflies(r, horizonY)
	}
}

func (m *AnimationManager) RenderForeground(
	r *render.TerminalRenderer,
	conditions *types.WeatherConditions,
) {
	if conditions.IsRaining && m.rainIntensity >= 0 {
		m.renderRain(r)
	}

	if conditions.IsSnowing && m.snowIntensity >= 0 {
		m.renderSnow(r)
	}

	if conditions.IsFoggy && m.fogIntensity >= 0 {
		m.renderFog(r)
	}

	if conditions.IsThunderstorm {
		m.updateThunderstorm()
		m.renderThunderstorm(r)
	}

	// 落叶：仅在 showLeaves 开启且不下雨、不雷暴、不下雪时显示（对齐 Rust 版）
	if m.showLeaves && !conditions.IsRaining && !conditions.IsThunderstorm && !conditions.IsSnowing {
		// 容量：max(10, width/8)
		maxLeaves := m.width / 8
		if maxLeaves < 10 {
			maxLeaves = 10
		}

		// 首次生成：散布全屏
		if len(m.leaves) == 0 {
			initialCount := m.width / 10
			if initialCount < 5 {
				initialCount = 5
			}
			for i := 0; i < initialCount; i++ {
				m.leaves = append(m.leaves, m.newLeaf(true))
			}
		}

		// 持续生成：每 15 帧，70% 概率在顶部生成 1 片
		m.leafSpawnCounter++
		if m.leafSpawnCounter >= 15 {
			m.leafSpawnCounter = 0
			if m.rng.Float64() < 0.7 && len(m.leaves) < maxLeaves {
				m.leaves = append(m.leaves, m.newLeaf(false))
			}
		}

		// 硬上限截断
		if len(m.leaves) > maxLeaves {
			m.leaves = m.leaves[:maxLeaves]
		}

		m.renderLeaves(r)
	}
}
