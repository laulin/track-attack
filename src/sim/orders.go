package sim

import (
	"container/heap"
	"fmt"
	"math"
	"slices"
)

const grid = 3

type cell struct{ x, z int }

func coord(p Vec) cell  { return cell{int(math.Round(p.X / grid)), int(math.Round(p.Z / grid))} }
func (c cell) pos() Vec { return V(float64(c.x*grid), float64(c.z*grid)) }

type option struct {
	cell
	score float64
}
type frontier []option

func (f frontier) Len() int           { return len(f) }
func (f frontier) Less(i, j int) bool { return f[i].score < f[j].score }
func (f frontier) Swap(i, j int)      { f[i], f[j] = f[j], f[i] }
func (f *frontier) Push(x any)        { *f = append(*f, x.(option)) }
func (f *frontier) Pop() any          { a := *f; v := a[len(a)-1]; *f = a[:len(a)-1]; return v }

// Use the same footprint and road speeds for planning as for manual driving.
func (w *World) path(u *Unit, dest Vec) []Vec {
	if w.Battle != nil {
		return w.route(u, dest)
	}
	speeds := w.surfaceSpeeds(u)
	start, goal := coord(u.Pos), coord(dest)
	if !w.Passable(goal.pos(), u) {
		return nil
	}
	parents := map[cell]cell{}
	costs := map[cell]float64{start: 0}
	free := map[cell]bool{start: true}
	open := &frontier{{start, 0}}
	for _, other := range w.Units {
		if other == u || other.HP <= 0 || other.Enemy || len(other.Path) > 0 {
			continue
		}
		c := coord(other.Pos)
		r := separation(u, other) + .5
		if other.Pos.Sub(goal.pos()).Len() < r {
			continue
		}
		for x := -2; x <= 2; x++ {
			for z := -2; z <= 2; z++ {
				n := cell{c.x + x, c.z + z}
				if n != start && other.Pos.Sub(n.pos()).Len() < r {
					free[n] = false
				}
			}
		}
	}
	for _, b := range w.Units {
		if b.Type == Pillbox && b.HP > 0 {
			c := coord(b.Pos)
			for x := -2; x <= 2; x++ {
				for z := -2; z <= 2; z++ {
					n := cell{c.x + x, c.z + z}
					if b.Pos.Sub(n.pos()).Len() < 5.6 {
						free[n] = false
					}
				}
			}
		}
	}
	for open.Len() > 0 {
		c := heap.Pop(open).(option).cell
		if c == goal {
			path := []Vec{goal.pos()}
			for c != start {
				c = parents[c]
				if c != start {
					path = append(path, c.pos())
				}
			}
			slices.Reverse(path)
			// Finish on the requested coordinates without overshooting
			// and reversing on the last, fractional grid step.
			previous := u.Pos
			if len(path) > 1 {
				previous = path[len(path)-2]
			}
			if goal.pos() != dest && w.clearLine(u, previous, dest) {
				path[len(path)-1] = dest
			}
			return path
		}
		for _, d := range []cell{{0, -1}, {1, 0}, {-1, 0}, {0, 1}, {1, -1}, {-1, -1}, {1, 1}, {-1, 1}} {
			n := cell{c.x + d.x, c.z + d.z}
			if _, ok := free[n]; !ok {
				free[n] = w.Passable(n.pos(), u)
			}
			if !free[n] {
				continue
			}
			gap := n.pos().Sub(c.pos())
			cost := costs[c] + gap.Len()
			if !w.Road(n.pos()) {
				cost += gap.Len() * (speeds.Road/speeds.Field - 1)
			}
			if prev, ok := costs[n]; ok && prev <= cost {
				continue
			}
			if !w.Passable(c.pos().Add(gap.Mul(.5)), u) || (math.Abs(n.pos().Z-River) < 12 || math.Abs(c.pos().Z-River) < 12) && n.x != c.x {
				continue
			}
			costs[n] = cost
			parents[n] = c
			heap.Push(open, option{n, cost + goal.pos().Sub(n.pos()).Len()})
		}
	}
	return nil
}
func (w *World) Select(i int) bool {
	if w.team != nil && (w.driver(i) > 0 || w.Vehicle(0) < 0) {
		return false
	}
	if i < 0 || i >= w.Pilots() || w.Units[i].Enemy || w.Units[i].HP == 0 {
		return false
	}
	if i != w.Active {
		w.leaveSeat(w.Active)
	}
	w.Active = i
	if w.team != nil {
		w.team[0].vehicle = i
	}
	return true
}

// Keep existing routes on a seat change. An idle vehicle must come to
// rest so its crew can repair it.
func (w *World) leaveSeat(i int) {
	if u := w.Units[i]; len(u.Path) == 0 && !u.Landing {
		u.Speed = 0
	}
}

