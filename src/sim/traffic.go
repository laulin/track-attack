package sim

import (
	"math"
	"slices"
)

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
	braking := routeBraking * w.brakeGrip(u)
	for _, b := range w.Units {
		if b == u || !w.blocksTraffic(b) {
			continue
		}
		d := b.Pos.Sub(u.Pos)
		along := d.dot(forward)
		r := separation(u, b)
		if along <= 0 || along > r+trafficGap+speed*speed/(2*braking) {
			continue
		}
		side := cross(forward, d)
		if math.Abs(side) >= r {
			continue
		}
		gap := along - math.Sqrt(r*r-side*side)
		lead := max(0, b.Speed*Forward(b.Yaw).dot(forward))
		speed = min(speed, math.Sqrt(lead*lead+2*braking*max(0, gap-trafficGap)))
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

// Plan a pass for the entire slower column, so the fast vehicle never
// needs to squeeze into a gap between two tanks. Check at 4 Hz.
func (w *World) passTraffic(u *Unit) {
	if u.Enemy || u.Leader != 0 || u.Infantry() || u.Landing || w.Tick%15 != 0 {
		return
	}
	dir := u.Path[0].Sub(u.Pos).Unit()
	if dir.dot(Forward(u.Yaw)) < .995 {
		return
	}
	column := []*Unit{u}
	var lead, ahead, width float64
	nearest := math.Inf(1)
	for _, b := range w.Units {
		if b == u || b.Enemy || b.Speed < 1 || b.Landing || !w.blocksTraffic(b) {
			continue
		}
		d := b.Pos.Sub(u.Pos)
		dist := d.dot(dir)
		if dist <= 0 || dist > 85 || math.Abs(cross(dir, d)) > 1.5 || dir.dot(Forward(b.Yaw)) < .995 {
			continue
		}
		if u.Speed < b.Speed-.5 {
			return
		}
		column = append(column, b)
		lead = max(lead, w.speedLimit(b))
		nearest, ahead = min(nearest, dist), max(ahead, dist)
		width = max(width, separation(u, b)+.8)
	}
	if nearest > 36 {
		return
	}
	gain := w.speedLimit(u) - lead
	if gain < 1 {
		return
	}
	// A vehicle parked in a rear slot on a bridge would seal the
	// crossing for crews whose slots are farther along the same road.
	if w.Battle != nil && w.Atlas().river(u.Goal, width) {
		for _, b := range column[1:] {
			d := b.Goal.Sub(u.Goal)
			if d.dot(dir) > 0 && math.Abs(cross(dir, d)) < width {
				return
			}
		}
	}
	// Allow for acceleration from column speed and enough time to
	// gain two clearances before pulling back into the original lane.
	run := max(0, lead*lead-u.Speed*u.Speed) / (2 * routeAcceleration)
	alongside := (ahead+2*width)/gain + gain/(2*routeAcceleration)
	end := run + lead*alongside + ahead + 2*width
	right := V(-dir.Z, dir.X)
	for _, offset := range []float64{-width, width, -width / 2, width / 2} {
		shift := right.Mul(offset)
		path := w.passingLane(u, column, dir, shift, end, lead)
		if path == nil {
			continue
		}
		if math.Abs(offset) == width {
			u.Path = path
			return
		}
		// Share the road only when every other crew can safely yield.
		// Never steer a manually driven vehicle or change a follow order.
		lanes := make([][]Vec, len(column))
		lanes[0] = path
		for i, b := range column[1:] {
			d := b.Pos.Sub(u.Pos)
			if len(b.Path) == 0 || b.Leader != 0 {
				break
			}
			move := right.Mul(-offset - d.dot(right))
			lanes[i+1] = w.passingLane(b, column, dir, move, end-d.dot(dir), 0)
			if lanes[i+1] == nil {
				break
			}
		}
		if lanes[len(lanes)-1] != nil {
			for i, path := range lanes {
				column[i].Path = path
			}
			return
		}
	}
}

// Replace only straight grid steps. Test the departure, passing lane and
// return against the terrain and other traffic before changing either path.
func (w *World) passingLane(u *Unit, column []*Unit, dir, offset Vec, end, lead float64) []Vec {
	start := max(20., 5*offset.Len())
	end = max(end, start+12)
	for i, waypoint := range u.Path {
		leg := waypoint.Sub(u.Pos)
		length := leg.dot(dir)
		if length < 0 || math.Abs(cross(dir, leg)) > .2+.05*length {
			break
		}
		if length < end+start {
			continue
		}
		enter := u.Pos.Add(dir.Mul(start)).Add(offset)
		exit := u.Pos.Add(dir.Mul(end)).Add(offset)
		back := u.Pos.Add(leg.Mul((end + start) / length))
		// A soft shoulder can be slower than staying in line.
		s := w.surfaceSpeeds(u)
		onRoad := w.Road(u.Pos)
		for d := start; d <= end; d += 5 {
			p := enter.Add(dir.Mul(d - start))
			if u.equipmentSpeed(w.groundSpeed(p, s)) <= lead || onRoad && !w.Road(p) {
				return nil
			}
		}
		from := u.Pos
		for _, to := range []Vec{enter, exit, back} {
			if !w.clearLine(u, from, to) {
				return nil
			}
			for _, other := range w.Units {
				if w.blocksTraffic(other) && !slices.Contains(column, other) &&
					(Strip{from, to, 0}).Distance(other.Pos) < separation(u, other)+.3 {
					return nil
				}
			}
			from = to
		}
		return append([]Vec{enter, exit, back}, u.Path[i:]...)
	}
	return nil
}
