package main

import "trackattack/src/sim"

const olive = 0x56633c

// Three twin bogies and their return rollers are shared by the Sherman
// family and the M10. The transmission cover projects below the glacis.
func (m *mesh) shermanLower(c int) {
	m.tracks(1.19, .57, 2.83, 1.15, 6, .315, c)
	m.box(0, .4, 0, 1.99, .84, 5.16, shade(c, .66))
	m.wheel(0, .86, -2.4, .48, 1.85, shade(c, .88))
	for _, s := range sides {
		m.box(s*1.21, 1.15, 0, .68, .09, 5.65, shade(c, .73))
		for _, z := range []float64{-1.32, 0, 1.32} {
			m.taper(s*1.45, .55, z, .14, .47, .88, .15, .4, 0, c)
			m.box(s*1.5, .79, z, .12, .19, .55, shade(c, .83))
			m.wheel(s*1.44, 1, z+.26, .137, .15, iron)
		}
	}
}

func (v *vehicleMesh) sherman(role string, onboard bool) {
	const c = olive
	b, g := &v.hull, &v.turret
	b.shermanLower(c)
	if role == "M4A1" {
		// Rounded shoulders on the cast hull.
		b.armourPlate(1.19, .48, .96, .91, .15, c, false, station{-2.79, .79}, station{-2.32, 1.32}, station{-1.78, 1.47}, station{2.27, 1.47}, station{2.8, 1.05})
		b.armourPlate(1.67, .22, .85, .92, .1, c, false, station{-2.39, .76}, station{-1.96, 1.27}, station{-1.47, 1.41}, station{2.22, 1.41}, station{2.7, 1.01})
	} else {
		b.taper(0, 1.19, 0, 2.9, .7, 5.71, 2.54, 4.52, .38, c)
	}
	if role == "M4A2" {
		for _, s := range sides {
			b.grille(.49*s, 1.89, 2.1, .83, .68, c)
			b.box(1.34*s, 1.29, 1.31, .19, .497, 1.16, shade(c, .83))
			for j := range 4 {
				b.box(1.44*s, 1.37, .93+float64(j)*.25, .075, .36, .19, iron)
			}
		}
	} else {
		b.grille(0, 1.89, 2.04, 1.68, .78, c)
	}
	if role != "FIREFLY" {
		b.tube(.56, 1.55, -2.16, .33, .138, .094, shade(c, .76))
		b.tube(.56, 1.55, -2.47, .29, .046, .032, iron)
	}
	b.box(.62, 1.49, 2.78, .87, .41, .42, 0x97805a)
	for _, s := range sides {
		b.box(s*1.04, 1.32, 2.67, .24, .17, .29, shade(c, .71))
		b.box(s*1.04, 1.35, 2.81, .16, .12, .07, 0x973b27)
		b.tube(s*.97, 1.45, -2.23, .39, .148, .135, shade(c, .76))
		b.tube(s*.97, 1.45, -2.62, .029, .105, .103, 0xe9d7a2)
		b.hatch(s*.7, 1.89, -1.49, .28, c)
		b.box(s*.7, 1.98, -1.58, .21, .085, .12, iron)
	}
	if role == "M4A1" {
		b.star(1.455, 1.43, 0, .22, .122)
	} else {
		b.star(1.382, 1.49, .07, .29, .257)
	}
	g.frustum(0, 1.88, 0, 1.13, 1.12, .14, 16, shade(c, .58))
	y := 2.91
	tip := 4.3
	brake := false
	switch role {
	case "M4A1", "M4A2":
		g.armourPlate(2.02, .89, .86, .93, .04, c, false, station{-1.16, .65}, station{-.61, 1.14}, station{.24, 1.23}, station{1.4, .91}, station{1.61, .62})
		g.box(0, 2.14, -1.22, 1.38, .71, .39, shade(c, .83))
		tip = 5.28
	default:
		g.frustum(0, 2.02, 0, 1.24, 1.12, .68, 14, c)
		g.frustum(0, 2.7, 0, 1.12, .98, .21, 14, c)
		g.box(0, 2.19, -1.15, 1.02, .61, .53, shade(c, .76))
		if role == "FIREFLY" {
			// Projecting armoured radio box behind the turret.
			g.box(0, 2.18, 1.38, 1.56, .65, 1.03, shade(c, .84))
			g.box(0, 2.83, 1.42, 1.61, .067, 1, c)
			for _, s := range sides {
				g.box(.58*s, 2.28, 1.91, .083, .46, .046, iron)
			}
			g.box(-.44, y, .03, .62, .083, .68, shade(c, .77))
			g.box(-.44, y+.08, .03, .55, .045, .61, c)
			tip, brake = 6.05, true
		} else {
			g.taper(0, 2.28, 1.02, 1.4, .48, .8, 1.22, .65, 0, c)
		}
	}
	if role != "FIREFLY" {
		g.hatch(-.47, y, -.09, .32, c)
	}
	g.box(.15, y, -.76, .34, .12, .16, iron)
	g.commander(y, .42, c, onboard)
	if !onboard && role != "FIREFLY" && role != "CRAB" {
		g.pintle(y+.19, c)
	}
	v.aerial(g, -.62, 2.85, .57, 1.49)
	v.muzzle = g.cannon(2.485, 1.34, tip, .097, brake, c)
	b.engineering(role)
}

