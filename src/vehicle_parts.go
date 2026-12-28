package main

import "math"

const (
	rubber = 0x292d28
	iron   = 0x404138
	slot   = 0x20251f
	paint  = 0xeee9cf
)

var sides = [...]float64{-1, 1}

// A horizontal armour contour is specified from nose to tail on one side.
// Mirror it for the other side. The roof can be narrower and set further back.
type station struct{ z, halfWidth float64 }

func (m *mesh) armourPlate(y, h, scaleX, scaleZ, dz float64, c int, open bool, sections ...station) {
	n := len(sections) * 2
	vertex := func(i int, top bool) point {
		i %= n
		side := 1.
		if i >= len(sections) {
			side = -1
			i = n - 1 - i
		}
		s := sections[i]
		if top {
			return p(side*s.halfWidth*scaleX, y+h, s.z*scaleZ+dz)
		}
		return p(side*s.halfWidth, y, s.z)
	}
	for i := range n {
		a, b := vertex(i, false), vertex(i+1, false)
		d, e := vertex(i, true), vertex(i+1, true)
		m.quad(a, d, e, b, c)
		if !open {
			if i > 0 && i < n-1 {
				m.tri(vertex(0, true), e, d, c)
				m.tri(vertex(0, false), a, b, c)
			}
			continue
		}
		// Closed rim and inner face around the crew compartment.
		inside := func(q point) point { return p(.91*q.x, q.y, .92*q.z) }
		m.quad(d, inside(d), inside(e), e, shade(c, 1.23))
		m.quad(inside(a), inside(b), inside(e), inside(d), shade(c, .53))
	}
}

// Visible wheel faces are annular strips. Only the outside of each road
// wheel needs a recessed hub, keeping the triangle count down on heavy tanks.
func (m *mesh) roadWheel(x, y, z, r, depth float64, c int) {
	side := math.Copysign(1, x)
	at := func(i int, radius, offset float64) point {
		a := side * float64(i) * math.Pi / 6
		return p(x+side*offset, y+radius*math.Cos(a), z+radius*math.Sin(a))
	}
	for i := range 12 {
		a, b := at(i, r, 0), at(i+1, r, 0)
		d, e := at(i, .78*r, .012), at(i+1, .78*r, .012)
		f, g := at(i, .38*r, .018), at(i+1, .38*r, .018)
		m.quad(a, at(i, r, -depth), at(i+1, r, -depth), b, rubber)
		m.quad(a, b, e, d, 0x353931)
		m.quad(d, e, g, f, shade(c, .73))
		m.tri(f, g, at(0, 0, .065), shade(c, 1.12))
		m.tri(at(i+1, r, -depth), at(i, r, -depth), at(0, 0, -depth), rubber)
	}
}

// Track belt in profile. The end wheels sit on the sloping runs, above
// the line of road wheels. x and half are the centreline and half length.
func (m *mesh) tracks(x, width, half, height float64, count int, r float64, c int) {
	end := min(.44, height*.36)
	rise := min(.69, half*.37)
	corner := min(.24, height*.29)
	thickness := min(.115, height*.142)
	// Allow room for the end wheels and the sloped sections of the belt.
	dy := height - end - .09 - (r + thickness)
	span := half - end - .085 - math.Sqrt(max(0, (end+r)*(end+r)-dy*dy))
	span = min(span, half-rise-r*.65)
	for _, s := range sides {
		outer := s * (x + width/2)
		inner := s * (x - width/2)
		m.box(s*x, .25, 0, width*.7, height-.41, 2*half-.78, slot)
		profile := func(inset float64) [8]point {
			l := half - inset
			return [8]point{
				p(outer, .025+inset, -l+rise), p(outer, .025+inset, l-rise),
				p(outer, height*.43, l), p(outer, height-corner-inset, l),
				p(outer, height-inset, l-corner), p(outer, height-inset, -l+corner),
				p(outer, height-corner-inset, -l), p(outer, height*.43, -l)}
		}
		edge, inside := profile(0), profile(thickness)
		for i, a := range edge {
			j := (i + 1) % len(edge)
			b := edge[j]
			d, e := inside[i], inside[j]
			f, g := a, b
			f.x, g.x = inner, inner
			if s < 0 {
				a, b = b, a
				d, e = e, d
				f, g = g, f
			}
			m.quad(a, d, e, b, rubber)
			m.quad(a, b, g, f, iron)
			d.x, e.x = inner, inner
			m.quad(f, g, e, d, rubber)
			// The dark suspension plate closes the space behind the wheels.
			d.x, e.x = s*x, s*x
			centre := p(s*x, height/2, 0)
			m.tri(centre, e, d, slot)
			m.tri(centre, d, e, slot)
		}
		for _, t := range sides {
			m.roadWheel(outer, height-end-.09, t*(half-end-.085), end, width*.9, shade(c, 1.08))
			for j := range 5 {
				y := height*.45 + float64(j)*(height*.55-corner-.02)/4
				m.box(s*x, y, t*(half+.006), width+.018, .035, .034, rubber)
			}
		}
		for i := range count {
			z := span * (2*float64(i)/float64(count-1) - 1)
			offset := .012
			if span/float64(count-1) < r && i%2 == 1 {
				offset = -.10
			}
			m.roadWheel(outer+s*offset, r+thickness, z, r, width*.8, c)
		}
		for z := -half + rise + .06; z < half-rise+.01; z += .29 {
			m.box(s*x, .012, z, width+.046, .086, .14, iron)
		}
	}
}

