package main

import (
	"math"
	"trackattack/src/sim"
)

// Slate and pale stone in the plain, warmer earth walls in the west and
// timber framing further east. The whole holding uses the same palette.
func (m *mesh) farmBuilding(o sim.Object, plain bool, detail terrainDetail) {
	if o.HP == 0 {
		m.ruin(o, o.ID, -1, detail)
		return
	}
	tile := sim.TileAt(o.Vec)
	seed := tile.X*17 + tile.Z*31
	timber := !plain && tile.X >= 120 && seed%4 != 0
	wall, roof := 0xd7c59f, 0x535964
	switch {
	case timber:
		wall, roof = 0xe5d6b7, 0x974f39
	case !plain && tile.X < 46:
		wall = 0xb08a62
	case !plain && seed%3 == 0:
		wall, roof = 0xc2aa87, 0x99573e
	}
	const beam = 0x513a2b
	home := o.Rural == sim.Farmhouse
	h := o.Eaves()
	tall := h > 5
	w, d := o.W, o.D
	ridge := o.RoofHeight()
	m.box(0, -.1, 0, w, h+.1, d, wall)
	m.taper(0, h, 0, w, ridge-h, d, .04, d, 0, wall)
	// Leave the gable wall visible below the overhanging slate or tile.
	for _, s := range sides {
		x, z := s*(w/2+.38), s*(d/2+.33)
		a, b := p(0, ridge+.19, -z), p(0, ridge+.19, z)
		c, e := p(x, h-.1, z), p(x, h-.1, -z)
		m.quad(a, b, c, e, roof)
		if detail != horizon {
			m.quad(a, e, c, b, shade(roof, .55))
			m.spar(a, e, .12, shade(roof, .72))
			m.spar(b, c, .12, shade(roof, .72))
			m.box(x, h-.2, 0, .14, .16, d+.74, shade(roof, .7))
		}
	}
	if home {
		z := d * .37
		m.box(0, ridge-.65, z, .84, 1.9, .85, 0x915039)
		m.box(0, ridge+1.17, z, 1.05, .23, 1.05, 0xad6d50)
		if tall {
			m.box(0, ridge-.65, -z, .84, 1.9, .85, 0x915039)
			m.box(0, ridge+1.17, -z, 1.05, .23, 1.05, 0xad6d50)
		}
	}
	if detail == horizon {
		return
	}
	m.box(0, -.09, 0, w+.12, .71, d+.12, 0x897864)
	m.box(0, ridge+.16, 0, .24, .14, d+.8, shade(roof, 1.25))
	door := 0x694930
	if home {
		door = []int{0x436a62, 0x476078, 0x754130}[seed%3]
	}
	for _, s := range sides {
		// Gable loft hatch and sill.
		end := s * (d/2 + .03)
		if home {
			m.box(0, 1, end, 1.23, 1.32, .19, 0x343632)
			m.box(0, .92, end, 1.49, .12, .43, 0xc0ad8a)
			if tall {
				m.box(0, 3.54, end, 1.23, 1.32, .19, 0x343632)
			}
		} else {
			// Stout barn doors below the hay loft.
			m.box(0, 0, end, 3.32, h-.18, .16, beam)
			for _, leaf := range sides {
				m.box(leaf*.79, 0, end+s*.09, 1.51, h-.38, .1, door)
				m.spar(p(leaf*1.5, .2, end+s*.17), p(leaf*.07, h-.59, end+s*.17), .12, 0xb38b59)
			}
		}
		m.box(0, h+.25, end, 1.15, 1.24, .13, beam)
		m.box(0, h+.34, end+s*.06, .91, 1.04, .08, door)
		m.box(0, h+.18, end, 1.46, .13, .36, 0xc0ad8a)
		x := s * w / 2
		m.box(x, h-.25, 0, .17, .22, d+.42, beam)
		if timber {
			for i := -4; i <= 4; i++ {
				m.box(x, .57, float64(i)*d/8, .16, h-.67, .18, beam)
			}
			m.box(x, .58, 0, .18, .16, d, beam)
			m.box(0, h-.18, end, w, .19, .16, beam)
			if tall {
				m.box(x, 2.77, 0, .19, .22, d, beam)
			}
			for _, edge := range sides {
				m.box(edge*w*.35, .56, end, .18, h-.6, .16, beam)
				m.box(edge*w*.21, .56, end, .16, h-.6, .16, beam)
			}
			for i := -2; i <= 2; i++ {
				m.box(float64(i), h, end, .15, ridge-h-math.Abs(float64(i))*.78, .15, beam)
			}
		}
		if home {
			m.box(x, 0, 0, .26, 2.4, 1.48, beam)
			m.box(x+s*.11, .03, 0, .1, 2.19, 1.18, door)
		} else {
			m.box(x, 0, 0, .25, h-.22, 4.76, 0x362b21)
			for _, leaf := range sides {
				m.box(x+s*.12, 0, leaf*1.14, .12, h-.37, 2.18, door)
				if detail == foreground {
					m.spar(p(x+s*.23, .26, leaf*2.15), p(x+s*.23, h-.63, leaf*.12), .12, 0xb38b59)
					for _, y := range []float64{.22, h - .63} {
						m.box(x+s*.22, y, leaf*1.14, .12, .13, 2.18, 0xb38b59)
					}
				}
			}
		}
		for _, bank := range sides {
			for i := range 2 {
				if !home && i == 0 {
					continue
				}
				z := bank * d * (.19 + float64(i)*.19)
				if tall {
					m.box(x, 3.54, z, .23, 1.34, 1.02, 0x2d3536)
					m.box(x, 3.46, z, .42, .12, 1.33, 0xd5c8ac)
					m.box(x, 3.54, z, .28, 1.35, .07, 0xe7dcbc)
					m.box(x, 4.27, z, .28, .07, 1.06, 0xe7dcbc)
				}
				m.box(x, 1, z, .23, 1.34, 1.02, 0x2d3536)
				if detail != foreground {
					continue
				}
				m.box(x, .92, z, .47, .13, 1.34, 0xd5c8ac)
				m.box(x, 1, z, .29, 1.35, .065, 0xe7dcbc)
				m.box(x, 1.74, z, .29, .07, 1.06, 0xe7dcbc)
				if home {
					for _, shutter := range sides {
						m.box(x, 1, z+shutter*.8, .21, 1.34, .5, door)
					}
				}
			}
			if timber && detail == foreground {
				m.spar(p(x+s*.08, .69, bank*d*.49), p(x+s*.08, min(2.7, h-.23), bank*d*.38), .14, beam)
			}
		}
	}
}