func (m *mesh) engineering(role string) {
	switch role {
	case "RHINO":
		m.box(0, .45, -2.93, 3.21, .23, .22, iron)
		for j := -2; j <= 2; j++ {
			x := float64(j) * .71
			m.taper(x, .21, -3.56, .125, .43, .84, .13, .29, .54, shade(olive, .82))
			m.taper(x, .64, -3.02, .13, .22, .29, .13, .07, .06, iron)
		}
	case "DOZER":
		for _, s := range sides {
			m.box(s*1.57, .51, -1.88, .18, .21, 2.81, iron)
		}
		m.taper(0, .13, -3.27, 3.87, 1.21, .21, 3.87, .2, .29, olive)
		m.box(0, .09, -3.34, 3.91, .16, .26, iron)
		m.box(0, 1.34, -2.98, 3.89, .084, .29, shade(olive, 1.14))
		for i := range 10 {
			m.box(float64(i)*.39-1.76, .14, -3.48, .055, .055, .029, 0xa69b78)
		}
	case "CRAB":
		for _, s := range sides {
			m.box(s*1.7, .91, -2.95, .23, .27, 4.45, olive)
			m.box(s*1.62, 1.12, -1.48, .65, .6, 1.05, iron)
			m.wheel(s*1.7, 1.04, -5.1, .38, .31, shade(olive, .82))
		}
		m.wheel(0, 1.04, -5.1, .29, 3.8, olive)
		for i := range 18 {
			x := float64(i)*.19 - 1.6
			z := -5.1 + .19*float64(i%3-1)
			m.box(x, .13, z, .046, .83, .046, iron)
			m.box(x, .08, z, .14, .12, .14, iron)
		}
	case "DD":
		// Folded flotation screen, with twin propellers at the stern.
		for i := range 3 {
			m.box(0, 1.16+.108*float64(i), 0, 3.42, .09, 6.03, 0x787454)
		}
		for _, s := range sides {
			m.tube(.79*s, .69, 3.18, .58, .13, .16, iron)
			m.box(.79*s, .34, 3.09, .14, .7, .08, 0x9b8651)
			m.box(.79*s, .62, 3.09, .71, .14, .08, 0x9b8651)
		}
	}
}

// Four road wheels in two bogies, high rear engine deck and a narrow
// turret with a long, flat-sided bustle distinguish the M5 from the M4.
const stuartOlive = 0x73794c

func (b *mesh) stuartHull(scott bool) {
	const c = stuartOlive
	b.origin = p(0, 0, .27)
	b.tracks(1.07, .46, 2.7, 1.18, 4, .397, c)
	b.box(0, .39, 0, 1.8, .85, 4.94, shade(c, .64))
	b.taper(0, 1.11, 0, 2.53, .81, 5.41, 2.34, 4.19, .45, c)
	b.taper(0, 1.88, 1.86, 2.36, .41, 1.45, 2.19, 1.23, .05, c)
	b.grille(0, 2.29, 1.96, 1.87, .81, c)
	b.star(1.237, 1.52, .03, .3, .117)
	if !scott {
		b.tube(.41, 1.51, -2.02, .31, .152, .108, shade(c, .76))
		b.tube(.41, 1.51, -2.31, .29, .046, .031, iron)
	}
	b.box(0, .71, -2.52, 1.77, .36, .24, shade(c, .8))
	b.box(0, .74, 2.5, 1.46, .31, .27, iron)
	b.box(0, 1.27, 2.55, 1.91, .54, .15, shade(c, .81))
	for _, s := range sides {
		b.box(s*1.12, 1.17, 0, .53, .098, 5.43, shade(c, .7))
		for _, z := range []float64{-.92, .92} {
			b.taper(s*1.28, .6, z, .16, .49, 1.02, .14, .48, 0, c)
			b.wheel(s*1.26, 1.04, z, .15, .22, iron)
		}
		b.box(s*.67, 1.88, -1.33, .53, .19, .62, c)
		b.box(s*.67, 1.97, -1.65, .36, .065, .044, slot)
		b.tube(.9*s, 1.49, -2.08, .32, .148, .134, iron)
		b.tube(.9*s, 1.49, -2.4, .03, .105, .094, paint)
		b.box(s*.66, 1.32, 2.64, .15, .14, .07, 0x903d26)
		b.box(s*1.19, 1.32, 1.85, .28, .45, 1.27, shade(c, .86))
	}
	b.origin = point{}
}

