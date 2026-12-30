package main

import (
	"math"
	"testing"
	"trackattack/src/sim"
)

func TestPeriscopeSweep(t *testing.T) {
	w := sim.Mission(0, 1)
	u := w.Player()
	u.Yaw, u.Aim = math.Pi-.01, math.Pi-.4
	var o optics
	o.reset(u)
	original := u.Bore(sim.Main)
	o.moveHead(100, -20)
	if math.Abs(o.head.Yaw-100*mouseSensitivity) > 1e-9 || math.Abs(o.head.Pitch-(-.001+20*mouseSensitivity)) > 1e-9 || o.direction(u).Yaw >= 0 {
		t.Fatal("periscope did not follow the mouse immediately across north", o.head)
	}
	stopped := o.head
	o.advance(.05)
	o.advance(1)
	if o.head != stopped {
		t.Fatal("periscope kept moving after the mouse stopped", o.head)
	}
	o.moveHead(10000, -10000)
	if o.head.Yaw != o.scanLimit || o.head.Pitch != .12 || o.magnification() != 1 {
		t.Fatal("periscope missed its stops", o.head)
	}
	o.moveHead(-1, 1)
	if o.head.Yaw >= o.scanLimit || o.head.Pitch >= .12 {
		t.Fatal("periscope did not reverse immediately at the stops", o.head)
	}
	in := o.weaponInput(u, 0, 0, true)
	if !in.Periscope || in.Sight == nil || *in.Sight != o.direction(u) || in.Fire || in.MG {
		t.Fatal("driver input should only observe")
	}
	w.Step(in)
	if u.Bore(sim.Main) != original || u.Reload != 0 || u.Belts[0].Used != 0 {
		t.Fatal("scanning changed the weapon")
	}
	offset := sim.Delta(u.Aim, u.Yaw)
	w.Step(o.weaponInput(u, 0, 1, false))
	if u.Yaw == math.Pi-.01 || math.Abs(sim.Delta(u.Aim, u.Yaw)-offset) > 1e-8 ||
		math.Abs(sim.Delta(o.direction(u).Yaw, u.Yaw)-o.head.Yaw) > 1e-8 {
		t.Fatal("turret or periscope drifted during a hull turn")
	}
	o.center(u)
	if o.head != (sim.Sight{Pitch: -.001}) {
		t.Fatal("failed to center periscope")
	}
}

func TestTankStations(t *testing.T) {
	g := game{w: sim.Mission(0, 1), sc: &scene{}}
	u := g.w.Player()
	u.Aim = .71
	g.reset(u)
	g.moveHead(-260, 30)
	g.advance(.8)
	driver := g.direction(u)
	g.switchInterior()
	tr := &g.sc.transition
	if !tr.interior || tr.from.yaw != driver.Yaw || g.direction(u) != u.Bore(sim.Main) {
		t.Fatal("transition did not join the two independent sights")
	}
	tr.advance(.5)
	mid := g.sc.viewpoint(g.w, g.w.Active, g.optics)
	if !tr.active() || mid.yaw <= driver.Yaw || mid.yaw >= u.Aim {
		t.Fatal("station change jumped", mid)
	}
	tr.advance(.5)
	if tr.active() {
		t.Fatal("station change took over a second")
	}
	g.move(90, 5, 12)
	g.advance(1)
	if math.Abs(g.magnification()-8) > .001 || g.look == u.Bore(sim.Main) || g.direction(u) != u.Bore(sim.Main) {
		t.Fatal("sight ran ahead of the traversing gun")
	}
	g.w.Step(g.weaponInput(u, 0, 0, false))
	if u.Aim <= .71 || u.Aim >= g.look.Yaw || g.direction(u) != u.Bore(sim.Main) {
		t.Fatal("sight lost the moving bore")
	}
	g.post(u, sim.Glasses)
	g.post(u, sim.Main)
	if !g.gunner || g.look != u.Bore(sim.Main) {
		t.Fatal("binoculars changed the gunner station")
	}
	g.switchPost()
	tr.advance(.4)
	if g.view != sim.Mounted || g.magnification() != 1 || g.direction(u) != u.Mount {
		t.Fatal("roof view inherited the telescope")
	}
	g.switchPost()
	tr.advance(.4)
	g.switchInterior()
	if tr.duration != 1 || !tr.gunner || !g.tankDriver() || g.direction(u) != driver || g.magnification() != 1 {
		t.Fatal("driver did not regain the original periscope")
	}
	if bearingDegrees(-math.Pi/2) != 270 || bearingDegrees(2*math.Pi-.001) != 0 {
		t.Fatal("wrong compass wrap")
	}
}