func (m *mesh) appleTree(id int, detail terrainDetail) {
	first := len(m.rgba)
	bark := 0x60432d
	c := []int{0x567333, 0x627d32, 0x6a873b, 0x587335, 0x76903a}[id%5]
	h := 2.8 + float64(id%7)*.09
	m.taper(0, -.1, 0, .51, 2.45, .53, .27, .25, .1, bark)
	if detail != foreground {
		m.frustum(0, h-1.22, 0, 1.15, 2.94, 1.34, 6, shade(c, .81))
		m.frustum(0, h+.12, 0, 2.94, .97, 1.62, 6, c)
	} else {
		for i := range 4 {
			sn, cs := math.Sincos(float64(i)*math.Pi/2 + float64(id%13))
			x, z := cs*1.45, sn*1.45
			y := h + sn*.24
			m.rod(p(0, 1.05, 0), p(x, y, z), .17, .085, 5, bark)
			m.frustum(x, y-1.15, z, .76, 1.71, 1.17, 6, shade(c, .8))
			m.frustum(x, y, z, 1.71, .66, 1.35, 6, shade(c, 1+cs*.1))
		}
		m.frustum(0, h+.45, 0, 1.95, .76, 1.43, 6, shade(c, 1.12))
	}
	m.treePhase(first, id)
}

func (m *mesh) rural(o sim.Object, plain bool, detail terrainDetail) {
	m.origin, m.axis = p(o.X, 0, o.Z), o.Axis
	switch o.Rural {
	case sim.AppleTree:
		if o.HP > 0 {
			m.appleTree(o.ID, detail)
		} else {
			m.frustum(0, -.1, 0, .28, .21, .53, 5, 0x60432d)
		}
	case sim.Haystack:
		straw := []int{0xd5ac58, 0xc79643, 0xe2bc66}[o.ID%3]
		if o.HP == 0 {
			m.frustum(0, -.1, 0, 2.1, 1.55, .38, 8, straw)
		} else {
			h := 1.04 + float64(o.ID%4)*.13
			m.frustum(0, -.1, 0, 1.76, 2.06, h+.1, 9, shade(straw, .86))
			m.frustum(0, h, 0, 2.16, 1.59, .78, 9, straw)
			m.frustum(0, h+.78, 0, 1.59, .44, .69, 9, shade(straw, 1.04))
			if detail == foreground {
				m.box(0, h+1.4, 0, .14, .56, .14, 0x665036)
				for i := range 19 {
					x, z := math.Sincos(float64(i) * 2.4)
					m.frustum(x*1.82, -.1, z*1.82, .61, .17, .24+.19*x*x, 5, straw)
					m.spar(p(2.15*x, h-.1, 2.15*z), p(1.59*x, h+.74, 1.59*z), .07, shade(straw, 1.1))
				}
			}
		}
	default:
		m.farmBuilding(o, plain, detail)
	}
	m.origin, m.axis = point{}, sim.Vec{}
}

