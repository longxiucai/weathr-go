package animation

import (
	"math"

	"github.com/longxiucai/weathr-go/internal/render"
	"github.com/longxiucai/weathr-go/internal/types"
)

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
	scale float64
}

func (m *AnimationManager) newCloud(x float64, color render.Color, baseWindX float64) cloud {
	shapeIdx := m.rng.Intn(len(cloudShapes))
	shape := make([]string, len(cloudShapes[shapeIdx]))
	copy(shape, cloudShapes[shapeIdx])

	yRange := m.height / 3
	if yRange < 1 {
		yRange = 1
	}

	scale := 0.8 + m.rng.Float64()*0.4
	if m.cloudCoverage == types.CloudOvercast {
		scale *= 1.3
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
