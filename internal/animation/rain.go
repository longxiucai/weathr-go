package animation

import (
	"math"

	"github.com/longxiucai/weathr-go/internal/render"
	"github.com/longxiucai/weathr-go/internal/types"
)

func (m *AnimationManager) newRaindrop() raindrop {
	zIndex := 0
	if m.rng.Float64() > 0.5 {
		zIndex = 1
	}

	var speedY float64
	var chars []rune
	var color render.Color

	switch m.rainIntensity {
	case types.RainDrizzle:
		if zIndex == 1 {
			speedY = 0.4
			color = render.ColorCyan
		} else {
			speedY = 0.2
			color = render.ColorDarkGrey
		}
		chars = []rune{'.', ','}

	case types.RainLight:
		if zIndex == 1 {
			speedY = 0.7
			color = render.ColorWhite
		} else {
			speedY = 0.4
			color = render.ColorDarkGrey
		}
		chars = []rune{'|', ':', '.'}

	case types.RainHeavy:
		if zIndex == 1 {
			speedY = 0.9
			color = render.ColorCyan
		} else {
			speedY = 0.6
			color = render.ColorDarkGrey
		}
		chars = []rune{'|', ':'}

	case types.RainStorm:
		if zIndex == 1 {
			speedY = 1.8
			color = render.ColorWhite
		} else {
			speedY = 1.2
			color = render.ColorDarkGrey
		}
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

	directionRad := float64(m.windDirection) * math.Pi / 180.0
	windX := -math.Sin(directionRad)
	speedFactor := float64(m.windSpeed) / 20.0
	appliedWind := speedFactor * windX * 0.5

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

func (m *AnimationManager) renderRain(r *render.TerminalRenderer) {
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

	for len(m.raindrops) < targetCount {
		for i := 0; i < spawnRate && len(m.raindrops) < targetCount; i++ {
			m.raindrops = append(m.raindrops, m.newRaindrop())
		}
		break
	}

	groundY := m.height - 1
	newSplashes := make([]splash, 0)

	i := 0
	for i < len(m.raindrops) {
		d := &m.raindrops[i]

		d.x += d.vx
		d.y += d.vy

		if int(d.y) >= groundY {
			if d.zIndex == 1 && m.rng.Float64() < splashChance {
				newSplashes = append(newSplashes, splash{
					x:        int(d.x),
					y:        groundY,
					timer:    0,
					maxTimer: 3,
				})
			}
			m.raindrops = append(m.raindrops[:i], m.raindrops[i+1:]...)
			continue
		}

		if d.x < -10 || d.x > float64(m.width+10) {
			m.raindrops = append(m.raindrops[:i], m.raindrops[i+1:]...)
			continue
		}

		i++
	}

	j := 0
	for j < len(m.splashes) {
		m.splashes[j].timer++
		if m.splashes[j].timer >= m.splashes[j].maxTimer {
			m.splashes = append(m.splashes[:j], m.splashes[j+1:]...)
			continue
		}
		j++
	}

	m.splashes = append(m.splashes, newSplashes...)
	if len(m.splashes) > 100 {
		m.splashes = m.splashes[len(m.splashes)-100:]
	}

	for _, d := range m.raindrops {
		x := int(d.x)
		y := int(d.y)

		if x >= 0 && x < m.width && y >= 0 && y < m.height {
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
