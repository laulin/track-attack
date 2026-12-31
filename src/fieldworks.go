package main

import (
	"math"
	"trackattack/src/sim"
)

// Long strands are visible across the approach. Reserve the individual
// twists of the wire and the barbs for the near model.
func wireFence(close bool) mesh {
	var m mesh
	const wire = 0x403d36
	for i := range 5 {
		x := float64(i-2) * 3.5
		for _, side := range sides {
			m.rod(p(x, -.18, .64*side), p(x, 1.29, -.48*side), .068, .048, 5, 0x645039)
		}
		m.box(x, .6, 0, .17, .14, .18, wire)
	}
	for _, y := range []float64{.34, .73, 1.12} {
		m.rod(p(-7, y, .23), p(7, y, .23), .019, .019, 4, wire)
	}
	if close {
		turn := func(i int) point {
			a := float64(i) * math.Pi / 5
			return p(float64(i)/20-7, .54+.524*math.Sin(a), -.206+.49*math.Cos(a))
		}
		for i := range 280 {
			a, b := turn(i), turn(i+1)
			m.rod(a, b, .016, .016, 3, wire)
			if i%7 == 0 {
				m.rod(a.add(p(-.08, -.067, 0)), a.add(p(.08, .067, 0)), .014, .005, 3, wire)
				m.rod(a.add(p(-.07, .064, 0)), a.add(p(.07, -.064, 0)), .014, .005, 3, wire)
			}
		}
	}
	return m
}

func breastwork() mesh {
	var m mesh
	m.taper(0, -.16, 0, 10.6, .72, 3.54, 8.32, 1.48, .24, 0x776240)
	m.taper(0, .56, .24, 8.37, .12, 1.52, 7.36, 1.17, .09, 0x605538)
	for row := range 4 {
		m.box(0, float64(row)*.19-.11, 1.13, 8.61, .183, .22, shade(0x664a31, .85+float64(row%2)*.24))
	}
	for k := -2; k <= 2; k++ {
		m.box(float64(k)*1.95, -.1, 1.32, .16, .91, .16, 0x493a28)
	}
	m.ammoBox(-2.39, -.07, 1.86)
	m.ammoBox(-3.52, -.07, 1.86)
	m.ammoBox(-3.03, .29, 1.86)
	m.origin = p(0, .704, 8.68)
	m.bagWall(8.36, 10, 2)
	return m
}

func (s *scene) loadFieldWorks(w *sim.World) {
	s.works = w.BatteryWorks()
	if len(w.Battle.TroopCraft) > 0 {
		s.gear["teeth"] = dragonTeeth().upload()
		s.gear["hedgehogs"] = hedgehogs().upload()
	}
	if len(s.works) > 0 || len(w.Battle.TroopCraft) > 0 {
		s.gear["wire"] = wireFence(true).upload()
		s.gear["fence"] = wireFence(false).upload()
		s.gear["breastwork"] = breastwork().upload()
	}
}

func (s *scene) drawFieldWorks(view *frustum) {
	for _, work := range s.works {
		d := work.Sub(s.origin)
		if !view.visible(d, 8, 2) {
			continue
		}
		name := "breastwork"
		if work.Wire {
			name = "fence"
			if d.Len() < 140 {
				name = "wire"
			}
		}
		s.draw(s.gear[name], p(work.X, 0, work.Z), work.Yaw)
	}
}

// Canvas command tent with a flysheet, guy ropes and a field radio mast.
func commandTent() mesh {
	var m mesh
	const canvas, trim = 0x77734d, 0x514f37
	m.taper(0, -.1, 0, 5.2, 1.94, 6, 4.9, 6, 0, canvas)
	m.taper(0, 1.8, 0, 5.42, 1.52, 6.46, .14, 6.46, 0, 0x91875d)
	m.box(0, 3.31, 0, .17, .08, 6.55, trim)
	m.taper(0, 0, -3.015, 2.25, 2.24, .04, .8, .04, 0, 0x28291e)
	for _, side := range sides {
		m.rod(p(side*1.14, 0, -3.05), p(side*.39, 2.23, -3.05), .066, .04, 6, trim)
		for _, z := range []float64{-2.95, 0, 2.95} {
			m.rod(p(0, 3.34, z), p(side*2.7, 1.83, z), .035, .035, 5, trim)
			m.rod(p(side*2.7, 1.83, z), p(side*3.86, 0, z), .025, .02, 5, 0xc3ac7f)
		}
		for _, z := range []float64{-1.5, 1.5} {
			m.box(side*2.52, .9, z, .1, .53, 1, trim)
		}
	}
	m.rod(p(2.4, 0, -3.41), p(2.4, 6.8, -3.41), .072, .029, 6, gunMetal)
	for _, y := range []float64{5.7, 6.38} {
		m.box(2.4, y, -3.41, 1.42, .05, .06, gunMetal)
	}
	for i := range 3 {
		m.ammoBox(-1.85, .35*float64(i), -3.55)
	}
	m.origin = p(2.45, 0, 2.3)
	m.bagWall(6.6, 5, 3)
	return m
}