func (v *vehicleMesh) stuart(onboard bool) {
	const c = stuartOlive
	v.hull.stuartHull(false)
	g := &v.turret
	g.frustum(0, 1.92, 0, .92, .89, .12, 12, iron)
	g.armourPlate(2.04, .87, .86, .9, .09, c, false, station{-1.02, .45}, station{-.58, .85}, station{.1, .89}, station{.76, .74}, station{1.36, .61})
	g.box(0, 2.28, 1.33, 1.31, .52, .31, shade(c, .81))
	g.box(-.78, 2.32, .56, .14, .51, .89, shade(c, .79))
	if !onboard {
		g.box(-.78, 2.77, .54, .104, .46, .104, iron)
		g.box(-.78, 3.17, .54, .15, .13, .61, slot)
		support := g.drilledSleeve(supportM2, -.78, 3.24, .24, .05, 4, 0x383c37)
		g.tube(-.78, 3.24, .24-support, .73-support, .036, .032, iron)
	}
	g.wheel(0, 2.46, -.97, .313, .78, shade(c, .79))
	g.hatch(-.38, 2.91, .14, .295, c)
	g.commander(2.91, .334, c, onboard)
	v.aerial(g, .49, 2.9, 1, 1.18)
	v.muzzle = g.cannon(2.46, 1.16, 3.15, .068, false, c)
	v.scaleBy(sim.Stuart.ModelScale())
}

func (v *vehicleMesh) scaleBy(f float64) {
	v.hull.scaleBy(f)
	v.turret.scaleBy(f)
	tip := v.antenna.tip
	v.antenna.tip = p(tip.x*f, tip.y*f, tip.z*f)
	v.muzzle = p(v.muzzle.x*f, v.muzzle.y*f, v.muzzle.z*f)
}

