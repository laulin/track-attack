package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const splashLife = 2.2

// A compact column of water breaks up into drops. Sample the trajectories
// directly so even a strafing pass leaves room in the shared particle pool.
func (f *effects) splash(w *sim.World, v eruption) {
	t, scale := v.age, v.power
	at := func(a, d, y float64) point {
		return v.at.add(p(math.Cos(a)*d*scale, y*scale, math.Sin(a)*d*scale))
	}
	// A widening ring of foam fades on the surface. Break the ring where
	// it reaches the shore or the side of a bridge.
	radius := .38 + 4.7*(1-math.Exp(-1.45*t))
	fade := 1 - t/splashLife
	foam := rl.Fade(rgb(0xdaf6fa), float32(.85*fade))
	const segments = 20
	edge := func(i int) (rl.Vector3, rl.Vector3) {
		a := v.angle + float64(i)*2*math.Pi/segments
		d := radius * (1 + .045*math.Sin(7*a))
		inner, outer := at(a, d-.33*fade, 0), at(a, d, 0)
		inner.y, outer.y = .025, .025
		return inner.relative(f.origin).vec(), outer.relative(f.origin).vec()
	}
	a, b := edge(0)
	for i := range segments {
		c, d := edge(i + 1)
		mid := at(v.angle+(float64(i)+.5)*2*math.Pi/segments, radius, 0)
		if w.OpenWater(sim.V(mid.x, mid.z)) {
			rl.DrawTriangle3D(a, c, b, foam)
			rl.DrawTriangle3D(b, c, d, foam)
		}
		a, b = c, d
	}
	if t < 1.1 {
		height := (.6 + 22*t) * (1 - t/1.1)
		for i := range 6 {
			h := float64(i) / 6
			center := at(v.angle+2.4*float64(i), h*t*.46, height*h)
			size := (2.8 - 1.6*h + 1.3*t) * scale
			f.cloud(center, size, size*.8+height*scale*.3, dust, 0xe3f6fa, 1-t/1.1)
		}
	}
	// Fast vertical jets stay close to the impact. Lower arcs throw
	// droplets out beyond the base of the column.
	jets := 24
	if scale < .3 {
		jets = 10
	}
	for i := range jets {
		angle := v.angle + float64(i)*2.39996
		speed := .6 + float64(i%7)*.8
		vy := 14 - 1.7*speed + 2*math.Sin(7*angle)
		y := .08 + t*(vy-8*t)
		if y <= 0 {
			continue
		}
		head := at(angle, speed*t, y)
		if t > 0 {
			tail := max(0, t-.06)
			from := at(angle, speed*tail, .08+tail*(vy-8*tail))
			r := float32(scale * .075 * fade)
			rl.DrawCylinderEx(from.relative(f.origin).vec(), head.relative(f.origin).vec(), r*.35, r, 4, rgb(0xe4f8ff))
		}
		size := scale * (1.55 - t) * .8
		f.cloud(head, size, size*1.6, dust, 0xb7dfe9, .9*fade)
	}
}