// Automatic transfers follow the numbered roster, wrapping past the last crew.
func (w *World) transferCrew() bool {
	if w.team != nil {
		return w.assignCrews()
	}
	if w.Player().HP > 0 {
		return true
	}
	count := w.Pilots()
	for offset := 1; offset < count; offset++ {
		i := (w.Active + offset) % count
		u := w.Units[i]
		if !u.Escaped && u.Arrival <= w.Tick && w.Select(i) {
			w.Notify(fmt.Sprintf("Control transferred · Vehicle %d · %s", i+1, u.Label()))
			return true
		}
	}
	return false
}

func (w *World) Stop(i int) {
	if i < 0 || i >= w.Pilots() {
		return
	}
	u := w.Units[i]
	u.Gunner = gunner{}
	u.Tactics = tactics{}
	u.Directive = Directive{}
	u.CurrentOrder, u.Queue = nil, nil
	u.Sweeping = false
	u.Path = nil
	u.Speed = 0
}
func (w *World) Order(i int, v Vec) bool {
	return w.planOrder(i, v, nil)
}

func (w *World) planOrder(i int, v Vec, order *MapOrder) bool {
	if i < 0 || i >= w.Pilots() {
		return false
	}
	u := w.Units[i]
	if u.Enemy || u.HP == 0 {
		return false
	}
	start := u
	if u.Landing {
		onLand := *u
		onLand.Pos = u.Craft.Exit()
		onLand.Landing = false
		start = &onLand
	}
	path := w.path(start, v)
	if len(path) == 0 && order != nil {
		// Search once from the driver's side of the obstruction. Retrying
		// the full routing graph for every adjacent grid point is costly.
		clear := func(a, b Vec) bool { return w.clearLine(start, a, b) }
		free := func(p Vec) bool {
			for _, other := range w.Units[:w.Pilots()] {
				if other != u && w.present(other) {
					park := other.Pos
					if len(other.Path) > 0 {
						park = other.Goal
					}
					if park.Sub(p).Len() < separation(u, other)+.5 {
						return false
					}
				}
			}
			return true
		}
		path = gridSearch(start.Pos, v, 5000, 1, clear, nil, free)
	}
	if len(path) == 0 {
		w.Notify("Destination unreachable")
		return false
	}
	u.Directive = Directive{}
	if order != nil {
		v = path[len(path)-1]
		order.Point = v
	}
	u.CurrentOrder, u.Queue = order, nil
	u.Sweeping = false
	u.Path = path
	u.Goal = v
	u.Wait = 0
	u.PlanVersion = w.Revision
	w.Notify("Order received · " + u.Label())
	return true
}
func (w *World) follow(u *Unit) {
	if u.Wait == 30 && w.avoidTraffic(u) {
		u.Wait = 0
		return
	}
	if u.Wait > 75 || w.Battle == nil && u.PlanVersion != w.Revision {
		u.Path = w.path(u, u.Goal)
		u.Wait = 0
		u.PlanVersion = w.Revision
		if len(u.Path) == 0 {
			if !u.Enemy {
				w.Notify("Route blocked")
			}
			u.Speed = 0
			return
		}
	}
	w.driveRoute(u)
}
func (w *World) observe(view int) {
	crews := w.Units[:w.Pilots()]
	w.observeBunkers(crews, view)
	for _, e := range w.Units {
		if !e.Enemy || e.HP == 0 {
			continue
		}
		// Keep an explicitly assigned contact while the player can still
		// see it. Once lost, only normal detection or a new mark can reacquire it.
		seen, nearby, assigned := false, false, false
		for _, a := range crews {
			if w.Visible(a, e) || e.FireSeenUntil > w.Tick && !a.Landing && w.exposed(a, e, a.spottingView()) {
				seen = true
				break
			}
			nearby = nearby || w.detectsNearby(a, e)
			if e.Seen && a.HP > 0 && w.AttackTarget(a) == e {
				assigned = true
			}
		}
		if !seen {
			e.FireSeenUntil = 0
		}
		if assigned && !seen {
			for slot, observer := range w.drivers() {
				if w.exposed(observer, e, w.station(slot, view)) {
					seen = true
					break
				}
			}
		}
		seen = seen || w.krinkeltReport(e)
		if seen || nearby {
			w.spotEnemy(e, !seen)
			w.reportEncounter(e)
		} else {
			e.Seen, e.ProximityOnly = false, false
		}
	}
}
func (w *World) resolve() {
	alive := w.transferCrew()
	if w.Captured {
		w.Won = true
	}
	if !w.Won && !alive {
		w.Lost = true
	}
}
