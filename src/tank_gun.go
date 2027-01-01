package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

const recoilTravel = 22.

func (l tankLayout) telescope() mesh {
	var m mesh
	loop := func(r, z float64) []point {
		points := make([]point, 80)
		for i := range points {
			a := float64(i) * 2 * math.Pi / float64(len(points))
			points[i] = p(r*math.Cos(a), r*math.Sin(a), z)
		}
		return points
	}
	prev := loop(lensRadius, 0)
	for _, band := range []struct {
		r, z float64
		c    int
	}{
		{265, 1, 0xacc4a5}, {271, 11, 0x171c19}, {278, 16, 0x40473c}, {284, 17, 0x151713},
		{290, 18, l.trim}, {314, 18, 0x3c4036}, {318, 15, 0x93917c}, {327, 1, 0x171813},
		{335, -60, 0x2d312b}, {380, -96, l.paint}, {404, -115, 0x252823}, {3400, -264, 0x353931},
	} {
		next := loop(band.r, band.z)
		m.lip(prev, next, band.c)
		prev = next
	}
	for i := range 16 {
		a := (float64(i) + .5) * math.Pi / 8
		m.stud(302*math.Cos(a), 302*math.Sin(a), 21, 6)
	}
	// The sight sits between the two weapon mounts, inside the mantlet.
	for _, side := range sides {
		x := side * 563
		m.box(x, -438, -164, 460, 918, 130, shade(l.paint, .6))
		m.box(x, -386, -87, 420, 796, 45, l.paint)
		for i := range 5 {
			y := float64(i)*153 - 331
			m.box(x, y, -86, 421, 24, 52, shade(l.paint, .55))
			m.box(x, y+21, -54, 422, 6, 14, l.trim)
			for _, dx := range []float64{-163, -96, 96, 163} {
				m.stud(x+dx, y+12, -52, 8)
			}
		}
		m.rod(p(301*side, 316, 68), p(733*side, 316, 68), 32, 32, 12, 0x30332b)
		for j := range 4 {
			x := side * (341 + float64(j)*84)
			m.rod(p(x, 316, 68), p(x+side*22, 316, 68), 39, 39, 12, 0x686b55)
		}
	}
	// A cast support and a short splined shaft carry the traverse wheel.
	m.box(-405, -275, -13, 149, 157, 120, 0x353931)
	m.tube(-391, -117, 56, 120, 82, 103, l.paint)
	m.tube(-391, -117, 82, 38, 44, 68, 0x21241f)
	m.tube(-391, -117, 115, 39, 28, 30, l.trim)
	// The guards and recoil cylinders stay on the mantlet when the
	// breech runs back between them.
	for _, s := range sides {
		m.tube(420+77*s, 158, -67, 151, 34, 36, 0x92978d)
		m.tube(420+77*s, 158, -59, 15, 36, 36, 0x393e3d)
		m.tube(420+77*s, 158, -56, 4, 27, 28, 0x1b201d)
		y := s*204 + 13
		m.box(518, y-15, -40, 390, 30, 104, 0x393f3c)
		m.box(518, y-4, 13, 388, 8, 8, 0x939587)
		m.rod(p(353, y, -22), p(353, y, 65), 21, 19, 12, 0x999e92)
		m.rod(p(353, y, 65), p(378, y, 98), 17, 15, 12, 0xdcd9c5)
		m.rod(p(374, y, 96), p(740, y, 112), 15, 15, 12, 0xc3c2b1)
		m.tube(351, y, 75, 12, 12, 14, 0x333632)
		m.stud(351, y, 76, 8)
	}
	return m
}

func traverseWheel(trim int) mesh {
	var m mesh
	at := func(r, a float64) point { return p(r*math.Cos(a), r*math.Sin(a), 72) }
	for i := range 32 {
		a := float64(i) * math.Pi / 16
		m.rod(at(108, a), at(108, a+math.Pi/16), 10, 10, 8, 0x161a17)
		if i%8 == 0 {
			m.rod(at(18, a), at(108, a), 11, 7, 8, trim)
		}
	}
	m.tube(0, 0, 91, 10, 22, 25, 0x252921)
	m.tube(66, -85, 161, 96, 16, 11, 0x392c1f)
	m.tube(66, -85, 170, 11, 15, 16, trim)
	return m
}