// Two staggered rows share a buried footing. The rear teeth are higher
// and the casting seams and lifting eyes catch the light above the sand.
func dragonTeeth() mesh {
	var m mesh
	m.box(0, -.17, 0, 14, .23, 4, 0x67665b)
	for row := range 2 {
		for i := range 5 {
			x := float64(i-2)*2.8 + .41*float64(2*row-1)
			z := 1.15 - float64(row)*2.3
			h := 1.06 + float64(row)*.37
			concrete := shade(0x989586, .84+.06*float64((i*3+row)%5))
			m.taper(x, .04, z, 1.81, h, 1.65, .57, .53, -.16, concrete)
			m.taper(x, .04, z, 1.86, h*.31, 1.7, 1.48, 1.36, -.05, shade(concrete, .72))
			m.box(x, h+.04, z-.16, .55, .045, .51, shade(concrete, 1.13))
			for _, side := range sides {
				m.box(x+side*.083, h+.07, z-.16, .034, .115, .034, 0x504236)
			}
			m.box(x, h+.18, z-.16, .2, .031, .034, 0x504236)
		}
	}
	return m
}

// Three intersecting steel beams, with riveted plates across the joint.
func hedgehogs() mesh {
	var m mesh
	for i := range 4 {
		m.origin = p(float64(i)*3.5-5.25, 0, .27*float64(2*(i%2)-1))
		m.axis = sim.Forward(1.13 + .34*float64(i))
		for _, s := range sides {
			for _, z := range sides {
				m.rod(p(-.91*s, -.12, z*.094), p(.91*s, 1.79, z*.094), .084, .084, 4, 0x443d35)
			}
			m.rod(p(-.91*s, -.12, 0), p(.91*s, 1.79, 0), .088, .088, 4, 0x302e29)
			m.box(0, .63, s*.15, .49, .43, .053, 0x594638)
			for _, x := range sides {
				m.box(x*.17, .95, s*.18, .056, .055, .05, 0x87725d)
			}
		}
		m.rod(p(0, .53, -1.23), p(0, 1.17, 1.23), .153, .153, 4, 0x393631)
	}
	return m
}

// Tents and equipment are scenery. Keep each variant inside the footprint
// already reserved by camp parking and replacement placement.
var campModels = [...]string{"tent", "aid", "signals", "workshop", "supply", "outpost"}

func themedTent(kind string) mesh {
	m := commandTent()
	m.origin = point{}
	switch kind {
	case "aid":
		for _, z := range []float64{-3.06, 3.06} {
			m.box(0, 2.52, z, 1.4, 1.28, .05, 0xe6e1ca)
			m.box(0, 2.52, z, .35, 1.06, .08, 0xb63829)
			m.box(0, 2.52, z, 1.06, .35, .08, 0xb63829)
		}
		for i := range 2 {
			x := -3.2 + float64(i)*6.4
			m.box(x, .45, 0, 1.05, .14, 2.6, 0xbcae88)
			for _, sign := range sides {
				m.rod(p(x+sign*.5, .42, -1.7), p(x+sign*.5, .42, 1.7), .06, .06, 7, 0x51402c)
			}
		}
	case "signals":
		m.rod(p(-3, 0, 2), p(-3, 10, 2), .12, .04, 8, gunMetal)
		for i := range 4 {
			m.box(-3, 7+float64(i)*.78, 2, 2.8-float64(i)*.3, .06, .06, gunMetal)
		}
		for _, sign := range sides {
			m.rod(p(-3, 8.5, 2), p(sign*3, 0, -3), .015, .015, 4, 0x3e3930)
		}
	case "workshop":
		for i := range 4 {
			y := .21 + float64(i)*.4
			m.rod(p(-3.33, y-.19, 0), p(-3.33, y+.19, 0), .74, .74, 15, 0x292c24)
		}
		for _, sign := range sides {
			m.rod(p(3.2, 0, 2*sign), p(3.2, 3.6, 2*sign), .1, .1, 6, 0x56523d)
		}
		m.box(3.2, 3.6, 0, .25, .24, 4.4, 0x927744)
		m.rod(p(3.2, 3.6, 0), p(3.2, 1.3, 0), .04, .04, 5, gunMetal)
		m.box(3.2, 1.15, 0, 1, .6, 1.45, 0x45473c)
	case "supply":
		for i := range 6 {
			z := float64(i%3)*1.05 - 1
			y := float64(i/3) * 1.14
			m.rod(p(-3.25, y, z), p(-3.25, y+1.12, z), .46, .46, 12, 0x50583c)
			for _, h := range []float64{.22, .84} {
				m.rod(p(-3.25, y+h, z), p(-3.25, y+h+.06, z), .48, .48, 12, gunMetal)
			}
		}
		for i := range 9 {
			m.ammoBox(3.2, float64(i/3)*.37, float64(i%3)-1)
		}
	case "outpost":
		for _, sign := range sides {
			m.origin = p(3.15*sign, 0, -2.5)
			m.bagWall(1.7, 3, 4)
		}
	}
	return m
}
