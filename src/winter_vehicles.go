package main

import (
	"math"
	"trackattack/src/sim"
)

// Apply broken whitewash in local space so the pattern follows each plate
// through turret movement. Leave tyres, openings and markings exposed.
func (m *mesh) whitewash() {
	for i := 0; i < len(m.xyz); i += 3 {
		j := i / 3 * 4
		c := m.rgba[j : j+3]
		if c[1] < 68 || c[1] > 190 || m.xyz[i+1] < .72 {
			continue
		}
		x, y, z := float64(m.xyz[i]), float64(m.xyz[i+1]), float64(m.xyz[i+2])
		coverage := .32 + .51*smooth((noise(1.7*z+.6*y, 1.9*x-y)-.28)*2.5)
		for k, col := range []float64{220, 225, 219} {
			c[k] = byte(float64(c[k])*(1-coverage) + col*coverage)
		}
	}
}

func (id vehicleID) finish(onboard, winter bool) vehicleMesh {
	v := id.build(onboard)
	if winter {
		v.hull.whitewash()
		v.turret.whitewash()
	} else if id.kind == sim.HalfTrack || id.role == "M8" {
		v.hull.summerCamo()
		v.turret.summerCamo()
	}
	return v
}

// Five large road wheels, a low glacis and the broad M6 gun shield.
func (v *vehicleMesh) chaffee(onboard bool) {
	b, g := &v.hull, &v.turret
	const c = 0x5b674d
	b.tracks(1.36, .5, 3.05, 1.2, 5, .424, c)
	b.box(0, .39, 0, 2.38, .8, 5.51, shade(c, .78))
	b.taper(0, 1.02, 0, 3.05, .85, 6.11, 2.77, 4.52, .42, c)
	b.grille(0, 1.87, 1.95, 2.23, 1.1, c)
	b.star(1.454, 1.45, .29, .27, .165)
	for _, s := range sides {
		b.box(1.42*s, 1.19, 0, .61, .09, 6.13, c)
		b.box(1.44*s, 1.28, 1.6, .47, .29, 1.91, c)
		b.hatch(.68*s, 1.87, -1.34, .31, c)
		b.tube(s*1.16, 1.41, -2.5, .24, .14, .12, iron)
	}
	g.frustum(0, 1.87, 0, 1.24, 1.18, .16, 14, iron)
	g.armourPlate(2.03, .86, .82, .87, .13, c, false, station{-1.24, .81}, station{-.56, 1.31}, station{.68, 1.22}, station{1.59, .78})
	g.wheel(0, 2.42, -1.17, .43, 1.78, shade(c, .84))
	g.hatch(-.52, 2.89, -.06, .32, c)
	g.commander(2.89, .36, c, onboard)
	v.aerial(g, -.73, 2.79, 1.08, 1.4)
	if !onboard {
		g.pintle(3.08, c)
	}
	v.muzzle = g.cannon(2.43, 1.42, 4.5, .09, false, c)
	v.scaleBy(sim.Stuart.ModelScale())
}

func (v *vehicleMesh) winterAxis(role string) {
	b, g := &v.hull, &v.turret
	const c = 0x847c5d
	wheels, half, r := 8, 2.96, .27
	switch role {
	case "HETZER", "GRILLE":
		wheels, half, r = 4, 2.44, .415
	case "WESPE":
		wheels, half, r = 5, 2.4, .327
	case "HUMMEL":
		half = 3.36
	}
	b.tracks(1.14, .47, half, 1.09, wheels, r, c)
	b.box(0, .38, 0, 2.08, .81, 2*half-.32, shade(c, .74))
	b.taper(0, .94, 0, 2.73, .41, 2*half, 2.46, 2*half-.93, .24, c)
	for _, s := range sides {
		b.box(1.18*s, 1.09, 0, .62, .09, 2*half, c)
	}
	switch role {
	case "HETZER", "BRUMMBAR":
		heavy := role == "BRUMMBAR"
		h, top, tip, bore := .86, 1.65, 4.15, .087
		if heavy {
			h, top, tip, bore = 1.48, 2.46, 3.25, .167
			b.skirts(1.52, .63, 0, 5.44, .86, 5, c)
		}
		b.taper(0, 1.12, -.36, 2.92, h, half*1.57, top, half*1.12, .42, c)
		b.grille(0, 1.35, half-.55, 1.89, .72, c)
		b.hatch(-.35, 1.12+h, .53, .27, c)
		b.cross(1.35, 1.27, .55, .13)
		b.aerial(-.57, 1.12+h, .89, 1.23)
		g.tube(0, sim.StuGHeight, -sim.StuGPivot, .94, .46, .24, c)
		v.muzzle = g.cannon(sim.StuGHeight, 2.36, tip, bore, false, c)
	case "WIRBELWIND":
		b.box(0, 1.26, .15, 2.62, .45, 4.5, c)
		b.grille(0, 1.71, 1.91, 1.8, .86, c)
		b.cross(1.32, 1.46, 1, .16)
		g.frustum(0, 1.71, 0, 1.02, 1.11, .16, 10, iron)
		g.frustum(0, 1.87, 0, 1.1, 1.45, .47, 9, c)
		g.armourPlate(2.34, .58, .79, .79, 0, c, true, station{-1.29, .52}, station{-.64, 1.31}, station{.42, 1.39}, station{1.24, .76}, station{1.4, .19})
		g.box(0, 2.08, 0, .84, .79, 2, iron)
		for _, x := range sides {
			for _, y := range sides {
				g.tube(x*.24, 2.51+y*.15, -.88, 2.61, .079, .04, iron)
				g.tube(x*.24, 2.51+y*.15, -3.39, .16, .07, .07, slot)
			}
		}
		v.muzzle = p(0, 2.51, -3.55)
	default:
		// Open rear compartment. The Hummel has a longer chassis, the
		// Grille a short, thick infantry gun and the Wespe a lighter howitzer.
		length, bore, h := 3.29, .114, 1.33
		if role == "GRILLE" {
			length, bore, h = 2.19, .166, 1.09
		}
		if role == "HUMMEL" {
			length, bore, h = 4.78, .154, 1.54
		}
		b.grille(0, 1.35, -half+1.17, 1.55, .65, c)
		b.box(-.79, 1.35, -1.14, .72, .44, .73, c)
		b.box(-.79, 1.55, -1.52, .46, .09, .04, slot)
		b.armourPlate(1.32, h, .89, .96, .04, c, true, station{-.93, .98}, station{-.43, 1.39}, station{half - .42, 1.39}, station{half - .23, 1.13})
		b.cross(1.34, 1.89, 1.32, .19)
		b.box(0, 1.36, .21, .65, .82, 1.79, iron)
		v.muzzle = b.gunTube(p(0, 2.04, -.36), math.Pi/9, length, bore, true, c)
	}
}
