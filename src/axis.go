package main

import "trackattack/src/sim"

const sand = 0x938762

func (m *mesh) exhausts(y, z float64, c int) {
	for _, s := range sides {
		m.box(s*.68, y, z, .38, .42, .29, shade(c, .69))
		m.frustum(s*.68, y+.3, z+.055, .125, .095, .71, 8, 0x584938)
		m.frustum(s*.68, y+1.01, z+.055, .068, .068, .013, 8, slot)
	}
}

// Schürzen are separate hanging panels with gaps between the plates.
func (m *mesh) skirts(x, y, z, length, h float64, n, c int) {
	d := length / float64(n)
	for _, s := range sides {
		m.box(s*(x-.09), y+h-.14, z, .18, .07, length, iron)
		for j := range n {
			at := z - length/2 + d*(float64(j)+.5)
			m.box(s*x, y, at, .062, h, d-.043, shade(c, .95-.065*float64(j%2)))
			m.box(s*x, y+h, at, .083, .061, .16, iron)
		}
	}
}

func (v *vehicleMesh) panzerII() {
	const c = 0x707367
	b, g := &v.hull, &v.turret
	b.tracks(1.02, .37, 2.38, 1.04, 5, .313, c)
	b.box(0, .35, 0, 1.74, .81, 4.14, shade(c, .78))
	b.taper(0, .89, 0, 2.19, .47, 4.77, 1.98, 3.8, .26, c)
	b.taper(0, 1.36, -.24, 2.03, .31, 2.57, 1.84, 2.26, .04, c)
	b.grille(.04, 1.36, 1.62, 1.37, .81, c)
	b.box(0, .73, -2.135, 1.73, .29, .26, shade(c, .81))
	b.tube(-.86, 1.19, -1.89, .32, .107, .095, paint)
	b.box(.44, 1.43, -1.47, .56, .14, .08, slot)
	for _, s := range sides {
		b.box(s*1.03, 1.06, 0, .49, .09, 4.83, c)
		b.box(s*1.04, 1.15, .88, .42, .26, 1.71, shade(c, .79))
	}
	b.cross(1.262, 1.28, .97, .123)
	g.frustum(0, 1.67, 0, .76, .76, .09, 12, iron)
	g.armourPlate(1.76, .64, .78, .85, 0, c, false, station{-.86, .5}, station{-.5, .82}, station{.57, .82}, station{.91, .56})
	g.cupola(-.14, 2.4, .29, .269, c)
	g.box(0, 1.85, -.83, .72, .44, .28, shade(c, .71))
	v.muzzle = g.cannon(2.07, .91, 2.35, .055, false, c)
	b.aerial(.92, 1.3, 1.69, 1.85)
}

