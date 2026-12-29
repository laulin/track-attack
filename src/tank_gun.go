package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

const lensRadius = 262.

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
	for _, s := range sides {
		m.box(502, 212*s-22, -47, 390, 44, 140, 0x252a26)
		m.box(502, 212*s-6, 32, 390, 12, 24, 0x969586)
		for i := range 4 {
			m.stud(344+float64(i)*81, s*212, 44, 9)
		}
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
	m.browningReceiver(0x505652)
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

func (c *tankCab) buildGunner() {
	c.scope = studioModel(c.layout.telescope())
	c.handwheel = studioModel(traverseWheel(c.layout.trim))
	c.coax = studioModel(c.layout.coaxMount())
	var cradle, block, caseBody mesh
	// Recoil slide and breech ring. Leave the sides of the casting visible
	// behind the machined ways, even with the block fully closed.
	cradle.taper(0, -111, -121, 205, 207, 211, 182, 204, 3, c.layout.paint)
	cradle.box(0, -103, -29, 186, 198, 49, 0x333832)
	cradle.box(0, -89, -14, 162, 177, 24, 0x575d53)
	cradle.tube(0, 0, 0, 21, 62, 64, 0xa5a697)
	cradle.tube(0, 0, 1, 2, 52, 53, 0x464941)
	cradle.tube(0, 0, 2, 2, 42, 45, 0x171b18)
	cradle.tube(0, 0, 3, 2, 36, 37, 0x080a09)
	for _, s := range sides {
		// Recoil cylinders, retaining bands and exposed piston ends.
		x := 57 * s
		cradle.tube(x, 105, -14, 218, 25, 24, 0x484f43)
		for _, z := range []float64{-194, -84, -21} {
			cradle.tube(x, 105, z, 13, 28, 28, 0x242a25)
			cradle.tube(x, 105, z+2, 5, 26, 28, 0x909284)
		}
		cradle.tube(x, 105, 4, 22, 17, 17, 0xc3c3b4)
		cradle.tube(x, 105, 11, 8, 13, 15, 0x45473c)
		cradle.stud(x, 105, 12, 7)
		cradle.box(81*s, -111, -4, 30, 209, 46, 0x454b43)
		cradle.box(81*s, -108, 20, 24, 201, 8, 0x777c70)
		cradle.box(67*s, -113, 14, 7, 206, 27, 0xb4b1a2)
		cradle.box(93*s, -110, 15, 4, 204, 16, 0x282d27)
		for i := range 5 {
			cradle.stud(s*82, float64(i)*43-97, 25, 5)
		}
		cradle.box(s*84, -123, 15, 38, 11, 38, 0x232820)
	}
	// Vertical sliding wedge, removable firing pin and cam lever.
	block.box(0, -74, 15, 126, 150, 22, 0x878b7f)
	block.box(0, -67, 27, 117, 131, 8, 0x4c534c)
	block.box(0, 51, 33, 116, 7, 5, 0xa7a695)
	block.box(0, -64, 33, 116, 8, 5, 0x2d332c)
	for _, s := range sides {
		block.box(54*s, -55, 34, 6, 105, 5, 0x74796d)
		for _, v := range sides {
			block.stud(42*s, 43*v, 35, 5)
		}
	}
	block.tube(0, 0, 39, 9, 36, 38, 0x242922)
	block.tube(0, 0, 43, 6, 30, 32, 0xc0bcab)
	block.tube(0, 0, 52, 10, 23, 26, 0x565c55)
	block.rod(p(0, 0, 48), p(0, 0, 58), 13, 12, 6, 0x2a2d26)
	block.rod(p(0, 0, 55), p(40, 35, 68), 9, 7, 8, 0xbbb69d)
	block.rod(p(40, 35, 68), p(45, 59, 81), 7, 8, 9, 0x827d62)
	block.tube(45, 59, 110, 35, 11, 13, 0x33281e)
	block.tube(45, 59, 113, 5, 10, 12, 0x8e794e)
	c.breech, c.block = studioModel(cradle), studioModel(block)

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
	if u.Ammo == 0 {
		c.open = 1
	}
	if u.Reload <= 0 {
		return c
	}
	f := 1 - u.Reload/u.Gun().Delay
	c.recoil = smooth(f/.038) * (1 - smooth((f-.038)/.15))
	c.open = smooth((f - .06) / .09)
	c.eject = smooth((f - .15) / .25)
	if u.Ammo > 0 {
		c.load = smooth((f - .44) / .43)
		c.open *= 1 - smooth((f-.87)/.13)
	}
	return c
}

func (c *tankCab) gun(g gunCycle, traverse float64) {
	rl.DrawModelEx(c.handwheel, p(-391, -117, 65).vec(), p(0, 0, 1).vec(), float32(-traverse*6*180/math.Pi), p(.78, .78, .78).vec(), rl.White)
	rl.DrawModel(c.scope, rl.Vector3{}, 1, rl.White)
	rl.PushMatrix()
	applyRecoilSlide(g)
	rl.DrawModel(c.breech, rl.Vector3{}, 1, rl.White)
	rl.DrawModel(c.block, p(0, -150*g.open, 0).vec(), 1, rl.White)
	rl.PopMatrix()
}

func applyRecoilSlide(g gunCycle) {
	rl.Translatef(440, -4, 6)
	rl.Rotatef(-23, 0, 1, 0)
	rl.Scalef(1.63, 1.63, 1.63)
	rl.Translatef(0, 0, float32(g.recoil*49))
}

func (c *tankCab) ammunition(g gunCycle) {
	rl.PushMatrix()
	defer rl.PopMatrix()
	applyRecoilSlide(g)
	if g.open > 0 && (g.recoil > 0 || g.eject > 0) && g.eject < 1 {
		t := g.eject
		rl.DrawModelEx(c.brass, p(12*t, 60*t-359*t*t, 215*t-.5).vec(), p(1, 0, 0).vec(), float32(175*t*t), p(1, 1, 1).vec(), rl.White)
	}
	if g.load > 0 && g.open > 0 {
		// Guide the nose up to the chamber, pivot the base into line,
		// then seat the round before the block slides over the primer.
		lift := 1 - smooth(g.load/.35)
		tilt := 48 * (1 - smooth((g.load-.2)/.28))
		ram := smooth((g.load - .48) / .52)
		rl.Translatef(0, float32(-238*lift), float32(6-190.5*ram))
		rl.Rotatef(float32(tilt), 1, 0, 0)
		rl.DrawModel(c.round, p(0, 0, 184).vec(), 1, rl.White)
	}
}

func (s *scene) drawTankInterior(w *sim.World, o optics, k bindings) {
	if s.observing {
		return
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
				return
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
				return
			}
		}
	}
	if view != sim.Main || u.HasDriver() {
		return
	}
	c := &s.tank
	c.prepare(interiorFor(modelID(u)))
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
		distance += g.recoil * 22
	}
	fov := 2 * math.Atan(float64(rl.GetScreenHeight())/(2*float64(scale)*eyeDistance)) * 180 / math.Pi
	cam := rl.NewCamera3D(p(x, y, distance).vec(), p(x, y, 0).vec(), p(0, 1, 0).vec(), float32(fov), rl.CameraPerspective)
	rl.BeginTextureMode(c.frame)
	rl.ClearBackground(rl.Blank)
	rl.SetClipPlanes(20, 5000)
	rl.BeginMode3D(cam)
	if gunner {
		c.gun(g, sim.Delta(u.Aim, u.Yaw))
		s.drawCoax(w, u)
	} else {
		c.driver(u)
	}
	rl.EndMode3D()
	if !t.flight {
		// Keep the labels and lamps on the panel as the eye moves away.
		zoom := eyeDistance / distance
		rl.BeginMode2D(rl.Camera2D{Target: xy(640, 360), Offset: xy(640-x*zoom, 360+y*zoom), Zoom: float32(zoom)})
		o.gunner = gunner
		o.tankInstruments(w, k)
		rl.EndMode2D()
	}
	// Foreground objects pass in front of panel labels and use the same
	// depth buffer as the rest of the compartment.
	rl.BeginMode3D(cam)
	if gunner {
		c.ammunition(g)
	} else {
		c.drawControls(s.cab.steering)
	}
	rl.EndMode3D()
	rl.SetClipPlanes(.075, 2800)
	rl.EndTextureMode()
	daylight := toneOf(0x909dbf).mix(toneOf(0xffffff), w.Daylight())
	src := rl.NewRectangle(0, 0, float32(c.frame.Texture.Width), -float32(c.frame.Texture.Height))
	rl.DrawTextureRec(c.frame.Texture, src, rl.Vector2{}, rgb(daylight.tint(0xffffff)))
	if shadeOut > 0 {
		panel(-1500, -1200, 4400, 3200, 0x0d0f0b, uint8(255*shadeOut))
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
	rl.Translatef(-483, 9, -12)
	rl.Rotatef(23, 0, 1, 0)
	rl.Rotatef(-16, 1, 0, 0)
	rl.Scalef(610, 610, 610)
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
