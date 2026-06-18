package animation

import (
	"math"
	"math/rand"
	"time"

	"github.com/veirt/weathr/internal/render"
	"github.com/veirt/weathr/internal/types"
)

// ========================
// 🌪 Wind Field (Perlin-like turbulence)
// ========================

type WindField struct {
	time float64
}

func NewWindField() *WindField {
	return &WindField{}
}

func hash(x, y float64) float64 {
	n := math.Sin(x*127.1+y*311.7) * 43758.5453
	return n - math.Floor(n)
}

func smoothstep(t float64) float64 {
	return t * t * (3 - 2*t)
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func noise(x, y float64) float64 {
	x0 := math.Floor(x)
	y0 := math.Floor(y)

	x1 := x0 + 1
	y1 := y0 + 1

	sx := smoothstep(x - x0)
	sy := smoothstep(y - y0)

	n00 := hash(x0, y0)
	n10 := hash(x1, y0)
	n01 := hash(x0, y1)
	n11 := hash(x1, y1)

	a := lerp(n00, n10, sx)
	b := lerp(n01, n11, sx)

	return lerp(a, b, sy)
}

func (w *WindField) Sample(x, y float64) (float64, float64) {
	w.time += 0.0005

	t := w.time

	n1 := noise(x*0.01+t, y*0.01)
	n2 := noise(x*0.02-t, y*0.02+t)
	n3 := noise(x*0.005, y*0.005+t)

	wx := (n1*2 - 1) + (n2*2-1)*0.5
	wy := (n3*2 - 1)

	return wx, wy
}

// ========================
// 🌧 Entities
// ========================

// raindrop - 参考Rust原版实现
type raindrop struct {
	x, y      float64
	vx, vy    float64
	speed     float64
	length    int
	character rune
	color     render.Color
	zIndex    int // 0=背景(远), 1=前景(近)
}

// splash - 雨滴落地溅起效果
type splash struct {
	x, y     int
	timer    int
	maxTimer int
}

// fogWisp - 雾气粒子（参考Rust原版）
type fogWisp struct {
	x, y        float64
	speedX      float64
	character   rune
	color       render.Color
	lifetime    int
	maxLifetime int
}

type snowflake struct {
	x, y   float64
	vx, vy float64
	speed  float64
	size   int
}

type star struct {
	x, y    int
	twinkle float64
	bright  bool
}

// shootingStar - 流星效果（参考Rust原版）
type shootingStar struct {
	x, y     float64
	speedX   float64
	speedY   float64
	length   int
	active   bool
	lifetime int
}

type firefly struct {
	x          float64
	y          float64
	vx         float64
	vy         float64
	glowPhase  float64
	glowSpeed  float64
	brightness float64
}

type leaf struct {
	x, y     float64
	rotation float64
	speed    float64
}

// ========================
// 🎛 AnimationManager
// ========================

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
	splashes        []splash // 雨滴落地溅起
	snowflakes      []snowflake
	fogWisps        []fogWisp // 雾气粒子
	stars           []star
	shootingStar    *shootingStar // 流星效果
	fireflies       []firefly
	leaves          []leaf
	clouds          []cloud
	lightningBolts  []lightningBolt
	lightningState  lightningState
	lightningTimer  int
	nextLightningIn int
	lightningFlash  bool

	// 新增：太阳/月亮可见度
	sunVisibility  float64
	moonVisibility float64
}

// ========================
// 🧱 Constructor
// ========================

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

// ========================
// 🎛 Update Methods
// ========================

func (m *AnimationManager) UpdateCondition(condition types.WeatherCondition) {
	m.condition = condition
	m.rainIntensity = condition.RainIntensity()
	m.snowIntensity = condition.SnowIntensity()
	m.fogIntensity = condition.FogIntensity()
	m.cloudCoverage = condition.CloudCoverage()
	m.sunVisibility = condition.SunVisibility()
	m.moonVisibility = condition.MoonVisibility()

	// 更新雨滴数量
	if condition.IsRaining() {
		count := m.getRainCount()
		if len(m.raindrops) != count {
			m.raindrops = make([]raindrop, count)
			for i := range m.raindrops {
				m.raindrops[i] = m.newRaindrop()
			}
		}
	}

	// 更新雪花数量
	if condition.IsSnowing() {
		count := m.getSnowCount()
		if len(m.snowflakes) != count {
			m.snowflakes = make([]snowflake, count)
			for i := range m.snowflakes {
				m.snowflakes[i] = m.newSnowflake()
			}
		}
	}

	// 更新云层
	m.updateCloudCount()
}

func (m *AnimationManager) getRainCount() int {
	switch m.rainIntensity {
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
	// 根据云量等级调整云的数量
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
		targetCount = m.width / 25 // 满天云
	}

	// 逐渐调整云的数量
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
		// 随机移除一些云
		keepCount := targetCount
		if keepCount > 0 {
			m.clouds = m.clouds[:keepCount]
		} else {
			m.clouds = nil
		}
	}
}

