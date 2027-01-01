package main

import (
	"math"
	"testing"
	"trackattack/src/sim"
)

func TestLensStations(t *testing.T) {
	w := sim.Mission(0, 1)
	u := w.Player()
	s := scene{}
	var o optics
	o.reset(u)
	window := func() lensWindow { return s.lensWindow(u, o, s.tankView(w, o)) }

	layout := interiorFor(modelID(u))
	if v := window(); v.kind != driverLens || v.width != layout.width || v.height != layout.height || v.bevel != layout.bevel || v.y != 34 {
		t.Fatal("periscope does not fit the driver's port", v)
	}
	o.moveHead(180, 15)
	if v := window(); v.x == 0 || v.y == 34 {
		t.Fatal("glass did not move with the housing", v)
	}
	o.gunner = true
	u.Reload = .96 * u.Gun().Delay
	gun := window()
	if gun.kind != gunLens || gun.width >= lensRadius || math.Abs(gun.width-sightRadius(u)) > 1e-8 {
		t.Fatal("gun sight does not follow recoil", gun)
	}
	o.zoom[sim.Main] = 3
	if window() != gun {
		t.Fatal("zoom moved the gun sight glass")
	}
	u.Scope = true
	if window().kind != 0 {
		t.Fatal("broken sight should use the damage overlay")
	}
	o.post(u, sim.Glasses)
	binoculars := window()
	o.zoom[sim.Glasses] = 1
	o.look.Yaw += .5
	if binoculars.kind != binocularLens || window() != binoculars {
		t.Fatal("binoculars should keep their own fixed lenses")
	}
	s.observing = true
	if window().kind != 0 {
		t.Fatal("observer inherited the player's optics")
	}
	s.observing = false
	o.post(u, sim.Mounted)
	goggles := window()
	o.iron = 1
	if goggles.kind != commanderGoggles || window() != goggles {
		t.Fatal("the commander's goggles should stay fixed while aiming, even with a damaged sight")
	}
	s.observing = true
	if window().kind != 0 {
		t.Fatal("observer inherited the commander's goggles")
	}
	s.observing = false
	u.Scope = false
	for _, vehicle := range []sim.Vehicle{sim.Jeep, sim.HalfTrack} {
		u.Type = vehicle
		o.reset(u)
		if window().kind != 0 {
			t.Fatal("windshield received periscope effects", vehicle)
		}
		o.post(u, sim.Mounted)
		if window().kind != 0 {
			t.Fatal("non-tank gunner inherited the commander's goggles", vehicle)
		}
	}
}

func TestLensStationChange(t *testing.T) {
	g := game{w: sim.Mission(0, 1), sc: &scene{}}
	g.reset(g.w.Player())
	g.switchInterior()
	for _, kind := range []int{driverLens, gunLens} {
		g.sc.transition.advance(.25)
		view := g.sc.tankView(g.w, g.optics)
		lens := g.sc.lensWindow(g.w.Player(), g.optics, view)
		if lens.kind != kind || lens.x == 0 || math.Abs(lens.x+view.x*eyeDistance/view.distance) > 1e-8 {
			t.Fatalf("glass detached from the moving housing: %+v", lens)
		}
		g.sc.transition.advance(.25)
	}
}

func TestGlareProjection(t *testing.T) {
	v := viewpoint{fov: 90}
	if got := v.glareSource(tone{1, .5, -2}, 2, .02, .8); got != [4]float32{.625, .625, .01, .8} {
		t.Fatal("glare does not align with the sky texture", got)
	}
	for _, dir := range []tone{{0, 0, 1}, {1, 0, 0}, {3, 0, -1}, {0, -2, -1}} {
		if got := v.glareSource(dir, 2, .02, 1); got[3] != 0 {
			t.Fatal("off-screen light cast glare", dir, got)
		}
	}
	v.yaw, v.pitch = 1.2, .35
	dir := skyDirection(v.yaw, v.pitch)
	wide := v.glareSource(dir, 1.6, .02, 1)
	v.fov = 30
	zoom := v.glareSource(dir, 1.6, .02, 1)
	if math.Abs(float64(zoom[0])-.5) > 1e-6 || math.Abs(float64(zoom[1])-.5) > 1e-6 || zoom[2] <= wide[2] {
		t.Fatal("zoom lost the light on the optical axis", wide, zoom)
	}
}

func TestBrettevilleFlareGlare(t *testing.T) {
	w := sim.Deploy(9, 1, sim.Campaign, 0, nil)
	v := viewpoint{pos: w.Player().Pos, height: 3.6, fov: 78}
	w.Tick = 90
	a := conditions(w, v.pos)
	f := a.flare
	v.yaw = math.Atan2(float64(f[0]), -float64(f[2]))
	v.pitch = math.Atan2(float64(f[1])-v.height, math.Hypot(float64(f[0]), float64(f[2])))
	sun, _, peak := v.skyGlare(a, 16./9)
	if sun[3] != 0 || peak[3] != 1 || math.Abs(float64(peak[0])-.5) > 1e-6 || math.Abs(float64(peak[1])-.5) > 1e-6 {
		t.Fatal("night flare is not centered over the illuminated site", sun, peak)
	}
	w.Tick = 300
	_, _, fading := v.skyGlare(conditions(w, v.pos), 16./9)
	w.Tick = 360
	_, _, expired := v.skyGlare(conditions(w, v.pos), 16./9)
	if fading[1] >= peak[1] || fading[3] <= 0 || fading[3] >= peak[3] || expired[3] != 0 {
		t.Fatal("glare should descend and fade with the flare", peak, fading, expired)
	}
}
