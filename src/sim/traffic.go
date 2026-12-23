package sim

import "math"

// A circle enclosing the tracks also leaves room for a pivot on the spot.
func separation(a, b *Unit) float64 {
	if a.armoured() && b.armoured() {
		return 3.2 * (a.Type.ModelScale() + b.Type.ModelScale())
	}
	if b.Type == Pillbox {
		return 5
	}
	return 3.35
}

// A reinforcement can arrive at a site occupied since deployment.
func (w *World) occupiedByTank(u *Unit) bool {
	for _, b := range w.Units {
		if b != u && b.armoured() && b.HP > 0 && !b.Escaped && b.Arrival <= w.Tick && u.Pos.Sub(b.Pos).Len() < separation(u, b) {
			return true
		}
	}
	return false
}

// A garrison occupies its building, so only the walls obstruct traffic.
func (w *World) blocksTraffic(u *Unit) bool {
	return w.present(u) && u.Garrison == 0 && (u.Enemy || !u.Infantry())
}

func (w *World) blocker(u *Unit, from, to Vec) *Unit {
	for _, b := range w.Units {
		if b == u || !w.blocksTraffic(b) {
			continue
		}
		d := to.Sub(b.Pos)
		r := separation(u, b)
		if d.dot(d) >= r*r {
			continue
		}
		prev := from.Sub(b.Pos)
		if d.dot(d) < prev.dot(prev) {
			return b
		}
	}
	return nil
}

// Keep the stopping gap within the short probe used by avoidTraffic.
const trafficGap = .33

// Leave braking room to the first vehicle in the hull's path. Match a
// moving column's forward speed and stop just short of a parked vehicle.
func (w *World) trafficSpeed(u *Unit, forward Vec, speed float64) float64 {
	for _, b := range w.Units {
		if b == u || !w.blocksTraffic(b) {
			continue
		}
		d := b.Pos.Sub(u.Pos)
		along := d.dot(forward)
		r := separation(u, b)
		if along <= 0 || along > r+trafficGap+speed*speed/(2*routeBraking) {
			continue
		}
		side := cross(forward, d)
		if math.Abs(side) >= r {
			continue
		}
		gap := along - math.Sqrt(r*r-side*side)
		lead := max(0, b.Speed*Forward(b.Yaw).dot(forward))
		speed = min(speed, math.Sqrt(lead*lead+2*routeBraking*max(0, gap-trafficGap)))
	}
	return speed
}

// Wait briefly for a moving column. For a stationary obstacle, rejoin
// the existing itinerary just beyond it without replanning the whole map.
func (w *World) avoidTraffic(u *Unit) bool {
	b := w.blocker(u, u.Pos, u.Pos.Add(Forward(u.Yaw).Mul(.4)))
	if b == nil && w.Passable(u.Pos.Add(Forward(u.Yaw).Mul(firstStep)), u) {
		return false
	}
	if b != nil && b.Speed > .1 {
		return true
	}
	if b != nil && u.Pos.Sub(u.Goal).Len() < separation(u, b)+1 {
		u.Path = nil
		return true
	}
	clear := w.trafficLine(u)
	for i, p := range u.Path {
		d := p.Sub(u.Pos)
		if d.Len() < 15 && i+1 < len(u.Path) {
			continue
		}
		rest := u.Path[i+1:]
		if d.Len() > 22 {
			p = u.Pos.Add(d.Unit().Mul(22))
			rest = u.Path[i:]
		}
		path := searchRoute(u.Pos, p, 160, clear)
		if len(path) == 0 {
			return false
		}
		u.Path = append(path, rest...)
		return true
	}
	return false
}

const firstStep = routeAcceleration * DT * DT

// Cache nearby traffic for a local search, both for the platoon and for
// assault tanks that need to get around a stationary vehicle.
func (w *World) trafficLine(u *Unit) func(Vec, Vec) bool {
	near := []*Unit{}
	for _, v := range w.Units {
		if v != u && w.blocksTraffic(v) && v.Pos.Sub(u.Pos).Len() < 32 {
			near = append(near, v)
		}
	}
	return func(a, c Vec) bool {
		for _, v := range near {
			r := separation(u, v) + .45
			if (Strip{a, c, 0}).Distance(v.Pos) < r && (a.Sub(v.Pos).Len() >= r || c.Sub(a).dot(a.Sub(v.Pos)) < 0) {
				return false
			}
		}
		return w.clearLine(u, a, c)
	}
}

func (w *World) assaultHeading(u *Unit, delta Vec) float64 {
	// Commit to a side when passing a stationary vehicle. Picking
	// a fresh tangent every quarter second can make a tank circle it.
	a := &u.Tactics
	for len(a.Detour) > 0 && a.Detour[0].Sub(u.Pos).Len() < 1 {
		a.Detour = a.Detour[1:]
	}
	if w.Tick >= a.RouteAt {
		a.Detour = nil
		next := u.Pos.Add(delta.Unit().Mul(2))
		if v := w.blocker(u, u.Pos, next); v != nil && math.Abs(v.Speed) < .1 {
			p := u.Pos.Add(delta.Unit().Mul(min(22, delta.Len())))
			a.Detour = searchRoute(u.Pos, p, 160, w.trafficLine(u))
			a.RouteAt = w.Tick + 2*60
			if len(a.Detour) > 0 {
				a.RouteAt = w.Tick + 15*60
			}
		}
	}
	if len(a.Detour) > 0 {
		return a.Detour[0].Sub(u.Pos).Heading()
	}
	return delta.Heading()
}