func (m *AnimationManager) getCloudColor() render.Color {
	// 根据天气条件返回不同的云颜色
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

func (m *AnimationManager) newRaindrop() raindrop {
	// 参考Rust原版实现
	zIndex := 0
	if m.rng.Float64() > 0.5 {
		zIndex = 1
	}

	// 根据雨强度设置速度、字符和颜色
	var speedY float64
	var chars []rune
	var color render.Color

	switch m.rainIntensity {
	case types.RainDrizzle:
		// 毛毛雨：慢速，小点，青色
		if zIndex == 1 {
			speedY = 0.4
			color = render.ColorCyan
		} else {
			speedY = 0.2
			color = render.ColorDarkGrey
		}
		chars = []rune{'.', ','}

	case types.RainLight:
		// 小雨：中速，竖线，白色
		if zIndex == 1 {
			speedY = 0.7
			color = render.ColorWhite
		} else {
			speedY = 0.4
			color = render.ColorDarkGrey
		}
		chars = []rune{'|', ':', '.'}

	case types.RainHeavy:
		// 大雨：较快，粗竖线，青色
		if zIndex == 1 {
			speedY = 0.9
			color = render.ColorCyan
		} else {
			speedY = 0.6
			color = render.ColorDarkGrey
		}
		chars = []rune{'|', ':'}

	case types.RainStorm:
		// 暴雨：最快，斜线，白色
		if zIndex == 1 {
			speedY = 1.8
			color = render.ColorWhite
		} else {
			speedY = 1.2
			color = render.ColorDarkGrey
		}
		// 根据风向选择斜线方向
		if m.windSpeed > 0 {
			chars = []rune{'\\'}
		} else {
			chars = []rune{'/'}
		}
	default:
		speedY = 0.5
		color = render.ColorLightBlue
		chars = []rune{'|'}
	}

	charIdx := m.rng.Intn(len(chars))

	// 基础风速（参考Rust）
	baseWind := 0.0
	switch m.rainIntensity {
	case types.RainDrizzle:
		baseWind = 0.05
	case types.RainLight:
		baseWind = 0.1
	case types.RainHeavy:
		baseWind = 0.15
	case types.RainStorm:
		baseWind = 0.8
	}

	// 风向影响（参考Rust原版 set_wind）
	directionRad := float64(m.windDirection) * math.Pi / 180.0
	windX := -math.Sin(directionRad)
	speedFactor := float64(m.windSpeed) / 20.0
	appliedWind := speedFactor * windX * 0.5 // 风对雨的影响因子

	// 随机起始位置（允许屏幕外生成）
	span := m.width * 2
	x := m.rng.Float64()*float64(span) - float64(m.width)*0.5

	return raindrop{
		x:         x,
		y:         0,
		vx:        baseWind + appliedWind + (m.rng.Float64()*0.1 - 0.05),
		vy:        speedY + m.rng.Float64()*0.2,
		speed:     0,
		length:    1,
		character: chars[charIdx],
		color:     color,
		zIndex:    zIndex,
	}
}

// ========================
// ❄ Snow (保留原有的风场效果！)
// ========================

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

func (m *AnimationManager) newSnowflake() snowflake {
	return snowflake{
		x:     m.rng.Float64() * float64(m.width),
		y:     -5 - m.rng.Float64()*10,
		vx:    0,
		vy:    0,
		speed: 0.5 + m.rng.Float64()*1.5,
		size:  1 + m.rng.Intn(2),
	}
}

// ========================
// 🌬 Wind / Control
// ========================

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
}

// ========================
// 🌌 BACKGROUND
// ========================

func (m *AnimationManager) RenderBackground(
	r *render.TerminalRenderer,
	conditions *types.WeatherConditions,
	isNight bool,
	temperature float64,
	horizonY int,
) {

	// 更新云层
	m.updateClouds()
	m.renderClouds(r)

	// 根据可见度显示天体
	if conditions.ShouldShowCelestial() {
		if isNight {
			// 显示星星和月亮
			m.renderStars(r)
			if m.moonVisibility > 0.1 {
				m.renderMoon(r)
			}
		} else {
			// 显示太阳
			if m.sunVisibility > 0.1 {
				m.renderSun(r)
			}
		}
	}

	// 夜晚的萤火虫（根据天气条件判断）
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

	// 落叶效果
	if m.showLeaves {
		if len(m.leaves) < 10 {
			m.leaves = append(m.leaves, m.newLeaf())
		}
		m.renderLeaves(r)
	}
}

// ========================
// 🌫 FOREGROUND
// ========================

func (m *AnimationManager) RenderForeground(
	r *render.TerminalRenderer,
	conditions *types.WeatherConditions,
) {
	if conditions.IsRaining && m.rainIntensity >= 0 {
		m.renderRain(r)
	}

	// ❄️ 保留原有的雪粒子风场效果！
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
}