// The coax shares the .30 receiver and belt with the roof models. Its
// fixed mount carries a firing solenoid, a buffer and a case chute.
func (l tankLayout) coaxMount() mesh {
	var m mesh
	m.browningReceiver(0x5d6363)
	m.tube(0, 0, 0, .13, .043, .039, 0x222825)
	m.tube(0, 0, .024, .053, .065, .069, 0x676f69)
	// Retaining straps on the cast mounting collar.
	for _, s := range sides {
		m.box(.076*s, -.08, .061, .026, .175, .058, 0x919382)
		m.tube(.076*s, .076, .092, .01, .012, .012, 0x363931)
		m.rod(p(.076*s, .076, .092), p(.076*s, .076, .102), .008, .008, 6, 0xa39e88)
	}
	// Short feed tray with a flared lip at the top of the ammunition box.
	m.box(.164, -.201, .094, .125, .163, .148, l.paint)
	m.box(.164, -.05, .094, .134, .016, .155, 0x272b23)
	m.box(.164, -.032, .094, .108, .008, .127, 0x171813)
	for _, x := range []float64{.118, .21} {
		m.box(x, -.197, .168, .013, .144, .012, 0x30372b)
		m.tube(x, -.071, .177, .009, .006, .007, l.trim)
	}
	m.box(0, -.074, .44, .118, .165, .029, 0x282e2a)
	m.box(0, -.069, .519, .111, .154, .032, 0x373c38)
	m.box(0, -.061, .533, .095, .134, .012, 0x666a5f)
	m.box(0, .083, .461, .076, .012, .104, 0x282e2d)
	m.box(0, .095, .491, .061, .006, .043, 0x8a8b7b)
	m.tube(0, .01, .552, .019, .042, .044, 0x202521)
	m.tube(0, .01, .604, .059, .03, .033, 0x64685e)
	m.tube(0, .01, .61, .009, .023, .025, 0x272b27)
	for _, side := range sides {
		for _, h := range []float64{-.049, .058} {
			m.rod(p(.036*side, h, .54), p(.036*side, h, .55), .007, .006, 6, 0xb2b399)
		}
		m.box(side*.052, -.092, .2, .018, .105, .173, 0x242822)
		m.box(side*.066, -.076, .22, .012, .056, .139, l.paint)
		for i := range 4 {
			z := .288 + .039*float64(i)
			m.rod(p(.046*side, .043, z), p(.053*side, .043, z), .005, .004, 8, 0x979983)
		}
	}
	m.box(0, -.117, .19, .139, .032, .17, l.paint)
	m.box(0, -.123, .191, .083, .01, .118, 0x111610)
	m.box(0, .077, .32, .052, .016, .185, 0x383c34)
	for i := range 7 {
		m.box(0, .093, .259+float64(i)*.02, .054, .005, .009, 0x77786a)
	}
	m.rod(p(.092, .036, .225), p(.092, .065, .331), .014, .016, 10, 0x282621)
	m.tube(.092, .065, .335, .009, .013, .013, 0x99977e)
	for i := range 5 {
		h := .012 * float64(i)
		m.tube(0, .01, .552+h, .005, .033, .033, 0x2a2e28)
	}
	// Braced mounting fork, cover latch and the trigger cable.
	m.box(.071, -.056, .228, .012, .029, .114, 0x888a72)
	for _, z := range []float64{.184, .27} {
		m.rod(p(.075, -.042, z), p(.085, -.042, z), .009, .008, 6, 0x373a35)
	}
	m.box(.02, .068, .456, .085, .025, .038, 0x252a26)
	m.tube(.027, .076, .491, .024, .009, .009, l.trim)
	path := []point{{0, -.055, .544}, {0, -.087, .582}, {.034, -.107, .583}, {.055, -.132, .562}, {.044, -.15, .496}, {-.03, -.18, .43}, {-.135, -.19, .406}}
	for i := 1; i < len(path); i++ {
		m.rod(path[i-1], path[i], .008, .008, 9, 0x171b18)
	}
	m.tube(0, -.055, .562, .02, .014, .014, l.trim)
	return m
}

