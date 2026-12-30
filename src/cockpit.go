package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

func screw(x, y, r float64) {
	dot(x, y+1, r+1, 0x202119)
	dot(x, y-1, r, 0x95917b)
	dot(x, y, r-1, 0x686954)
	line(x-r*.54, y+r*.54, x+r*.54, y-r*.54, 1.8, 0x37362c)
}

// The scale follows the direction of observation. The small brass index
// below the graduations marks the hull when it lies inside the arc.
const compassScale = 4.5

func azimuth(look, hull float64) {
	const w = 432.
	const k = compassScale
	rect(640-w/2-4, 17, w+8, 58, 0x686950)
	rect(640-w/2-4, 15, w+8, 58, 0x22241d)
	rect(640-w/2, 19, w, 49, 0x323428)
	deg := look * 180 / math.Pi
	for i := int(math.Floor(deg/5)) - 9; i <= int(math.Floor(deg/5))+10; i++ {
		x := 640 + (float64(i*5)-deg)*k
		if math.Abs(x-640) > 207 {
			continue
		}
		h := 6.
		if i%3 == 0 {
			h = 11
			v := (i*5%360 + 360) % 360
			s := fmtf("%03d", v)
			if v%45 == 0 {
				s = [8]string{"N", "NE", "E", "SE", "S", tr("SW"), tr("W"), tr("NW")}[v/45]
			}
			if math.Abs(x-640) < 198 {
				label(mono, x, 25, 16, ivory, s, true)
			}
		}
		line(x, 45, x, 45+h, 1.6, muted)
	}
	rect(639, 16, 2, 7, gold)
	rect(639, 42, 2, 17, gold)
	x := 640 + max(-205., min(205., sim.Delta(hull, look)*180/math.Pi*k))
	rl.DrawTriangle(xy(x, 55), xy(x-6, 64), xy(x+6, 64), rgb(gold))
}

const (
	turretColor = 0xff956b
	prismColor  = 0x94dccc
)

func bearingDegrees(yaw float64) int {
	return (int(math.Round(yaw*180/math.Pi))%360 + 360) % 360
}

func (o optics) tankCompass(u *sim.Unit, look float64) {
	// Separate lanes keep all three indices visible when aligned.
	x := func(yaw float64) float64 {
		return 640 + max(-205., min(205., sim.Delta(yaw, look)*180/math.Pi*compassScale))
	}
	tx, px := x(u.Aim), x(u.Yaw+o.head.Yaw)
	rect(tx-6, 50, 12, 4, turretColor)
	rect(tx-2, 44, 4, 8, turretColor)
	rect(px-7, 65, 14, 3, prismColor)
	rect(px-1.5, 61, 3, 5, prismColor)
}

// Space on either side of the ammunition panel for the steering levers.
const (
	tillerInner = 166.
	tillerOuter = 262.
)