// A Churchill's tracks wrap around the hull above the sponson doors.
// The forward turret position leaves a long, flat engine deck behind it.
func (v *vehicleMesh) churchill(role string, onboard bool) {
	const c = 0x535f41
	b, g := &v.hull, &v.turret
	b.origin = p(0, 0, .49)
	b.tracks(1.32, .64, 3.77, 1.66, 11, .267, c)
	b.box(0, .37, 0, 2.1, 1.16, 6.45, shade(c, .74))
	b.box(0, 1.44, .2, 2.08, .38, 5.81, c)
	b.taper(0, 1.2, -2.86, 2.1, .62, 1.09, 2.05, .51, .28, c)
	b.box(.51, 1.52, -2.94, .64, .27, .24, shade(c, .81))
	b.box(.51, 1.63, -3.064, .45, .061, .03, slot)
	b.tube(-.53, 1.48, -2.77, .52, .2, .13, iron)
	b.grille(0, 1.82, 1.93, 1.69, 1.76, c)
	for _, s := range sides {
		b.box(s*1.3, .74, 0, .69, .79, 6.51, c)
		for j := -3; j <= 3; j++ {
			b.box(s*1.33, 1.64, float64(j)*.97, .75, .115, .939, c)
		}
		b.box(s*1.655, .82, -.4, .08, .641, .9, shade(c, .64))
		b.box(s*1.7, .87, -.4, .052, .538, .79, c)
		b.box(s*1.716, 1.11, -.16, .06, .058, .19, iron)
		b.box(s*1.65, .91, 1.39, .38, .72, 1.21, shade(c, .77))
		for j := range 5 {
			b.box(s*1.843, 1.02+.101*float64(j), 1.39, .045, .045, 1.06, slot)
		}
		b.box(s*1.34, .88, -2.02, .66, .54, 1.48, shade(c, .9))
		b.tube(s*.82, 1.37, -3.21, .17, .13, .11, paint)
	}
	g.frustum(0, 1.82, 0, 1, .97, .12, 12, iron)
	g.armourPlate(1.94, .89, .92, .95, 0, c, false, station{-1.15, .84}, station{-.74, 1.16}, station{.68, 1.16}, station{1.18, .82})
	g.box(0, 2.08, 1.28, 1.94, .56, .53, shade(c, .86))
	g.box(0, 2.64, 1.31, 1.99, .052, .57, c)
	g.box(-.15, 2.83, -.82, .29, .123, .16, iron)
	for _, s := range sides {
		g.box(s*1.144, 2.12, .11, .099, .46, .69, shade(c, .85))
		g.box(s*1.199, 2.37, .11, .05, .061, .29, slot)
		b.box(.75*s, .86, 3.23, .29, .29, .15, iron)
		b.box(.75*s, .95, 3.32, .14, .105, .046, 0x903d26)
	}
	g.hatch(-.52, 2.83, -.17, .302, c)
	g.commander(2.83, .38, c, onboard)
	v.aerial(g, -.72, 2.83, .67, 1.22)
	g.box(0, 2.05, -1.15, 1.08, .63, .36, shade(c, .81))
	if role == "AVRE" {
		g.tube(0, 2.37, -1.29, .94, .276, .29, iron)
		g.tube(0, 2.37, -2.05, .23, .337, .337, c)
		g.tube(0, 2.37, -2.28, .01, .238, .238, slot)
		v.muzzle = p(0, 2.37, -2.29)
		for _, s := range sides {
			b.box(s*.74, .58, -3.49, .23, 1.11, .26, iron)
			b.box(s*1.52, .62, -2.82, .43, .84, .17, shade(c, .65))
		}
	} else {
		v.muzzle = g.cannon(2.37, 1.27, 3.49, .094, false, c)
	}
	if role == "CROC" {
		b.tube(-.53, 1.48, -3.25, .48, .12, .081, iron)
		b.box(0, .56, 3.94, .22, .21, 1.69, iron)
		b.taper(0, .43, 5.8, 1.86, .94, 2.58, 1.47, 2.14, .03, shade(c, .86))
		b.hatch(0, 1.37, 5.77, .31, c)
		for _, s := range sides {
			b.wheel(s*.94, .55, 5.9, .54, .35, rubber)
			b.wheel(s*.94, .55, 5.9, .32, .38, c)
			b.box(.51*s, .91, 5.77, .081, .49, 2.21, iron)
		}
	}
	b.origin = point{}
}

func (v *vehicleMesh) cromwell(onboard bool) {
	const c = 0x5e6946
	b, g := &v.hull, &v.turret
	b.tracks(1.18, .48, 3.12, 1.26, 5, .493, c)
	b.box(0, .46, 0, 2.05, .88, 5.76, shade(c, .72))
	b.taper(0, .97, 0, 2.1, .42, 6.12, 2.1, 5.13, .22, c)
	b.box(0, 1.36, .1, 2.51, .39, 4.87, c)
	b.box(.62, 1.43, -2.36, .67, .23, .12, iron)
	b.box(.62, 1.53, -2.43, .47, .055, .04, slot)
	b.tube(-.57, 1.51, -2.26, .49, .108, .038, iron)
	for _, s := range sides {
		b.box(s*1.19, 1.27, 0, .68, .092, 6.23, c)
		for j := range 3 {
			b.box(s*1.37, 1.36, float64(j-1)*1.61, .39, .33, 1.43, shade(c, .83))
		}
		b.grille(s*.58, 1.75, 1.96, .97, .89, c)
		g.box(s*1.163, 1.93, 0, .1, .76, 1.99, shade(c, .94))
		for i := range 5 {
			for _, y := range []float64{2.04, 2.56} {
				g.box(s*1.23, y, float64(i)*.416-.83, .071, .072, .076, shade(c, 1.23))
			}
		}
	}
	g.frustum(0, 1.75, 0, 1.09, 1.09, .12, 12, iron)
	g.box(0, 1.87, 0, 2.29, .85, 2.14, c)
	g.box(0, 1.9, -1.13, 2.35, .8, .2, shade(c, .82))
	g.box(0, 2.06, 1.24, 2.03, .54, .43, shade(c, .81))
	g.box(0, 2.01, -1.26, .73, .6, .23, c)
	g.hatch(-.54, 2.72, -.06, .31, c)
	g.commander(2.72, .39, c, onboard)
	v.aerial(g, -.85, 2.72, .74, 1.32)
	v.muzzle = g.cannon(2.32, 1.35, 4.16, .09, true, c)
}

