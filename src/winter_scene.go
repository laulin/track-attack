package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

func (m *mesh) fir(o sim.Object, detail terrainDetail) {
	m.origin = p(o.X, 0, o.Z)
	defer func() { m.origin = point{} }()
	h := 9. + float64(o.ID%11)*.59
	m.box(0, 0, 0, .49, h*.46, .5, 0x554539)
	first := len(m.rgba)
	layers, n := 3, 6
	if detail == horizon {
		layers, n = 1, 4
	}
	for i := range layers {
		f := float64(i) / float64(layers)
		y, r := (.19+.57*f)*h, (.23-.13*f)*h
		height := (.81 - .57*f) * h
		if i < layers-1 {
			height *= .63
		}
		m.frustum(0, y, 0, r, .02, height, n, 0x304d42)
		m.frustum(0, y+.066*h, 0, r*.91, .015, height-.045*h, n, 0xcad7d5)
	}
	m.treePhase(first, o.ID)
}

// Slate gables, exposed stone foundations and a recessed double barn door.
func (m *mesh) winterHouse(o sim.Object, detail terrainDetail) {
	m.origin, m.axis = p(o.X, 0, o.Z), o.Axis
	w, d := o.W, o.D
	farm := o.Kind == sim.House && o.Axis == (sim.Vec{}) && w > 10
	wall := []int{0x9d9588, 0xbfb8a7, 0x877e78, 0xc8bcac}[o.ID%4]
	h := 4.85 + float64(o.ID%4)*.49
	if farm {
		h = 4.4
	}
	if o.Kind == sim.Church {
		h = 8
	}
	m.box(0, 0, 0, w, h, d, wall)
	m.box(0, 0, 0, w+.12, .84, d+.12, 0x756f69)
	m.taper(0, h, 0, w+.88, 3.8, d+.89, .18, d+.89, 0, 0x454e5a)
	m.taper(0, h+.25, 0, w+.77, 3.74, d+.81, .17, d+.81, 0, 0xe3e7e1)
	if o.Kind == sim.Church {
		m.box(0, 0, d*.36, 5.25, 15, 5.25, 0x928982)
		m.taper(0, 15, d*.36, 6.1, 10.4, 6.1, .12, .12, 0, 0x46505c)
		m.box(0, 25, d*.36, .16, 2.4, .16, iron)
		m.box(0, 26.5, d*.36, 1.31, .16, .16, iron)
	} else {
		m.box(.85, h+1.6, d*.21, .92, 2.75, .78, 0x86594d)
		m.box(.85, h+4.35, d*.21, 1.05, .17, .92, 0xe3e7e1)
	}
	if detail != horizon {
		for _, s := range sides {
			x := s * (w*.5 + .03)
			z := s * (d*.5 + .46)
			m.tri(p(-s*w*.49, h, z), p(s*w*.49, h, z), p(0, h+3.68, z), wall)
			m.box(0, h+.79, z, .75, 1.12, .08, 0x403f39)
			if farm {
				m.box(x, 0, 1.8, .12, 3.91, 4.4, 0x573f34)
				for _, k := range sides {
					m.box(x+s*.07, .04, 1.8+k*1.04, .1, 3.67, 1.97, 0x805642)
					m.spar(p(x+s*.17, .25, 1.8+k*.1), p(x+s*.17, 3.48, 1.8+k*1.91), .13, 0x49382f)
				}
			} else {
				m.box(x, 0, 0, .11, 2.47, 1.32, 0x523c34)
			}
			for _, k := range sides {
				if farm && k > 0 {
					continue
				}
				for j := range 2 {
					y := 1. + float64(j)*2.56
					if farm && j > 0 {
						break
					}
					m.box(x, y, k*d*.31, .11, 1.45, 1.02, 0x303e44)
					if detail == foreground {
						m.box(x, y-.07, k*d*.31, .36, .13, 1.29, 0xe3e7e1)
						m.box(x+s*.08, y+.81, k*d*.31, .06, .072, 1.13, 0xaea997)
						for _, q := range sides {
							m.box(x, y, k*d*.31+q*.87, .14, 1.49, .47, 0x485c57)
						}
					}
				}
				m.box(k*w*.27, 1, z, 1.07, 1.52, .11, 0x374349)
			}
		}
	}
	m.origin, m.axis = point{}, sim.Vec{}
}

