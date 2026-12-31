package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

// Keep the flight in world coordinates until the camera origin is known.
type viewpoint struct {
	pos                     sim.Vec
	height, yaw, pitch, fov float64
}

func (o optics) shoulderLean() float64 {
	return smooth((math.Abs(o.head.Yaw) - math.Pi/2) / (math.Pi / 3))
}

func (o optics) station(v pose) viewpoint {
	u := v.unit
	s := o.direction(u)
	height := u.EyeHeight(o.view)
	pos := v.pos.Add(u.Type.SightOffset(o.view, v.aim))
	if u.Type == sim.HalfTrack {
		pos = pos.Add(u.CarrierOffset(o.view, v.yaw))
		if o.view == sim.Main {
			// Lean out of the open left window to reverse, or look
			// down the aisle over the right shoulder.
			s.Yaw = v.yaw + o.head.Yaw
			lean := o.shoulderLean()
			shift := .38
			if o.head.Yaw < 0 {
				shift = -.8
			}
			pos = pos.Add(sim.Forward(v.yaw + math.Pi/2).Mul(shift * lean))
			height += .105 * lean
		}
	}
	return viewpoint{
		pos:    pos,
		height: height, yaw: s.Yaw, pitch: s.Pitch, fov: o.fov(u),
	}
}

func (v viewpoint) camera(origin sim.Vec) rl.Camera3D {
	eye := v.pos.Sub(origin)
	dir := sim.Forward(v.yaw)
	return rl.NewCamera3D(p(eye.X, v.height, eye.Z).vec(),
		p(eye.X+dir.X, v.height+math.Tan(v.pitch), eye.Z+dir.Z).vec(),
		p(0, 1, 0).vec(), float32(v.fov), rl.CameraPerspective)
}

type transition struct {
	from                     viewpoint
	source                   *sim.Unit
	sourcePos                sim.Vec
	view                     int
	flight, interior, gunner bool
	open                     bool
	elapsed, duration        float64
}

func (t transition) active() bool { return t.duration > 0 }

func (t *transition) advance(seconds float64) {
	if !t.active() {
		return
	}
	t.elapsed += seconds
	if t.elapsed >= t.duration {
		*t = transition{}
	}
}

func smooth(x float64) float64 {
	x = max(0, min(1, x))
	return x * x * (3 - 2*x)
}

func (t transition) sample(to viewpoint, chassis sim.Vec) viewpoint {
	if !t.active() {
		return to
	}
	f := t.elapsed / t.duration
	a := t.from
	if !t.flight {
		// The cupola and the gunner move with the hull during a change of post.
		a.pos = a.pos.Add(chassis.Sub(t.sourcePos))
	}
	mix := smooth(f)
	travel := mix
	if t.flight {
		travel = smooth((f - .19) / .62)
	}
	v := viewpoint{
		pos:    a.pos.Add(to.pos.Sub(a.pos).Mul(travel)),
		height: a.height + (to.height-a.height)*mix,
		yaw:    a.yaw + sim.Delta(to.yaw, a.yaw)*mix,
		pitch:  a.pitch + (to.pitch-a.pitch)*mix,
		fov:    a.fov + (to.fov-a.fov)*mix,
	}
	if !t.flight {
		// Duck under the hatch rim and settle onto the new sight.
		v.pitch -= .115 * math.Sin(math.Pi*mix)
		return v
	}
	// Rise above the first vehicle, traverse, then drop onto the second.
	// Keep a slight forward tilt so the camera never crosses its up axis.
	lift := smooth(min(f, 1-f) / .31)
	height := min(70., 14+.46*a.pos.Sub(to.pos).Len())
	v.height += (height - v.height) * lift
	v.pitch += (-1.46 - v.pitch) * lift
	v.fov += (66 - v.fov) * lift
	v.pos = v.pos.Sub(sim.Forward(v.yaw).Mul(.11 * height * lift))
	return v
}

// Move the eye with the visible cab or mount. The tank sight and
// binoculars keep the simulation's ray origin.
func (s *scene) crewView(o optics, v pose) viewpoint {
	eye := o.station(v)
	if o.view == sim.Mounted || o.view == sim.Main && v.unit.HasDriver() {
		eye.height += s.chassisBase(v.unit) - sim.ChassisLift
	}
	return eye
}

func (s *scene) viewpoint(w *sim.World, index int, o optics) viewpoint {
	v := s.pose(index, w.Units[index])
	if s.observing {
		dist := w.ChaseDistance(v.pos, v.yaw)
		return viewpoint{pos: v.pos.Sub(sim.Forward(v.yaw).Mul(dist)), height: 5.6, yaw: v.yaw, pitch: -math.Atan2(3.3, dist), fov: 58}
	}
	return s.transition.sample(s.crewView(o, v), v.pos)
}

// An interrupted move starts at the displayed camera, even if a different
// tank was selected before the previous flight finished.
func (g *game) beginTransition(old int, flight bool) {
	s := g.sc
	from := s.viewpoint(g.w, old, g.optics)
	duration := .38
	if flight {
		distance := from.pos.Sub(g.w.Player().Pos).Len()
		duration = .78 + min(.34, distance/480)
	}
	s.transition = transition{
		from: from, source: g.w.Units[old], sourcePos: s.pose(old, g.w.Units[old]).pos,
		view: g.view, gunner: g.gunner, flight: flight, duration: duration, open: s.transition.active(),
	}
	g.trigger = false
}

func (g *game) switchInterior() {
	g.beginTransition(g.w.Active, false)
	g.sc.transition.duration = 1
	g.sc.transition.interior = true
	g.gunner = !g.gunner
	g.look = g.w.Player().Bore(sim.Main)
	g.ignoreMouse = true
}

func (g *game) switchPost() string {
	u := g.w.Player()
	from := g.mgStation(u)
	// Reversing V mid-climb retraces the same path through the hatch.
	t := &g.sc.transition
	if t.active() && t.view != sim.Glasses {
		t.elapsed = t.duration - t.elapsed
		t.view = g.view
		t.from = g.sc.crewView(g.optics, g.sc.pose(g.w.Active, g.w.Player()))
		t.sourcePos = g.sc.pose(g.w.Active, g.w.Player()).pos
	} else {
		g.beginTransition(g.w.Active, false)
	}
	g.post(u, (g.view+1)%2)
	if !u.IsTank() || from == g.view {
		return ""
	}
	if g.view == sim.Mounted {
		return "hatch_open"
	}
	return "hatch_close"
}

func (g *game) changeCrew(old int) {
	if !g.tactical && !g.w.Lost {
		g.beginTransition(old, true)
	}
	g.reset(g.w.Player())
	g.ignoreMouse = true
}

func (g *game) takeControl(index int) bool {
	old := g.w.Active
	if g.guest != nil {
		if !g.available(index) || g.spectator() {
			return false
		}
		if index != old {
			g.extra.Take = index + 1
		}
		g.tactical = false
		return true
	}
	if !g.w.Select(index) {
		return false
	}
	g.tactical = false
	if old != index {
		g.changeCrew(old)
	}
	return true
}

// Let the aperture expand past the screen edges as the player leaves
// the sight. Reverse that movement when settling into the destination.
func (t transition) overlay() {
	if t.view != sim.Glasses || t.open {
		return
	}
	span := .65
	if t.flight {
		span = .25
	}
	progress := t.elapsed / t.duration / span
	if progress >= 1 {
		return
	}
	center := xy(640, 320)
	rl.BeginMode2D(rl.Camera2D{Target: center, Offset: center, Zoom: float32(1 + 2.35*smooth(progress))})
	binocularMask()
	rl.EndMode2D()
}
