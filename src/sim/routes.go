package sim

import (
	"container/heap"
	"math"
	"slices"
)

// Cost is bounded by the local search budget, independent of the theatre area.
func (w *World) clearLine(u *Unit, a, b Vec) bool {
	d := b.Sub(a)
	// Include the first step when leaving a wall after a blocked turn.
	if a == u.Pos && !w.Passable(a.Add(d.Unit().Mul(firstStep)), u) {
		return false
	}
	steps := max(1, int(math.Ceil(d.Len()/.65)))
	for i := 1; i <= steps; i++ {
		if !w.Passable(a.Add(d.Mul(float64(i)/float64(steps))), u) {
			return false
		}
	}
	return true
}

// Sample the whole segment, since the endpoints can both be on dry
// ground with a marsh between them.
func (w *World) travelTime(a, b Vec, s Spec) float64 {
	d := b.Sub(a)
	length := d.Len()
	steps := max(1, int(math.Ceil(length/grid)))
	var seconds float64
	for i := range steps {
		p := a.Add(d.Mul((float64(i) + .5) / float64(steps)))
		seconds += 1 / w.groundSpeed(p, s)
	}
	return seconds * length / float64(steps)
}

// Even a sharp turn can be made on the move. Charge for the time
// lost slowing down and getting back to cruising speed.
func (w *World) routeTime(u *Unit, path []Vec) (seconds, slowDelay float64) {
	s := w.surfaceSpeeds(u)
	pos, yaw := u.Pos, u.Yaw
	for _, p := range path {
		if p == pos {
			continue
		}
		next := p.Sub(pos).Heading()
		elapsed := w.travelTime(pos, p, s)
		seconds += elapsed
		if pos == u.Pos {
			seconds += math.Abs(Delta(next, yaw)) / hullTurnRate
		} else {
			cruise := p.Sub(pos).Len() / elapsed
			loss := max(0, cruise-bendSpeed(Forward(yaw), Forward(next)))
			seconds += loss * loss / (2 * cruise) * (1/routeBraking + 1/routeAcceleration)
		}
		slowDelay += max(0, elapsed-p.Sub(pos).Len()/s.Field)
		pos, yaw = p, next
	}
	return seconds, slowDelay
}

func (w *World) route(u *Unit, dest Vec) []Vec {
	if !w.canCross(dest, u) {
		return nil
	}
	var best []Vec
	bestTime, slowDelay := math.Inf(1), math.Inf(1)
	consider := func(path []Vec) {
		if len(path) == 0 {
			return
		}
		if seconds, delay := w.routeTime(u, path); seconds < bestTime {
			best, bestTime, slowDelay = path, seconds, delay
		}
	}

	distance := dest.Sub(u.Pos).Len()
	s := w.surfaceSpeeds(u)
	fieldTime := distance / s.Field
	if distance > TileSize {
		consider(w.roadRoute(u, dest))
		if bestTime <= fieldTime {
			return best
		}
	}
	if len(best) == 0 {
		consider(w.localRoute(u, dest, 5000))
	} else if w.clearLine(u, u.Pos, dest) {
		consider([]Vec{dest})
	}

	// Avoid replanning tiny formation adjustments. Even a short rendezvous
	// can justify taking the road when it bypasses a slow stretch.
	const detourThreshold = 2 // seconds
	if slowDelay < detourThreshold {
		return best
	}
	if distance <= TileSize {
		consider(w.roadRoute(u, dest))
	}
	if bestTime > fieldTime+detourThreshold {
		// Span several terrain tiles without expanding every 3 m cell.
		// Limit stride so collision checks stay local on theatre-wide orders.
		stride := min(16, max(1, int(math.Ceil(distance/(16*grid)))))
		clear := func(a, b Vec) bool { return w.clearLine(u, a, b) }
		// Equivalent metres at this vehicle's road speed keep the
		// travel cost on the same scale as the straight-line heuristic.
		cost := func(a, b Vec) float64 { return s.Road * w.travelTime(a, b, s) }
		consider(gridRoute(u.Pos, dest, 1000, stride, clear, cost))
	}
	return best
}

func (w *World) localRoute(u *Unit, dest Vec, budget int) []Vec {
	clear := func(a, b Vec) bool { return w.clearLine(u, a, b) }
	if clear(u.Pos, dest) {
		return []Vec{dest}
	}
	// Prefer room to turn beside walls without ruling out narrow passages.
	cost := func(a, b Vec) float64 {
		length := b.Sub(a).Len()
		if !w.canFit(b, u, Radius+.5) || !w.canFit(a.Add(b).Mul(.5), u, Radius+.5) {
			length += grid
		}
		return length
	}
	path := gridRoute(u.Pos, dest, budget, 1, clear, cost)
	// Smooth grid staircases on the way to a road. Keep turns needed
	// for wall clearance and never skip a mapped road vertex here.
	out := path[:0]
	a := u.Pos
	for i, b := range path {
		if i+1 < len(path) {
			c := path[i+1]
			if c.Sub(a).Len() <= 20*grid && cost(a, c) <= cost(a, b)+cost(b, c) && clear(a, c) {
				continue
			}
		}
		out = append(out, b)
		a = b
	}
	return out
}
func searchRoute(origin, dest Vec, budget int, clear func(Vec, Vec) bool) []Vec {
	if clear(origin, dest) {
		return []Vec{dest}
	}
	return gridRoute(origin, dest, budget, 1, clear, nil)
}

func gridRoute(origin, dest Vec, budget, stride int, clear func(Vec, Vec) bool, edgeCost func(Vec, Vec) float64) []Vec {
	return gridSearch(origin, dest, budget, stride, clear, edgeCost, nil)
}

