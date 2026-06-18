package animation

import (
	"math"

	"github.com/longxiucai/weathr-go/internal/render"
	"github.com/longxiucai/weathr-go/internal/types"
)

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

func (m *AnimationManager) renderSnow(r *render.TerminalRenderer) {

	m.windField.Sample(0, 0)

	var baseWindX float64
	directionRad := float64(m.windDirection) * math.Pi / 180.0
	windX := -math.Sin(directionRad)
	speedFactor := float64(m.windSpeed) / 20.0
	baseWindX = speedFactor * windX

	for i, f := range m.snowflakes {

		wx, wy := m.windField.Sample(f.x, f.y)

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
