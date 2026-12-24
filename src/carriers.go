package main

import (
	"math"
	"trackattack/src/sim"
)

// The Scott shares the Stuart running gear. The larger open turret
// wraps around a short howitzer with a cylindrical recoil cover.
func (v *vehicleMesh) scott(onboard bool) {
	v.hull.stuartHull(true)
	const c = 0x657044
	g := &v.turret
	g.frustum(0, 1.92, 0, 1.08, 1.03, .17, 16, iron)
	g.armourPlate(2.07, .97, .87, .92, .05, c, true,
		station{-1.14, .68}, station{-.57, 1.12}, station{.53, 1.13}, station{1.29, .75})
	g.box(0, 2.13, -.44, .68, .64, 1.1, iron)
	g.box(0, 2.31, .12, .48, .43, .23, gunMetal)
	g.wheel(0, 2.58, -1.11, .505, 1.45, shade(c, .82))
	g.tube(0, 2.58, -1.27, .87, .41, .32, c)
	g.tube(0, 2.58, -2.05, .14, .352, .352, shade(c, .78))
	v.muzzle = g.cannon(2.58, 2.17, 2.74, .139, false, c)
	g.box(0, 2.23, 1.32, 1.46, .49, .33, shade(c, .83))
	for _, s := range sides {
		g.box(s*.52, 2.21, 1.32, .07, .53, .36, iron)
		g.box(s*.82, 2.16, .19, .21, .23, .64, 0x635639)
		for j := range 3 {
			g.frustum(s*.81, 2.4, .01+.17*float64(j), .068, .064, .28, 8, 0xb49759)
		}
	}
	g.aerial(-.72, 2.83, .78, 1.24)
	g.rod(p(.39, 2.28, .16), p(.39, 3.04, .16), .065, .065, 8, iron)
	if !onboard {
		g.pintle(3.04, c)
	}
	v.scaleBy(sim.Stuart.ModelScale())
}

