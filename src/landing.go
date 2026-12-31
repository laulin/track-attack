package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

func goliathHull() mesh {
	var m mesh
	// The demolition carrier has its own tracks and no turret.
	m.taper(0, .1, 0, .81, .39, 1.47, .872, 1.63, 0, 0x686b55)
	m.taper(0, .49, 0, 1.04, .126, 1.68, .862, 1.42, .09, 0x686b55)
	m.grille(0, .616, .249, .59, .56, 0x686b55)
	m.box(0, .614, -.338, .673, .026, .477, shade(olive, 1.12))
	m.tracks(.493, .223, .88, .522, 4, .119, olive)
	for _, s := range sides {
		m.box(.5*s, .518, 0, .294, .047, 1.73, 0x434a46)
		m.box(.31*s, .26, -.817, .081, .087, .121, iron)
	}
	return m
}

func fittings(upload func(mesh) rl.Model) map[string]rl.Model {
	models := map[string]rl.Model{}
	var m mesh
	finish := func(name string) { models[name] = upload(m); m = mesh{} }
	const steel = 0x434a46
	// Canvas raised around the hull during the crossing.
	for i := range 4 {
		y := .421 + .378*float64(i)
		x, z := 1.68+.061*float64(i), 3.051+.089*float64(i)
		m.armourPlate(y, .38, (x+.061)/x, (z+.089)/z, 0, 0x787454, true,
			station{-z, x - .54}, station{-z + .52, x}, station{z - .46, x}, station{z, x - .48})
		m.armourPlate(y, .049, 1, 1, 0, steel, true,
			station{-z - .025, x - .54}, station{-z + .51, x + .03}, station{z - .45, x + .03}, station{z + .025, x - .48})
	}
	finish("DD")
	// Landing craft with well deck, bow ramp, wheelhouse, mast and wake.
	m.taper(0, -.55, 0, 4.4, deckHeight+.55, 13, 5.1, 14, 0, 0x4b595c)
	for _, side := range []float64{-1, 1} {
		m.box(side*2.35, .42, 0, .37, 1.54, 14, 0x758586)
		for i := range 7 {
			m.box(side*2.55, .55, float64(i)*2-6, .15, 1.27, .14, 0x56666b)
		}
		for i := range 6 {
			z := float64(i)*2.21 - 5.61
			m.box(side*2.36, 2.055, z, .09, .38, .09, steel)
		}
		m.box(side*2.36, 2.415, 0, .052, .059, 11.21, steel)
		m.frustum(side*1.68, 2.71, 6.41, .193, .193, 1.54, 10, steel)
		m.frustum(side*1.68, 4.25, 6.41, .22, .22, .079, 10, iron)
		m.box(side*2.3, 1.93, 0, .5, .13, 14, 0xb7b9ae)
	}

	for i := range 5 {
		m.box(float64(i)*.501-.15, 3.214, 4.168, .048, .447, .072, steel)
	}
	m.box(0, .4, 5.3, 4.55, 2.3, 3.2, 0x667678)
	m.box(.85, 2.65, 5.25, 2.05, 1.16, 2, 0x91a0a0)
	m.box(.85, 3.22, 5.25, 2.12, .39, 2.15, 0x293d41)
	m.box(.85, 3.75, 5.25, 2.34, .16, 2.26, 0x6a787d)
	m.box(-.71, 2.26, 5, .13, 4.6, .13, steel)
	m.box(-.71, 5.43, 5, 2.5, .11, .14, steel)
	m.box(-.71, 6, 5.48, .09, .58, 1.3, 0xa04d39)
	finish("LCT")
	// A lower, open well deck leaves room for four ranks of riflemen.
	m.taper(0, -.55, 0, 4.4, deckHeight+.55, 13, 5.1, 14, 0, 0x4b595c)
	for _, side := range sides {
		m.box(side*2.35, .42, 0, .37, 1.18, 14, 0x718082)
		m.box(side*2.35, 1.6, 0, .43, .07, 14, 0xa0aaa4)
		for j := range 8 {
			m.box(side*2.55, .18, float64(j)*1.85-6.35, .15, 1.43, .13, steel)
		}
		m.box(side*1.86, .48, 0, .46, .39, 10, 0x545e58)
		m.box(side*1.86, .87, 0, .5, .08, 10, 0x88704d)
	}
	m.box(0, .45, 5.22, 4.51, .92, 3.54, 0x607172)
	m.box(1.45, 1.37, 5.3, 1.25, .96, 2.1, 0x798687)
	m.box(1.45, 2.03, 5.3, 1.28, .21, 2.16, 0x252f35)
	m.box(-1.3, 1.37, 6, .067, 2.71, .067, steel)
	m.box(-1.3, 3.49, 6.53, .036, .51, 1.08, 0xb6b8a1)
	finish("troop boat")
	m.box(0, .45, -6.9, 4.6, 1.64, .21, 0x667375)
	for j := -3; j <= 3; j++ {
		m.box(float64(j)*.63, .536, -7.014, .096, 1.49, .07, 0x56666b)
	}
	// Stiffeners on the inside of the raised ramp, visible from the tank.
	m.box(0, 2.02, -6.9, 4.7, .11, .32, 0x596668)
	for j := -3; j <= 3; j++ {
		x := float64(j) * .68
		m.box(x, .45, -6.74, .11, 1.56, .14, 0x505c5e)
		for i := range 5 {
			m.box(x, .68+float64(i)*.29, -6.66, .038, .038, .025, 0x96a1a0)
		}
	}
	for _, side := range []float64{-1, 1} {
		m.box(side*2.15, 1.81, -6.7, .19, .3, .2, steel)
	}
	finish("bow")
	for _, side := range []float64{-1, 1} {
		for i := range 5 {
			m.ground(side*(2.8+float64(i)*.36), .04, 5+float64(i)*2, .66, 4, 0xb3c8bf)
		}
	}
	finish("wake")
	m.taper(0, .01, -8, 4.6, .47, 1, 4.6, 1, 1.2, 0x677477)
	finish("ramp")
	m.taper(0, 0, 0, 8, 2.1, 6, 7.4, 5.4, 0, 0x504e43)
	m.box(0, 2.1, .4, 7.1, .22, 4.8, 0x282926)
	for i := range 8 {
		m.box(float64(i%4)*1.8-2.7, 2.28, float64(i/4)*2.5-1, 1.76, .25+float64(i*7%5)*.13, 2.36, 0x615e52)
	}
	finish("ruin")
	return models
}
func (s *scene) landing(w *sim.World, view *frustum) {
	if w.Battle.Number < 1 || w.Battle.Number > 5 {
		return
	}
	for i, u := range w.Units[:w.Pilots()] {
		if c := u.Craft; c != nil {
			pos := c.Pos
			if !c.Beached {
				pos = s.pose(i, u).pos
			}
			s.drawCraft(w, view, c, pos, "LCT", i == w.Active)
		}
	}
	for i := range w.Battle.TroopCraft {
		c := &w.Battle.TroopCraft[i]
		s.drawCraft(w, view, c, c.Pos, "troop boat", false)
	}
}

func craftHeave(tick int, pos sim.Vec) float64 {
	return .07 * math.Sin(float64(tick)*.038+pos.X*.2)
}

func (s *scene) drawCraft(w *sim.World, view *frustum, c *sim.LandingCraft, pos sim.Vec, hull string, active bool) {
	if !view.visible(pos.Sub(s.origin), 16, 6) {
		return
	}
	height := 0.
	bow := "ramp"
	if !c.Beached {
		if !active {
			height = craftHeave(w.Tick, pos)
		}
		bow = "bow"
	}
	if c.Sunk {
		height = -1.85
	}
	base := p(pos.X, height, pos.Z)
	s.draw(s.gear[hull], base, c.Dir.Heading())
	s.draw(s.gear[bow], base, c.Dir.Heading())
	if !c.Beached {
		s.draw(s.gear["wake"], base, c.Dir.Heading())
	}
}