// The upper and lower arms of the breech ring straddle the loading
// channel. Local -Z points down the bore, +X along the sliding block.
func breechRing() mesh {
	var m mesh
	const enamel, steel, shadow = 0xc3c2b1, 0x848887, 0x303433
	m.tube(0, 0, -49, 85, 87, 67, enamel)
	m.tube(0, 0, -62, 18, 83, 82, shadow)
	m.box(6, -91, -45, 192, 182, 30, steel)
	// Join the rectangular face to the chamber with a bevel, then
	// continue the bore into the casting so the case can enter it.
	ring := func(r, z float64) []point {
		loop := make([]point, 32)
		for i := range loop {
			sn, cs := math.Sincos(float64(i) * math.Pi / 16)
			d := r
			if r == 0 {
				d = min(90/math.Abs(cs), 62/math.Abs(sn))
			}
			loop[i] = p(d*cs, d*sn, z)
		}
		return loop
	}
	m.tube(0, 0, -29, 2, 36, 36, 0x070807)
	m.lip(ring(33, -30), ring(33, 0), 0x191b1a)
	m.lip(ring(33, 0), ring(36, 3), 0x656860)
	m.lip(ring(36, 3), ring(39, 3), 0xcdcbbf)
	m.lip(ring(39, 3), ring(42, 0), shadow)
	m.lip(ring(42, 0), ring(0, 0), 0x737777)
	// Meet the front of the casting without overlapping its side faces.
	m.lip(ring(0, 0), ring(0, -30), steel)
	for _, s := range sides {
		m.box(41*s, -13, 3, 11, 26, 6, shadow)
		m.box(38*s, -9, 6, 6, 18, 4, 0xb5b3a5)
		for _, y := range sides {
			m.tube(50*s, 31*y, 1, 3, 7, 7, 0x181b1a)
			m.rod(p(50*s, 31*y, 1), p(50*s, 31*y, 3), 5, 4, 6, steel)
		}
		// The wear line stands half a unit proud of the guide, leaving
		// half a unit of clearance on each side of the sliding wedge.
		m.box(8, 77*s-16, 8, 202, 32, 132, enamel)
		m.box(8, 59*s-3, 34, 196, 6, 70, steel)
		m.box(8, 56.5*s-1, 52, 194, 2, 11, 0xd5d3c7)
		m.box(8, 74*s-14, 75, 194, 28, 4, 0xa2a39b)
		m.box(8, 89*s-2, 75, 193, 4, 5, 0xe2dfcc)
		for _, x := range []float64{-75, 80} {
			m.tube(x, 76*s, 79, 3, 11, 12, 0x535553)
			m.tube(x, 76*s, 80, 2, 9, 10, 0x171b1b)
			m.rod(p(x, 76*s, 79), p(x, 76*s, 84), 7, 6, 6, 0x424745)
		}
		// Guide shoes on the exposed flank and the recoil piston ends.
		m.box(-91, 73*s-11, 0, 9, 22, 97, 0x777a76)
		m.rod(p(-94, 73*s, 19), p(-100, 73*s, 19), 10, 9, 10, shadow)
		m.rod(p(-100, 73*s, 19), p(-102, 73*s, 19), 6, 6, 6, enamel)
		m.tube(57*s, 112, -15, 140, 17, 18, 0xd4d3c8)
		m.box(57*s, 88, -21, 34, 27, 36, steel)
		m.tube(57*s, 112, -2, 16, 23, 24, shadow)
		m.tube(57*s, 112, 5, 7, 19, 20, steel)
		m.stud(57*s, 112, 7, 10)
	}
	// Curved clearance in the fixed rear bridge for the cartridge rim.
	edge := func(i int, back bool) point {
		a := math.Pi * (float64(i)/16 - .5)
		z := 76.
		if back {
			z = 63
		}
		return p(9+56*math.Cos(a), 56*math.Sin(a), z)
	}
	for i := range 16 {
		a, b := edge(i, false), edge(i+1, false)
		m.quad(a, p(109, a.y, a.z), p(109, b.y, b.z), b, enamel)
		m.quad(a, b, edge(i+1, true), edge(i, true), shade(steel, 1-a.y/105))
	}
	m.box(87, -60, 69, 44, 120, 12, steel)
	return m
}

