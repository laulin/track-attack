package sim

import "math"

// One fighter-bomber shares its turnaround and return trip across all
// weapons. Store the run separately so artillery can fire during climb-out.
const (
	AirTurnSeconds   = 20
	AirRefuelSeconds = 180
)

var airLoad = [fireModeCount]int{Strafe: 5, Rockets: 3, Bomb: 1}

func (m FireMode) Aircraft() bool { return m >= Strafe && m <= Bomb }

func (w *World) HasAircraft() bool {
	return w.Battle != nil && w.Battle.FireNames[Strafe] != ""
}

func (b *Battle) loadAircraft() {
	for m := Strafe; m <= Bomb; m++ {
		b.FireNames[m] = m.Profile().Name
		b.Calls[m] = airLoad[m]
	}
}

func (w *World) airRestriction() string {
	if !w.HasAircraft() {
		return "Air support unavailable"
	}
	if w.Battle.WinterMission > 0 {
		if w.Night() || w.weather().Clearing < 1 {
			return "Air support needs clear skies and daylight"
		}
	} else if w.Night() || w.Visibility() < 300 {
		return "Poor weather"
	}
	if w.Battle.Number == 22 && w.enemyCount("PANTHER", true) == 0 {
		return "Destroy a Panther"
	}
	return ""
}

func (w *World) AircraftReady() bool {
	return w.HasAircraft() && w.RefuelUntil == 0 && w.ReloadLeft(Strafe) == 0 &&
		!(w.Fire.Active() && w.Fire.Mode.Aircraft()) && w.airRestriction() == ""
}

func (w *World) CanRecall() bool {
	if !w.HasAircraft() || w.RefuelUntil != 0 || w.Fire.Active() && w.Fire.Mode.Aircraft() {
		return false
	}
	for m := Strafe; m <= Bomb; m++ {
		if w.Salvos(m) < airLoad[m] {
			return true
		}
	}
	return false
}

func (w *World) RecallAircraft() bool {
	if !w.CanRecall() {
		return false
	}
	w.RefuelUntil = w.Tick + AirRefuelSeconds*60
	for m := Strafe; m <= Bomb; m++ {
		w.readyAt[m] = w.RefuelUntil
	}
	w.Notify("Aircraft returning to base · Resupply")
	return true
}

func (w *World) finishPass() {
	empty := true
	for m := Strafe; m <= Bomb; m++ {
		w.readyAt[m] = w.Tick + AirTurnSeconds*60
		empty = empty && w.Salvos(m) == 0
	}
	if empty {
		w.RecallAircraft()
	}
}

type AirRun struct {
	Mode         FireMode
	Target, Axis Vec
	Start        int
	Points       []Vec
}

// Cross the observer's line of sight. A pass has a fixed ground track,
// even if the observer subsequently moves, turns or changes vehicle.
func AttackAxis(observer, target Vec) Vec {
	dir := target.Sub(observer).Unit()
	if dir.Len() < .99 {
		return V(1, 0)
	}
	return V(-dir.Z, dir.X)
}

func (m FireMode) sweep() (spacing, drift float64) {
	switch m {
	case Strafe:
		return 3, 2
	case Rockets:
		return 7, 4
	}
	return 0, 0
}

// Footprint encloses every possible impact and its blast, including the
// random cross-track error of wing-mounted weapons.
func (m FireMode) Footprint(target, axis Vec) Strip {
	p := m.Profile()
	spacing, drift := m.sweep()
	if spacing == 0 {
		return Strip{target, target, 2 * p.Radius()}
	}
	delta := axis.Mul(float64(p.Count-1) * spacing / 2)
	return Strip{target.Sub(delta), target.Add(delta), 2 * (p.Blast + drift)}
}

func (w *World) beginPass(observer Vec, a FireOrder) {
	r := &AirRun{Mode: a.Mode, Target: a.Target, Axis: AttackAxis(observer, a.Target), Start: a.Start, Points: a.Points}
	w.Flight = r
	w.Battle.Calls[a.Mode]--
	side := V(-r.Axis.Z, r.Axis.X)
	spacing, drift := a.Mode.sweep()
	for i := range a.Points {
		t := float64(i) - float64(len(a.Points)-1)*.5
		p := a.Target.Add(r.Axis.Mul(t * spacing))
		if drift > 0 {
			p = p.Add(side.Mul(drift * (2*w.random() - 1)))
		}
		a.Points[i] = p
	}
}

type AircraftPose struct {
	Pos                      Vec
	Height, Yaw, Pitch, Bank float64
}

func (r *AirRun) Time(tick int, fraction float64) float64 {
	return (float64(tick-r.Start) + fraction) * DT
}

// Seconds relative to the first impact. The diving passes recover through
// a smooth pull-out. Bombing is a level run with a ballistic release.
func (r *AirRun) Pose(t float64) AircraftPose {
	x, h, vertical := 90*t-213, 55-18*t, -18.
	pull := 1.1
	if r.Mode == Bomb {
		x, h, vertical = 90*t, 1+.5*9.81*3.6*3.6, 0
		pull = -1.5
	}
	d := max(0., t-pull)
	accel := min(d, 3.8)
	h += 9 * accel * (d - .5*accel)
	vertical += 9 * accel
	// Bank into a climbing turn once clear of the target.
	turn := max(0., t-2.9)
	angle := turn * .18
	x += 500 * (math.Sin(angle) - angle)
	side := V(-r.Axis.Z, r.Axis.X)
	return AircraftPose{
		Pos:    r.Target.Add(r.Axis.Mul(x)).Add(side.Mul(500 * (1 - math.Cos(angle)))),
		Height: h, Yaw: r.Axis.Heading() + angle, Pitch: math.Atan2(vertical, 90),
		Bank: -.91 * min(1, max(0, t-2.4)),
	}
}

func (r *AirRun) Release(i int) float64 {
	end := float64(i*r.Mode.Profile().Interval) * DT
	switch r.Mode {
	case Rockets:
		return end - .68
	case Bomb:
		return end - 3.6
	default:
		return end - .22
	}
}

// Sample each visible round from its own release point to the exact
// simulated impact. The bomb inherits the plane's horizontal velocity.
func (r *AirRun) Round(i int, t float64) (Vec, float64, bool) {
	start, end := r.Release(i), float64(i*r.Mode.Profile().Interval)*DT
	if t < start || t > end {
		return Vec{}, 0, false
	}
	flight := end - start
	f := (t - start) / flight
	pose := r.Pose(start)
	side := V(-r.Axis.Z, r.Axis.X)
	pos := pose.Pos
	height := pose.Height - 1
	if r.Mode != Bomb {
		pos = pos.Add(side.Mul(float64(1-2*(i%2)) * 2.7)).Add(r.Axis.Mul(1.7))
		height = pose.Height - .6
	}
	return pos.Add(r.Points[i].Sub(pos).Mul(f)), (1 - f) * (height + .5*9.81*flight*flight*f), true
}
