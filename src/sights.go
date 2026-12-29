package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

type optics struct {
	view, previous         int
	look                   sim.Sight
	halfTrack              bool
	head                   sim.Sight  // driver's angles relative to the chassis
	zoom, target           [3]float64 // logarithmic magnification by station
	coax, gunner, ironHeld bool
	scan                   sim.Sight // Desired periscope angles, relative to the hull.
	scanLimit              float64
	mortar                 bool
	iron                   float64
	hitTime                float64
}

func (o *optics) reset(u *sim.Unit) {
	*o = optics{look: u.Bore(sim.Main), mortar: u.Role == "M21", halfTrack: u.Type == sim.HalfTrack}
	if o.mortar {
		o.zoom[sim.Mounted], o.target[sim.Mounted] = 1, 1
	}
	if !u.HasDriver() {
		o.scanLimit = interiorFor(modelID(u)).arc * math.Pi / 180
		o.zoom[sim.Main], o.target[sim.Main] = 1, 1
	}
	o.center(u)
}

func (o *optics) center(u *sim.Unit) {
	if o.tankDriver() {
		o.scan = sim.Sight{Pitch: -.001}
		o.head = o.scan
		return
	}
	if u.HasDriver() && o.view == sim.Main {
		o.head = sim.Sight{Pitch: u.Bore(sim.Main).Pitch}
		return
	}
	o.look = sim.Sight{Yaw: u.Yaw, Pitch: -.01}
}

// Clamp before wrapping the world bearing. Even a fast mouse sweep must
// stop at the driver's shoulder without jumping to the opposite side.
func (o *optics) turnHead(yaw, pitch float64) {
	const degree = math.Pi / 180
	limit := 85 * degree
	if o.halfTrack {
		limit = math.Pi
	}
	o.head.Yaw = max(-limit, min(limit, yaw))
	o.head.Pitch = max(-35*degree, min(40*degree, pitch))
}

func (o *optics) moveHead(dx, dy float64) {
	if o.tankDriver() {
		o.scan.Yaw = max(-o.scanLimit, min(o.scanLimit, o.scan.Yaw+dx*mouseSensitivity))
		o.scan.Pitch = max(-.18, min(.12, o.scan.Pitch-dy*mouseSensitivity))
		return
	}
	o.turnHead(o.head.Yaw+dx*mouseSensitivity, o.head.Pitch-dy*mouseSensitivity)
}

// Binoculars retain the underlying station.
func (o optics) mgStation(u *sim.Unit) int {
	view := o.view
	if view == sim.Glasses {
		view = o.previous
	}
	return u.BeltStation(view)
}

func (o *optics) post(u *sim.Unit, to int) {
	if to == sim.Glasses {
		o.previous = o.view
		o.look = o.direction(u)
	} else if o.view == sim.Glasses && u.HasDriver() && to == sim.Main {
		yaw := sim.Delta(o.look.Yaw, u.Yaw)
		if math.Abs(yaw) > math.Pi-1e-8 {
			yaw = math.Copysign(math.Pi, o.head.Yaw)
		}
		o.turnHead(yaw, o.look.Pitch)
	} else if o.view != sim.Glasses || to == sim.Main && o.gunner {
		o.look = u.Bore(to)
	}
	o.ironHeld, o.iron = false, 0
	o.view = to
	o.move(0, 0, 0)
}

const mouseSensitivity = .0026

