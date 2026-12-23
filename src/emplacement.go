package main

import (
	"math"
	"trackattack/src/sim"
)

// A tapered cylinder between two joints, including the two end faces.
func (m *mesh) rod(a, b point, r, tip float64, n, c int) {
	dx, dy, dz := b.x-a.x, b.y-a.y, b.z-a.z
	h := math.Hypot(dx, dz)
	length := math.Hypot(h, dy)
	ux, uz := 1., 0.
	if h > 0 {
		ux, uz = dz/h, -dx/h
	}
	vx, vy, vz := dy*uz/length, (dz*ux-dx*uz)/length, -dy*ux/length
	edge := func(i int) (point, point) {
		sn, cs := math.Sincos(2 * math.Pi * float64(i) / float64(n))
		x, y, z := cs*ux+sn*vx, sn*vy, cs*uz+sn*vz
		return a.add(p(r*x, r*y, r*z)), b.add(p(tip*x, tip*y, tip*z))
	}
	l, rim := edge(0)
	for i := 1; i <= n; i++ {
		next, end := edge(i)
		m.quad(l, next, end, rim, c)
		m.tri(a, next, l, c)
		m.tri(b, rim, end, c)
		l, rim = next, end
	}
}

const (
	gunMetal   = 0x343936
	fieldPaint = 0x918557
	gunShadow  = 0x20241f
)

// The carriage stays in place while the upper mount traverses with the aim.
func (v *vehicleMesh) emplacement(role string) {
	h, t := &v.hull, &v.turret
	switch role {
	case "MG":
		h.bagWall(1.47, 7, 4)
		h.ammoBox(-1, -.14, .92)
		h.frustum(0, -.2, 0, 1.85, 1.71, .095, 11, 0x766246)
		v.muzzle = t.machineGun()
	case "BUNK":
		// Reinforced machine-gun post with a recessed firing bay and earth cover.
		h.taper(0, -.2, 0, 7.5, 1.3, 6, 6.1, 4.7, 0, 0x787462)
		h.box(0, 1.1, .5, 5.9, 1.12, 3.55, 0x34372e)
		for _, side := range sides {
			h.taper(2.42*side, 1.1, -.28, 1.28, 1.14, 4.28, 1.08, 4, 0, 0x878472)
		}
		h.taper(0, 2.22, 0, 6.56, .55, 5.4, 6.12, 5, 0, 0x928e7d)
		h.taper(0, 2.77, .16, 6.15, .42, 4.76, 4.2, 3.2, .26, 0x64623c)
		h.origin = p(0, 1.1, 0)
		h.bagWall(2.34, 6, 2)
		t.origin = p(0, .71, -1.7)
		v.muzzle = t.machineGun().add(t.origin)
	case "PAK", "AT3", "AT57", "AT6", "ART", "NEB", "FLAK20", "FLAK88":
		// The earth platform and two returns mark the extent of the position.
		h.frustum(0, -.21, 0, 3.83, 3.32, .19, 13, 0x81704d)
		for _, side := range sides {
			h.axis = sim.V(.42, side*.9075)
			h.bagWall(3.2, 5, 3)
		}
		h.axis = sim.Vec{}
		h.ammoBox(-2.31, -.02, 1.33)
		h.ammoBox(-2.31, .32, 1.33)
		h.ammoBox(-2.32, -.02, 1.89)
		if role != "FLAK20" && role != "NEB" {
			for i := range 4 {
				x := 1.95 + float64(i%2)*.24
				z := 1.21 + float64(i/2)*.24
				h.frustum(x, -.018, z, .091, .081, .43, 8, 0xb28a4f)
				h.frustum(x, .412, z, .074, .072, .15, 8, gunMetal)
				h.frustum(x, .562, z, .072, .016, .144, 8, gunShadow)
			}
		}
		switch role {
		case "FLAK20", "FLAK88":
			v.flak(role == "FLAK88")
		default:
			v.towedGun(role)
		}
	default:
		h.object(sim.Object{Kind: sim.Bunker, Rect: sim.Rect{W: 8, D: 6}, HP: 1}, 0)
		for _, side := range sides {
			h.taper(side*3.51, -.18, .19, 1.95, 1.65, 5.74, .56, 4.35, .31, 0x706949)
			h.box(side*2.7, 1.98, -2.61, 1.61, .62, .56, 0x747263)
		}
		h.taper(0, 3.4, .31, 7.23, .19, 4.74, 5.35, 3.45, .3, 0x74744b)
		t.box(0, 2.035, -2.56, 1.08, .48, .56, 0x4a4b41)
		v.muzzle = t.gunTube(p(0, 2.27, -2.69), 0, 2.62, .121, false, gunMetal)
	}
}

func (m *mesh) ammoBox(x, y, z float64) {
	m.box(x, y, z, .98, .3, .44, 0x765633)
	m.box(x, y+.3, z, 1, .04, .45, 0xa48451)
	for _, s := range sides {
		m.box(x+s*.36, y, z, .066, .35, .46, 0x494739)
		m.box(x+s*.495, y+.15, z, .042, .065, .22, 0x453924)
	}
}

