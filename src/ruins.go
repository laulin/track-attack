package main

import (
	"math"
	"math/rand"
	"trackattack/src/sim"
)

func (m *mesh) house(o sim.Object, id int, detail terrainDetail) {
	m.origin, m.axis = p(o.X, 0, o.Z), o.Axis
	// Local -X faces the street. On the training map houses flank the
	// central avenue and the two side roads.
	side := -1.
	if o.Axis == (sim.Vec{}) && (o.X < 0 || o.X > 30 && o.X < 52 || o.X == 84) {
		side = 1
	}
	if detail != horizon {
		m.ground(0, -.041, 0, o.W+4, o.D+4, 0x867b64)
		m.box(side*(o.W/2+1.1), -.08, 0, 2.4, .15, o.D+1.7, 0xa49a82)
		m.box(side*(o.W/2+2.25), -.07, 0, .24, .18, o.D+1.7, 0x897f70)
	}
	if o.HP == 0 {
		m.ruin(o, id, side, detail)
	} else {
		m.building(o, id, detail)
	}
	if detail == foreground && (id%4 == 0 || o.HP == 0 && id%2 == 1) {
		m.lamp(side*(o.W/2+1.83), o.D*.4, side, o.HP == 0)
	}
	m.origin, m.axis = point{}, sim.Vec{}
}

// A square-section spar between two points, also used for bent ironwork.
func (m *mesh) spar(a, b point, w float64, c int) {
	dx, dz := b.x-a.x, b.z-a.z
	l := math.Hypot(dx, dz)
	if l < .001 {
		return
	}
	edge := p(dz*w/l, 0, -dx*w/l)
	for i, offset := range []point{{}, edge} {
		x, y := a.add(offset), b.add(offset)
		z, v := x.add(p(0, w, 0)), y.add(p(0, w, 0))
		if i == 0 {
			m.quad(x, y, v, z, c)
		} else {
			m.quad(x, z, v, y, shade(c, .75))
		}
	}
	x, y := a.add(p(0, w, 0)), b.add(p(0, w, 0))
	m.quad(x, y, y.add(edge), x.add(edge), shade(c, 1.18))
	m.quad(a, b, b.add(edge), a.add(edge), shade(c, .6))
}

func (m *mesh) lamp(x, z, side float64, down bool) {
	const iron = 0x343a36
	m.taper(x, 0, z, .41, .62, .41, .23, .23, 0, iron)
	if down {
		m.spar(p(x, .52, z), p(x+side*1.25, .12, z-3.45), .13, iron)
		m.spar(p(x+side*1.25, .12, z-3.45), p(x+side*2.18, .27, z-4), .1, iron)
		x, z = x+side*2.18, z-4
		m.taper(x, .07, z, .64, .34, .49, .25, .23, .17, iron)
		m.box(x, .12, z-.28, .32, .16, .12, 0xd6ba78)
		return
	}
	m.box(x, .47, z, .13, 3.54, .13, iron)
	m.box(x+side*.49, 3.94, z, 1.17, .09, .11, iron)
	m.spar(p(x, 3.27, z), p(x+side*.77, 3.89, z), .07, iron)
	m.frustum(x+side, 3.78, z, .36, .09, .26, 7, iron)
	m.frustum(x+side, 3.5, z, .12, .19, .28, 6, 0xe3c992)
}