// A light two-rail fence. Leave an eight-metre opening facing the lane.
func (m *mesh) rails(x, from, to float64) {
	const wood = 0x816143
	for _, y := range []float64{.35, .86} {
		m.box(x, y, (from+to)/2, .1, .14, to-from, wood)
	}
	n := int(math.Ceil((to - from) / 3.2))
	for i := range n + 1 {
		m.box(x, -.1, from+(to-from)*float64(i)/float64(n), .17, 1.31, .17, 0x614831)
	}
}

func (m *mesh) farmPlot(plot sim.Plot, detail terrainDetail) {
	m.origin, m.axis = p(plot.X, 0, plot.Z), plot.Axis
	switch plot.Use {
	case sim.Farm:
		seed := int(plot.X + plot.Z)
		m.ground(0, -.055, 0, 31, 29, []int{0xb7a078, 0xa59370, 0xb6a984}[seed%3])
		if detail == foreground {
			for i := range 64 {
				x, z := math.Sincos(float64(seed+i) * 2.4)
				m.ground(x*float64(i%13), -.047, z*float64(i%14), .41+z*.27, .26+x*.14, 0xa89670)
			}
		}
		if plot.Drive > 0 {
			length := plot.Drive - 12
			m.ground(-12-length/2, -.048, 0, length, 4.4, 0xa99a69)
			for _, side := range sides {
				m.ground(-12-length/2, -.038, side*.95, length, .66, 0xcbb184)
				m.ribbon(sim.V(-12, side*.95), sim.V(-5, side*1.72), -.038, .64, 0xbea77d)
			}
		}
		if detail != horizon {
			m.rails(-19, -18, -4)
			m.rails(-19, 4, 18)
			for _, s := range sides {
				if seed%3 == 0 {
					continue
				}
				m.box(-19, -.1, s*4, .7, 1.94, .7, 0xb8a684)
				m.taper(-19, 1.84, s*4, .91, .29, .91, .54, .54, 0, 0x907c63)
			}
			if seed%4 != 0 {
				m.frustum(7, -.09, -7, .89, .89, 1, 10, 0x928476)
				m.frustum(7, .91, -7, .99, .99, .19, 10, 0xcebd9a)
				m.frustum(7, 1.1, -7, .71, .71, .01, 10, 0x373837)
				for _, s := range sides {
					m.box(7+s*.8, 1.1, -7, .12, 1.35, .15, 0x684a34)
				}
				m.rod(p(6, 2.1, -7), p(8, 2.1, -7), .12, .12, 6, 0x856041)
			}
		}
		if detail == foreground {
			if seed%3 != 1 {
				m.farmCart()
			} else {
				for i := range 6 {
					z := 5.6 + float64(i)*1.25
					m.ground(-7, -.034, z, 11, 1.17, 0x775b42)
					for k := range 12 {
						m.frustum(float64(k)*.89-12, -.07, z, .19, .38, .43, 5, []int{0x547137, 0x6e8c40, 0x69833d}[i%3])
					}
				}
			}
			for i := range 3 {
				z := 3.6 + float64(i)
				m.frustum(9, 0, z, .37, .45, .52, 8, 0x845531)
				m.frustum(9, .52, z, .45, .37, .52, 8, 0x98633e)
				for _, y := range []float64{.16, .78} {
					m.frustum(9, y, z, .42, .42, .09, 8, 0x403b33)
				}
			}
		}
	case sim.Orchard:
		m.ground(0, -.061, 0, 39, 39, 0x83984e)
		if detail != horizon {
			m.rails(-19, -19, -4)
			m.rails(-19, 4, 19)
			m.rails(19, -19, 19)
		}
	case sim.Hayfield:
		m.ground(0, -.061, 0, 32, 23, 0xb5a45e)
		if detail == foreground {
			for i := range 13 {
				m.ground(0, -.052, float64(i)*1.75-10.5, 32, .74, 0xc0ad67)
			}
		}
	}
	m.origin, m.axis = point{}, sim.Vec{}
}

func (m *mesh) farmCart() {
	const wood = 0x916238
	m.box(-8, .63, 10, 3.2, .19, 1.61, wood)
	for _, s := range sides {
		m.box(-10.8, .49, 10+s*.59, 3.3, .14, .12, wood)
		for i := range 3 {
			m.box(-8, .85+float64(i)*.23, 10+s*.77, 3.2, .19, .09, wood)
		}
		z := 10 + s*.95
		rim := func(i int) point {
			sn, cs := math.Sincos(float64(i) * math.Pi / 6)
			return p(-8+.72*cs, .66+.72*sn, z)
		}
		for i := range 12 {
			m.spar(rim(i), rim(i+1), .086, 0x443832)
			m.spar(p(-8, .66, z), rim(i), .047, wood)
		}
	}
	m.taper(-8, .83, 10, 3.11, 1.16, 1.45, 2.34, 1.1, 0, 0xd1a857)
}