func (s *scene) tracksInSnow(w *sim.World, view frustum) {
	for _, mark := range w.SnowTracks() {
		a, b := mark.A.Sub(s.origin), mark.B.Sub(s.origin)
		if math.Abs(a.X) > 190 || math.Abs(a.Z) > 190 || !view.visible(a, 2, 1) {
			continue
		}
		height := -.081
		if mark.Road {
			height = .019
		}
		dir := b.Sub(a).Unit()
		right := sim.V(-dir.Z, dir.X)
		fade := float64(w.Tick-mark.Tick) / sim.SnowTrackLife
		color := rl.Fade(rgb(0x515e69), float32(.53*(1-fade*fade)))
		for _, side := range sides {
			offset := right.Mul(side * mark.HalfGauge)
			at := func(pos sim.Vec, width float64) rl.Vector3 {
				v := pos.Add(offset).Add(right.Mul(width))
				return p(v.X, height, v.Z).vec()
			}
			l, r := at(a, -.231), at(a, .231)
			end := b.Add(dir.Mul(.055))
			x, y := at(end, .231), at(end, -.231)
			rl.DrawTriangle3D(l, r, x, color)
			rl.DrawTriangle3D(l, x, y, color)
		}
	}
}

// Condensation forms just below the eye at the exposed hatch. Its short
// lifetime keeps the sight picture clear between breaths.
func (s *scene) breath(eye viewpoint, seconds float64, wind sim.Vec) {
	dir := sim.Forward(eye.yaw)
	for i := range 4 {
		age := math.Mod(seconds, 3.65) - float64(i)*.12
		if age < 0 || age > 1.16 {
			continue
		}
		pos := eye.pos.Add(sim.V(-dir.Z, dir.X).Mul(.08 + .06*age)).Add(dir.Mul(.33 + .47*age)).Add(wind.Mul(.12 * age * age))
		at := p(pos.X, eye.height-.17+.18*age, pos.Z)
		s.fx.cloud(at, .18+.37*age, .12+.28*age, dust, 0xf1f6fc, .068*math.Sin(age*math.Pi/1.16))
	}
}

// Reuse the fixed world-space precipitation field with slower, drifting
// particles. Depth testing hides flakes behind walls and the gun shield.
func snowfall(eye viewpoint, seconds float64, weather sim.Weather) {
	count := int(float64(len(shower)) * weather.Snow)
	if count == 0 {
		return
	}
	dir := sim.Forward(eye.yaw)
	right := sim.V(-dir.Z, dir.X)
	for _, d := range shower[:count] {
		sway := .24 * math.Sin(d.y+seconds*1.5)
		x := math.Remainder(d.x+weather.Drift.X*.56+sway-eye.pos.X, 40)
		z := math.Remainder(d.z+weather.Drift.Z*.56-sway-eye.pos.Z, 40)
		depth := x*dir.X + z*dir.Z
		if depth < 1.6 || depth > 19 {
			continue
		}
		y := math.Mod(d.y+15-math.Mod(d.speed*.105*seconds, 15), 15)
		r := (.009 + .0013*depth) * (1 + weather.Blizzard*(.6+.1*(d.speed-8)))
		a := p(x, y+r, z).vec()
		b := p(x-right.X*r, y, z-right.Z*r).vec()
		c := p(x, y-r, z).vec()
		e := p(x+right.X*r, y, z+right.Z*r).vec()
		col := rl.Fade(rgb(0xf6faff), float32(.87*min(1, (19-depth)/6)))
		rl.DrawTriangle3D(a, b, c, col)
		rl.DrawTriangle3D(a, c, e, col)
	}
}