// ========================
// 🌟 STARS (增强版)
// ========================
func (m *AnimationManager) renderStars(r *render.TerminalRenderer) {
	// 月亮区域（用于排除星星渲染）
	moonX := m.width - 55
	moonY := 3
	moonWidth := 13 // 最大月亮宽度
	moonHeight := 7 // 最大月亮高度

	for i, st := range m.stars {

		// =========================
		// 0. 排除月亮区域（关键修复）
		// =========================
		if st.x >= moonX && st.x < moonX+moonWidth &&
			st.y >= moonY && st.y < moonY+moonHeight {
			continue // 跳过月亮区域
		}

		// =========================
		// 1. 稳定周期推进（关键）
		// =========================
		st.twinkle += 0.0025 + m.rng.Float64()*0.0008

		if st.twinkle > 1 {
			st.twinkle -= 1
			st.bright = !st.bright
		}

		// =========================
		// 2. 云层影响（轻微，不破坏结构）
		// =========================
		cloud := m.cloudCoverage.Density()

		// =========================
		// 3. 生成“单峰呼吸曲线”（核心）
		//    小 → 大 → 小（不会回跳）
		// =========================
		phase := st.twinkle
		var b float64

		if phase < 0.5 {
			b = phase * 2
		} else {
			b = (1 - phase) * 2
		}

		// 云层衰减
		b *= (1.0 - cloud*0.6)

		x := st.x
		y := st.y

		if x < 0 || x >= m.width || y < 0 || y >= m.height {
			m.stars[i] = st
			continue
		}

		// =========================
		// 4. 星等系统（完全保留逻辑，只统一白色）
		// =========================
		switch {

		// 超亮星（主星）
		case b > 0.85 && st.bright:
			r.RenderChar(x, y, '★', render.ColorWhite)

		// 亮星
		case b > 0.65:
			r.RenderChar(x, y, '✦', render.ColorWhite)

		// 中等星
		case b > 0.35:
			r.RenderChar(x, y, '·', render.ColorWhite)

		// 暗星（背景层）
		case b > 0.15:
			r.RenderChar(x, y, '.', render.ColorWhite)

		// 极暗星（几乎不可见）
		case b > 0.05:
			r.RenderChar(x, y, '`', render.ColorWhite)
		}

		m.stars[i] = st
	}

	// =========================
	// 5. 流星效果（参考Rust原版）
	// =========================
	m.updateAndRenderShootingStar(r)
}

// ========================
// 💫 SHOOTING STAR (流星效果 - 参考Rust原版)
// ========================

func (m *AnimationManager) updateAndRenderShootingStar(r *render.TerminalRenderer) {
	// 更新现有流星
	if m.shootingStar != nil && m.shootingStar.active {
		m.shootingStar.x += m.shootingStar.speedX
		m.shootingStar.y += m.shootingStar.speedY
		m.shootingStar.lifetime++

		// 流星超出屏幕或生命周期结束
		if m.shootingStar.x < 0 || m.shootingStar.y >= float64(m.height) ||
			m.shootingStar.lifetime > 50 {
			m.shootingStar = nil
		}
	} else {
		// 随机生成新流星 (0.5%概率每帧)
		if m.rng.Float64() < 0.005 {
			halfWidth := m.width / 2
			quarterWidth := m.width / 4
			quarterHeight := m.height / 4

			if halfWidth > 0 && quarterHeight > 0 {
				startX := quarterWidth + m.rng.Intn(halfWidth)
				startY := m.rng.Intn(quarterHeight)

				// 随机方向（左或右）
				var speedX float64
				if m.rng.Intn(2) == 0 {
					speedX = 1.5
				} else {
					speedX = -1.5
				}

				m.shootingStar = &shootingStar{
					x:        float64(startX),
					y:        float64(startY),
					speedX:   speedX,
					speedY:   0.5 + m.rng.Float64()*0.5,
					length:   5 + m.rng.Intn(3),
					active:   true,
					lifetime: 0,
				}
			}
		}
	}

	// 渲染流星
	if m.shootingStar != nil && m.shootingStar.active {
		// 流星头部
		headX := int(m.shootingStar.x)
		headY := int(m.shootingStar.y)

		if headX >= 0 && headX < m.width && headY >= 0 && headY < m.height {
			r.RenderChar(headX, headY, '*', render.ColorWhite)
		}

		// 流星尾巴
		for i := 1; i < m.shootingStar.length; i++ {
			trailX := int(m.shootingStar.x - m.shootingStar.speedX*float64(i))
			trailY := int(m.shootingStar.y - m.shootingStar.speedY*float64(i))

			if trailX >= 0 && trailX < m.width && trailY >= 0 && trailY < m.height {
				var ch rune
				if i == 1 {
					ch = '+'
				} else {
					ch = '.'
				}
				r.RenderChar(trailX, trailY, ch, render.ColorWhite)
			}
		}
	}
}

