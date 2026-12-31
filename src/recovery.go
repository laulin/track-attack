package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

func (g *game) requestRecovery(crew int) {
	if g.guest != nil && crew == g.w.Active {
		g.extra.CallRecovery = true
		return
	}
	g.order(sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.RequestRecovery}, Group: []int{crew}})
}

func recoveryHalfTrack() mesh {
	const steel = 0x383c32
	var m mesh
	m.m3Chassis(false)
	// The crane sits behind the open cab. Leave the tailgate clear for the sling.
	m.frustum(0, 1.24, .63, .54, .36, 1.13, 12, steel)
	m.frustum(0, 2.37, .63, .4, .4, .19, 12, 0xb8893c)
	m.box(0, 2.04, 2.64, 2.3, .12, .87, steel)
	// Gas cylinder, wire feed, hose and torch.
	m.frustum(-.83, 2.12, 2.47, .17, .17, .82, 10, 0x39556a)
	m.frustum(-.83, 2.94, 2.47, .17, .07, .11, 10, 0x64879a)
	m.box(-.83, 3.05, 2.47, .12, .14, .11, 0xc19653)
	m.box(.82, 2.16, 2.63, .47, .42, .66, 0x905837)
	for i := range 4 {
		m.box(.82, 2.22+float64(i)*.07, 2.97, .34, .033, .02, slot)
	}
	m.rod(p(.69, 2.44, 2.98), p(.52, 2.08, 3.27), .04, .04, 6, rubber)
	m.rod(p(.52, 2.08, 3.27), p(.23, 2.47, 3.18), .04, .04, 6, rubber)
	m.rod(p(.23, 2.47, 3.18), p(0, 2.24, 3.1), .065, .033, 6, iron)
	return m
}

func fuelLoad() mesh {
	var m mesh
	for _, side := range sides {
		x := side * .33
		m.frustum(x, 0, 0, .305, .305, .82, 14, 0xa05533)
		for _, y := range []float64{.02, .27, .54, .8} {
			m.frustum(x, y, 0, .322, .322, .035, 14, 0x393e35)
		}
		m.frustum(x+.18, .84, 0, .053, .053, .045, 8, iron)
	}
	return m
}

func ammoLoad() mesh {
	var m mesh
	for _, z := range []float64{-.24, .24} {
		m.ammoBox(0, 0, z)
		m.ammoBox(0, .35, z)
	}
	return m
}

func (s *scene) drawRecovery(w *sim.World, eye sim.Vec, view *frustum) {
	r := w.Recovery
	pos, yaw, visible := r.Pose(s.fraction)
	if !visible || !view.visible(pos.Sub(eye), 7, 6) {
		return
	}
	baseY := s.recoveryTravel.height
	s.drawChassis(s.gear["recovery"], p(pos.X, baseY, pos.Z), yaw, s.recoveryTravel)
	back := sim.Forward(yaw).Mul(-1)
	pivot := pos.Add(back.Mul(.63))
	boom, reach, rise := back, 2.03, 1.48
	loadHeight := 2.17
	carrying := r.Action == sim.AmmoDepot || r.Action == sim.FuelDepot
	if carrying {
		t := (float64(r.Progress) + s.fraction) / sim.ServiceTicks
		lift := smooth(t / .21)
		turn := smooth((t - .18) / .4)
		lower := smooth((t - .58) / .24)
		reset := smooth((t - .82) / .18)
		bearing := w.Units[r.Crew].Pos.Sub(pivot).Heading()
		swing := sim.Delta(bearing, back.Heading())
		// Swing clear of the workbench, even when unloading straight aft.
		swing = math.Copysign(min(1.95, max(.75, math.Abs(swing))), swing)
		boom = sim.Forward(back.Heading() + swing*turn*(1-reset))
		rise += 1.17 * lift * (1 - reset)
		reach += 1.66 * turn * (1 - reset)
		loadHeight += 1.06*lift - 3.13*lower
		if t < .82 {
			load := pivot.Add(boom.Mul(reach))
			name := "ammoLoad"
			if r.Action == sim.FuelDepot {
				name = "fuelLoad"
			}
			s.draw(s.gear[name], p(load.X, baseY+loadHeight, load.Z), yaw+swing*turn)
		}
		loadHeight += 2.07 * reset
	}
	// Telescoping jib, hydraulic cylinder, pulley, cable and sling.
	at := func(d, h float64) point {
		a := pivot.Add(boom.Mul(d)).Sub(s.origin)
		return p(a.X, baseY+h, a.Z)
	}
	s.beginWorldBatch()
	rod := func(a, b point, r float32, c int) { rl.DrawCylinderEx(a.vec(), b.vec(), r, r, 8, rgb(c)) }
	base, tip := at(0, 2.56), at(reach, 2.56+rise)
	rod(base, tip, .11, 0x484b3b)
	rod(base, at(reach*.56, 2.56+rise*.56), .17, 0xb78536)
	rod(at(.35, 2.34), at(reach*.48, 2.56+rise*.48), .065, 0xb3ada0)
	rl.DrawSphereEx(tip.vec(), .18, 7, 9, rgb(iron))
	hook := at(reach, loadHeight+1.24)
	rod(tip, hook, .025, slot)
	rl.DrawSphereEx(hook.vec(), .095, 6, 8, rgb(0xb88736))
	if carrying && float64(r.Progress)/sim.ServiceTicks < .82 {
		for _, side := range sides {
			offset := p(-boom.Z*.42, -.51, boom.X*.42)
			rod(hook, hook.add(p(offset.x*side, offset.y, offset.z*side)), .025, iron)
		}
	}
	rl.EndShaderMode()
}