func (m *mesh) ruin(o sim.Object, id int, side float64, detail terrainDetail) {
	wall, _ := o.Walls()
	x := wall.X - o.X
	inward := math.Copysign(1, -x)
	d := o.D
	stone := []int{0x978775, 0xb49f82, 0x776b5c, 0xa9957c}[id%4]
	m.taper(0, -.08, 0, o.W+.9, .68, d+.8, o.W*.64, d*.67, 0, 0x665c50)
	// At gun height the continuous surviving wall matches Object.Walls.
	m.box(x, 0, 0, .48, 3.8, d, stone)
	if detail == horizon {
		return
	}
	// A broken upper floor, sometimes with a lintel still spanning a
	// window opening, sometimes reduced to an uneven gable stump.
	if id%4 == 0 || id%4 == 3 {
		for i := range 5 {
			z := d * (float64(i) - 2) * .205
			h := .43 + float64((id*5+i*7)%13)*.14
			if i >= 1 && i <= 3 {
				h += 1.46
			}
			m.box(x, 3.79, z, .48, h, d*.092, shade(stone, .86))
		}
		m.box(x, 5.63, 0, .53, .27, d*.51, 0x514439)
		m.box(x, 5.9, 0, .45, .54, d*.44, stone)
	} else {
		for i := range 9 {
			z := d * ((float64(i)+.5)/9 - .5)
			h := .09 + float64((id*13+i*7+i*i)%11)*.13
			if id%4 == 2 {
				h += 1.32 * (1 - math.Abs(z)/d*2)
			}
			m.box(x, 3.79, z, .48, h, d/9, shade(stone, .78+.06*float64(i%4)))
		}
	}
	if id%5 != 0 {
		m.box(x+inward*.39, 0, -d*.41, .92, 5.45+float64(id%4)*.68, .98, 0x684d40)
	}
	m.taper(side*o.W*.37, .03, 0, 6.6, .97, d+1, 2.2, d*.4, .65, 0x857663)
	m.spar(p(x, 3.25, -d*.31), p(inward*o.W*.26, .4, d*.12), .23, 0x3f332b)
	if detail != foreground {
		return
	}
	r := rand.New(rand.NewSource(int64(id + 401)))
	// Cracks and soot on both faces, exposed joist ends and broken rafters.
	for _, face := range sides {
		for i := range 15 {
			z := r.Float64()*d*.82 - d*.41
			y := .54 + r.Float64()*3.05
			m.box(x+face*.24, y, z, .04, .11+.13*r.Float64(), .25+.7*r.Float64(), shade(stone, .5+.28*r.Float64()))
			if i%4 == 0 {
				m.box(x+face*.42, 2.86, z, .79, .18, .2, 0x49382d)
			}
		}
	}
	// Soot, fragments of slate and scorched masonry at the footing.
	for i := range 11 {
		z := r.Float64()*d - d*.5
		m.frustum(side*(o.W/2+r.Float64()*2), .006, z, .72+r.Float64()*1.35, .4, .06, 6, 0x5d5449)
		if i%2 == 0 {
			m.spar(p(x, 1.05, z), p(x+side*3, .07, z+1.4), .15, 0x493729)
		}
	}
	for j := range 6 {
		z := r.Float64()*d - d*.5
		m.spar(p(x, 1.2+r.Float64()*2.68, z), p(inward*r.Float64()*o.W*.56, .23, z+r.Float64()*3-1.5), .09+.13*r.Float64(), 0x483a31)
		if j%2 == 0 {
			m.box(inward*o.W*.4, .25, z, .58, .47, .86, stone)
		}
	}
	for i := range 74 {
		z := (r.Float64() - .5) * (d + 2.9)
		x := r.Float64()*(o.W+4.4) - o.W*.5
		size := .16 + .83*r.Float64()
		h := max(0., .97-math.Abs(x-o.W*.37)*.31-math.Abs(z)*.09)
		if i%3 == 0 {
			x = o.W*.5 + 2 + r.Float64()*2.9
			size *= .47
			h = 0
		}
		col := []int{0xc3ac8b, 0x8c7c68, 0x9b6347, 0x62584f, 0x47413a, 0xb2a58e}[r.Intn(6)]
		m.taper(x*side, h+.025, z, size, .6*size, .84*size, size*(.38+r.Float64()*.5), .53*size, .3*size, col)
	}
}

// A few ruins emit only smoke. Keep the same seed in the flame sprites
// and local lights, including on the training map without terrain IDs.
func ruinFire(o *sim.Object, index int) (int, bool) {
	if o.HP != 0 || o.Kind != sim.House {
		return 0, false
	}
	if o.ID == 0 {
		return index, true
	}
	return o.ID, (o.ID*17+o.ID/1000)%11 == 0
}

// Fires are sampled from the simulation clock, including while paused or
// viewing a newly streamed tile. Only nearby fires need individual flames.
func (s *scene) fires(objects []sim.Object, eye sim.Vec, view *frustum, seconds float64) {
	for i, o := range objects {
		id, smokes := ruinFire(&o, i)
		if !smokes {
			continue
		}
		delta := o.Vec.Sub(eye)
		dist := delta.Len()
		if dist > 800 || !view.visible(delta, 18, 42) {
			continue
		}
		at := p(o.X, 0, o.Z)
		t := seconds + float64(id%97)
		fade := min(1, (800-dist)/260)
		count := 10
		if dist > 230 {
			count = 5
		}
		for j := range count {
			u := math.Mod(float64(j)/float64(count)+t*.092, 1)
			size := (5 + u*14) * (.82 + .12*float64(id%4))
			pos := at.add(p(math.Sin(u*19+t)*1.2, 3+u*(22+float64(id%13)), math.Cos(t*.85+u*17))).add(s.fx.windDrift(u / .092))
			s.fx.cloud(pos, size, size*1.23, soot, 0x46433f, .71*(1-u)*fade)
		}
		if dist > 260 || id%5 == 0 {
			continue
		}
		for j := range 6 {
			a := float64(j) * 2.399
			u := math.Mod(t*(1.15+.09*float64(j))+a, 1)
			pos := at.add(p(math.Sin(a)*2.3+u*.48, 1.25+u*2.5, math.Cos(a)*2.4))
			s.fx.cloud(pos, 2.9-1.4*u, 5.7-2*u, fireball, 0xff6217, 1-u*u)
			s.fx.cloud(pos.add(p(0, -.48, 0)), 1.6, 3.3, fireball, 0xffdb65, .94*(1-u))
		}
		s.fx.cloud(at.add(p(0, 2, 0)), 10, 9, glow, 0xff8a26, .62+.18*math.Sin(t*17))
	}
}