// ========================
// 🌙 MOON (增强版 - 根据可见度调整大小)
// ========================
func (m *AnimationManager) renderMoon(r *render.TerminalRenderer) {
	moonX := m.width - 55
	moonY := 3

	// 根据可见度选择月亮图案大小
	var moon []string
	if m.moonVisibility > 0.7 {
		// 大而明亮的月亮
		// moon = []string{
		// 	"         ___---___                    ",
		// 	"      .--         --.      ",
		// 	"    ./   ()      .-. \\.",
		// 	"   /   o    .   (   )  \\",
		// 	"  / .            '-'    \\         ",
		// 	" | ()    .  O         .  |      ",
		// 	"|    o           ()       |",
		// 	"|       .--.          O   |            ",
		// 	" | .   |    |            |",
		// 	"  \\    `.__.'    o   .  /    ",
		// 	"   \\                   /                    ",
		// 	"    `\\  o    ()      /'",
		// 	"      `--___   ___--'",
		// 	"            ---",
		// }
		moon = []string{
			"    _..._    ",
			"  .::::@::.  ",
			".:::@@@@@:::. ",
			":::@@@@@::::: ",
			" ::@@@::::::: ",
			" `:::::::::' ",
			"   `':::'`   ",
		}
	} else if m.moonVisibility > 0.4 {
		// 中等月亮
		moon = []string{
			"   _..._   ",
			" .:::@:::. ",
			"::@@@:::::",
			"`::::::::'",
			"  `'::'`  ",
		}
	} else {
		// 小而暗淡的月亮
		moon = []string{
			"  _._  ",
			" (:@:) ",
			" `' `' ",
		}
	}

	// 根据云量调整颜色亮度
	brightness := m.moonVisibility * (1.0 - m.cloudCoverage.Density()*0.5)
	var moonColor render.Color
	if brightness > 0.7 {
		moonColor = render.ColorLightYellow
	} else if brightness > 0.4 {
		moonColor = render.NewColor(200, 200, 180)
	} else {
		moonColor = render.NewColor(150, 150, 140)
	}

	for y, line := range moon {
		for x, ch := range line {
			if ch != ' ' {
				r.RenderChar(moonX+x, moonY+y, ch, moonColor)
			}
		}
	}
}

// ========================
// ☀️ SUN (增强版 - 根据可见度调整大小和亮度)
// ========================

func (m *AnimationManager) renderSun(r *render.TerminalRenderer) {
	sunX := m.width - 42
	sunY := 2

	// 根据可见度选择太阳图案
	var sun []string
	var sunColor render.Color

	if m.sunVisibility > 0.8 {
		// 大而明亮的太阳
		sun = []string{
			"      ;   :   ;      ",
			"   .   \\_,!,_/   ,   ",
			"    `.,'     `.,'    ",
			"     /    ☀    \\     ",
			" ~ -- :         : -- ~",
			"     \\         /     ",
			"    ,'`._   _.'`.    ",
			"   '   / `!` \\   `   ",
			"      ;   :   ;      ",
		}
		sunColor = render.ColorYellow
	} else if m.sunVisibility > 0.5 {
		// 中等太阳
		sun = []string{
			"    ;   :   ;    ",
			"  .  \\__,_/  .  ",
			"   `,'   `,'   ",
			"   /   ☀   \\   ",
			"  :         :  ",
			"   \\       /   ",
			"    `'._.'`    ",
		}
		sunColor = render.NewColor(255, 220, 100)
	} else {
		// 小而暗淡的太阳
		sun = []string{
			"  ; : ;  ",
			" . ☀ . ",
			"  `'`  ",
		}
		sunColor = render.NewColor(200, 180, 120)
	}

	// 根据云量进一步调暗
	cloudDim := 1.0 - m.cloudCoverage.Density()*0.6
	if cloudDim < 0.3 {
		// 云太厚，几乎看不见太阳
		return
	}

	for y, line := range sun {
		for x, ch := range line {
			if ch != ' ' && ch != '☀' {
				r.RenderChar(sunX+x, sunY+y, ch, sunColor)
			} else if ch == '☀' {
				// 太阳中心用更亮的颜色
				r.RenderChar(sunX+x, sunY+y, '●', render.NewColor(255, 255, 200))
			}
		}
	}
}

// ========================
// 🪲 FIREFLIES
// ========================

