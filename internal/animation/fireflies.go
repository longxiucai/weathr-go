package animation

import (
	"math"

	"github.com/longxiucai/weathr-go/internal/render"
)

func (m *AnimationManager) newFirefly(horizonY int) firefly {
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

		if m.rng.Float64() < 0.02 {
			f.vx = (m.rng.Float64() - 0.5) * 0.3
			f.vy = (m.rng.Float64() - 0.5) * 0.2
		}

		f.x += f.vx
		f.y += f.vy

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

		f.glowPhase += f.glowSpeed
		if f.glowPhase > 6.28318 {
			f.glowPhase -= 6.28318
		}

		glow := (math.Sin(f.glowPhase) + 1) / 2
		brightness := uint8(glow * 255.0)

		f.brightness = float64(brightness)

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