// Lay each course half a bag out of phase. Chamfer the corners and pinch
// the upper and lower seams so the shadows separate the individual sacks.
func (m *mesh) bagWall(radius float64, count, rows int) {
	for row := range rows {
		for i := range count {
			a := (float64(i) - float64(count-1)*.5 + float64(row%2)*.42) * .74 / radius
			sn, cs := math.Sincos(a)
			r := radius - .04*float64(row)
			y := float64(row)*.25 - .06
			c := []int{0x9b8961, 0xa59771, 0x8c805b, 0xb09d73, 0x897954}[(row*7+i*3)%5]
			var low, mid, high [8]point
			for j, q := range [...]sim.Vec{{X: -.3, Z: -.23}, {X: .3, Z: -.23}, {X: .38, Z: -.14}, {X: .38, Z: .14}, {X: .3, Z: .23}, {X: -.3, Z: .23}, {X: -.38, Z: .14}, {X: -.38, Z: -.14}} {
				x, z := cs*q.X-sn*q.Z, sn*q.X+cs*q.Z
				center := p(sn*r, y, -cs*r)
				low[j] = center.add(p(x*.85, 0, z*.8))
				mid[j] = center.add(p(x, .14, z))
				high[j] = center.add(p(x*.86, .285, z*.78))
			}
			for j := range mid {
				k := (j + 1) % 8
				m.quad(low[j], mid[j], mid[k], low[k], shade(c, .82))
				m.quad(mid[j], high[j], high[k], mid[k], c)
				if j > 0 && j < 7 {
					m.tri(high[0], high[k], high[j], c)
				}
			}
		}
	}
}

func (m *mesh) machineGun() point {
	for _, foot := range []point{p(-.48, 0, -.62), p(.48, 0, -.62), p(0, 0, .49)} {
		m.rod(foot, p(0, 1.12, -.3), .034, .05, 6, gunMetal)
	}
	m.box(0, 1.09, -.34, .14, .16, .54, gunMetal)
	m.taper(0, 1.08, .085, .108, .13, .36, .078, .31, 0, 0x64452e)
	m.box(0, .97, -.11, .07, .15, .095, gunShadow)
	m.tube(0, 1.18, -.59, .98, .059, .046, gunMetal)
	for i := range 10 {
		m.box(0, 1.164, -.66-.088*float64(i), .116, .035, .048, 0x111414)
	}
	m.tube(0, 1.18, -1.57, .14, .044, .067, gunShadow)
	m.box(0, 1.21, -1.46, .025, .085, .042, gunMetal)
	m.box(-.33, .75, -.39, .24, .31, .4, 0x5c623c)
	for i := range 10 {
		a := float64(i) * .17
		m.box(-.075-.245*math.Sin(a), .97+.23*math.Cos(a), -.4, .031, .034, .18, 0xc3a05b)
	}
	return p(0, 1.18, -1.71)
}

// Build along an inclined bore. The jacket, collars and dark bore all
// share the same centre line, including the flash at the open end.
func (m *mesh) gunTube(at point, slope, length, r float64, brake bool, c int) point {
	along := func(d float64) point { return at.add(p(0, d*slope, -d)) }
	collar := func(start, end, w, tip float64, col int) {
		m.rod(along(start), along(end), w*r, tip*r, 10, col)
	}
	collar(0, length, 1.23, .84, c)
	collar(.03, length*.36, 1.64, 1.38, shade(c, .83))
	collar(length*.34, length*.38, 1.53, 1.53, gunMetal)
	collar(length*.94, length, 1.03, 1.03, shade(c, .75))
	if brake {
		collar(length-.39, length, 1.64, 1.64, c)
		for _, d := range []float64{length - .28, length - .12} {
			a := along(d)
			m.box(a.x, a.y-.64*r, a.z, 3.3*r, 1.28*r, .09, gunShadow)
		}
	}
	collar(length, length+.012, .73, .73, 0x0e100f)
	return along(length + .012)
}

