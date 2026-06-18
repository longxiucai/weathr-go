package animation

import "github.com/longxiucai/weathr-go/internal/render"

func (m *AnimationManager) renderStars(r *render.TerminalRenderer) {
	moonX := m.width - 55
	moonY := 3
	moonWidth := 13
	moonHeight := 7

	for i, st := range m.stars {

		if st.x >= moonX && st.x < moonX+moonWidth &&
			st.y >= moonY && st.y < moonY+moonHeight {
			continue
		}

		st.twinkle += 0.0025 + m.rng.Float64()*0.0008

		if st.twinkle > 1 {
			st.twinkle -= 1
			st.bright = !st.bright
		}

		cloud := m.cloudCoverage.Density()

		phase := st.twinkle
		var b float64

		if phase < 0.5 {
			b = phase * 2
		} else {
			b = (1 - phase) * 2
		}

		b *= (1.0 - cloud*0.6)

		x := st.x
		y := st.y

		if x < 0 || x >= m.width || y < 0 || y >= m.height {
			m.stars[i] = st
			continue
		}

		switch {

		case b > 0.85 && st.bright:
			r.RenderChar(x, y, '★', render.ColorWhite)

		case b > 0.65:
			r.RenderChar(x, y, '✦', render.ColorWhite)

		case b > 0.35:
			r.RenderChar(x, y, '·', render.ColorWhite)

		case b > 0.15:
			r.RenderChar(x, y, '.', render.ColorWhite)

		case b > 0.05:
			r.RenderChar(x, y, '`', render.ColorWhite)
		}

		m.stars[i] = st
	}

	m.updateAndRenderShootingStar(r)
}

func (m *AnimationManager) updateAndRenderShootingStar(r *render.TerminalRenderer) {
	if m.shootingStar != nil && m.shootingStar.active {
		m.shootingStar.x += m.shootingStar.speedX
		m.shootingStar.y += m.shootingStar.speedY
		m.shootingStar.lifetime++

		if m.shootingStar.x < 0 || m.shootingStar.y >= float64(m.height) ||
			m.shootingStar.lifetime > 50 {
			m.shootingStar = nil
		}
	} else {
		if m.rng.Float64() < 0.005 {
			halfWidth := m.width / 2
			quarterWidth := m.width / 4
			quarterHeight := m.height / 4

			if halfWidth > 0 && quarterHeight > 0 {
				startX := quarterWidth + m.rng.Intn(halfWidth)
				startY := m.rng.Intn(quarterHeight)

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

	if m.shootingStar != nil && m.shootingStar.active {
		headX := int(m.shootingStar.x)
		headY := int(m.shootingStar.y)

		if headX >= 0 && headX < m.width && headY >= 0 && headY < m.height {
			r.RenderChar(headX, headY, '*', render.ColorWhite)
		}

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

func (m *AnimationManager) renderMoon(r *render.TerminalRenderer) {
	moonX := m.width - 55
	moonY := 3

	var moon []string
	if m.moonVisibility > 0.7 {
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
		moon = []string{
			"   _..._   ",
			" .:::@:::. ",
			"::@@@:::::",
			"`::::::::'",
			"  `'::'`  ",
		}
	} else {
		moon = []string{
			"  _._  ",
			" (:@:) ",
			" `' `' ",
		}
	}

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

func (m *AnimationManager) renderSun(r *render.TerminalRenderer) {
	sunX := m.width - 42
	sunY := 2

	var sun []string
	var sunColor render.Color

	if m.sunVisibility > 0.8 {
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
		sun = []string{
			"  ; : ;  ",
			" . ☀ . ",
			"  `'`  ",
		}
		sunColor = render.NewColor(200, 180, 120)
	}

	cloudDim := 1.0 - m.cloudCoverage.Density()*0.6
	if cloudDim < 0.3 {
		return
	}

	for y, line := range sun {
		for x, ch := range line {
			if ch != ' ' && ch != '☀' {
				r.RenderChar(sunX+x, sunY+y, ch, sunColor)
			} else if ch == '☀' {
				r.RenderChar(sunX+x, sunY+y, '●', render.NewColor(255, 255, 200))
			}
		}
	}
}