func (v *vehicleMesh) panzerIV(jagd bool) {
	const c = 0x958967
	b, g := &v.hull, &v.turret
	b.tracks(1.19, .49, 2.96, 1.08, 8, .27, c)
	b.box(0, .38, 0, 2.03, .83, 5.41, shade(c, .71))
	b.taper(0, .96, 0, 2.28, .36, 5.91, 2.19, 5.04, .22, c)
	for _, s := range sides {
		b.box(s*1.21, 1.09, 0, .67, .095, 5.89, c)
		for j := range 4 {
			z := float64(j)*1.06 - 1.59
			b.taper(s*1.41, .5, z, .12, .29, .66, .11, .21, 0, shade(c, .79))
			b.wheel(s*1.34, .9, z, .128, .21, iron)
		}
	}
	b.wheel(0, .88, 2.85, .237, 1.81, 0x594e40)
	if jagd {
		b.taper(0, 1.17, -.71, 3.02, .76, 4.59, 2.25, 3.13, .37, c)
		b.grille(0, 1.32, 2.04, 1.8, 1.14, c)
		b.skirts(1.53, .61, -.12, 5.13, .61, 5, c)
		b.cross(1.569, .91, 1.92, .17)
		b.box(-.71, 1.61, -2.36, .51, .122, .29, shade(c, .66))
		b.box(-.71, 1.63, -2.515, .36, .065, .044, slot)
		b.hatch(-.52, 1.93, .36, .33, c)
		b.box(-.52, 2.03, .13, .26, .12, .13, iron)
		b.hatch(.52, 1.93, .36, .3, c)
		b.tube(0, 1.55, -2.16, .93, .486, .26, shade(c, .91))
		v.muzzle = b.cannon(1.55, 3.04, 5.64, .089, false, c)
		return
	}
	b.box(0, 1.19, .32, 2.69, .55, 4.47, c)
	b.grille(0, 1.74, 1.93, 1.92, 1.04, c)
	b.box(-.63, 1.39, -1.94, .57, .16, .13, iron)
	b.tube(.69, 1.46, -1.89, .36, .119, .052, iron)
	b.skirts(1.6, .64, 0, 5.34, .84, 5, c)
	b.cross(1.638, 1.09, 1.04, .208)
	g.frustum(0, 1.74, 0, 1.04, 1, .13, 12, iron)
	g.armourPlate(1.87, .82, .86, .92, .07, c, false, station{-1.15, .72}, station{-.44, 1.13}, station{.52, 1.13}, station{1.15, .76})
	g.box(0, 2.02, 1.31, 1.69, .57, .61, shade(c, .83))
	g.box(0, 2.06, -1.19, 1.16, .51, .51, shade(c, .82))
	for _, s := range sides {
		g.box(s*1.22, 1.97, .18, .083, .71, 1.82, c)
		g.box(s*1.16, 2.15, .4, .19, .09, 1.22, iron)
	}
	g.cupola(0, 2.69, .58, .373, c)
	v.muzzle = g.cannon(2.312, 1.36, 4.58, .087, true, c)
}

// StuG III G. A stepped glacis, six wheels and a low, broad fighting
// compartment. Only the mantlet and barrel move about the trunnions.
func (v *vehicleMesh) stug() {
	const c = 0x867c5d
	b := &v.hull
	b.tracks(1.19, .47, 2.76, 1.058, 6, .314, c)
	b.box(0, .38, 0, 2.07, .78, 5.03, shade(c, .69))
	b.taper(0, .89, 0, 2.25, .39, 5.62, 2.19, 4.64, .31, c)
	b.box(0, 1.23, 1.96, 2.21, .17, 1.43, c)
	b.grille(0, 1.4, 1.92, 1.73, 1.17, c)
	b.armourPlate(1.11, .84, .83, .85, .042, c, false, station{-1.87, .91}, station{-1.4, 1.45}, station{.82, 1.45}, station{1.33, 1.13})
	for _, s := range sides {
		b.box(s*1.2, 1.07, 0, .66, .093, 5.56, c)
		b.box(s*1.22, 1.17, 1.92, .56, .225, 1.27, shade(c, .83))
		b.taper(s*.75, 1.26, -1.82, .61, .41, .69, .59, .29, .18, shade(c, .86))
		b.box(s*.79, 1.67, -1.76, .49, .103, .15, iron)
		for j := range 4 {
			b.box(s*(.55+float64(j)*.141), 1.37, -2.086, .053, .054, .098, shade(c, 1.22))
		}
		b.box(s*.67, .81, 2.52, .62, .27, .39, iron)
		b.tube(s*1.23, 1.21, -2.19, .28, .112, .099, iron)
		b.tube(s*1.23, 1.21, -2.47, .034, .078, .078, paint)
		b.box(s*1.45, 1.12, .33, .15, .54, 1.17, shade(c, .89))
	}
	for j := -3; j <= 3; j++ {
		b.box(float64(j)*.214, 1.068, -2.518, .19, .107, .28, iron)
	}
	b.cross(1.533, 1.39, .33, .188)
	b.cupola(-.64, 1.95, .49, .346, c)
	b.hatch(.57, 1.95, .22, .33, c)
	b.taper(.54, 1.95, -.34, .69, .39, .089, .51, .09, .08, shade(c, .8))
	b.aerial(-.93, 1.92, .98, 1.14)
	v.turret.tube(0, sim.StuGHeight, -sim.StuGPivot, .91, .493, .264, shade(c, .81))
	v.muzzle = v.turret.cannon(sim.StuGHeight, 2.33, 4.26, .093, true, c)
}