func (o optics) tankInstruments(w *sim.World, k bindings) {
	u := w.Player()
	l := interiorFor(modelID(u))
	x := 640 - tillerInner
	if o.gunner || l.wheel {
		x = 30
		fuelGauge(366, 558, u.Fuel)
		equipmentPanel(u)
	} else {
		for i, d := range l.dials() {
			name := "KM/H"
			if i != 0 {
				name = tr("STATUS")
				if l.twin {
					name = fmtf("ENG %d", 3-i)
				}
			}
			k := eyeDistance / (eyeDistance - 47)
			mid(640+k*d.x, 360-k*d.y+d.z*.31, 14, ivory, name)
			if i == 0 {
				for j := 1; j <= 3; j++ {
					a := 3.87 - float64(j)*1.15
					r := k * (d.z - 23)
					label(mono, 640+k*d.x+r*math.Cos(a), 354-k*d.y-r*math.Sin(a), 12, muted, fmtf("%d", 20*j), true)
				}
			}
		}
		fuelGauge(640-tillerOuter-66, 558, u.Fuel)
		equipmentPanelAt(u, 640+tillerOuter, 352)
	}
	instrumentCase(x, 558, 2*tillerInner, 144)
	fit(x+14, 570, 88, 16, gold, fmtf("HULL %03d°", bearingDegrees(u.Yaw)))
	fit(x+107, 570, 107, 16, turretColor, fmtf("TURRET %03d°", bearingDegrees(u.Aim)))
	fit(x+219, 570, 105, 16, prismColor, fmtf("SCOPE %03d°", bearingDegrees(u.Yaw+o.head.Yaw)))
	rect(x+10, 593, 312, 1, 0x645d49)
	fit(x+14, 602, 108, 18, ivory, fmtf("%s   %02d RDS", tr(u.Gun().Name), u.Ammo))
	if u.HasCoax() || !u.Gun().HEOnly() {
		fit(x+129, 603, 85, 16, gold, k.name(cycleAmmo)+tr("  AMMO"))
	}
	hint := tr("RMB  AIM")
	if o.gunner {
		hint = tr("RMB  DRIVE")
	}
	fit(x+225, 603, 100, 16, gold, hint)
	progress := 1 - u.Reload/u.Gun().Delay
	if u.Ammo == 0 {
		progress = 0
	}
	rect(x+14, 630, 304, 6, 0x454d40)
	rect(x+14, 630, 304*progress, 6, teal)
	stock := u.ShellStock()
	selected := w.SelectedRound()
	if o.coax {
		selected = 3
	}
	for i, name := range [...]string{"AP", "HE", "SMK", "COAX"} {
		count := 0
		if i == 3 {
			if !u.HasCoax() {
				continue
			}
			count = u.BeltCapacity() - u.Belts[sim.Main].Used
		} else {
			if u.Gun().HEOnly() && i != 1 {
				continue
			}
			count = stock[i]
		}
		cx := x + 49 + float64(i)*78
		color := muted
		if count == 0 {
			color = carmin
		}
		if i == selected {
			rect(cx-34, 652, 68, 31, gold)
			color = ink
		}
		label(mono, cx, 658, 16, color, fmtf("%s %02d", name, count), true)
	}
	if u.CanFireArea() && u.Gun().HEOnly() {
		code(x+186, 659, 16, ivory, fmtf("MAP SMK %02d", u.AreaAmmo(true)))
	}
	if u.Scope {
		if o.gunner {
			dot(640, 360, lensRadius, 0x1b221e)
		} else {
			rect(640-l.width-16, 326-l.height-10, 2*l.width+32, 2*l.height+20, 0x1b221e)
		}
		for i := range 13 {
			a := float64(i) * 2.413
			line(689, 293, 689+math.Cos(a)*181, 293+math.Sin(a)*112, 2, muted)
		}
		mid(640, 388, 23, gold, tr("Broken periscope   /   Switch stations"))
	}
}

const (
	lensRadius  = 262.
	lensEdge    = .76
	markerInset = 23.
)

func sightRadius(u *sim.Unit) float64 {
	return lensRadius * eyeDistance / (eyeDistance + recoilTravel*breechCycle(u).recoil)
}

// Invert the radial sampling in gun_sight.fs so a marker follows its
// target even at the edge. Inside the graduated field the scale is linear.
func lensPosition(distance, radius float64) float64 {
	edge := radius * lensEdge
	if distance <= edge {
		return distance
	}
	d := distance - edge
	return edge + 2*d/(1+math.Sqrt(1+4*d/radius))
}