func (m *AnimationManager) newFirefly(horizonY int) firefly {
	// 萤火虫在地面附近（horizon_y下方1-8行范围）
	minY := float64(horizonY + 1)
	maxY := float64(horizonY + 8)
	if maxY > float64(m.height-1) {
		maxY = float64(m.height - 1)
	}

	return firefly{
		x: m.rng.Float64() * float64(m.width),
		y: minY + m.rng.Float64()*(maxY-minY),

		vx: (m.rng.Float64() - 0.5) * 0.3,
		vy: (m.rng.Float64() - 0.5) * 0.2,

		glowPhase: m.rng.Float64() * 6.28318,
		glowSpeed: 0.1 + m.rng.Float64()*0.15,
	}
}
func (m *AnimationManager) renderFireflies(r *render.TerminalRenderer, horizonY int) {

	for i, f := range m.fireflies {

		// =========================
		// 1. 运动更新（随机扰动）
		// =========================
		if m.rng.Float64() < 0.02 {
			f.vx = (m.rng.Float64() - 0.5) * 0.3
			f.vy = (m.rng.Float64() - 0.5) * 0.2
		}

		f.x += f.vx
		f.y += f.vy

		// =========================
		// 2. 边界处理（水平wrap，垂直bounce）
		// =========================
		if f.x < 0 {
			f.x = float64(m.width)
		}
		if f.x > float64(m.width) {
			f.x = 0
		}

		minY := float64(horizonY + 1)
		maxY := float64(horizonY + 8)
		if maxY > float64(m.height-1) {
			maxY = float64(m.height - 1)
		}

		if f.y < minY {
			f.y = minY
			f.vy = math.Abs(f.vy)
		}
		if f.y > maxY {
			f.y = maxY
			f.vy = -math.Abs(f.vy)
		}

		// =========================
		// 3. glow（正弦呼吸，匹配Rust原版）
		// =========================
		f.glowPhase += f.glowSpeed
		if f.glowPhase > 6.28318 {
			f.glowPhase -= 6.28318
		}

		glow := (math.Sin(f.glowPhase) + 1) / 2
		brightness := uint8(glow * 255.0)

		f.brightness = float64(brightness)

		// =========================
		// 4. 渲染映射（匹配Rust原版）
		// brightness > 200: '*', Yellow
		// brightness > 128: '.', RGB(200, 255, 100)
		// brightness > 64:  '·', RGB(150, 200, 80)
		// =========================
		x := int(f.x)
		y := int(f.y)

		if x >= 0 && x < m.width && y >= 0 && y < m.height && brightness > 64 {
			var char rune
			var color render.Color

			if brightness > 200 {
				char = '*'
				color = render.ColorYellow
			} else if brightness > 128 {
				char = '.'
				color = render.NewColor(200, 255, 100)
			} else {
				char = '·'
				color = render.NewColor(150, 200, 80)
			}

			r.RenderChar(x, y, char, color)
		}

		m.fireflies[i] = f
	}
}

// ========================
// 🍂 LEAVES
// ========================

func (m *AnimationManager) newLeaf() leaf {
	return leaf{
		x:        m.rng.Float64() * float64(m.width),
		y:        -5,
		rotation: m.rng.Float64() * 360,
		speed:    1 + m.rng.Float64()*2,
	}
}

func (m *AnimationManager) renderLeaves(r *render.TerminalRenderer) {
	for i, l := range m.leaves {

		l.y += l.speed
		l.x += 0.5 * float64(m.rng.Intn(3)-1)
		l.rotation += 2

		if l.y > float64(m.height) {
			m.leaves[i] = m.newLeaf()
			continue
		}

		r.RenderChar(int(l.x), int(l.y), '🍂', render.ColorYellow)

		m.leaves[i] = l
	}
}

// ========================
// 🌧 RAIN (增强版 - 根据强度调整)
// ========================
func (m *AnimationManager) renderRain(r *render.TerminalRenderer) {
	// 计算目标雨滴数量
	targetCount := 0
	spawnRate := 1
	splashChance := 0.3

	switch m.rainIntensity {
	case types.RainDrizzle:
		targetCount = m.width / 4
		spawnRate = 1
		splashChance = 0.1
	case types.RainLight:
		targetCount = m.width / 2
		spawnRate = 2
		splashChance = 0.3
	case types.RainHeavy:
		targetCount = m.width
		spawnRate = 5
		splashChance = 0.6
	case types.RainStorm:
		targetCount = int(float64(m.width) * 1.5)
		spawnRate = 5
		splashChance = 0.6
	}
	if targetCount < 10 {
		targetCount = 10
	}

	// 生成新雨滴
	for len(m.raindrops) < targetCount {
		for i := 0; i < spawnRate && len(m.raindrops) < targetCount; i++ {
			m.raindrops = append(m.raindrops, m.newRaindrop())
		}
		break
	}

	// 更新雨滴
	groundY := m.height - 1
	newSplashes := make([]splash, 0)

	i := 0
	for i < len(m.raindrops) {
		d := &m.raindrops[i]

		// 更新位置
		d.x += d.vx
		d.y += d.vy

		// 检查是否落地
		if int(d.y) >= groundY {
			// 生成溅起效果（只有前景雨滴才会溅起）
			if d.zIndex == 1 && m.rng.Float64() < splashChance {
				newSplashes = append(newSplashes, splash{
					x:        int(d.x),
					y:        groundY,
					timer:    0,
					maxTimer: 3,
				})
			}
			// 移除这个雨滴
			m.raindrops = append(m.raindrops[:i], m.raindrops[i+1:]...)
			continue
		}

		// 检查是否超出水平边界
		if d.x < -10 || d.x > float64(m.width+10) {
			m.raindrops = append(m.raindrops[:i], m.raindrops[i+1:]...)
			continue
		}

		i++
	}

	// 更新溅起效果
	j := 0
	for j < len(m.splashes) {
		m.splashes[j].timer++
		if m.splashes[j].timer >= m.splashes[j].maxTimer {
			m.splashes = append(m.splashes[:j], m.splashes[j+1:]...)
			continue
		}
		j++
	}

	// 添加新的溅起效果
	m.splashes = append(m.splashes, newSplashes...)
	if len(m.splashes) > 100 {
		m.splashes = m.splashes[len(m.splashes)-100:]
	}

	// 渲染雨滴
	for _, d := range m.raindrops {
		x := int(d.x)
		y := int(d.y)

		if x >= 0 && x < m.width && y >= 0 && y < m.height {
			// 根据风速调整字符
			ch := d.character
			if m.rainIntensity == types.RainStorm || m.rainIntensity == types.RainHeavy {
				if d.vx > 0.5 {
					ch = '\\'
				} else if d.vx < -0.5 {
					ch = '/'
				}
			}

			r.RenderChar(x, y, ch, d.color)
		}
	}

	// 渲染溅起效果
	for _, s := range m.splashes {
		if s.x >= 0 && s.x < m.width && s.y >= 0 && s.y < m.height {
			var ch rune
			switch s.timer {
			case 0:
				ch = '.'
			case 1:
				ch = 'o'
			case 2:
				ch = 'O'
			default:
				ch = ' '
			}
			r.RenderChar(s.x, s.y, ch, render.ColorWhite)
		}
	}
}