func (v *vehicleMesh) towedGun(role string) {
	h, t := &v.hull, &v.turret
	radius, y, c := .54, 1.06, fieldPaint
	if role == "ART" {
		radius, y, c = .72, 1.49, 0x6d704e
	}
	h.box(0, radius-.16, 0, 2.25, .25, .32, gunMetal)
	h.frustum(0, radius, 0, .62, .48, y-radius-.13, 10, c)
	for _, side := range sides {
		h.roadWheel(side*1.24, radius, 0, radius, .28, c)
		h.wheel(side*1.25, radius, 0, .15, .14, c)
		h.rod(p(side*.32, radius, 0), p(side*1.48, .14, 3.06), .19, .115, 7, c)
		h.taper(side*1.48, -.04, 3.06, .53, .42, .33, .41, .19, .09, gunMetal)
		h.box(side*.69, radius+.12, .83, .26, .12, .43, shade(c, .74))
	}
	if role == "NEB" {
		t.box(0, .79, 0, 1.36, .34, .85, gunMetal)
		for i := range 6 {
			sn, cs := math.Sincos(float64(i) * math.Pi / 3)
			a := p(.42*sn, 1.58+.42*cs, .84)
			b := a.add(p(0, .88, -2.32))
			t.rod(a, b, .206, .206, 10, 0x696d54)
			t.rod(b, b.add(p(0, .004, -.01)), .164, .164, 10, 0x171b18)
			if i == 0 {
				v.muzzle = b
			}
		}
		return
	}
	t.box(0, y-.27, .24, .71, .46, 1.54, c)
	t.box(0, y-.17, .99, .47, .42, .4, gunMetal)
	t.wheel(-.54, y-.14, .54, .24, .082, gunMetal)
	if role == "ART" {
		for _, side := range sides {
			t.rod(p(side*.26, y-.08, .48), p(side*.26, y+.59, -1.43), .12, .096, 8, gunMetal)
			t.box(side*.5, y-.64, -.26, .15, .86, .93, c)
			t.wheel(side*.59, y, 0, .19, .11, fieldPaint)
		}
		v.muzzle = t.gunTube(p(0, y, -.12), .36, 2.94, .193, true, c)
	} else {
		for _, side := range sides {
			t.taper(side*.83, .59, -.76, 1.29, .99, .106, 1.06, .095, .37, c)
			t.taper(side*.52, 1.56, -.39, .53, .23, .09, .38, .09, .09, c)
			t.box(side*.53, .22, -.76, 1.03, .39, .09, shade(c, .84))
			for i := range 4 {
				x := side * (.42 + .26*float64(i))
				t.box(x, .72, -.776, .046, .048, .069, gunMetal)
			}
		}
		t.box(-.51, 1.39, -.49, .22, .11, .15, gunShadow)
		t.rod(p(0, y-.14, -.38), p(0, y-.13, -1.91), .11, .074, 8, gunMetal)
		length, bore := 3.72, .092
		if role == "AT57" || role == "AT6" {
			length, bore = 2.64, .07
		}
		v.muzzle = t.gunTube(p(0, y, -.46), .012, length, bore, role == "PAK", c)
	}
}

func (v *vehicleMesh) flak(heavy bool) {
	h, t := &v.hull, &v.turret
	c := 0x666e60
	legs, reach := 3, 1.87
	if heavy {
		legs, reach, c = 4, 2.72, 0x938660
	}
	for i := range legs {
		a := float64(i) * 2 * math.Pi / float64(legs)
		h.axis = sim.V(math.Cos(a), math.Sin(a))
		h.taper(0, .13, -reach*.5, .41, .31, reach, .32, reach-.26, .13, c)
		h.frustum(0, -.03, -reach, .33, .26, .12, 8, gunMetal)
		h.frustum(0, .09, -reach, .09, .09, .56, 7, c)
		h.box(0, .65, -reach, .48, .055, .06, gunMetal)
	}
	h.axis = sim.Vec{}
	h.frustum(0, .05, 0, .82, .51, .64, 10, c)
	h.frustum(0, .65, 0, .73, .73, .16, 12, gunShadow)
	t.frustum(0, .81, 0, .94, .91, .16, 12, c)
	t.box(0, .97, .81, .56, .14, .46, 0x453a2d)
	t.box(0, 1.08, 1.04, .56, .45, .08, gunMetal)
	if heavy {
		for _, s := range sides {
			t.taper(s*.53, .93, 0, .29, 1.28, 1.45, .21, .77, -.16, c)
			t.wheel(s*.68, 2, -.12, .24, .18, gunMetal)
			t.wheel(s*.77, 1.52, .23, .25, .09, c)
			t.wheel(s*.83, 1.52, .23, .17, .05, gunShadow)
			t.wheel(s*.88, 1.63, .24, .038, .16, fieldPaint)
			t.rod(p(s*.31, 1.38, .73), p(s*.31, 1.88, -1.87), .12, .098, 8, gunMetal)
		}
		t.box(0, 1.64, .42, .72, .69, 1.81, c)
		t.box(0, 1.72, 1.36, .49, .5, .18, gunMetal)
		t.rod(p(0, 2.39, .89), p(0, 2.96, -2.01), .148, .125, 10, c)
		t.box(0, 2.45, -1.91, .23, .52, .24, c)
		v.muzzle = t.gunTube(p(0, 2.08, -.24), .2, 5.39, .127, false, c)
	} else {
		for _, s := range sides {
			t.taper(s*.83, 1, -.49, .79, 1.19, .12, .58, .1, .32, c)
			t.taper(s*1.19, 1, -.48, .28, .7, .12, .22, .12, .18, c)
			for i := range 2 {
				y := 1.36 + float64(i)*.51
				t.box(s*.35, y-.19, .06, .32, .38, .89, gunMetal)
				t.box(s*.59, y-.06, .24, .29, .26, .49, 0x363a30)
				end := t.gunTube(p(s*.34, y, -.27), .53, 2.13, .052, false, gunMetal)
				if i == 1 && s > 0 {
					v.muzzle = end
				}
			}
		}
	}
}
