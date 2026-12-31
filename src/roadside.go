package main

import (
	"math"
	"strings"
	"trackattack/src/sim"
)

// Round ends close the outside of bends and fan out at junctions. Keep
// both shoulders below the running surface of any intersecting street.
func (m *mesh) road(a, b sim.Vec, width, y float64, start, end, urban bool, detail terrainDetail, winter bool) {
	dir := b.Sub(a).Unit()
	right := sim.V(-dir.Z, dir.X)
	verge, paving, rut := 0xa28e68, 0xc3ac85, 0xaa9575
	if urban {
		verge, paving, rut = 0x938776, 0xb1a38f, 0x9b8e7c
	}
	if winter {
		verge, paving, rut = 0xd1dad9, 0xa9a59e, 0x88847e
	}
	for i, c := range []int{verge, paving} {
		w, h := width+float64(1-i)*2*shoulderWidth, y+float64(1-i)*shoulderHeight
		m.ribbon(a, b, h, w, c)
		m.ribbonEnds(a, b, w, h, c, start, end)
	}
	if detail == horizon {
		return
	}
	for _, side := range sides {
		offset := right.Mul(side * min(width*.26, 1.52))
		m.ribbon(a.Add(offset), b.Add(offset), y+.006, .49, rut)
		if detail != foreground {
			continue
		}
		for z := .37; z < b.Sub(a).Len(); z += .91 {
			at := a.Add(dir.Mul(z))
			t := math.Sin(31*at.X + 73*at.Z + side)
			v := at.Add(right.Mul(side * (width*.5 + .29*t)))
			m.ribbon(v, v.Add(dir.Mul(.25+.16*t)), y+.012, .15+.12*t, verge)
			if t > -.4 {
				v = at.Add(offset).Add(right.Mul(.08 * t))
				m.ribbon(v, v.Add(dir.Mul(.11)), y+.012, .45+.18*t, shade(rut, .91))
			}
		}
	}
}

func (m *mesh) ribbonEnds(a, b sim.Vec, w, h float64, c int, start, end bool) {
	if !start && !end {
		return
	}
	dir := b.Sub(a).Unit()
	right := sim.V(-dir.Z, dir.X)
	for j, at := range []sim.Vec{a, b} {
		if j == 0 && !start || j == 1 && !end {
			continue
		}
		side := float64(2*j - 1)
		center := p(at.X, h, at.Z)
		edge := func(k int) point {
			ang := float64(k) * math.Pi / 8
			v := at.Add(right.Mul(side * w * .5 * math.Cos(ang))).Add(dir.Mul(side * w * .5 * math.Sin(ang)))
			return p(v.X, h, v.Z)
		}
		for k := range 8 {
			m.tri(center, edge(k), edge(k+1), c)
		}
	}
}

// The deck follows the road through bends and junctions. Keep each side
// open where another road joins the bridge.
func (m *mesh) bridge(atlas *sim.Atlas, a, b sim.Vec, width float64, start, end bool, detail terrainDetail) {
	const steel, timber = 0x484e46, 0x8c785f
	dir := b.Sub(a).Unit()
	length := b.Sub(a).Len()
	deck := width + 2*sim.BridgeShoulder
	m.ribbonEnds(a, b, deck, .075, timber, start, end)
	m.origin, m.axis = p(a.X, 0, a.Z), sim.V(dir.Z, -dir.X)
	m.box(0, -.08, length/2, deck, bridgeHeight+.08, length, timber)
	if detail == foreground {
		boards := int(math.Ceil(length / .32))
		step := length / float64(boards)
		for i := range boards {
			z := (float64(i) + .5) * step
			c := shade(timber, 1.08+.11*math.Sin(a.X+a.Z+z*13))
			m.ground(0, bridgeHeight+.005, z, deck-.6, step*.95, c)
		}
	}
	bays := int(math.Ceil(length / 3))
	step := length / float64(bays)
	for _, side := range sides {
		x := side * (deck/2 - .24)
		for i := range bays {
			z := (float64(i) + .5) * step
			edge := a.Add(dir.Mul(z)).Add(m.axis.Mul(x))
			if !atlas.ClearRailing(edge) {
				continue
			}
			m.box(x, .08, z, .48, .23, step, 0x948e7d)
			m.box(x, .3, z-step/2, .21, .97, .21, steel)
			m.box(x, 1.12, z, .17, .13, step, steel)
			if detail == horizon {
				continue
			}
			m.box(x, .3, z+step/2, .21, .97, .21, steel)
			m.spar(p(x-.05, .31, z-step/2), p(x-.05, 1.07, z+step/2), .1, steel)
			m.spar(p(x-.05, 1.07, z-step/2), p(x-.05, .31, z+step/2), .1, steel)
		}
	}
	m.axis, m.origin = sim.Vec{}, point{}
}

