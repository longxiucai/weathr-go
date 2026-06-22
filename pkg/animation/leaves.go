package animation

import (
	"math"

	"github.com/longxiucai/weathr-go/pkg/render"
)

// 秋色调色板 — 对应 Rust 版的 6 种 autumn colors
var leafColors = []render.Color{
	render.NewColor(255, 165, 0),   // Orange
	render.NewColor(218, 165, 32),  // Golden
	render.NewColor(184, 134, 11),  // Dark golden
	render.NewColor(205, 92, 92),   // Indian red
	render.NewColor(160, 82, 45),   // Sienna
	render.NewColor(139, 69, 19),   // Saddle brown
}

var leafChars = []rune{'*', '+', ',', '.', '~'}

func (m *AnimationManager) newLeaf(scatter bool) leaf {
	x := m.rng.Float64() * float64(m.width)

	var y float64
	if scatter {
		// 初始散布：随机分布在整个屏幕高度
		y = m.rng.Float64() * float64(m.height)
	} else {
		// 重生：从顶部上方生成
		y = -(m.rng.Float64() * 5.0)
	}

	fallSpeed := 0.15 + m.rng.Float64()*0.2
	swaySpeed := 0.05 + m.rng.Float64()*0.1
	swayPhase := m.rng.Float64() * math.Pi * 2.0
	swayAmplitude := 0.5 + m.rng.Float64()*1.5

	color := leafColors[m.rng.Intn(len(leafColors))]
	character := leafChars[m.rng.Intn(len(leafChars))]

	return leaf{
		x:             x,
		y:             y,
		fallSpeed:     fallSpeed,
		swaySpeed:     swaySpeed,
		swayPhase:     swayPhase,
		swayAmplitude: swayAmplitude,
		rotation:      0,
		color:         color,
		character:     character,
	}
}

// getCharacter 根据翻滚状态返回当前显示字符
// 对应 Rust 版 Leaf::get_character()
func (l *leaf) getCharacter() rune {
	switch l.rotation % 4 {
	case 1:
		if l.character == '*' {
			return '+'
		}
		return l.character
	case 2:
		if l.character == '+' {
			return '*'
		}
		return l.character
	default:
		return l.character
	}
}

func (m *AnimationManager) renderLeaves(r *render.TerminalRenderer) {
	for i := range m.leaves {
		l := &m.leaves[i]

		// 物理更新
		l.y += l.fallSpeed

		l.swayPhase += l.swaySpeed
		if l.swayPhase > math.Pi*2.0 {
			l.swayPhase -= math.Pi * 2.0
		}

		swayOffset := math.Sin(l.swayPhase) * l.swayAmplitude
		l.x += swayOffset * 0.1

		l.rotation = uint8(math.Sin(l.swayPhase*2.0) * 4.0)

		// 超出底部则重生
		if l.y > float64(m.height) {
			m.leaves[i] = m.newLeaf(false)
			continue
		}

		// 超出左右边界则移除（由生成逻辑补充）
		if l.x < -10.0 || l.x > float64(m.width)+10.0 {
			m.leaves[i] = m.newLeaf(false)
			continue
		}

		r.RenderChar(int(l.x), int(l.y), l.getCharacter(), l.color)
	}
}
