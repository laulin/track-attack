package sim

import "math"

const (
	routeAcceleration = 2.4 // m/s²
	routeBraking      = 3.2 // 17.4 m to stop from 38 km/h
	arrivalRadius     = .25
	minPreview        = 3. // metres
)

func (u *Unit) lookAhead() float64 { return max(minPreview, u.Speed*.95) }

// Aim partway down the next leg. A row of short grid steps should feel
// like one curve, while a building or a parked tank must still be respected.
func (w *World) routeTarget(u *Unit) Vec {
	path := u.Path
	target := path[0]
	ahead := u.lookAhead() - target.Sub(u.Pos).Len()
	if ahead <= 0 || len(path) == 1 {
		return target
	}
	clear := w.trafficLine(u)
	for _, p := range path[1:] {
		leg := p.Sub(target)
		length := leg.Len()
		if length > ahead {
			p = target.Add(leg.Mul(ahead / length))
		}
		if !clear(u.Pos, p) {
			break
		}
		target = p
		ahead -= length
		if ahead <= 0 {
			break
		}
	}
	return target
}

// The change in velocity is proportional to the difference between
// unit headings. Shallow road bends need no reduction in speed.
func bendSpeed(from, to Vec) float64 {
	return 3 / max(.01, to.Sub(from).Len())
}

// Limit speed at each upcoming bend and work backwards from it using
// v² = vCorner² + 2ad. Only inspect the braking distance ahead.
func (w *World) routeSpeed(u *Unit) float64 {
	speed := w.speedLimit(u)
	if w.Battle == nil {
		speed *= .74
	}
	speed2 := speed * speed
	braking := routeBraking * w.brakeGrip(u)
	dist := u.Path[0].Sub(u.Pos).Len()
	dir := Forward(u.Yaw)
	for i, p := range u.Path {
		if dist > speed2/(2*braking)+minPreview {
			break
		}
		if i == len(u.Path)-1 {
			// Rounding the last few corners shortens the stopping distance.
			remaining := max(dist-minPreview, p.Sub(u.Pos).Len())
			speed2 = min(speed2, 2*braking*max(0, remaining-arrivalRadius/2))
			break
		}
		leg := u.Path[i+1].Sub(p)
		if leg.Len() < .001 {
			continue
		}
		next := leg.Unit()
		corner := bendSpeed(dir, next)
		speed2 = min(speed2, corner*corner+2*braking*max(0, dist-minPreview))
		dir = next
		dist += leg.Len()
	}
	return math.Sqrt(speed2)
}

func (w *World) driveRoute(u *Unit) {
	forward := Forward(u.Yaw)
	for len(u.Path) > 1 {
		d := u.Path[0].Sub(u.Pos)
		// A rounded corner passes beside the waypoint. Retire it when it
		// falls behind the hull without spending a frame stationary.
		if d.Len() > arrivalRadius {
			if d.dot(forward) > 0 || d.Len() > u.lookAhead() {
				break
			}
			// A detour can begin behind us. Never discard it just because
			// the next point is ahead on the other side of a wall.
			next := u.Path[1].Sub(u.Pos)
			check := u.Pos.Add(next.Unit().Mul(min(next.Len(), u.lookAhead())))
			if next.dot(forward) <= 0 || !w.trafficLine(u)(u.Pos, check) {
				break
			}
		}
		u.Path = u.Path[1:]
	}
	remaining := u.Path[0].Sub(u.Pos).Len()
	if len(u.Path) == 1 && remaining <= arrivalRadius {
		w.advanceHull(u, 0, routeBraking)
		if u.Speed == 0 {
			u.Path = nil
		}
		return
	}
	aim := w.routeTarget(u).Sub(u.Pos)
	distance, angle := aim.Len(), Delta(aim.Heading(), u.Yaw)
	speed := w.routeSpeed(u)
	// A wall or the end of the route can shorten the preview. Leave
	// enough room to stop if the turn is still blocked on the next step.
	if distance < minPreview && distance > arrivalRadius {
		speed = min(speed, math.Sqrt(2*routeBraking*w.brakeGrip(u)*(distance-arrivalRadius/2)))
	}
	// The arc through the aim point has radius d / (2 sin(angle)).
	// Limit entry speed to what the tracks can steer through that arc.
	rate := u.turnRate()
	switch {
	case math.Abs(angle) > math.Pi/2:
		speed = 0
	case u.Speed == 0 && math.Abs(angle) > .12:
		speed = 0
	case math.Abs(angle) > .01:
		speed = min(speed, .5*rate*distance/math.Sin(math.Abs(angle)))
	}
	// Retain steering authority at walking speed and when turning in place.
	gain := max(2.5, 2*u.Speed/max(distance, .1))
	w.turnHull(u, max(-rate, min(rate, angle*gain)))
	trying := speed > 0
	speed = w.trafficSpeed(u, Forward(u.Yaw), speed)
	accel := routeAcceleration
	if u.Speed > speed {
		accel = routeBraking
	}
	w.advanceHull(u, speed, accel)
	if trying && u.Speed == 0 {
		u.Wait++
	} else {
		u.Wait = 0
	}
}
