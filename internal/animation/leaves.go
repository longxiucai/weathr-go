package animation

import "github.com/longxiucai/weathr-go/internal/render"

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
