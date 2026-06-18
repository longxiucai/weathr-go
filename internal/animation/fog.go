package animation

import (
	"github.com/longxiucai/weathr-go/internal/render"
	"github.com/longxiucai/weathr-go/internal/types"
)

func (m *AnimationManager) renderFog(r *render.TerminalRenderer) {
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
	_ = spawnDelay

	if len(m.fogWisps) < targetCount {
		for i := 0; i < 2 && len(m.fogWisps) < targetCount; i++ {
			m.fogWisps = append(m.fogWisps, m.newFogWisp())
		}
	}

	i := 0
	for i < len(m.fogWisps) {
		w := &m.fogWisps[i]

		w.x += w.speedX
		w.lifetime++

		if w.lifetime >= w.maxLifetime || w.x < -5 || w.x > float64(m.width+5) {
			m.fogWisps = append(m.fogWisps[:i], m.fogWisps[i+1:]...)
			continue
		}

		i++
	}

	for _, w := range m.fogWisps {
		x := int(w.x)
		y := int(w.y)

		if x >= 0 && x < m.width && y >= 0 && y < m.height {
			r.RenderChar(x, y, w.character, w.color)
		}
	}
}

func (m *AnimationManager) newFogWisp() fogWisp {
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

	chars := []rune{'.', ',', '-', '~'}
	charIdx := m.rng.Intn(len(chars))

	colors := []render.Color{
		render.ColorLightGrey,
		render.ColorDarkGrey,
		render.NewColor(120, 120, 120),
	}
	colorIdx := m.rng.Intn(len(colors))

	speedX := (m.rng.Float64() - 0.5) * 0.15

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