func (v *vehicleMesh) tiger() {
	const c = 0x88816a
	b, g := &v.hull, &v.turret
	b.tracks(1.37, .77, 3.17, 1.31, 8, .454, c)
	b.box(0, .43, 0, 2.19, .91, 5.88, shade(c, .66))
	b.taper(0, 1, 0, 2.31, .43, 6.21, 2.3, 5.37, .33, c)
	b.box(0, 1.33, .18, 3.52, .62, 5.25, c)
	b.skirts(1.781, 1.07, .05, 5.85, .33, 4, c)
	b.cross(1.776, 1.659, .13, .206)
	b.exhausts(.94, 2.914, c)
	b.box(0, 1.17, -2.95, 1.75, .189, .19, iron)
	for j := -4; j <= 4; j++ {
		b.box(float64(j)*.19, 1.21, -3.04, .132, .096, .071, shade(c, .71))
	}
	b.box(-.75, 1.51, -2.48, .57, .25, .16, shade(c, .64))
	b.box(-.75, 1.6, -2.57, .44, .067, .041, slot)
	b.tube(.8, 1.63, -2.41, .42, .164, .061, iron)
	for _, s := range sides {
		b.grille(s*.99, 1.95, 2.02, 1.18, 1.19, c)
		b.hatch(s*.95, 1.95, -1.82, .31, c)
		b.tube(s*1.54, 1.46, -2.43, .17, .124, .11, paint)
	}
	g.frustum(0, 1.95, 0, 1.24, 1.24, .104, 16, iron)
	g.armourPlate(2.054, .94, 1, 1, 0, c, false, station{-1.17, .97}, station{-.52, 1.27}, station{.2, 1.32}, station{.77, 1.13}, station{1.14, .67}, station{1.29, .29})
	for _, s := range sides {
		for j := range 4 {
			g.box(1.285*s, 2.38, float64(j)*.2-.34, .137, .49, .15, iron)
		}
	}
	g.box(0, 2.19, 1.38, 2.05, .68, .62, shade(c, .84))
	g.box(0, 2.87, 1.39, 2.09, .064, .66, c)
	g.wheel(0, 2.5, -1.14, .453, 1.98, shade(c, .83))
	g.box(0, 2.19, -1.44, .68, .63, .36, c)
	g.cupola(-.56, 2.994, .45, .385, c)
	g.hatch(.55, 2.994, .28, .33, c)
	v.muzzle = g.cannon(2.5, 1.58, 5.51, .112, true, c)
}