func breechBlock() mesh {
	var m mesh
	// A solid wedge slides behind the bridge. Only the flush striker
	// bushing and the ends of its locking pins face the gunner.
	m.box(0, -55, 33, 158, 110, 50, 0x525a5c)
	m.box(0, -48, 59, 157, 96, 3, 0x717777)
	for _, s := range sides {
		m.box(0, 49*s-2, 59, 158, 4, 4, 0xb5b7ac)
		m.box(0, 40*s-1, 61, 158, 2, 1, 0x3a4141)
		m.box(-71, 29*s-6, 60, 15, 12, 3, 0x474e4c)
		m.tube(-54, 27*s, 61, 2, 6, 6, 0x303433)
		m.rod(p(-54, 27*s, 61), p(-54, 27*s, 62), 4, 4, 6, 0x929387)
	}
	m.tube(0, 0, 61, 2, 22, 23, 0x272d2e)
	m.tube(0, 0, 61.5, 1, 19, 20, 0xbcbeb5)
	m.tube(0, 0, 62, 1, 15, 16, 0x4c5352)
	m.tube(0, 0, 62.5, 1, 6, 7, 0x202323)
	return m
}

func (c *tankCab) buildGunner() {
	c.scope = studioModel(c.layout.telescope())
	c.handwheel = studioModel(traverseWheel(c.layout.trim))
	c.coax = studioModel(c.layout.coaxMount())
	c.breech = studioModel(breechRing())
	c.block = studioModel(breechBlock())

	var caseBody mesh
	caseBody.tube(0, 0, 0, 103, 31, 26, 0xe5ae52)
	caseBody.tube(0, 0, 4, 8, 35, 35, 0xf1c36a)
	caseBody.tube(0, 0, 4.5, 1, 32, 32, 0xad7636)
	caseBody.tube(0, 0, 5, 1, 30, 30, 0xecc268)
	caseBody.tube(0, 0, 5.5, 1, 15, 15, 0xc38946)
	caseBody.tube(0, 0, 6, 2, 12, 12, 0x725031)
	caseBody.tube(0, 0, 7, 2, 8, 8, 0xfad694)
	caseBody.tube(0, 0, -103, 2, 24, 24, 0x473b2b)
	c.brass = caseBody.upload()
	caseBody.tube(0, 0, -102, 36, 25, 23, 0x454d36)
	caseBody.tube(0, 0, -106, 8, 26, 26, 0xf8cf59)
	caseBody.tube(0, 0, -138, 46, 23, 4, 0x343d30)
	c.round = caseBody.upload()
}

// All motion follows the simulation reload timer, including after a seat
// change, a network correction or a saved game loaded mid-cycle.
type gunCycle struct {
	recoil, open, eject, load float64
}

func breechCycle(u *sim.Unit) gunCycle {
	var c gunCycle
	if u.Reload <= 0 {
		if u.Ammo == 0 {
			c.open, c.eject = 1, 1
		}
		return c
	}
	f := 1 - u.Reload/u.Gun().Delay
	c.recoil = smooth(f/.038) * (1 - smooth((f-.038)/.15))
	c.open = smooth((f - .07) / .10)
	c.eject = smooth((f - .17) / .25)
	if u.Ammo > 0 {
		c.load = smooth((f - .44) / .41)
		c.open *= 1 - smooth((f-.87)/.115)
	}
	return c
}

