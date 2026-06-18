package animation

import "github.com/longxiucai/weathr-go/pkg/render"

const maxBolts = 10

func (m *AnimationManager) updateThunderstorm() {
	// Guard: terminal too small for lightning
	if m.width < 12 || m.height < 8 {
		m.lightningBolts = nil
		m.lightningFlash = false
		m.lightningState = lightningIdle
		m.lightningTimer = 0
		m.nextLightningIn = 60 + m.rng.Intn(120)
		return
	}

	switch m.lightningState {
	case lightningIdle:
		m.lightningFlash = false
		if m.lightningTimer >= m.nextLightningIn {
			m.lightningTimer = 0
			if m.generateLightning() {
				m.lightningState = lightningForming
			} else {
				m.nextLightningIn = 30 + m.rng.Intn(200)
			}
		} else {
			m.lightningTimer++
		}

	case lightningForming:
		m.lightningState = lightningStrike
		m.lightningTimer = 0

	case lightningStrike:
		m.lightningFlash = true
		m.lightningState = lightningFlash
		m.lightningTimer = 0

	case lightningFlash:
		m.lightningFlash = false
		if m.lightningTimer > 2 {
			m.lightningState = lightningFading
			m.lightningTimer = 0
		} else {
			m.lightningTimer++
		}

	case lightningFading:
		// Age each bolt and remove expired ones (matching Rust's retain_mut)
		alive := m.lightningBolts[:0]
		for i := range m.lightningBolts {
			m.lightningBolts[i].age++
			if m.lightningBolts[i].age < m.lightningBolts[i].maxAge {
				alive = append(alive, m.lightningBolts[i])
			}
		}
		m.lightningBolts = alive

		if len(m.lightningBolts) == 0 {
			m.lightningState = lightningIdle
			m.lightningTimer = 0
			m.nextLightningIn = 30 + m.rng.Intn(200)
		}
	}
}

func (m *AnimationManager) generateLightning() bool {
	if m.width < 12 || m.height < 8 {
		return false
	}

	usableWidth := m.width - 10
	if usableWidth <= 0 {
		return false
	}

	bolt := lightningBolt{
		segments: make([]boltSegment, 0),
		age:      0,
		maxAge:   10,
	}

	startX := m.rng.Intn(usableWidth) + 5
	x := startX
	y := 2 // Start below top bar

	// Start point
	bolt.segments = append(bolt.segments, boltSegment{
		x:  x,
		y:  y,
		ch: '+',
	})

	minYEnd := m.height / 3
	maxYEnd := m.height - 2
	yEnd := minYEnd + m.rng.Intn(maxYEnd-minYEnd+1)
	maxX := m.width - 3

	for y < yEnd {
		direction := m.rng.Intn(3) - 1 // -1, 0, 1
		x += direction
		y++

		// Constrain x
		if x < 2 {
			x = 2
		}
		if x > maxX {
			x = maxX
		}

		var ch rune
		switch direction {
		case -1:
			ch = '/'
		case 1:
			ch = '\\'
		default:
			ch = '|'
		}

		bolt.segments = append(bolt.segments, boltSegment{
			x:  x,
			y:  y,
			ch: ch,
		})

		// Occasionally branch
		if m.rng.Float64() < 0.2 {
			branchDir := -direction
			bx := x + branchDir
			by := y + 1
			for i := 0; i < 3; i++ {
				if by < m.height-2 {
					var branchCh rune
					if branchDir < 0 {
						branchCh = '/'
					} else {
						branchCh = '\\'
					}
					bolt.segments = append(bolt.segments, boltSegment{
						x:  bx,
						y:  by,
						ch: branchCh,
					})
					bx += branchDir
					by++
				}
			}
		}
	}

	m.lightningBolts = append(m.lightningBolts, bolt)

	// Cap bolt count
	for len(m.lightningBolts) > maxBolts {
		m.lightningBolts = m.lightningBolts[1:]
	}

	return true
}

func (m *AnimationManager) renderThunderstorm(r *render.TerminalRenderer) {
	// Screen flash effect (Go-specific enhancement)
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

	// Determine bolt color based on flash state
	var boltColor render.Color
	if m.lightningFlash {
		boltColor = render.ColorWhite
	} else {
		boltColor = render.ColorYellow
	}

	for _, bolt := range m.lightningBolts {
		if bolt.age >= bolt.maxAge {
			continue
		}

		// Brightness-based color gradient for fading bolts
		brightness := 1.0 - float64(bolt.age)/float64(bolt.maxAge)
		if brightness <= 0.4 {
			boltColor = render.NewColor(150, 150, 200)
		} else if brightness <= 0.7 {
			boltColor = render.NewColor(200, 200, 255)
		} else {
			boltColor = render.ColorWhite
		}

		for _, seg := range bolt.segments {
			if seg.x >= 0 && seg.x < m.width && seg.y >= 0 && seg.y < m.height {
				r.RenderChar(seg.x, seg.y, seg.ch, boltColor)
			}
		}
	}
}
