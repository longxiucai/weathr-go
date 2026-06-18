package animation

import "github.com/longxiucai/weathr-go/internal/render"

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