// ========================
// ❄️ SNOW (保留原有的风场效果！)
// ========================

func (m *AnimationManager) renderSnow(r *render.TerminalRenderer) {

	m.windField.Sample(0, 0)

	// 计算风向的水平分量（参考Rust原版 set_wind）
	// direction_deg: 0=北 90=东 180=南 270=西
	// 风从该方向吹来，所以雪花向相反方向飘
	var baseWindX float64
	// if m.windSpeed < 30 {
	// 	directionRad := float64(m.windDirection) * math.Pi / 180.0
	// 	windX := -math.Sin(directionRad)           // 水平分量
	// 	speedFactor := float64(m.windSpeed) / 20.0 // 风速归一化
	// 	baseWindX = speedFactor * windX            // 基础水平风速
	// } else {
	// 	baseWindX = float64(m.windSpeed)
	// }
	directionRad := float64(m.windDirection) * math.Pi / 180.0
	windX := -math.Sin(directionRad)           // 水平分量
	speedFactor := float64(m.windSpeed) / 20.0 // 风速归一化
	baseWindX = speedFactor * windX            // 基础水平风速

	for i, f := range m.snowflakes {

		wx, wy := m.windField.Sample(f.x, f.y)

		// 风场扰动乱飘的效果
		// targetVX := wx * float64(m.windSpeed) * 0.8

		targetVX := wx*0.5 + baseWindX*0.8
		targetVY := f.speed + wy*0.3

		f.vx = f.vx*0.9 + targetVX*0.1
		f.vy = f.vy*0.9 + targetVY*0.1

		f.x += f.vx
		f.y += f.vy

		if f.y > float64(m.height) {
			m.snowflakes[i] = m.newSnowflake()
			continue
		}

		if f.x < 0 {
			f.x = float64(m.width)
		}
		if f.x > float64(m.width) {
			f.x = 0
		}

		// 根据雪强度选择字符
		var ch rune
		switch m.snowIntensity {
		case types.SnowLight:
			ch = '.'
		case types.SnowMedium:
			if f.size == 2 {
				ch = '*'
			} else {
				ch = '·'
			}
		case types.SnowHeavy:
			if f.size == 2 {
				ch = '❄'
			} else {
				ch = '*'
			}
		default:
			ch = '*'
			if f.size == 2 {
				ch = '❄'
			}
		}

		r.RenderChar(int(f.x), int(f.y), ch, render.ColorWhite)

		m.snowflakes[i] = f
	}
}

// ========================
// 🌫 FOG (参考Rust原版 - 飘动的雾气粒子)
// ========================

func (m *AnimationManager) renderFog(r *render.TerminalRenderer) {
	// 计算目标雾点数量和生成延迟
	var targetMultiplier float64
	spawnDelay := 1

	switch m.fogIntensity {
	case types.FogLight:
		targetMultiplier = 0.3
		spawnDelay = 4
	case types.FogMedium:
		targetMultiplier = 0.6
		spawnDelay = 2
	case types.FogHeavy:
		targetMultiplier = 1.0
		spawnDelay = 1
	default:
		targetMultiplier = 0.6
		spawnDelay = 2
	}

	targetCount := int(float64(m.width) * targetMultiplier)
	_ = spawnDelay // TODO: 实现spawn timer控制生成频率

	// 生成新的雾点
	if len(m.fogWisps) < targetCount {
		for i := 0; i < 2 && len(m.fogWisps) < targetCount; i++ {
			m.fogWisps = append(m.fogWisps, m.newFogWisp())
		}
	}

	// 更新雾点
	i := 0
	for i < len(m.fogWisps) {
		w := &m.fogWisps[i]

		// 更新位置
		w.x += w.speedX
		w.lifetime++

		// 检查是否存活
		if w.lifetime >= w.maxLifetime || w.x < -5 || w.x > float64(m.width+5) {
			m.fogWisps = append(m.fogWisps[:i], m.fogWisps[i+1:]...)
			continue
		}

		i++
	}

	// 渲染雾点
	for _, w := range m.fogWisps {
		x := int(w.x)
		y := int(w.y)

		if x >= 0 && x < m.width && y >= 0 && y < m.height {
			r.RenderChar(x, y, w.character, w.color)
		}
	}
}