// The Panther and Tiger II both have a long sloping glacis, unlike the
// Tiger I. The Tiger II has a wider hull and a long, wedge-shaped turret.
func (v *vehicleMesh) pantherFamily(role string) {
	b, g := &v.hull, &v.turret
	king := role == "TIGER2"
	half, x, width, deck, count, c := 3.4, 1.34, .67, 1.96, 8, 0x807e60
	if king {
		half, x, width, deck, count, c = 3.72, 1.45, .8, 2.04, 9, sand
	}
	w := 2*x + width
	b.tracks(x, width, half, 1.295, count, .49, c)
	b.taper(0, .42, 0, 2.05, .8, half*2-1.22, 2.34, half*2, 0, shade(c, .79))
	b.taper(0, 1.21, 0, w, deck-1.21, 2*half, w-.64, 2*half-1.59, .48, c)
	b.skirts(w/2+.03, .97, 0, 2*half-.23, .39, 6, c)
	b.exhausts(1.12, half-.021, c)
	for _, s := range sides {
		b.grille(s*.84, deck, half-1.05, 1.09, 1.24, c)
		b.frustum(s*.86, deck+.08, half-.97, .409, .394, .055, 12, iron)
		b.frustum(s*.86, deck+.135, half-.97, .291, .291, .02, 12, shade(c, .89))
		b.box(s*(w/2-.078), 1.37, .96, .18, .396, 1.42, shade(c, .73))
	}
	b.tube(-1.16, 1.46, -half+.63, .31, .141, .129, iron)
	b.tube(-1.16, 1.46, -half+.32, .02, .095, .095, paint)
	for _, s := range sides {
		b.box(s*(w/2-.38), 1.25, half-.16, .642, .545, .39, shade(c, .8))
		b.box(s*(w/2-.38), 1.79, half-.16, .676, .048, .419, c)
	}
	b.cross(w/2+.023, 1.569, .87, .178)
	if role == "JPANTHER" {
		b.taper(0, 1.22, -.91, w, 1.43, 4.99, 2.07, 2.46, 1.19, c)
		b.tube(0, 1.86, -1.85, 1.04, .59, .345, shade(c, .81))
		b.tube(.84, 1.87, -2.03, .47, .136, .049, iron)
		b.taper(-.8, 1.95, -2.13, .561, .181, .17, .48, .16, .29, iron)
		b.hatch(-.55, 2.65, .43, .33, c)
		b.hatch(.55, 2.65, .43, .35, c)
		b.box(-.45, 2.65, -.52, .46, .12, .19, iron)
		v.muzzle = b.cannon(1.86, 2.81, 6.42, .109, true, c)
		return
	}
	b.tube(.78, 1.59, -half+.98, .54, .19, .097, iron)
	for _, s := range sides {
		b.hatch(.79*s, deck, -1.72, .29, c)
	}
	g.frustum(0, deck, 0, 1.14, 1.13, .113, 16, iron)
	y := deck + .113
	if king {
		g.armourPlate(y, 1.07, .79, .93, .1, c, false, station{-1.59, .89}, station{-.38, 1.42}, station{1.58, 1.38}, station{2.14, 1.07})
		g.tube(0, 2.56, -1.34, .71, .455, .247, shade(c, .8))
		for _, s := range sides {
			for j := range 6 {
				z := .12 + float64(j)*.25
				g.taper(1.32*s, y+.26, z, .22, .59, .19, .18, .18, 0, iron)
				g.box(1.436*s, y+.45, z, .036, .16, .17, shade(c, .81))
			}
		}
		g.cupola(-.61, y+1.07, .72, .366, c)
		g.hatch(.58, y+1.07, .59, .32, c)
		v.muzzle = g.cannon(2.56, 1.94, 6.67, .114, true, c)
	} else {
		g.armourPlate(y, .884, .78, .93, .031, c, false, station{-1.29, .8}, station{.57, 1.24}, station{1.43, 1.09})
		g.wheel(0, 2.509, -1.29, .475, 1.69, shade(c, .79))
		g.tube(0, 2.509, -1.71, .19, .224, .183, shade(c, .88))
		g.tube(-.46, 2.509, -1.71, .067, .068, .068, slot)
		for _, s := range sides {
			g.box(.53*s, y+.13, 1.36, .113, .52, .163, iron)
		}
		g.cupola(-.47, y+.884, .66, .359, c)
		g.hatch(.46, y+.884, .59, .29, c)
		v.muzzle = g.cannon(2.509, 1.68, 5.77, .091, true, c)
	}
}

