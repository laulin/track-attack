package main

import (
	"math"
	"trackattack/src/sim"
)

func barricade() mesh {
	var m mesh
	for i := range 5 {
		x := float64(i-2) * 2.65
		for _, sign := range sides {
			m.rod(p(x, -.1, .94*sign), p(x, 1.58, -.8*sign), .16, .16, 6, 0x423e37)
			m.box(x-.08, .68, sign*.15, .16, .17, .1, 0x262724)
		}
	}
	for i := range 3 {
		y := .18 + .32*float64(i)
		for _, side := range sides {
			x := side * (2.94 + .08*float64(i))
			m.rod(p(x-2.95, y, -.28), p(x+2.95, y, .19), .19, .17, 9, shade(0x6a4830, 1-.08*float64(i)))
		}
	}
	for _, side := range sides {
		m.box(0, 1.05, side*.56, 11.8, .29, .12, 0xdac6a0)
		for i := range 12 {
			m.box(float64(i)-5.55, 1.05, side*.63, .49, .29, .04, 0x973b27)
		}
	}
	return m
}

// A raised, broken rim hides the flat road under the dark centre.
func shellCrater() mesh {
	var m mesh
	const n = 30
	rim := func(i int, radius, height float64) point {
		a := 2 * math.Pi * float64(i) / n
		r := radius * (1 + .05*math.Sin(a*7) + .035*math.Cos(a*11))
		return p(r*math.Cos(a), height*(1+.28*math.Sin(a*13)), r*math.Sin(a))
	}
	for i := range n {
		a, b := rim(i, 6.6, -.13), rim(i+1, 6.6, -.13)
		c, d := rim(i, 4.7, .76), rim(i+1, 4.7, .76)
		e, f := rim(i, 2.95, .07), rim(i+1, 2.95, .07)
		light := .94 + .12*math.Cos(float64(i)*2.4)
		m.quad(a, c, d, b, shade(0x6c5139, light))
		m.quad(c, e, f, d, shade(0x433327, light))
		m.tri(e, p(0, .04, 0), f, 0x241e1a)
		q := rim(i, 6.45+.84*math.Sin(float64(i)*3.95), 0)
		m.taper(q.x, -.14, q.z, .65, .31*light, .52, .33, .23, .09, shade(0x554539, light))
	}
	return m
}

func (s *scene) drawRoadblocks(w *sim.World, view *frustum) {
	for _, o := range w.Objects {
		if o.HP <= 0 || !view.visible(o.Vec.Sub(s.origin), 8, 2) {
			continue
		}
		name := "barricade"
		switch o.Kind {
		case sim.Barricade:
		case sim.Crater:
			name = "crater"
		case sim.DragonTeeth:
			name = "teeth"
		case sim.Hedgehog:
			name = "hedgehogs"
		case sim.BarbedWire:
			name = "fence"
			if o.Vec.Sub(s.origin).Len() < 140 {
				name = "wire"
			}
		default:
			continue
		}
		s.draw(s.gear[name], p(o.X, 0, o.Z), math.Atan2(o.Axis.Z, o.Axis.X))
	}
}