func (o *optics) move(dx, dy, wheel float64) {
	// The roof gun only magnifies when the iron sights are raised.
	if o.view != sim.Mounted || o.mortar {
		limit := 3.
		if o.view == sim.Glasses {
			limit = math.Log2(3)
		}
		o.target[o.view] = max(0, min(limit, o.target[o.view]+wheel*.5))
	}
	speed := mouseSensitivity / o.magnification()
	o.look.Yaw = sim.Delta(o.look.Yaw+dx*speed, 0)
	low, high := -.24, .39
	if o.view != sim.Main {
		low, high = -.62, .92
	}
	o.look.Pitch = max(low, min(high, o.look.Pitch-dy*speed))
}
func (o *optics) advance(dt float64) {
	if o.tankDriver() {
		// A geared hand control stops at the end of its arc, even on a fast sweep.
		o.head.Yaw += max(-1.65*dt, min(1.65*dt, o.scan.Yaw-o.head.Yaw))
		o.head.Pitch += max(-.6*dt, min(.6*dt, o.scan.Pitch-o.head.Pitch))
	}
	if o.ironHeld {
		o.iron = min(1, o.iron+dt*6)
	} else {
		o.iron = max(0, o.iron-dt*7)
	}
	z := &o.zoom[o.view]
	d := o.target[o.view] - *z
	*z += d * (1 - math.Exp(-13*dt))
	if math.Abs(d) < .0005 {
		*z = o.target[o.view]
	}
}
func (o optics) magnification() float64 {
	if o.tankDriver() {
		return 1
	}
	base := 1.
	if o.view == sim.Glasses {
		base = 4
	}
	z := base * math.Exp2(o.zoom[o.view])
	return z + o.iron*(min(8, z*2.5)-z)
}
func (o optics) direction(u *sim.Unit) sim.Sight {
	if o.view == sim.Main && o.gunner {
		return u.Bore(sim.Main)
	}
	if (u.HasDriver() || o.tankDriver()) && o.view == sim.Main {
		return sim.Sight{Yaw: sim.Delta(u.Yaw+o.head.Yaw, 0), Pitch: o.head.Pitch}
	}
	if o.ironHeld || (o.mortar || u.Role == "M16") && o.view == sim.Mounted {
		return u.Bore(o.view)
	}
	return o.look
}

func (o optics) fov(u *sim.Unit) float64 {
	fov := 55.
	if o.mortar && o.view == sim.Mounted {
		fov = 48
	} else if o.view == sim.Mounted {
		fov = 78
	} else if u.HasDriver() {
		fov = 62
		if o.halfTrack && o.view == sim.Main {
			fov += 12 * o.shoulderLean()
		}
	}
	return 2 * math.Atan(math.Tan(fov*math.Pi/360)/o.magnification()) * 180 / math.Pi
}

func (o optics) camera(w *sim.World) rl.Camera3D {
	v := o.station(currentPose(w.Player()))
	// Project the reticle relative to the viewer to preserve precision at long range.
	v.pos = sim.Vec{}
	return v.camera(sim.Vec{})
}
func (a *app) mouseMode() {
	if (a.screen != playing || !a.tactical) && a.mapCursor != rl.MouseCursorDefault {
		rl.SetMouseCursor(rl.MouseCursorDefault)
		a.mapCursor = rl.MouseCursorDefault
	}
	capture := a.screen == playing && !a.board && !a.tactical && rl.IsWindowFocused() && !a.w.Lost
	if capture == a.captured {
		return
	}
	a.captured = capture
	if capture {
		rl.DisableCursor()
		a.ignoreMouse = true
	} else {
		rl.EnableCursor()
	}
}

// Project the launch direction, including the automatic elevation.
func (o optics) aimPoint(w *sim.World, b sim.Sight) (float64, float64) {
	u := w.Player()
	d := sim.Delta(b.Yaw, o.direction(u).Yaw)
	if math.Abs(d) > math.Pi/2 {
		return 640 + math.Copysign(1400, d), 360
	}
	dir := sim.Forward(b.Yaw)
	v := rl.GetWorldToScreen(p(dir.X, u.EyeHeight(o.view)+math.Tan(b.Pitch), dir.Z).vec(), o.camera(w))
	return float64((v.X - offsetX) / scale), float64((v.Y - offsetY) / scale)
}