// Five-milliradian subdivisions are projected with the same vertical
// field of view as the terrain. The center stays on the range-zeroed ray.
func (o optics) gunReticle(w *sim.World, axis sim.Sight) {
	col := toneOf(0xffbf6c).mix(toneOf(0x161b13), w.Daylight()).tint(0xffffff)
	radius := sightRadius(w.Player())
	for i := range 12 {
		r := float32(radius) - 2*float32(i)
		rl.DrawRing(xy(640, 360), (r-2)*scale, r*scale, 0, 360, 144, rl.Fade(rl.Black, .48-.04*float32(i)))
	}
	focal := float64(rl.GetScreenHeight()) / (2 * float64(scale) * math.Tan(o.fov(w.Player())*math.Pi/360))
	spacing := math.Tan(.005) * focal
	step := 1
	if spacing < 6 {
		step = 2
	}
	for _, s := range sides {
		line(640+7*s, 360, 640+194*s, 360, 1.6, col)
		line(640+194*s, 360, 640+260*s, 360, 5, col)
		line(640, 360+7*s, 640, 360+153*s, 1.5, col)
		for i := step; float64(i)*spacing < 192; i += step {
			d := float64(i) * spacing
			h := 4.
			if i%4 == 0 {
				h = 10
			}
			line(640+s*d, 360-h, 640+s*d, 360+h, 1.5, col)
			if d < 153 {
				line(640-h, 360+s*d, 640+h, 360+s*d, 1.5, col)
			}
			if (i%8 == 0 || spacing > 20 && i%4 == 0) && d > 30 {
				label(mono, 640+s*d, 375, 14, col, fmtf("%d", 5*i), true)
			}
		}
	}
	dot(640, 360, 2.1, col)
	dot(640, 360, 1.1, 0xffcb70)
	// The launch axis includes automatic elevation. The small dot
	// tracks the ordered line of sight, which has no ballistic correction.
	bore := w.Player().Bore(sim.Main)
	limit := radius - markerInset
	_, dy, clipped := sightOffset(bore, axis, focal, limit)
	stroke := max(1.7, 1/float64(scale))
	ring(640, 360+dy, 8, stroke+3, 0x0d110f)
	ring(640, 360+dy, 8, stroke+.7, 0xffc553)
	if clipped {
		sightArrow(0, dy, gold)
	}
	x, y, outside := sightOffset(bore, o.look, focal, limit)
	if distance := math.Hypot(x, y); distance > 3 {
		if outside {
			sightArrow(x, y, ivory)
		} else {
			// Let the destination fade into the center as the gun catches up.
			at := xy(640+x, 360+y)
			alpha := float32(smooth((distance - 3) / 12))
			r := max(2*scale, 1.5)
			rl.DrawCircleV(at, r*1.7, rl.Fade(rgb(ink), alpha))
			rl.DrawCircleV(at, r, rl.Fade(rgb(ivory), alpha))
		}
		// Keep the destination readable even during a half-turn.
		delta := sim.Delta(o.look.Yaw, bore.Yaw) * 180 / math.Pi
		if math.Abs(delta) >= .05 {
			panel(539, 638, 202, 29, ink, 235)
			label(mono, 640, 644, 17, ivory, fmtf("AIM %03d°   %+.1f°", bearingDegrees(o.look.Yaw), delta), true)
		}
	}
	o.hitMarker(640, 360)
}

// Resolve the desired ray in camera coordinates. For a destination behind
// the gun, follow the same shortest turn as the turret instead of mirroring
// the marker through the back of the lens.
func sightOffset(bore, goal sim.Sight, focal, limit float64) (x, y float64, outside bool) {
	yaw := sim.Delta(goal.Yaw, bore.Yaw)
	sn, cs := math.Sincos(bore.Pitch)
	right, forward := math.Sincos(yaw)
	up := math.Tan(goal.Pitch)
	depth := cs*forward + sn*up
	x, y = right, sn*forward-cs*up
	if depth <= 0 {
		x, y = yaw, bore.Pitch-goal.Pitch
		r := math.Hypot(x, y)
		return limit * x / r, limit * y / r, true
	}
	r := math.Hypot(x, y)
	if r == 0 {
		return 0, 0, false
	}
	d := lensPosition(r*focal/depth, limit+markerInset)
	if d > limit {
		return limit * x / r, limit * y / r, true
	}
	return d * x / r, d * y / r, false
}

func sightLine(x, y, a, b float64, color int) {
	line(x, y, a, b, 4, 0x141813)
	line(x, y, a, b, 2, color)
}

func sightArrow(x, y float64, color int) {
	a := math.Atan2(y, x)
	for _, s := range sides {
		sightLine(640+x, 360+y, 640+x-15*math.Cos(a+s*.57), 360+y-15*math.Sin(a+s*.57), color)
	}
}
