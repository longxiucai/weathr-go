package animation

import "math"

type WindField struct {
	time float64
}

func NewWindField() *WindField {
	return &WindField{}
}

func hash(x, y float64) float64 {
	n := math.Sin(x*127.1+y*311.7) * 43758.5453
	return n - math.Floor(n)
}

func smoothstep(t float64) float64 {
	return t * t * (3 - 2*t)
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func noise(x, y float64) float64 {
	x0 := math.Floor(x)
	y0 := math.Floor(y)

	x1 := x0 + 1
	y1 := y0 + 1

	sx := smoothstep(x - x0)
	sy := smoothstep(y - y0)

	n00 := hash(x0, y0)
	n10 := hash(x1, y0)
	n01 := hash(x0, y1)
	n11 := hash(x1, y1)

	a := lerp(n00, n10, sx)
	b := lerp(n01, n11, sx)

	return lerp(a, b, sy)
}

func (w *WindField) Sample(x, y float64) (float64, float64) {
	w.time += 0.0005

	t := w.time

	n1 := noise(x*0.01+t, y*0.01)
	n2 := noise(x*0.02-t, y*0.02+t)
	n3 := noise(x*0.005, y*0.005+t)

	wx := (n1*2 - 1) + (n2*2-1)*0.5
	wy := (n3*2 - 1)

	return wx, wy
}