// The additive arc and sparks are depth-tested but do not write to the
// depth buffer. Animate from simulation time so a pause freezes the weld.
func (s *scene) welding(w *sim.World, cam rl.Camera3D) {
	r := w.Recovery
	if r.Phase != sim.OnSite || r.Action != sim.Workshop {
		return
	}
	_, yaw, _ := r.Pose(s.fraction)
	tail := r.Pos.Sub(sim.Forward(yaw).Mul(3.13))
	torch := p(tail.X, s.recoveryTravel.height+2.24, tail.Z).relative(s.origin)
	t := (float64(r.Progress) + s.fraction) * sim.DT
	pulse := float32(.78 + .14*math.Sin(87*t) + .08*math.Sin(153*t))
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	for i, c := range []int{0x126bff, 0x72dfff, 0xf5ffff} {
		size := []float32{2.6, .89, .34}[i] * pulse
		rl.DrawBillboardRec(cam, s.fx.atlas, atlasRect(glow), torch.vec(), rl.NewVector2(size, size), rgb(c))
	}
	for i := range 19 {
		age := math.Mod(t*2.7+float64(i)*.317, 1) * .37
		velocity := sim.Forward(float64(i) * 2.39996).Mul(1.2 + float64(i%4)*.64)
		spark := func(a float64) rl.Vector3 {
			return torch.add(p(velocity.X*a, 1.38*a-4.9*a*a, velocity.Z*a)).vec()
		}
		rl.DrawLine3D(spark(age), spark(age+.028), rgb(0x9bdbff))
	}
	rl.EndBlendMode()
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

func serviceBadge(w *sim.World, x, y float64, kind sim.DepotKind, active bool) {
	fg := 0x929697
	if active {
		fg = gold
	}
	dot(x, y, 16, ink)
	depotSymbol(x, y, ink, fg, kind)
	ring(x, y, 14, 2, 0x606465)
	if active {
		badgeProgress(x, y, float64(w.Recovery.Progress)/sim.ServiceTicks, gold)
	}
}

func badgeProgress(x, y, progress float64, color int) {
	angle := 2 * math.Pi * progress
	rl.DrawRing(xy(x, y), 12*scale, 15*scale, -90, float32(360*progress-90), 48, rgb(color))
	dot(x+13.5*math.Sin(angle), y-13.5*math.Cos(angle), 2.6, ivory)
}

func (s *scene) serviceIcons(w *sim.World, eye viewpoint, cam rl.Camera3D) {
	if w.Recovery.Phase != sim.OnSite {
		return
	}
	dir := sim.Forward(eye.yaw)
	for i, u := range w.Units[:w.Pilots()] {
		if i == w.Active && !s.transition.flight {
			continue
		}
		kind, active := w.ServiceIcon(i)
		if kind == "" {
			continue
		}
		pos := s.pose(i, u).pos
		d := pos.Sub(eye.pos)
		if dir.X*d.X+dir.Z*d.Z <= 0 || d.Len() > w.Visibility() {
			continue
		}
		height := 3.6 * u.Type.ModelScale()
		if u.IsJeep() {
			height = 2.65
		}
		v := rl.GetWorldToScreen(p(pos.X, height, pos.Z).relative(s.origin).vec(), cam)
		serviceBadge(w, float64((v.X-offsetX)/scale), float64((v.Y-offsetY)/scale)-17, kind, active)
	}
}

const recoveryBlue = 0x235773

// The rendezvous stays clickable while the half-track is still approaching.
func (g *game) recoveryPins(pins []marker) ([]marker, marker, bool) {
	r := g.w.Recovery
	used := append(append([]marker(nil), pins...), g.chart.depotPins(g.w, pins)...)
	if r.Phase == sim.Inbound || r.Phase == sim.OnSite {
		placed := g.chart.placePin(used, 0, r.Pos, 0, 1.2)
		if len(placed) > len(used) {
			return placed, placed[len(used)], true
		}
	}
	return used, marker{}, false
}

func (g *game) sendToRecovery(pins []marker, x, y float64) bool {
	_, m, ok := g.recoveryPins(pins)
	if !ok || math.Hypot(x-m.x, y-m.y) > 15 {
		return false
	}
	g.order(sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.Rally}, Group: g.group(false)})
	return true
}