// Only map orders allow a nearby alternative. An isolated courtyard can
// have a passable floor without a single drivable entrance.
func gridSearch(origin, dest Vec, budget, stride int, clear func(Vec, Vec) bool, edgeCost func(Vec, Vec) float64, alternative func(Vec) bool) []Vec {
	// Join the road network from an off-road position, or navigate an obstacle locally.
	start := coord(origin)
	open := frontier{{start, 0}}
	costs := map[cell]float64{start: 0}
	via := map[cell]cell{}
	nearest, distance := start, math.Inf(1)
	pathTo := func(c cell, path []Vec) []Vec {
		for c != start {
			path = append(path, c.pos())
			c = via[c]
		}
		slices.Reverse(path)
		return path
	}
	for ; len(open) > 0 && budget > 0; budget-- {
		c := heap.Pop(&open).(option).cell
		p := c.pos()
		if c == start {
			p = origin
		}
		distanceToGoal := p.Sub(dest).Len()
		if distanceToGoal < float64(7*stride) && clear(p, dest) {
			return pathTo(c, []Vec{dest})
		}
		if alternative != nil && c != start && distanceToGoal < distance && alternative(p) {
			nearest, distance = c, distanceToGoal
		}
		for _, d := range []cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
			n := cell{c.x + stride*d.x, c.z + stride*d.z}
			q := n.pos()
			cost := costs[c] + q.Sub(p).Len()
			if v, ok := costs[n]; ok && v <= cost {
				continue
			}
			if edgeCost != nil {
				cost = costs[c] + edgeCost(p, q)
				if v, ok := costs[n]; ok && v <= cost {
					continue
				}
			}
			if !clear(p, q) {
				continue
			}
			via[n] = c
			costs[n] = cost
			heap.Push(&open, option{n, cost + 1.15*q.Sub(dest).Len()})
		}
	}
	return pathTo(nearest, nil)
}

// A nearby road may be on the opposite bank. Join it via a bridge
// instead of planning an off-road shortcut through the water.
func (w *World) sameBank(p, q Vec, u *Unit) bool {
	d := q.Sub(p)
	steps := int(math.Ceil(d.Len() / 5))
	for i := 1; i < steps; i++ {
		at := p.Add(d.Mul(float64(i) / float64(steps)))
		if w.Atlas().river(at, 0) && !w.canCross(at, u) {
			return false
		}
	}
	return true
}

// Add temporary junctions at the projections of the start and destination.
// Only the chosen itinerary needs a detailed collision check.
func (w *World) roadRoute(u *Unit, dest Vec) []Vec {
	speeds := w.surfaceSpeeds(u)
	graph := map[Vec][]Vec{}
	link := func(a, b Vec) { graph[a] = append(graph[a], b); graph[b] = append(graph[b], a) }
	access := map[Strip]Vec{}
	connect := func(p Vec, radius float64) {
		seen := map[Strip]bool{}
		for _, t := range tiles(p, p, radius) {
			roads, _ := w.Atlas().Strips(t)
			for _, s := range roads {
				if seen[s] {
					continue
				}
				seen[s] = true
				q := s.Closest(p)
				if q.Sub(p).Len() >= radius || !w.canCross(q, u) || !w.sameBank(p, q, u) {
					continue
				}
				// When both projections lie on one strip, avoid
				// driving out to a junction and doubling back.
				if from, ok := access[s]; ok {
					link(from, q)
				}
				access[s] = q
				link(p, q)
				link(q, s.A)
				link(q, s.B)
			}
		}
	}
	// In open country the nearest road can be over 90 m away.
	// Widen the search only when a long trip has no local access.
	reach := min(2*float64(TileSize), dest.Sub(u.Pos).Len())
	for _, p := range []Vec{u.Pos, dest} {
		connect(p, 90)
		if len(graph[p]) == 0 && reach > 90 {
			connect(p, reach)
		}
		if len(graph[p]) == 0 {
			return nil
		}
	}
	cost := map[Vec]float64{u.Pos: 0}
	parent := map[Vec]Vec{}
	open := map[Vec]bool{u.Pos: true}
	for len(open) > 0 {
		best := math.Inf(1)
		var p Vec
		for v := range open {
			if h := cost[v] + v.Sub(dest).Len(); h < best || h == best && (v.X < p.X || v.X == p.X && v.Z < p.Z) {
				p = v
				best = h
			}
		}
		delete(open, p)
		if p == dest {
			var path []Vec
			for p != u.Pos {
				// A crater can cover a junction. Bypass the whole closed
				// stretch instead of trying to end a leg inside it.
				for parent[p] != u.Pos && w.roadClosed(parent[p], Radius, u) {
					parent[p] = parent[parent[p]]
				}
				if w.clearLine(u, parent[p], p) {
					path = append(path, p)
				} else {
					start := *u
					start.Pos = parent[p]
					budget := 1100
					if start.Pos.Sub(p).Len() > 90 {
						budget = 5000
					}
					part := w.localRoute(&start, p, budget)
					if len(part) == 0 {
						return nil
					}
					slices.Reverse(part)
					path = append(path, part...)
				}
				p = parent[p]
			}
			slices.Reverse(path)
			return path
		}
		for _, neighbors := range [][]Vec{w.Atlas().links[p], graph[p]} {
			for _, v := range neighbors {
				length := p.Sub(v).Len()
				if p == u.Pos || v == dest {
					// Only the links to the two endpoints can run off-road.
					length = speeds.Road * w.travelTime(p, v, speeds)
				}
				d := cost[p] + length
				if old, ok := cost[v]; ok && old <= d {
					continue
				}
				cost[v] = d
				parent[v] = p
				open[v] = true
			}
		}
	}
	return nil
}