func (v *vehicleMesh) carrier(role string, driver bool) {
	b, g := &v.hull, &v.turret
	b.m3Chassis(driver)
	b.aerial(-.99, 2.19, 2.71, 1.17)
	for _, side := range sides {
		b.box(side*.34, 1.34, 2.975, .038, .67, .04, m3Trim)
		b.box(side*.3, 1.76, 3.01, .14, .047, .05, iron)
		// Folded top rail and inner stiffeners of the troop compartment.
		b.box(side*.951, 2.213, 1.49, .064, .045, 2.87, m3Trim)
		for j := range 4 {
			z := .32 + .79*float64(j)
			b.box(side*.95, 1.3, z, .054, .92, .065, m3Trim)
			for _, y := range []float64{1.37, 2.14} {
				b.wheel(side*.92, y, z, .016, .018, iron)
			}
		}
	}
	switch role {
	case "M3":
		// Benches along the sides leave a passage to the rear door.
		for _, s := range sides {
			b.box(s*.69, 1.6, 1.58, .5, .13, 2.37, 0x635739)
			b.box(s*.94, 1.7, 1.58, .08, .37, 2.37, 0x524a35)
			b.rod(p(s*.62, 1.31, .18), p(s*.41, 2.44, 0), .048, .048, 8, m3Trim)
		}
		b.frustum(0, 2.39, 0, .49, .49, .09, 18, m3Olive)
		g.frustum(0, 2.48, 0, .097, .083, .32, 10, iron)
		g.browning50(0, 2.87, 0)
		g.box(-.22, 2.66, -.13, .24, .28, .37, m3Trim)
		v.muzzle = p(0, 2.87, -1.53)
	case "M21":
		for _, s := range sides {
			for j := range 5 {
				z := .56 + .45*float64(j)
				b.box(.78*s, 1.65, z, .31, .41, .38, 0x74673e)
				b.box(.78*s, 1.95, z, .32, .052, .39, m3Trim)
				b.box(.614*s, 1.9, z, .018, .12, .064, iron)
				b.box(.60*s, 1.91, z, .018, .025, .039, 0xb6a16d)
				for _, dz := range []float64{-.128, .128} {
					b.box(.78*s, 2.06, z+dz, .288, .017, .041, leather)
					b.box(.62*s, 1.65, z+dz, .023, .41, .041, leather)
				}
			}
		}
		g.frustum(0, 1.24, 0, .48, .41, .13, 12, iron)
		for _, s := range sides {
			g.rod(p(.47*s, 1.25, -.61), p(0, 2.29, -.39), .045, .04, 8, m3Olive)
		}
		g.rod(p(-.27, 1.89, -.51), p(.27, 1.89, -.51), .031, .031, 7, iron)
		v.muzzle = g.gunTube(p(0, 1.36, 0), 2.44, .66, .095, false, gunMetal)
	case "M16":
		// Powered Maxson mount with paired receivers and ammunition
		// drums on either side of the gunner's armored seat.
		b.frustum(0, 1.25, 1.45, .79, .64, .84, 16, m3Trim)
		b.frustum(0, 1.94, 1.45, .676, .674, .06, 24, m3Olive)
		b.box(0, 1.5, .738, .44, .33, .06, m3Trim)
		b.box(0, 1.53, .70, .38, .27, .024, iron)
		for i := range 5 {
			b.box(0, 1.55+.05*float64(i), .683, .312, .023, .033, m3Olive)
		}
		g.frustum(0, 2.09, 0, .67, .69, .22, 16, iron)
		g.frustum(0, 2.25, 0, .707, .707, .054, 24, m3Trim)
		for i := range 24 {
			sn, cs := math.Sincos(float64(i) * math.Pi / 12)
			g.rod(p(.659*sn, 2.166, .659*cs), p(.698*sn, 2.166, .698*cs), .022, .022, 6, 0x817e69)
		}
		g.box(0, 2.24, .21, .66, .36, .83, m3Olive)
		g.taper(0, 2.57, .51, .64, .59, .19, .51, .16, .12, 0x4c4933)
		g.taper(0, 2.29, -.47, .72, .69, .12, .52, .11, .13, m3Olive)
		g.wheel(0, 2.79, 0, .23, 1.17, iron)
		for _, s := range sides {
			x := s * sim.QuadOffsetX
			g.box(x, 2.38, .13, .22, .93, .8, m3Trim)
			for _, h := range sides {
				y := 2.89 + sim.QuadOffsetY*h
				g.browning50(x, y, -.11)
				g.wheel(.733*s, y-.04, .04, .235, .293, m3Olive)
				g.wheel(.89*s, y-.04, .04, .177, .024, m3Trim)
				g.wheel(.91*s, y-.04, .04, .061, .041, iron)
			}
		}
		v.muzzle = p(0, 2.89, -1.64)
	}
}

func (m *mesh) browning50(x, y, z float64) {
	m.box(x, y-.13, z, .16, .19, .71, gunMetal)
	m.box(x, y+.06, z, .17, .029, .55, iron)
	m.tube(x, y, z-.32, .38, .069, .061, iron)
	m.tube(x, y, z-.68, .85, .042, .032, gunMetal)
	m.tube(x, y, z-1.47, .06, .047, .047, slot)
	for _, side := range sides {
		m.frustum(x+side*.111, y-.14, z+.32, .028, .028, .17, 6, 0x67452e)
	}
}

// Break up the olive paint with dark green patches. Keep bare metal,
// rubber, canvas and recognition stars in their original colors.
func (m *mesh) summerCamo() {
	for i := 0; i < len(m.xyz); i += 3 {
		j := i / 3 * 4
		c := m.rgba[j : j+3]
		if c[1] <= c[0] || c[1] < 76 || c[1] > 170 || c[2]+18 > c[1] {
			continue
		}
		x, y, z := float64(m.xyz[i]), float64(m.xyz[i+1]), float64(m.xyz[i+2])
		patch := smooth((noise(1.3*z+.9*y, 1.7*x-y) - .38) * 4)
		for k, dark := range []float64{52, 68, 46} {
			c[k] = byte(math.Round(float64(c[k])*(1-patch) + dark*patch))
		}
	}
}