// Report whether the contact label needs to move clear of the gun marker.
func (o optics) reticle(w *sim.World, axis sim.Sight) bool {
	if o.view == sim.Mounted && (o.mortar || w.Player().Role == "M16") {
		if o.mortar {
			o.mortarSight(w)
		} else {
			o.quadSight(w.Player())
		}
		o.hitMarker(640, 360)
		return false
	}
	if o.view == sim.Mounted && o.iron > .5 {
		o.hitMarker(640, 360)
		return false
	}
	// Backlight the graticule as the contrast against the terrain drops.
	col := toneOf(0xc59361).mix(toneOf(ink), w.Daylight()).tint(0xffffff)
	stroke := max(1.2, 1/float64(scale))
	for _, sign := range []float64{-1, 1} {
		line(640+sign*8, 360, 640+sign*27, 360, stroke, col)
	}
	line(640, 368, 640, 378, stroke, col)
	dot(640, 360, 1.8, ink)
	dot(640, 360, 1, ivory)
	if o.view == sim.Glasses {
		return false
	}
	x, y := o.aimPoint(w, axis)
	rx, ry := 386., 120.
	if o.view == sim.Mounted {
		rx, ry = 575, 257
	} else if y < 360 {
		// At 8x the 75 mm gun rises about 170 px for a target at 1 km.
		ry = 190
	}
	f := max(1, math.Abs(x-640)/rx, math.Abs(y-360)/ry)
	x, y = 640+(x-640)/f, 360+(y-360)/f
	ring(x, y, 5.5, stroke+1.5, ink)
	ring(x, y, 5.5, stroke, gold)
	o.hitMarker(x, y)
	if f > 1 {
		a := math.Atan2(y-360, x-640)
		for _, s := range []float64{-1, 1} {
			line(x+16*math.Cos(a+s*.44), y+16*math.Sin(a+s*.44), x+23*math.Cos(a), y+23*math.Sin(a), 3, ink)
		}
	}
	return math.Abs(x-640) < 158 && y > 142 && y < 233
}

const hitDuration = .21

// Use display time so a hit remains visible even at accelerated game speed.
func (o *optics) updateHit(hit bool, dt float64) {
	if hit {
		o.hitTime = hitDuration
	} else {
		o.hitTime = max(0, o.hitTime-dt)
	}
}

// Four 45-degree strokes leave the ring and the iron sight post clear.
func (o optics) hitMarker(x, y float64) {
	if o.hitTime <= 0 {
		return
	}
	alpha := uint8(255 * min(1, o.hitTime/.12))
	outer := 12 + 3*max(0, 1-(hitDuration-o.hitTime)/.07)
	for _, dx := range [...]float64{-1, 1} {
		for _, dy := range [...]float64{-1, 1} {
			a, b := xy(x+dx*5, y+dy*5), xy(x+dx*outer, y+dy*outer)
			rl.DrawLineEx(a, b, 4*scale, rl.NewColor(26, 22, 14, alpha))
			rl.DrawLineEx(a, b, 2*scale, rl.NewColor(255, 243, 191, alpha))
		}
	}
}

func binocularMask() {
	const black = 0x10110e
	rect(-1500, -1200, 4400, 1247, black)
	rect(-1500, 673, 4400, 1300, black)
	for i := range 315 {
		y := float64(i)*2 + 46
		d := math.Sqrt(max(0, 315*315-(y-360)*(y-360)))
		rect(-1500, y, 1960-d, 3, black)
		rect(820+d, y, 2000, 3, black)
		if d < 180 {
			rect(460+d, y, 360-2*d, 3, black)
		}
	}
}

func (o optics) tankDriver() bool {
	return o.scanLimit > 0 && o.view == sim.Main && !o.gunner
}

// Keep the coax selector local. Saved shell stocks, map payloads and network
// round numbers still refer exclusively to the three cannon rounds.
func (g *game) cycleWeapon() {
	u := g.w.Player()
	if !g.coax && u.HasCoax() && (u.Gun().HEOnly() || g.w.SelectedRound() == len(u.ShellStock())-1) {
		g.coax = true
		return
	}
	g.coax = false
	g.w.ToggleShell()
}

func (o *optics) weaponInput(u *sim.Unit, gas, turn float64, shot bool) sim.Input {
	in := sim.Input{Gas: gas, Turn: turn, Iron: o.ironHeld, View: o.view, Sight: &o.look}
	if o.tankDriver() {
		s := o.direction(u)
		in.Sight, in.Periscope = &s, true
	} else if o.view == sim.Main && o.coax && u.HasCoax() {
		in.MG = shot
	} else {
		in.Fire = shot
	}
	return in
}