func (v *vehicleMesh) destroyer(achilles, onboard bool) {
	const c = 0x566644
	b, g := &v.hull, &v.turret
	b.shermanLower(c)
	b.taper(0, 1.16, 0, 3.09, .57, 5.94, 2.37, 4.63, .32, c)
	b.grille(0, 1.73, 2.17, 1.65, .71, c)
	b.star(1.39, 1.42, .09, .247, .632)
	for _, s := range sides {
		for j := range 3 {
			b.box(1.39*s, 1.36, float64(j)*.47+.93, .14, .105, .105, shade(c, .83))
		}
		b.hatch(s*.61, 1.73, -1.55, .27, c)
		b.tube(s*1.18, 1.31, -2.51, .31, .095, .086, paint)
	}
	g.frustum(0, 1.73, 0, 1.11, 1.09, .14, 16, slot)
	g.armourPlate(1.83, .89, .84, .86, .06, c, true, station{-1.36, .7}, station{-.28, 1.37}, station{1.29, .97})
	g.taper(0, 1.9, -1.41, 1.79, .81, .41, 1.43, .32, .34, shade(c, .81))
	g.box(0, 2.12, -.7, .46, .39, 1.61, iron)
	g.box(0, 2.14, .05, .38, .31, .29, slot)
	for _, s := range sides {
		g.taper(s*.76, 2.08, 1.38, .67, .64, .83, .44, .74, 0, shade(c, .84))
		g.box(s*.72, 2.01, .32, .28, .14, .67, 0x695a40)
	}
	g.box(sim.HatchX, 1.87, sim.HatchZ, .14, .84, .14, iron)
	if !onboard {
		g.pintle(2.71, c)
	}
	tip := 5.06
	if achilles {
		tip = 6.14
		g.tube(0, 2.31, -5.27, .39, .165, .165, shade(c, .79))
	}
	v.muzzle = g.cannon(2.31, 1.51, tip, .097, achilles, c)
}

// Six-wheel reconnaissance car on the M8 pattern.
func (v *vehicleMesh) scoutCar(onboard bool) {
	const c = 0x6a7449
	b, g := &v.hull, &v.turret
	b.taper(0, .55, 0, 1.65, .66, 5.39, 2.53, 5.87, 0, c)
	b.taper(0, 1.21, 0, 2.53, .56, 5.87, 1.98, 4.47, .36, c)
	b.grille(0, 1.77, 1.86, 1.42, 1.16, c)
	for _, s := range sides {
		for _, z := range []float64{-2.03, .88, 2.04} {
			b.wheel(s*1.16, .57, z, .56, .39, rubber)
			b.wheel(s*1.16, .57, z, .33, .41, c)
			b.wheel(s*1.16, .57, z, .16, .47, iron)
		}
		b.box(s*1.16, 1.17, -2.01, .54, .14, 1.69, c)
		b.box(s*1.16, 1.17, 1.46, .54, .14, 2.63, c)
		b.box(s*1.15, .74, -.59, .48, .68, 1.42, shade(c, .83))
		b.box(s*.51, 1.73, -1.41, .63, .23, .68, c)
		b.box(s*.51, 1.82, -1.76, .49, .075, .05, slot)
		v.aerial(b, s*1.04, 1.53, .78, 2.33)
		b.tube(s*.84, 1.36, -2.44, .37, .14, .123, iron)
		b.tube(s*.84, 1.36, -2.81, .04, .108, .107, paint)
		b.box(.81*s, 1.15, 2.92, .17, .12, .08, 0x903d26)
	}
	b.star(1.401, 1.09, -.59, .28, 0)
	g.frustum(0, 1.77, 0, .89, .86, .13, 12, iron)
	g.armourPlate(1.89, .71, .83, .88, .04, c, true, station{-.92, .49}, station{-.32, .91}, station{.65, .84}, station{1.01, .55})
	g.wheel(0, 2.26, -.96, .31, .91, shade(c, .74))
	g.box(sim.HatchX, 1.88, sim.HatchZ, .13, .73, .13, iron)
	if !onboard {
		g.pintle(2.6, c)
	}
	v.muzzle = g.cannon(2.26, 1.18, 3.09, .066, false, c)
	v.scaleBy(sim.Stuart.ModelScale())
}