func TestTurretDestination(t *testing.T) {
	const focal, limit = 690., lensRadius - 23
	const degree = math.Pi / 180
	w := sim.Mission(0, 1)
	u := w.Player()
	u.Aim = -degree
	o := optics{gunner: true, look: sim.Sight{Yaw: degree, Pitch: .01}}
	x, y, outside := sightOffset(u.Bore(sim.Main), o.look, focal, limit)
	if outside || x < 23 || x > 25 || y >= 0 {
		t.Fatal("expected a short right turn across north", x, y)
	}
	w.Step(o.weaponInput(u, 0, 0, false))
	next, _, _ := sightOffset(u.Bore(sim.Main), o.look, focal, limit)
	if next <= 0 || next >= x {
		t.Fatal("marker should approach the center as the turret turns", next)
	}
	for range 5 {
		w.Step(o.weaponInput(u, 0, 0, false))
	}
	x, y, outside = sightOffset(u.Bore(sim.Main), o.look, focal, limit)
	if outside || math.Hypot(x, y) > 1e-8 {
		t.Fatal("turret did not stop on the marker", x, y)
	}
	for _, yaw := range []float64{-3, -1.2, 1.2, 3} {
		goal := sim.Sight{Yaw: yaw, Pitch: .03}
		x, y, outside := sightOffset(u.Bore(sim.Main), goal, focal, limit)
		if !outside || x*yaw <= 0 || math.Abs(math.Hypot(x, y)-limit) > 1e-8 {
			t.Fatal("arrow does not indicate the shortest turn along the rim", yaw, x, y)
		}
	}
}

func TestTankSightElevation(t *testing.T) {
	w := sim.Mission(0, 1)
	bore := w.Player().Bore(sim.Main)
	_, gun := w.SightReadout(bore, sim.Main, false)
	_, coax := w.SightReadout(bore, sim.Main, true)
	const limit = lensRadius - 23
	x, y, outside := sightOffset(bore, gun, 690, limit)
	_, zoom, clipped := sightOffset(bore, gun, 8*690, limit)
	_, mg, _ := sightOffset(bore, coax, 690, limit)
	if outside || clipped || x != 0 || y >= mg || mg >= 0 || math.Abs(zoom-8*y) > 1e-8 {
		t.Fatal("elevation should match the weapon and zoom on the training target", x, y, zoom, mg)
	}
}

func TestGunSightEdge(t *testing.T) {
	const focal = 690.
	u := &sim.Unit{Type: sim.Sherman, Ammo: 1}
	for _, reload := range []float64{0, .962 * u.Gun().Delay} {
		u.Reload = reload
		radius := sightRadius(u)
		for _, distance := range []float64{0, 192, radius * lensEdge, radius * .9} {
			goal := sim.Sight{Yaw: math.Atan(distance / focal)}
			x, y, clipped := sightOffset(sim.Sight{}, goal, focal, radius-markerInset)
			if clipped || y != 0 || distance <= 192 && math.Abs(x-distance) > 1e-8 {
				t.Fatal("distortion reached the graduated field", distance, x, y)
			}
			// Project the marker back to the world sample used by the lens.
			edge := max(0, x/radius-lensEdge)
			if math.Abs(x+radius*edge*edge-distance) > 1e-8 {
				t.Fatal("aim marker drifted off its target", distance, x)
			}
		}
	}
}

func TestTankWeaponCycle(t *testing.T) {
	g := game{w: sim.Mission(0, 1), sc: &scene{}}
	u := g.w.Player()
	g.reset(u)
	g.switchInterior()
	g.sc.transition.advance(1)
	for i := range 3 {
		if g.coax || g.w.SelectedRound() != i {
			t.Fatalf("missing round %d", i)
		}
		g.cycleWeapon()
	}
	in := g.weaponInput(u, 0, 0, true)
	if !g.coax || !in.MG || in.Fire {
		t.Fatal("coax trigger fired the wrong gun")
	}
	g.w.Step(in)
	if u.Ammo != sim.FullAmmo || u.Reload != 0 || u.Belts[0].Used != 1 {
		t.Fatal("coax used a shell")
	}
	g.post(u, sim.Mounted)
	if in := g.weaponInput(u, 0, 0, true); !in.Fire || in.MG {
		t.Fatal("roof weapon lost its trigger")
	}
	g.post(u, sim.Main)
	g.cycleWeapon()
	g.w.Step(g.weaponInput(u, 0, 0, true))
	if g.coax || g.w.SelectedRound() != 0 || u.Ammo != sim.FullAmmo-1 || u.Reload <= 0 || u.Belts[0].Used != 1 {
		t.Fatal("failed to return to AP")
	}
	for _, role := range []string{"AVRE", "M8"} {
		u.Role = role
		g.reset(u)
		g.cycleWeapon()
		if g.coax != u.HasCoax() || g.w.SelectedRound() != 1 {
			t.Fatal("invalid HE-only selection", role)
		}
		g.cycleWeapon()
		if g.coax || g.w.SelectedRound() != 1 {
			t.Fatal("did not return to HE", role)
		}
	}
}

