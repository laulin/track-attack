package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type armorPaint struct{ sim.Armour }

var originalPaint armorPaint

// Compare nominal thicknesses within the selected vehicle.
func armorColor(strength float64) int {
	stops := [...]int{0x41cf77, 0xb9d847, 0xffcd3c, 0xff812b, 0xff3832}
	t := min(1., max(0., strength)) * float64(len(stops)-1)
	i := min(int(t), len(stops)-2)
	a, b := rgb(stops[i]), rgb(stops[i+1])
	blend := func(x, y byte) int {
		return int(math.Round(float64(x) + (float64(y)-float64(x))*(t-float64(i))))
	}
	return blend(a.R, b.R)<<16 | blend(a.G, b.G)<<8 | blend(a.B, b.B)
}

func (a armorPaint) limits() (int, int) {
	return min(a.Front.MM, a.Side.MM, a.Rear.MM, a.Roof.MM), max(a.Front.MM, a.Side.MM, a.Rear.MM, a.Roof.MM)
}

func (a armorPaint) color(p sim.Plate) int {
	lo, hi := a.limits()
	return armorColor(float64(p.MM-lo) / float64(max(1, hi-lo)))
}

// Assign each face by its outward normal in hull coordinates. Reserve
// the top zone for near-horizontal surfaces above the sloped glacis.
func (a armorPaint) tintFace(m *mesh, i int, normal rl.Vector3) {
	h := math.Hypot(float64(normal.X), float64(normal.Z))
	col := 0x696e62
	if i < m.barrel[0] || i >= m.barrel[1] {
		switch {
		case normal.Y > .94:
			col = a.color(a.Roof)
		case h > .3:
			col = a.color(a.Facing(-float64(normal.Z)/h, false))
		}
	}
	for j := i / 3 * 4; j < i/3*4+12; j += 4 {
		// Retain the contrast of track links, vision slots and markings.
		gain := min(1.16, .32+float64(m.rgba[j+1])/150)
		c := rgb(shade(col, gain))
		m.rgba[j], m.rgba[j+1], m.rgba[j+2] = c.R, c.G, c.B
	}
}

func (a armorPaint) ring(span, z float64) {
	const segments = 180
	edge := func(i int) (rl.Vector3, rl.Vector3) {
		s, c := math.Sincos(float64(i) * 2 * math.Pi / segments)
		at := func(r float64) rl.Vector3 {
			return p(s*r*span, .055, z-c*r*span).vec()
		}
		return at(.431), at(.449)
	}
	for i := range segments {
		cos := math.Cos((float64(i) + .5) * 2 * math.Pi / segments)
		tint := rgb(a.color(a.Facing(cos, false)))
		inner, outer := edge(i)
		next, far := edge(i + 1)
		rl.DrawTriangle3D(inner, next, far, tint)
		rl.DrawTriangle3D(inner, far, outer, tint)
	}
}

func (s *showroom) armorPanel(v vehicleCard, u *sim.Unit) armorPaint {
	const x, width = 1001., 251.
	a := armorPaint{u.Armour()}
	code(x, 179, 17, gold, tr("ARMOR THICKNESS"))
	if a == originalPaint {
		paragraph(x, 215, width, 19, ivory, tr("This unit has no armor plates in the simulation."))
		paragraph(x, 340, width, 18, muted, v.description())
		return a
	}
	for i := range 125 {
		rect(x+float64(i*2), 215, 2, 10, armorColor(float64(i)/124))
	}
	lo, hi := a.limits()
	code(x, 233, 16, muted, fmtf("%d mm", lo))
	code(x+191, 233, 16, muted, fmtf("%3d mm", hi))
	code(x, 277, 15, gold, tr("PLATE"))
	code(x+101, 277, 15, gold, tr("SLOPE"))
	code(x+177, 277, 15, gold, tr("ARMOR"))
	for i, plate := range []sim.Plate{a.Front, a.Side, a.Rear, a.Roof} {
		y := 302. + float64(i)*45
		name := [...]string{tr("Front"), tr("Side"), tr("Rear"), tr("Roof")}[i]
		if chip(x, y, width, 39, "  "+name, false) {
			s.yaw, s.pitch, s.spinning = float64(i)*math.Pi/2, 0, false
			if i == 3 {
				s.yaw, s.pitch, s.zoom = math.Pi, math.Pi/2-.001, .88
			}
		}
		rect(x, y, 5, 39, a.color(plate))
		if plate.MM == 0 {
			code(x+177, y+10, 18, ivory, tr("Open"))
		} else {
			code(x+101, y+10, 18, ivory, fmtf("%3d°", plate.Slope))
			code(x+177, y+10, 18, ivory, fmtf("%3d mm", plate.MM))
		}
	}
	code(x, 495, 15, muted, tr("Slope from vertical"))
	// The sight line to the hull center switches to a top view when
	// elevation dominates. Actual shots must cross the roof surface.
	cos := math.Cos(s.yaw)
	roof := math.Tan(s.pitch) > max(math.Abs(cos), math.Abs(math.Sin(s.yaw)))
	plate := a.Facing(cos, roof)
	code(x, 542, 16, gold, tr("EFFECTIVE ARMOR"))
	rect(x, 569, 5, 23, a.color(plate))
	value := fmtf("%.0f mm", a.Effective(cos, s.pitch, roof))
	if plate.MM == 0 {
		value = tr("Open compartment")
	}
	code(x+14, 569, 21, ivory, value)
	code(x, 609, 16, muted, fmtf("Bearing %3.0f°   Elev. %2.0f°", math.Acos(cos)*180/math.Pi, s.pitch*180/math.Pi))
	paragraph(x, 647, width, 17, muted, tr("Select a plate or drag the model to change the angle."))
	return a
}