// Five columns of seven bits, bottom bit at the top. Lettering belongs
// to the sign mesh, so it is lit, occluded and magnified with the board.
var enamel = map[rune][5]byte{
	'A': {126, 9, 9, 9, 126}, 'B': {127, 73, 73, 73, 54}, 'C': {62, 65, 65, 65, 34}, 'D': {127, 65, 65, 65, 62},
	'E': {127, 73, 73, 73, 65}, 'F': {127, 9, 9, 9, 1}, 'G': {62, 65, 73, 73, 122}, 'H': {127, 8, 8, 8, 127},
	'I': {0, 65, 127, 65, 0}, 'J': {32, 64, 65, 63, 1}, 'K': {127, 8, 20, 34, 65}, 'L': {127, 64, 64, 64, 64},
	'M': {127, 2, 12, 2, 127}, 'N': {127, 4, 8, 16, 127}, 'O': {62, 65, 65, 65, 62}, 'P': {127, 9, 9, 9, 6},
	'Q': {62, 65, 81, 33, 94}, 'R': {127, 9, 25, 41, 70}, 'S': {38, 73, 73, 73, 50}, 'T': {1, 1, 127, 1, 1},
	'U': {63, 64, 64, 64, 63}, 'V': {31, 32, 64, 32, 31}, 'W': {127, 32, 24, 32, 127}, 'X': {99, 20, 8, 20, 99},
	'Y': {7, 8, 112, 8, 7}, 'Z': {97, 81, 73, 69, 67}, '-': {8, 8, 8, 8, 8}, '’': {0, 0, 3, 0, 0},
}
var plainLetters = strings.NewReplacer("É", "E", "È", "E", "Ê", "E", "Ë", "E", "Â", "A", "À", "A", "Î", "I", "Ô", "O", "Û", "U", "Ç", "C", "'", "’", "SAINT-", "ST-", "SAINTE-", "STE-")

func (m *mesh) sign(s sim.Sign, detail terrainDetail) {
	m.origin = p(s.Pos.X, 0, s.Pos.Z)
	m.axis = sim.V(-s.Approach.Z, s.Approach.X)
	name := []rune(plainLetters.Replace(strings.ToUpper(tr(s.Name))))
	width := min(4.5, max(2.1, .29*float64(len(name))+.36))
	const ink = 0x252928
	for _, side := range sides {
		m.box(side*width*.36, -.09, 0, .115, 2.38, .13, 0x897e68)
		m.box(side*width*.36, 0, 0, .16, .41, .19, 0x585447)
	}
	m.box(0, 1.38, .08, width, .96, .12, ink)
	m.box(0, 1.44, .15, width-.1, .69, .04, 0xf5ebcf)
	m.box(0, 2.13, .15, width-.1, .16, .04, 0x863e2b)
	if s.Direction {
		m.box(0, 2.13, .16, width-.1, .16, .04, ink)
		m.box(0, 2.13, .19, .063, .105, .02, 0xffefd2)
		m.tri(p(0, 2.32, .21), p(-.14, 2.20, .21), p(.14, 2.20, .21), 0xffefd2)
	}
	if detail == foreground {
		dx := min(.065, (width-.29)/(6*float64(len(name))))
		for i, r := range name {
			for k, col := range enamel[r] {
				x := dx * float64(i*6+k-3*len(name))
				for j := 0; j < 7; j++ {
					if col&(1<<j) == 0 {
						continue
					}
					top := 2.04 - .074*float64(j)
					for j < 6 && col&(2<<j) != 0 {
						j++
					}
					bottom := 1.965 - .074*float64(j)
					m.quad(p(x, bottom, .184), p(x+dx*1.03, bottom, .184), p(x+dx*1.03, top, .184), p(x, top, .184), ink)
				}
			}
		}
	}
	m.axis, m.origin = sim.Vec{}, point{}
}

// A splintered telegraph line and shell holes along exposed approaches.
// Keep the cut timber and the raised lips outside the running surface.
func (m *mesh) verge(at, dir sim.Vec, seed int, detail terrainDetail) {
	m.origin, m.axis = p(at.X, 0, at.Z), sim.V(-dir.Z, dir.X)
	const wood = 0x594533
	if seed%5 == 0 {
		m.taper(0, -.09, 0, .26, 1.53, .26, .17, .12, .08, wood)
		m.spar(p(0, 1.27, 0), p(.83, .05, -4.75), .18, wood)
		m.box(.83, .04, -4.18, 1.66, .14, .13, wood)
	} else {
		m.taper(0, -.09, 0, .24, 6.85, .24, .14, .14, .08, wood)
		for _, y := range []float64{5.83, 6.42} {
			m.box(0, y, 0, 1.48, .13, .16, wood)
			for _, x := range []float64{-.62, -.32, .32, .62} {
				m.box(x, y+.13, 0, .1, .17, .1, 0x89958e)
			}
		}
	}
	if seed%3 != 1 {
		for i := range 3 {
			x := 2.8 + float64((seed+i*13)%7)
			z := float64(4-i*5) + math.Sin(float64(seed+i))
			radius := 1.52 + .42*float64((seed+i)%4)
			m.frustum(x, -.1, z, radius*1.35, radius, .34, 9, 0x705238)
			m.frustum(x, .236, z, radius*.88, radius*.87, .012, 9, 0x433830)
			if detail == foreground {
				for k := range 13 {
					a := float64(k) * 2.4
					size := .18 + .16*math.Sin(a*7)
					m.taper(x+radius*math.Cos(a), .12, z+radius*math.Sin(a), size*2, size, size, .12, .16, .09, 0x705942)
				}
			}
		}
	}
	m.origin, m.axis = point{}, sim.Vec{}
}