// Captured Hotchkiss, also the chassis for the open Becker conversion.
func (v *vehicleMesh) hotchkiss(becker bool) {
	const c = 0x79775f
	b, g := &v.hull, &v.turret
	b.tracks(.81, .32, 2.13, .89, 6, .22, c)
	b.box(0, .27, 0, 1.37, .68, 3.98, shade(c, .75))
	b.armourPlate(.88, .52, .86, .84, .05, c, false, station{-2.15, .59}, station{-1.58, .99}, station{1.72, .99}, station{2.07, .72})
	for _, s := range sides {
		b.box(s*.82, .9, 0, .49, .081, 4.32, c)
		for j := -1; j <= 1; j++ {
			b.taper(s*.96, .49, float64(j)*.79, .13, .32, .61, .12, .17, 0, c)
		}
	}
	if becker {
		b.armourPlate(1.33, 1.19, 1.14, 1.07, 0, sand, true, station{-1.24, .67}, station{-.69, 1.05}, station{1.62, 1.05}, station{1.93, .79})
		b.box(0, 1.4, .15, .49, .62, 1.86, iron)
		b.box(0, 1.97, -.72, .65, .45, 1.41, shade(sand, .76))
		b.taper(0, 1.65, -1.34, 1.37, .99, .22, 1.08, .22, .21, sand)
		b.box(-.51, 1.27, -1.56, .68, .38, .48, c)
		for _, s := range sides {
			b.box(s*1.16, 1.73, .65, .165, .51, 1.23, c)
		}
		b.cross(1.251, 1.97, .65, .205)
		v.muzzle = b.cannon(2.15, 1.4, 4.32, .095, true, sand)
	} else {
		b.grille(0, 1.4, 1.31, 1.23, .81, c)
		b.box(.54, 1.36, -1.22, .47, .29, .57, c)
		b.box(.54, 1.49, -1.52, .32, .062, .047, slot)
		g.frustum(0, 1.4, 0, .76, .76, .11, 12, iron)
		g.frustum(0, 1.51, 0, .79, .69, .52, 10, c)
		g.frustum(0, 2.03, 0, .69, .48, .21, 10, c)
		g.frustum(0, 2.24, .09, .285, .23, .184, 9, shade(c, .84))
		g.box(0, 1.58, -.71, .66, .46, .31, c)
		v.muzzle = g.cannon(1.82, .81, 1.8, .069, false, c)
		b.cross(.963, 1.17, .85, .155)
	}
}

func (v *vehicleMesh) halfTrack() {
	const c = 0x867f65
	b, g := &v.hull, &v.turret
	b.origin = p(0, 0, 1.11)
	b.tracks(.84, .37, 1.85, .94, 6, .294, c)
	b.origin = point{}
	b.box(0, .44, 0, 1.31, .59, 5.23, iron)
	for _, s := range sides {
		b.wheel(s*.94, .53, -2.02, .52, .34, rubber)
		b.wheel(s*.94, .53, -2.02, .309, .39, c)
		b.box(s*.93, 1.05, -2, .54, .11, 1.51, c)
		b.box(s*.94, .96, 1.04, .43, .33, 3.51, shade(c, .82))
	}
	b.taper(0, .79, -1.84, 1.63, .69, 1.92, 1.26, 1.61, .14, c)
	b.box(0, 1.09, -2.69, 1, .29, .062, iron)
	b.taper(0, 1.01, .89, 1.67, .51, 4.14, 2.19, 4.1, 0, c)
	b.armourPlate(1.52, .51, .81, .94, .045, c, true, station{-1.13, .96}, station{-.72, 1.1}, station{2.94, 1.1})
	b.box(0, 1.49, 1.13, 1.67, .055, 3.24, slot)
	for _, s := range sides {
		b.box(.69*s, 1.535, 1.23, .33, .173, 2.63, 0x645337)
		b.tube(s*.73, 1.19, -2.361, .28, .14, .118, iron)
		b.tube(s*.73, 1.19, -2.641, .031, .087, .087, paint)
		b.box(.46*s, 1.156, 2.94, .862, .645, .084, shade(c, .84))
	}
	b.box(0, 1.68, -1.094, 1.51, .112, .081, slot)
	b.cross(1.164, 1.137, 1.28, .134)
	g.box(0, 1.5, 0, .093, .82, .093, iron)
	g.taper(0, 2.01, -.29, .82, .47, .065, .51, .065, .13, c)
	g.box(0, 2.23, -.14, .16, .15, .99, iron)
	v.muzzle = g.cannon(2.32, .62, 1.52, .041, false, iron)
}