func (m *AnimationManager) newFogWisp() fogWisp {
	// 参考Rust原版实现
	groundLevel := m.height - 7
	if groundLevel < 0 {
		groundLevel = 0
	}
	fogZoneTop := groundLevel - 15
	if fogZoneTop < 0 {
		fogZoneTop = 0
	}

	x := m.rng.Float64() * float64(m.width)
	y := float64(fogZoneTop) + m.rng.Float64()*15.0

	// 雾点字符
	chars := []rune{'.', ',', '-', '~'}
	charIdx := m.rng.Intn(len(chars))

	// 雾点颜色
	colors := []render.Color{
		render.ColorLightGrey,
		render.ColorDarkGrey,
		render.NewColor(120, 120, 120),
	}
	colorIdx := m.rng.Intn(len(colors))

	// 水平速度（参考Rust：(random - 0.5) * 0.15）
	speedX := (m.rng.Float64() - 0.5) * 0.15

	// 生命周期：100-300帧
	maxLifetime := 100 + m.rng.Intn(200)

	return fogWisp{
		x:           x,
		y:           y,
		speedX:      speedX,
		character:   chars[charIdx],
		color:       colors[colorIdx],
		lifetime:    0,
		maxLifetime: maxLifetime,
	}
}

// ========================
// ☁️ CLOUDS (增强版)
// ========================

var cloudShapes = [][]string{
	{
		"      .-~~~-.",
		"   .-~        ~-.",
		"  (              )",
		"   ~-._      _.-~",
		"       ~----~",
	},
	{
		"    .-.",
		"   (   ).",
		"  (     ) )",
		"   `.__.'",
	},
	{
		"   _  __",
		"  ( `   )_",
		" (    )   `)",
		"  `--'     ",
	},
	{
		"     .--.",
		"  .-(    ).",
		" (___.__)__)",
	},
	{
		"      .-~~~--.",
		"    /         \\",
		"   |           |",
		"    \\         /",
		"      `~~~~'`",
	},
}

type cloud struct {
	x, y  float64
	speed float64
	windX float64
	shape []string
	color render.Color
	scale float64 // 云的大小缩放
}

func (m *AnimationManager) newCloud(x float64, color render.Color, baseWindX float64) cloud {
	shapeIdx := m.rng.Intn(len(cloudShapes))
	shape := make([]string, len(cloudShapes[shapeIdx]))
	copy(shape, cloudShapes[shapeIdx])

	yRange := m.height / 3
	if yRange < 1 {
		yRange = 1
	}

	// 根据云量调整云的大小
	scale := 0.8 + m.rng.Float64()*0.4
	if m.cloudCoverage == types.CloudOvercast {
		scale *= 1.3 // 阴天时云更大
	}

	return cloud{
		x:     x,
		y:     float64(m.rng.Intn(yRange)),
		speed: 0.02 + m.rng.Float64()*0.03,
		windX: baseWindX * (0.8 + m.rng.Float64()*0.4),
		shape: shape,
		color: color,
		scale: scale,
	}
}

func (m *AnimationManager) updateClouds() {
	baseWindX := (float64(m.windSpeed) / 50.0) * float64(math.Sin(float64(m.windDirection)*math.Pi/180)) * -1

	for i := range m.clouds {
		m.clouds[i].x += m.clouds[i].speed + m.clouds[i].windX
		// 更新云的颜色
		m.clouds[i].color = m.getCloudColor()
	}

	widthF := float64(m.width)
	newClouds := make([]cloud, 0, len(m.clouds))
	for _, c := range m.clouds {
		cloudWidth := 0
		for _, line := range c.shape {
			if len(line) > cloudWidth {
				cloudWidth = len(line)
			}
		}
		driftX := c.speed + c.windX
		if driftX >= 0 {
			if c.x < widthF {
				newClouds = append(newClouds, c)
			}
		} else {
			if c.x+float64(cloudWidth) > 0 {
				newClouds = append(newClouds, c)
			}
		}
	}
	m.clouds = newClouds

	// 根据云量调整生成概率
	spawnChance := 0.002
	switch m.cloudCoverage {
	case types.CloudFew:
		spawnChance = 0.003
	case types.CloudScattered:
		spawnChance = 0.006
	case types.CloudBroken:
		spawnChance = 0.01
	case types.CloudOvercast:
		spawnChance = 0.02
	}

	maxClouds := m.getMaxCloudCount()

	if len(m.clouds) < maxClouds && m.rng.Float64() < spawnChance {
		minGap := float64(m.width) / 8.0
		if minGap < 15 {
			minGap = 15
		}

		driftX := 0.02 + m.rng.Float64()*0.03 + baseWindX*(0.8+m.rng.Float64()*0.4)
		spawnFromLeft := driftX >= 0

		tooClose := false
		for _, c := range m.clouds {
			if spawnFromLeft {
				if c.x < minGap {
					tooClose = true
					break
				}
			} else {
				if c.x > widthF-minGap {
					tooClose = true
					break
				}
			}
		}

		if !tooClose {
			newCloud := m.newCloud(0, m.getCloudColor(), baseWindX)
			cloudWidth := 0
			for _, line := range newCloud.shape {
				if len(line) > cloudWidth {
					cloudWidth = len(line)
				}
			}
			if spawnFromLeft {
				newCloud.x = -float64(cloudWidth)
			} else {
				newCloud.x = widthF
			}
			m.clouds = append(m.clouds, newCloud)
		}
	}

	for i := range m.clouds {
		m.clouds[i].windX = baseWindX * (0.8 + m.rng.Float64()*0.4)
		m.clouds[i].color = m.getCloudColor()
	}
}