func (m *mesh) grille(x, y, z, w, d float64, c int) {
	m.box(x, y, z, w, .055, d, shade(c, .65))
	for i := range 6 {
		m.box(x, y+.054, z+(float64(i)-2.5)*d/6, w*.91, .026, d*.087, slot)
	}
}

func (m *mesh) hatch(x, y, z, r float64, c int) {
	m.frustum(x, y, z, r, r, .055, 12, shade(c, .56))
	m.frustum(x, y+.055, z, r*.96, r*.93, .046, 12, c)
	m.box(x, y+.1, z, .46*r, .042, .055, iron)
}

func (m *mesh) cupola(x, y, z, r float64, c int) {
	m.frustum(x, y, z, r, r*.94, .135, 12, shade(c, .76))
	m.frustum(x, y+.135, z, r*.94, r*.94, .082, 12, slot)
	for i := range 8 {
		a := float64(i) * math.Pi / 4
		m.box(x+.91*r*math.Cos(a), y+.134, z+.91*r*math.Sin(a), .084, .085, .084, c)
	}
	m.hatch(x, y+.217, z, r, c)
}

func (m *mesh) aerial(x, y, z, h float64) point {
	m.frustum(x, y, z, .073, .042, .145, 7, iron)
	m.box(x, y+.14, z, .026, h, .026, 0x34362c)
	return m.origin.add(p(x, y+.14+h, z))
}

// One continuous bore, with optional slotted brake at the muzzle. Both
// ends of the barrel are specified relative to the turret's yaw pivot.
func (m *mesh) cannon(y, start, tip, r float64, brake bool, c int) point {
	m.barrel[0] = len(m.xyz)
	m.tube(0, y, -start, tip-start, r*1.38, r*.85, c)
	m.tube(0, y, -start, .29, r*1.75, r*1.58, shade(c, .76))
	if brake {
		m.tube(0, y, -tip+.39, .39, r*1.55, r*1.47, shade(c, .79))
		for _, d := range []float64{.12, .28} {
			m.box(0, y-r*.6, -tip+d, r*3.1, r*1.2, .085, slot)
		}
	}
	m.tube(0, y, -tip, .012, r*.66, r*.66, 0x131610)
	m.barrel[1] = len(m.xyz)
	return p(0, y, -tip)
}

func (m *mesh) star(x, y, z, r, slope float64) {
	for _, s := range sides {
		mark := func(i int) point {
			a := s * float64(i) * math.Pi / 5
			radius := r
			if i%2 != 0 {
				radius *= .44
			}
			dy := radius * math.Cos(a)
			return p(s*(x-dy*slope), y+dy, z+math.Sin(a)*radius)
		}
		for i := range 10 {
			m.tri(p(s*x, y, z), mark(i), mark(i+1), paint)
		}
	}
}

func (m *mesh) cross(x, y, z, r float64) {
	for _, s := range sides {
		for i, col := range []int{paint, slot} {
			w := r * (.68 - .32*float64(i))
			offset := s * (x + float64(i)*.005)
			m.box(offset, y-r, z, .009, 2*r, w, col)
			m.box(offset, y-w/2, z, .009, w, 2*r, col)
		}
	}
}
