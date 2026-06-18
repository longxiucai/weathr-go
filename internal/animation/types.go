package animation

import "github.com/longxiucai/weathr-go/internal/render"

type raindrop struct {
	x, y      float64
	vx, vy    float64
	speed     float64
	length    int
	character rune
	color     render.Color
	zIndex    int
}

type splash struct {
	x, y     int
	timer    int
	maxTimer int
}

type fogWisp struct {
	x, y        float64
	speedX      float64
	character   rune
	color       render.Color
	lifetime    int
	maxLifetime int
}

type snowflake struct {
	x, y   float64
	vx, vy float64
	speed  float64
	size   int
}

type star struct {
	x, y    int
	twinkle float64
	bright  bool
}

type shootingStar struct {
	x, y     float64
	speedX   float64
	speedY   float64
	length   int
	active   bool
	lifetime int
}

type firefly struct {
	x          float64
	y          float64
	vx         float64
	vy         float64
	glowPhase  float64
	glowSpeed  float64
	brightness float64
}

type leaf struct {
	x, y     float64
	rotation float64
	speed    float64
}

type lightningBolt struct {
	segments []boltSegment
	age      int
	maxAge   int
}

type boltSegment struct {
	x, y int
	ch   rune
}

type lightningState int

const (
	lightningIdle lightningState = iota
	lightningForming
	lightningStrike
	lightningFlash
	lightningFading
)