func (m *AnimationManager) getMaxCloudCount() int {
	switch m.cloudCoverage {
	case types.CloudNone:
		return 0
	case types.CloudFew:
		return 3
	case types.CloudScattered:
		return 5
	case types.CloudBroken:
		return 8
	case types.CloudOvercast:
		return m.width / 20
	default:
		return 3
	}
}

func (m *AnimationManager) renderClouds(r *render.TerminalRenderer) {
	for _, c := range m.clouds {
		for row, line := range c.shape {
			y := int(c.y) + row
			x := int(c.x)

			if y < 0 || y >= m.height {
				continue
			}

			clip := 0
			if x < 0 {
				clip = -x
			}
			if clip > len(line) {
				continue
			}

			visible := line[clip:]
			if len(visible) == 0 {
				continue
			}

			startX := x
			if startX < 0 {
				startX = 0
			}

			for col, ch := range visible {
				renderX := startX + col
				if renderX >= m.width {
					break
				}
				if ch != ' ' {
					r.RenderChar(renderX, y, ch, c.color)
				}
			}
		}
	}
}

// ========================
// ⚡ THUNDERSTORM (增强版)
// ========================

type lightningBolt struct {
	segments []boltSegment
	age      int
	maxAge   int
}

type boltSegment struct {
	x, y int
	ch   rune
}

type lightningState int

const (
	lightningIdle lightningState = iota
	lightningForming
	lightningStrike
	lightningFlash
	lightningFading
)

func (m *AnimationManager) updateThunderstorm() {
	m.lightningTimer++

	switch m.lightningState {
	case lightningIdle:
		if m.lightningTimer >= m.nextLightningIn {
			m.lightningState = lightningForming
			m.lightningTimer = 0
			m.nextLightningIn = 30 + m.rng.Intn(60)
			m.lightningFlash = false
			m.generateLightning()
		}

	case lightningForming:
		if m.lightningTimer >= 3 {
			m.lightningState = lightningStrike
			m.lightningTimer = 0
			m.lightningFlash = true
		}

	case lightningStrike:
		if m.lightningTimer >= 2 {
			m.lightningState = lightningFlash
			m.lightningTimer = 0
		}

	case lightningFlash:
		m.lightningFlash = false
		if m.lightningTimer >= 5 {
			m.lightningState = lightningFading
			m.lightningTimer = 0
		}

	case lightningFading:
		for i := range m.lightningBolts {
			m.lightningBolts[i].age++
		}
		if m.lightningTimer >= 10 {
			m.lightningState = lightningIdle
			m.lightningTimer = 0
			m.lightningBolts = nil
		}
	}
}

func (m *AnimationManager) generateLightning() {
	bolt := lightningBolt{
		segments: make([]boltSegment, 0),
		age:      0,
		maxAge:   15,
	}

	x := m.rng.Intn(m.width)
	y := 0

	for y < m.height/2 {
		bolt.segments = append(bolt.segments, boltSegment{
			x:  x,
			y:  y,
			ch: '|',
		})

		y++
		x += m.rng.Intn(5) - 2

		if x < 0 {
			x = 0
		}
		if x >= m.width {
			x = m.width - 1
		}

		if m.rng.Float64() < 0.3 {
			bolt.segments[len(bolt.segments)-1].ch = '/'
		} else if m.rng.Float64() < 0.3 {
			bolt.segments[len(bolt.segments)-1].ch = '\\'
		}
	}

	m.lightningBolts = append(m.lightningBolts, bolt)
}

func (m *AnimationManager) renderThunderstorm(r *render.TerminalRenderer) {
	// 闪电闪光效果
	if m.lightningFlash {
		flashColor := render.NewColor(255, 255, 230)
		for y := 0; y < m.height; y++ {
			for x := 0; x < m.width; x++ {
				if m.rng.Float64() < 0.3 {
					r.RenderChar(x, y, ' ', flashColor)
				}
			}
		}
	}

	// 渲染闪电
	for _, bolt := range m.lightningBolts {
		if bolt.age >= bolt.maxAge {
			continue
		}

		brightness := 1.0 - float64(bolt.age)/float64(bolt.maxAge)
		var boltColor render.Color
		if brightness > 0.7 {
			boltColor = render.ColorWhite
		} else if brightness > 0.4 {
			boltColor = render.NewColor(200, 200, 255)
		} else {
			boltColor = render.NewColor(150, 150, 200)
		}

		for _, seg := range bolt.segments {
			if seg.x >= 0 && seg.x < m.width && seg.y >= 0 && seg.y < m.height {
				r.RenderChar(seg.x, seg.y, seg.ch, boltColor)
			}
		}
	}
}