func TestTankReloadAnimation(t *testing.T) {
	u := &sim.Unit{Type: sim.Sherman, Ammo: 1}
	at := func(f float64) gunCycle { u.Reload = (1 - f) * u.Gun().Delay; return breechCycle(u) }
	if at(.04).recoil < .95 || at(.04).open != 0 || at(.25).open != 1 || at(.25).eject <= 0 || at(.25).load != 0 {
		t.Fatal("breech should unlock after recoil and eject the case first")
	}
	if at(.65).load <= 0 || at(.65).eject != 1 || at(.65).open != 1 || at(.95).open >= 1 || at(1) != (gunCycle{}) {
		t.Fatal("round must enter the open breech before the block closes")
	}
	for i := range 100 {
		g := at(float64(i) / 100)
		if (g.eject > 0 && g.eject < 1 || g.load > 0 && g.load < 1) && g.open != 1 {
			t.Fatal("block obstructs a moving cartridge", i, g)
		}
		if g.load > 0 && g.eject != 1 {
			t.Fatal("new round arrived before ejection", i, g)
		}
	}
	u.Ammo = 0
	if at(.65).load != 0 || at(1) != (gunCycle{open: 1, eject: 1}) {
		t.Fatal("empty breech should stay open and clear after the last shot")
	}
}

func TestCockpitSurfaceClearance(t *testing.T) {
	// Sample the horizontal faces where differently painted parts overlap.
	// Two colours at the same height can alternate as the camera moves.
	panel := interiorFor(vehicleID{sim.Stuart, "AC"}).dashboardModel()
	breech := breechRing()
	for _, sample := range []struct {
		name string
		m    mesh
		x, z float32
	}{
		{"left ledge", panel, -640, 4},
		{"right ledge", panel, 640, 4},
		{"wear line", breech, -80, 52},
		{"guide shoe", breech, -92, 24},
	} {
		colors := map[float32][3]byte{}
		for i := 0; i < len(sample.m.xyz); i += 9 {
			v := sample.m.xyz[i : i+9]
			if v[1] != v[4] || v[1] != v[7] {
				continue
			}
			// Each horizontal box face consists of two triangles.
			if sample.x <= min(v[0], v[3], v[6]) || sample.x >= max(v[0], v[3], v[6]) ||
				sample.z <= min(v[2], v[5], v[8]) || sample.z >= max(v[2], v[5], v[8]) {
				continue
			}
			color := [3]byte(sample.m.rgba[i/3*4:])
			if other, ok := colors[v[1]]; ok && color != other {
				t.Errorf("%s has overlapping faces at y=%g", sample.name, v[1])
			}
			colors[v[1]] = color
		}
		if len(colors) < 2 {
			t.Errorf("%s sample missed the overlapping parts", sample.name)
		}
	}
}

func TestTankTillerClearance(t *testing.T) {
	// Check the projected grip and shaft against both panel edges, including
	// the parallax from looking to either side while steering at full lock.
	for _, role := range []string{"M4", "CHURCHILL"} {
		vertices := interiorFor(vehicleID{sim.Sherman, role}).tiller().xyz
		for _, steer := range []float64{-1.35, 0, 1.35} {
			for _, side := range sides {
				at, angle := tillerPose(side, steer)
				sn, cs := math.Sincos(angle)
				for i := 0; i < len(vertices); i += 3 {
					x := at.x + float64(vertices[i])
					z := at.z + sn*float64(vertices[i+1]) + cs*float64(vertices[i+2])
					for _, eye := range []float64{-14, 14} {
						offset := side * (eye + (x-eye)*eyeDistance/(eyeDistance-z))
						if offset <= tillerInner+3 || offset >= tillerOuter-3 {
							t.Fatalf("%s tiller overlaps an instrument at steering %.2f (offset %.1f)", role, steer, offset)
						}
					}
				}
			}
		}
	}
}

func TestTankChassisLayouts(t *testing.T) {
	sherman := interiorFor(vehicleID{sim.Sherman, "M4"})
	stuart := interiorFor(vehicleID{sim.Stuart, ""})
	churchill := interiorFor(vehicleID{sim.Sherman, "CHURCHILL"})
	if sherman.width == stuart.width || churchill.height == sherman.height || !churchill.british || len(stuart.dials()) != 3 {
		t.Fatal("missing chassis-specific controls")
	}
	for _, l := range []tankLayout{sherman, stuart, churchill, interiorFor(vehicleID{sim.Stuart, "AC"})} {
		if l.arc <= 0 || l.arc >= 90 {
			t.Fatal("invalid driver arc", l.arc)
		}
		for _, m := range []mesh{l.dashboardModel(), l.telescope(), l.coaxMount()} {
			if len(m.xyz) == 0 || len(m.xyz)*4 != len(m.rgba)*3 {
				t.Fatal("invalid cockpit mesh")
			}
			for _, x := range m.xyz {
				if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
					t.Fatal("invalid cockpit coordinate")
				}
			}
		}
	}
}