func (c *tankCab) gun(g gunCycle, traverse float64) {
	rl.DrawModelEx(c.handwheel, p(-391, -117, 65).vec(), p(0, 0, 1).vec(), float32(-traverse*6*180/math.Pi), p(.78, .78, .78).vec(), rl.White)
	rl.DrawModel(c.scope, rl.Vector3{}, 1, rl.White)
	rl.PushMatrix()
	defer rl.PopMatrix()
	rl.Translatef(414, 6, 0)
	rl.Scalef(1.36, 1.36, 1.36)
	rl.Translatef(0, 0, float32(g.recoil*49))
	rl.DrawModel(c.breech, rl.Vector3{}, 1, rl.White)
	rl.DrawModel(c.block, p(134*g.open, 0, 0).vec(), 1, rl.White)
	// Keep the spent primer visible as the block withdraws. The case
	// travels straight back until its mouth clears the rear bridge.
	if g.open > 0 && g.eject < 1 {
		t := g.eject
		fall := max(0, (t-.55)/.45)
		rl.DrawModelEx(c.brass, p(-74*fall, -270*fall*fall, 335*t-116*fall).vec(),
			p(1, 0, 0).vec(), float32(138*fall), p(1, 1, 1).vec(), rl.White)
	}
	if g.load > 0 && g.open > 0 {
		// Pivot around the nose, then drive the round along the bore.
		lift := 1 - smooth(g.load/.36)
		tilt := 1 - smooth((g.load-.24)/.28)
		ram := smooth((g.load - .38) / .62)
		rl.Translatef(0, float32(-180*lift), float32(89-273*ram))
		rl.Rotatef(float32(-29*tilt), 0, 1, 0)
		rl.Rotatef(float32(37*tilt), 1, 0, 0)
		rl.DrawModel(c.round, p(0, 0, 184).vec(), 1, rl.White)
	}
}

// Project both the glass and its housing from the same eye position, including
// recoil, driver movement and the pull away from a station.
type tankView struct {
	unit                     *sim.Unit
	gunner                   bool
	cycle                    gunCycle
	x, y, distance, shadeOut float64
}

func (s *scene) tankView(w *sim.World, o optics) tankView {
	if s.observing {
		return tankView{}
	}
	t, u, gunner := s.transition, w.Player(), o.gunner
	view := o.view
	pull, shift, shadeOut := 0., 0., 0.
	if t.active() {
		f := t.elapsed / t.duration
		if t.interior {
			// Withdraw from one eyepiece, duck across the bulkhead, then
			// lean into the other. The cut is hidden behind the housing.
			if f < .5 {
				gunner = t.gunner
			}
			pull = smooth(2 * min(f, 1-f))
			shift = 115 * pull
			if gunner {
				shift = -shift
			}
			shadeOut = smooth((pull - .72) / .28)
		} else {
			if t.open && f < .5 {
				return tankView{}
			}
			if f < .5 {
				u, view, gunner = t.source, t.view, t.gunner
			}
			span := .48
			if t.flight {
				span = .25
			}
			pull = -smooth(min(f, 1-f) / span)
			if pull <= -1 {
				return tankView{}
			}
		}
	}
	if view != sim.Main || u.HasDriver() {
		return tankView{}
	}
	g := breechCycle(u)
	x, y := shift, -135*max(0, pull)
	if !gunner {
		// Small seat movement gives foreground controls parallax without
		// disturbing the sight line or the compass.
		travel := (float64(w.Tick) + s.fraction) * sim.DT
		vibration := min(1, math.Abs(u.Speed)/12)
		x += 10*math.Sin(o.head.Yaw) - 3*s.cab.steering
		y += vibration * (1.6*math.Sin(travel*11) + .7*math.Sin(travel*27))
		y += 40 * (o.head.Pitch + .001)
	}
	distance := eyeDistance + pull*365
	if pull < 0 {
		distance = eyeDistance + pull*475
	}
	if gunner {
		distance += g.recoil * recoilTravel
	}
	return tankView{u, gunner, g, x, y, distance, shadeOut}
}

