package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	checkAmber = 0xffc14e
	checkGreen = 0x7de2ab
	checkRed   = 0xff6752
	checkInk   = 0x171b18
)

// The same shapes mark the vehicles, their objectives and the tactical map.
// A check means let through, a reticle means engage.
func checkpointMark(x, y float64, color int) {
	dot(x, y, 12, checkInk)
	switch color {
	case checkGreen:
		ring(x, y, 10, 2, color)
		line(x-5, y, x-1, y+4, 2.4, color)
		line(x-1, y+4, x+6, y-4, 2.4, color)
	case checkRed:
		ring(x, y, 7, 2, color)
		for _, s := range sides {
			line(x+s*4, y, x+s*11, y, 2, color)
			line(x, y+s*4, x, y+s*11, 2, color)
		}
	default:
		ring(x, y, 11, 2, color)
		mid(x, y-10, 19, color, "?")
	}
}

func checkpointBadge(w *sim.World, u *sim.Unit, x, y float64) {
	switch {
	case u.Checking():
		dot(x, y, 13, checkInk)
		for i := range 16 {
			a := float64(i) * math.Pi / 8
			c := 0x64583d
			if float64(i)/16 <= w.CheckProgress(u) {
				c = checkAmber
			}
			dot(x+10*math.Sin(a), y-10*math.Cos(a), 1.6, c)
		}
		radioWaves(x, y, checkAmber, w.Tick)
	case u.Uncertain():
		checkpointMark(x, y, checkAmber)
	case u.Enemy:
		checkpointMark(x, y, checkRed)
	default:
		checkpointMark(x, y, checkGreen)
	}
}

func radioWaves(x, y float64, c, tick int) {
	dot(x, y, 1.8, c)
	for _, s := range sides {
		for i := 0; i <= tick/12%3; i++ {
			d := float64(4 + i*3)
			for _, v := range sides {
				line(x+s*d, y, x+s*d*.76, y+v*d*.65, 1.5, c)
			}
		}
	}
}

// Show the bound control next to just one contact, even in a tight convoy.
func checkControl(x, y float64, k bindings, radioBroken bool, tick int) {
	key := k.name(winterOrder)
	if radioBroken {
		key = k.name(binoculars)
	}
	width := max(24., float64(rl.MeasureTextEx(title, key, 16, 0).X)+10)
	left := x - (width+32)/2
	panel(left-2, y-13, width+36, 26, checkInk, 243)
	rect(left, y-11, width, 22, checkAmber)
	mid(left+width/2, y-9, 16, checkInk, key)
	x = left + width + 16
	if radioBroken {
		for _, s := range sides {
			line(x+3*s, y-6, x+6*s, y+3, 6, checkAmber)
			dot(x+6*s, y+3, 5, checkAmber)
			dot(x+6*s, y+3, 3, checkInk)
		}
		line(x-4, y, x+4, y, 2, checkAmber)
	} else {
		radioWaves(x, y, checkAmber, tick)
	}
}

func checkpointScore(w *sim.World) {
	passed, stopped := w.CheckpointScore()
	checkpointMark(60, 62, checkGreen)
	code(79, 53, 16, ivory, fmtf("M10 %d/2", passed))
	checkpointMark(208, 62, checkRed)
	code(227, 53, 16, ivory, fmtf("Panther %d/5", stopped))
}

func (o optics) checkpointOverlay(w *sim.World, k bindings) {
	v := w.Player()
	if v.Scope && o.view == sim.Main && !v.HasDriver() {
		return
	}
	eye := o.station(currentPose(v))
	cam := o.camera(w)
	var marks []sim.Vec
	best := math.Inf(1)
	var control sim.Vec
	var bearing float64
	var approaching *sim.Unit
	for _, u := range w.Units {
		if !w.CheckpointContact(v, u, o.view) {
			continue
		}
		d := u.Pos.Sub(eye.pos)
		yaw := sim.Delta(d.Heading(), eye.yaw)
		if u.Uncertain() && (approaching == nil || math.Abs(yaw) < math.Abs(bearing)) {
			bearing, approaching = yaw, u
		}
		if math.Abs(yaw) > math.Pi/2 {
			continue
		}
		pos := rl.GetWorldToScreen(p(d.X, 3.2, d.Z).vec(), cam)
		x, y := float64((pos.X-offsetX)/scale), float64((pos.Y-offsetY)/scale)
		if o.view == sim.Main && o.gunner {
			r := math.Hypot(x-640, y-360)
			if r > 0 {
				ratio := lensPosition(r, sightRadius(v)) / r
				x, y = 640+(x-640)*ratio, 360+(y-360)*ratio
			}
			if math.Hypot(x-640, y-360) > sightRadius(v)-18 {
				continue
			}
		}
		if o.tankDriver() && (x < 208 || x > 1072 || y < 165 || y > 490) {
			continue
		}
		if o.view == sim.Glasses && math.Hypot(math.Abs(x-640)-180, y-360) > 295 {
			continue
		}
		if x < 60 || x > 1220 || y < 140 || y > 580 {
			continue
		}
		// Stack near-collinear contacts above the silhouettes, leaving
		// the center of the sight and the bore marker unobstructed.
		top := y - 12
		y -= 38
		for _, at := range marks {
			if math.Abs(at.X-x) < 32 {
				y = min(y, at.Z-30)
			}
		}
		marks = append(marks, sim.V(x, y))
		line(x, y+11, x, top, 1.5, checkInk)
		checkpointBadge(w, u, x, y)
		if u.Uncertain() && !u.Checking() && math.Abs(yaw) < best {
			control = sim.V(x, y)
			best = math.Abs(yaw)
		}
	}
	// Keep a bearing on the next arrival while the player is zoomed in
	// on another vehicle. Do not mark anything behind a wall.
	if approaching != nil && math.IsInf(best, 1) && !approaching.Checking() {
		x := 640 + max(-228., min(228., bearing*180/math.Pi*compassScale))
		checkpointMark(x, 84, checkAmber)
	}
	if !math.IsInf(best, 1) && !(v.Radio && o.view == sim.Glasses) {
		y := control.Z - 32
		for _, at := range marks {
			if math.Abs(at.X-control.X) < 65 {
				y = min(y, at.Z-32)
			}
		}
		checkControl(control.X, y, k, v.Radio, w.Tick)
	}
}