// Draw the M3 from above, with the front axle and chevron pointing
// along the same heading as the vehicle in the field.
func recoverySymbol(m marker, yaw float64) {
	d := sim.Forward(yaw)
	stroke := func(x, y, a, b, width float64, col int) {
		line(m.x-x*d.Z+y*d.X, m.y+x*d.X+y*d.Z,
			m.x-a*d.Z+b*d.X, m.y+a*d.X+b*d.Z, width, col)
	}
	dot(m.x, m.y, 15, ivory)
	ring(m.x, m.y, 15, 1.5, recoveryBlue)
	for _, side := range sides {
		stroke(side*7, -9, side*7, 2, 3, ink)
		stroke(side*6, 5, side*6, 9, 3, ink)
		stroke(side*6, 14, 0, 20, 5, ivory)
		stroke(side*6, 14, 0, 20, 3, recoveryBlue)
	}
	stroke(0, -10, 0, 4, 12, recoveryBlue)
	stroke(0, 4, 0, 10, 8, recoveryBlue)
	stroke(-4, -3, 4, -3, 2.5, ivory)
	stroke(0, -7, 0, 1, 2.5, ivory)
}

func (g *game) recoveryMap(pins []marker) {
	r, c := g.w.Recovery, g.chart
	pos, yaw, visible := r.Pose(g.sc.fraction)
	if !visible {
		return
	}
	used, site, marked := g.recoveryPins(pins)
	if r.Phase != sim.Returning {
		x, y := c.project(r.Pos)
		radius := sim.RecoveryRadius * c.width / c.size
		discs(x, y, radius, recoveryBlue, 33)
		ring(x, y, radius, 2, recoveryBlue)
		if marked {
			line(x, y, site.x, site.y, 2, recoveryBlue)
			if r.Phase == sim.Inbound {
				depotSymbol(site.x, site.y, recoveryBlue, ivory, sim.Workshop)
			} else {
				recoverySymbol(site, yaw)
			}
		}
	}
	if r.Phase != sim.OnSite {
		placed := c.placePin(used, 0, pos, 0, 1.25)
		if len(placed) > len(used) {
			m := placed[len(used)]
			x, y := c.project(pos)
			line(x, y, m.x, m.y, 1.5, recoveryBlue)
			dot(x, y, 2.5, recoveryBlue)
			recoverySymbol(m, yaw)
		}
		return
	}
	// Place each badge above its crew when possible. Use a leader for
	// displaced badges instead of hiding another crew in a tight group.
	for _, m := range pins {
		kind, active := g.w.ServiceIcon(m.index)
		if kind == "" {
			continue
		}
		pos := c.point(m.x, max(c.y+17, m.y-33))
		placed := c.placePin(used, m.index, pos, 0, 1.32)
		if len(placed) == len(used) {
			continue
		}
		used = placed
		icon := used[len(used)-1]
		line(m.x, m.y, icon.x, icon.y, 1.6, ink)
		serviceBadge(g.w, icon.x, icon.y, kind, active)
	}
}
