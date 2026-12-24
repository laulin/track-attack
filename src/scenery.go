package main

import (
	"math"
	"trackattack/src/sim"
)

func (m *mesh) ground(x, y, z, w, d float64, c int) {
	m.quad(p(x-w/2, y, z-d/2), p(x-w/2, y, z+d/2), p(x+w/2, y, z+d/2), p(x+w/2, y, z-d/2), c)
}

// Use a stable phase per standing tree. Fallen trees keep their rigid mesh.
func (m *mesh) treePhase(first, id int) {
	phase := byte(64 + (id * 79 & 127))
	for i := first + 3; i < len(m.rgba); i += 4 {
		m.rgba[i] = phase
	}
}

func (m *mesh) tree(h float64, c int) {
	m.taper(0, 0, 0, .7, h*.63, .65, .36, .33, 0, 0x644a34)
	m.frustum(0, h*.32, 0, h*.21, h*.36, h*.33, 7, shade(c, .8))
	m.frustum(0, h*.65, 0, h*.36, h*.12, h*.31, 7, c)
	m.frustum(0, h*.96, 0, h*.12, 0, h*.09, 7, shade(c, 1.05))
}
func (m *mesh) building(o sim.Object, variant int, detail terrainDetail) {
	w, d := o.W, o.D
	h := 5.3
	if variant%2 == 1 {
		h = 3.7
	}
	if o.Axis != (sim.Vec{}) && variant%5 < 2 {
		h += 2.45
	}
	roof := []int{0x56606a, 0x965439, 0x4c555b, 0x99764b}[variant%4]
	wall := []int{0xe4cfaa, 0xe8d8ae, 0xcdb893}[variant%3]
	if o.Kind == sim.Church {
		h = 8
		roof = 0x465269
		wall = 0xc6b796
	}
	if o.Kind == sim.House && variant%7 < 3 {
		wall = shade(wall, .78)
		roof = shade(roof, .69)
	}
	m.box(0, 0, 0, w, h, d, wall)
	if detail == foreground {
		m.box(0, 0, 0, w+.12, .55, d+.12, 0x89765a)
	}
	m.taper(0, h, 0, w+1, 3, d+1, .12, d+1, 0, roof)
	if o.Kind == sim.Church {
		m.box(0, 0, d*.4, 6, 16, 6, 0xcabb97)
		m.taper(0, 16, d*.4, 7, 10, 7, .14, .14, 0, 0x434d5b)
		if detail == foreground {
			m.box(0, 12, d*.4, 6.45, .45, 6.45, 0xa3957d)
			for _, s := range []float64{-1, 1} {
				m.box(s*3, 13, d*.4, .15, 1.96, 1.14, 0x343432)
				m.box(0, 13, d*.4+s*3, 1.14, 1.96, .15, 0x343432)
			}
			m.box(0, 25, d*.4, .17, 2.8, .17, 0x463c32)
			m.box(0, 26.8, d*.4, 1.4, .15, .17, 0x463c32)
		}
	} else if detail != horizon {
		m.box(1, h+1, d*.27, 1, 3, 1, 0x955940)
	}
	if detail == horizon {
		return
	}
	for _, s := range []float64{-1, 1} {
		z, x := s*(d/2+.03), s*(w/2+.04)
		// Keep the same openings at both scales. Beyond the foreground,
		// a single outward-facing quad replaces each solid door or pane.
		front := func(cx, y, width, height, depth float64, color int) {
			if detail == foreground {
				m.box(cx, y, z, width, height, depth, color)
				return
			}
			dx, face := s*width/2, z+s*depth/2
			m.quad(p(cx-dx, y, face), p(cx+dx, y, face), p(cx+dx, y+height, face), p(cx-dx, y+height, face), color)
		}
		side := func(cz, y, width, height, depth float64, color int) {
			if detail == foreground {
				m.box(x, y, cz, depth, height, width, color)
				return
			}
			dz, face := s*width/2, x+s*depth/2
			m.quad(p(face, y, cz+dz), p(face, y, cz-dz), p(face, y+height, cz-dz), p(face, y+height, cz+dz), color)
		}
		if detail == foreground {
			m.tri(p(-w/2, h, z), p(w/2, h, z), p(0, h+2.8, z), wall)
			m.tri(p(w/2, h, z), p(-w/2, h, z), p(0, h+2.8, z), wall)
		}
		front(0, .01, 1.7, 2.7, .18, 0x513e2e)
		for _, u := range []float64{-1, 1} {
			for y := 1.; y < h-1; y += 2.45 {
				front(u*w*.29, y, 1.45, 1.55, .2, 0x303d41)
				if detail == foreground {
					m.box(u*w*.29, y, z, 1.54, .12, .32, 0xf0dbb3)
					m.box(u*w*.29, y, z, .09, 1.55, .25, 0xbbad89)
				}
			}
		}
		for k := -1; k <= 1; k++ {
			pos := float64(k) * d * .32
			if o.Kind == sim.Church {
				side(pos, 2, 1.45, 4, .15, 0x344452)
				if detail == foreground {
					m.taper(x, 6, pos, .15, .9, 1.45, .15, .1, 0, 0x344452)
				}
				continue
			}
			for y := 1.; y < h-1; y += 2.45 {
				side(pos, y, 1.5, 1.48, .2, 0x233434)
				if detail == foreground {
					m.box(x, y, pos, .26, 1.48, .08, 0xbba888)
					m.box(x, y, pos, .3, .12, 1.74, 0xf4e4bc)
					for _, u := range []float64{-1, 1} {
						m.box(x, y, pos+u*.98, .17, 1.5, .4, 0x506555)
					}
				}
			}
		}
		side(d*.16, 0, 1.48, 2.65, .23, 0x674535)
		if detail == foreground && o.Kind == sim.House && variant%7 < 3 {
			for j := range 12 {
				pos := d * (.43 * math.Sin(float64(j*13+variant)))
				y := h * (.56 + .38*math.Cos(float64(j*17+variant)))
				m.box(x, y, pos, .15, .13, .31+float64(j%3)*.17, shade(wall, .51))
			}
			// A boarded-up opening and a battered shutter.
			m.spar(p(x+s*.18, .95, -d*.32-.87), p(x+s*.18, 1.9, -d*.32+.87), .18, 0x795b3f)
			m.spar(p(x+s*.18, 2.1, -d*.32-.87), p(x+s*.18, 1.5, -d*.32+.87), .16, 0x634f38)
		}
		if detail == foreground && variant%2 == 0 && o.Kind != sim.Church {
			m.box(0, h-.3, 0, w+.25, .26, d+.25, 0x664732)
			m.box(0, 2.82, 0, w+.24, .17, d+.24, 0x664732)
			for k := -2; k <= 2; k++ {
				m.box(x, .4, float64(k)*d*.237, .12, h-.45, .2, 0x664732)
			}
		}
	}
}
func (m *mesh) object(o sim.Object, i int) {
	if o.Kind == sim.House || o.Kind == sim.Church {
		m.house(o, i, foreground)
		return
	}
	m.origin = p(o.X, 0, o.Z)
	w, d := o.W, o.D
	if o.HP <= 0 {
		switch o.Kind {
		case sim.Bridge:
			for _, s := range []float64{-1, 1} {
				m.box(0, 0, s*10, w, .33, 4, 0x897462)
				m.box(s*4, 0, s*9, 1, 1, 6, 0x998876)
			}
		case sim.Tree:
			m.frustum(0, 0, 0, .37, .31, .52, 7, 0x765134)
		case sim.Hedge:
			m.taper(0, 0, 0, w, .29, d, w*.8, d*.8, 0, 0x746e37)
		default:
			m.box(0, 0, 0, w, .43, d, 0x807667)
			m.box(-w/2+.24, 0, 0, .48, 3.8, d, 0xb7a784)
			for k := range 10 {
				m.box(-w*.41+float64(k)*.92, .34, math.Sin(float64(k))*d*.37, 1.4, .33+.21*float64(k%4), 1.2, 0x8c7d60)
			}
		}
		return
	}
	switch o.Kind {
	case sim.Hedge:
		c := []int{0x596f2d, 0x637f33, 0x516a31, 0x6a8135}[i%4]
		m.taper(0, 0, 0, w+.52, .74, d+.52, w, d, 0, 0x675632)
		m.taper(0, .52, 0, w+.25, 1.46, d+.25, w*.91, d*.92, 0, shade(c, .82))
		for j := range 4 {
			x, z := float64(j)*1.46-2.16, .33*math.Sin(float64(i*5+j*7))
			if w < d {
				x, z = z, x
			}
			f := float64((j*5+i*3)%7) / 7
			m.frustum(x, 1.12, z, 1.31, .71, 1.14+.79*f, 6, shade(c, .86+.18*f))
			m.frustum(x, 2.26+.79*f, z, .71, .18, .17, 6, shade(c, 1+.11*f))
		}
	case sim.Tree:
		first := len(m.rgba)
		m.canopy(i)
		m.treePhase(first, i)
	case sim.Bridge:
		m.box(0, -.12, 0, w, .22, d, 0xb09e80)
		for _, s := range []float64{-1, 1} {
			m.box(s*(w/2-.23), .05, 0, .54, .96, d, 0xb3a48d)
			m.box(s*(w/2-.23), 1, 0, .7, .14, d+.1, 0xd3c5a6)
			for z := -12.; z <= 12; z += 6 {
				m.box(s*(w/2-.23), 0, z, .85, 1.4, .92, 0x8e856e)
			}
		}
	case sim.Hangar:
		m.box(0, 0, 0, w, .086, d, 0x8d8c77)
		for _, s := range []float64{-1, 1} {
			m.box(s*(w/2-.22), 0, 0, .45, 5, d, 0x748078)
		}
		m.taper(0, 5, 0, w+.5, 1.7, d+1, w*.52, d+1, 0, 0x535f5d)
		m.box(0, 4, 0, w, 1, d, 0x65746a)
	case sim.Bunker:
		m.taper(0, 0, 0, w, 2, d, w-.6, d-.6, 0, 0x888576)
		m.box(0, 2, 0, w-1, .55, d-.9, 0x282e2a)
		m.taper(0, 2.55, 0, w, .85, d, w-.7, d-.7, 0, 0x969586)
	}
}

func treeStyle(i int) (float64, int) {
	h := 6.6 + float64(i%6)*.78
	c := []int{0x53732d, 0x6b833e, 0x7d913b, 0x486736}[i%4]
	return h, c
}

func (m *mesh) canopy(i int) {
	h, c := treeStyle(i)
	m.tree(h, c)
	for j := range 5 {
		a := float64(j)*2.399 + float64(i)
		x, z := math.Cos(a)*h*.26, math.Sin(a)*h*.26
		y := h * (.34 + float64(j)*.071)
		r := h * (.22 - .011*float64(j))
		tint := shade(c, .79+.055*float64(j))
		m.frustum(x, y, z, r*.56, r, h*.18, 6, tint)
		m.frustum(x, y+h*.18, z, r, .28*r, h*.16, 6, tint)
	}
}