func (s *scene) drawTankInterior(w *sim.World, o optics, k bindings, view tankView) {
	if view.unit == nil {
		return
	}
	u, gunner := view.unit, view.gunner
	x, y, distance := view.x, view.y, view.distance
	c := &s.tank
	c.prepare(interiorFor(modelID(u)))
	fov := 2 * math.Atan(float64(rl.GetScreenHeight())/(2*float64(scale)*eyeDistance)) * 180 / math.Pi
	cam := rl.NewCamera3D(p(x, y, distance).vec(), p(x, y, 0).vec(), p(0, 1, 0).vec(), float32(fov), rl.CameraPerspective)
	rl.BeginTextureMode(c.frame)
	rl.ClearBackground(rl.Blank)
	rl.SetClipPlanes(20, 5000)
	rl.BeginMode3D(cam)
	if gunner {
		c.gun(view.cycle, sim.Delta(u.Aim, u.Yaw))
		s.drawCoax(w, u)
	} else {
		c.driver(u)
	}
	rl.EndMode3D()
	if !s.transition.flight {
		// Keep the labels and lamps on the panel as the eye moves away.
		zoom := eyeDistance / distance
		rl.BeginMode2D(rl.Camera2D{Target: xy(640, 360), Offset: xy(640-x*zoom, 360+y*zoom), Zoom: float32(zoom)})
		o.gunner = gunner
		o.tankInstruments(w, k)
		rl.EndMode2D()
	}
	if !gunner {
		// The steering levers pass in front of the instrument panel.
		rl.BeginMode3D(cam)
		c.drawControls(s.cab.steering)
		rl.EndMode3D()
	}
	rl.SetClipPlanes(.075, 2800)
	rl.EndTextureMode()
	daylight := toneOf(0x909dbf).mix(toneOf(0xffffff), w.Daylight())
	src := rl.NewRectangle(0, 0, float32(c.frame.Texture.Width), -float32(c.frame.Texture.Height))
	rl.DrawTextureRec(c.frame.Texture, src, rl.Vector2{}, rgb(daylight.tint(0xffffff)))
	if view.shadeOut > 0 {
		panel(-1500, -1200, 4400, 3200, 0x0d0f0b, uint8(255*view.shadeOut))
	}
}

// Reuse the .30 receiver and its feed path. Belt shots come from the coax
// station so a burst on the roof cannot eject cases inside the turret.
func (s *scene) drawCoax(w *sim.World, u *sim.Unit) {
	if !u.HasCoax() {
		return
	}
	belt := u.Belts[sim.Main]
	age := func(shot int) float64 {
		if shot == 0 {
			return 1
		}
		return max(0, (float64(w.Tick-shot)+s.fraction)*sim.DT)
	}
	elapsed := age(belt.Shots[0])
	kick := mountRecoil(elapsed) * .4
	rl.PushMatrix()
	defer rl.PopMatrix()
	// Both receivers run parallel to the sight along local -Z.
	rl.Translatef(-437, 36, -91)
	rl.Scalef(500, 500, 500)
	rl.DrawModel(s.tank.coax, p(0, 0, kick).vec(), 1, rl.White)
	for i := range min(11, u.BeltCapacity()-belt.Used) {
		x, y, roll := lightBelt(float64(i) - min(1, elapsed/.085))
		rl.DrawModelEx(s.station.round[1], p(-x, y, .11+kick).vec(), p(0, 0, 1).vec(), float32(-roll*180/math.Pi), p(1, 1, 1).vec(), rl.White)
	}
	for _, shot := range belt.Shots {
		t := age(shot)
		if t < .44 {
			rl.DrawModelEx(s.station.brass[1], p(.03+.14*t, -.13-.49*t-4.9*t*t, .19+.95*t).vec(), p(.6, 1, 0).vec(), float32(1860*t), p(1, 1, 1).vec(), rl.White)
		}
	}
}
