package sim

import (
	"cmp"
	"math"
	"slices"
)

type OrderKind int

const (
	Move OrderKind = iota
	AttackMove
	Engage
	AreaFire
	Halt
)

// Enemy is one-based relative to the enemy roster, just like Directive.
// A zero facing leaves the driver on the bearing of the last leg.
type MapOrder struct {
	Kind   OrderKind
	Point  Vec
	Facing Vec
	Enemy  int  `json:",omitempty"`
	Smoke  bool `json:",omitempty"`
}

type FormationPlace struct {
	Crew  int
	Point Vec
	Valid bool
}

func (w *World) OnMap(p Vec) bool {
	if w.Battle != nil {
		return w.Atlas().Inside(p)
	}
	return math.Max(math.Abs(p.X), math.Abs(p.Z)) <= Limit
}

// Check nearby positions in order of distance. Use metre precision near
// walls, then the route planner's grid for wider rivers and obstacles.
var slotOffsets = func() []Vec {
	var offsets []Vec
	for x := -60; x <= 60; x++ {
		for z := -60; z <= 60; z++ {
			if x*x+z*z <= 144 || x%grid == 0 && z%grid == 0 {
				offsets = append(offsets, V(float64(x), float64(z)))
			}
		}
	}
	slices.SortStableFunc(offsets, func(a, b Vec) int { return cmp.Compare(a.dot(a), b.dot(b)) })
	return offsets
}()

func (w *World) freeSlot(u *Unit, p Vec, placed []FormationPlace, parked []*Unit) bool {
	if !w.Passable(p, u) || w.Battle == nil && !w.Passable(coord(p).pos(), u) {
		return false
	}
	for _, other := range parked {
		if p.Sub(other.Pos).Len() < separation(u, other)+.5 {
			return false
		}
	}
	for _, prev := range placed {
		if prev.Valid && p.Sub(prev.Point).Len() < separation(u, w.Units[prev.Crew])+1 {
			return false
		}
	}
	return true
}

// Both the order preview and the driver use these positions. Centre each
// row laterally and subtract the centroid along the direction of travel.
func (w *World) Places(group []int, target, facing Vec) []FormationPlace {
	var center Vec
	var places []FormationPlace
	for _, i := range group {
		if i >= 0 && i < w.Pilots() && w.present(w.Units[i]) && !w.Units[i].Enemy {
			center = center.Add(w.Units[i].Pos)
			places = append(places, FormationPlace{Crew: i})
		}
	}
	n := len(places)
	if n == 0 || !w.OnMap(target) {
		for i := range places {
			places[i].Point = target
		}
		return places
	}
	var parked []*Unit
	for i, other := range w.Units {
		if (other.Enemy && !other.Seen) || !w.blocksTraffic(other) || len(other.Path) > 0 || slices.Contains(group, i) {
			continue
		}
		if other.Pos.Sub(target).Len() < 120 {
			parked = append(parked, other)
		}
	}
	dir := facing.Unit()
	if dir.Len() < .5 {
		dir = target.Sub(center.Mul(1 / float64(n))).Unit()
		if dir.Len() < .5 {
			dir = Forward(w.Units[places[0].Crew].Yaw)
		}
	}
	right := V(-dir.Z, dir.X)
	var meanRow float64
	for j := range places {
		meanRow += float64(j/3) / float64(n)
	}
	for j := range places {
		row := j / 3
		columns := min(3, n-row*3)
		side := float64(j%3) - float64(columns-1)/2
		p := target.Add(right.Mul(11 * side)).Add(dir.Mul(12 * (meanRow - float64(row))))
		slot := &places[j]
		slot.Point = p
		u := w.Units[slot.Crew]
		if u.Landing {
			onLand := *u
			onLand.Landing = false
			u = &onLand
		}
		for _, offset := range slotOffsets {
			q := p.Add(offset)
			if w.freeSlot(u, q, places[:j], parked) {
				slot.Point, slot.Valid = q, true
				break
			}
		}
	}
	return places
}

func (w *World) MapMove(group []int, target, facing Vec, advance, queue bool) {
	kind := Move
	if advance {
		kind = AttackMove
	}
	failed := false
	for _, slot := range w.Places(group, target, facing) {
		if !slot.Valid || !w.issue(slot.Crew, MapOrder{Kind: kind, Point: slot.Point, Facing: facing}, queue) {
			failed = true
		}
	}
	if failed {
		w.Notify("Destination unreachable")
	}
}

func (w *World) MapAttack(group []int, target *Unit, queue bool) {
	index := slices.Index(w.Units[w.Pilots():], target)
	if target == nil || index < 0 || !target.Enemy || !w.present(target) {
		w.Notify("Target lost")
		return
	}
	for _, i := range group {
		w.issue(i, MapOrder{Kind: Engage, Enemy: index + 1, Point: target.Last}, queue)
	}
	w.Notify("Target designated · " + target.Label())
}

func (u *Unit) CanFireArea() bool {
	return u.Role == "M21" || u.Role == "M8" || u.Role == "M105" || u.Role == "AVRE"
}

func (u *Unit) AreaInRange(point Vec) bool {
	d := point.Sub(u.SightPosition(u.gunView())).Len()
	return u.CanFireArea() && d >= mortarMinRange && d <= carrierRange
}

func (w *World) AreaSmoke() bool { return w.Battle != nil && w.Battle.Round == smoke }

// AfterRoute returns a copy for previewing queued orders from the end
// of the current route. Engagements have no fixed destination.
func (u *Unit) AfterRoute() Unit {
	planned := *u
	if len(u.Path) > 0 {
		planned.Pos = u.Path[len(u.Path)-1]
	}
	if o := u.CurrentOrder; o != nil && o.Facing != (Vec{}) {
		planned.Yaw = o.Facing.Heading()
	}
	return planned
}

func (u *Unit) PreviewMove(o MapOrder) {
	if o.Kind == Move || o.Kind == AttackMove {
		u.Pos = o.Point
		if o.Facing != (Vec{}) {
			u.Yaw = o.Facing.Heading()
		}
	}
}

// AreaPreview covers the widest pattern among the guns that can take the order.
func (w *World) AreaPreview(group []int, point Vec, queue bool) (FireProfile, int) {
	var area FireProfile
	count := 0
	if !w.OnMap(point) {
		return area, count
	}
	useSmoke := w.AreaSmoke()
	for _, i := range group {
		if i < 0 || i >= w.Pilots() {
			continue
		}
		u := w.Units[i]
		if !w.present(u) || u.Enemy || !u.CanFireArea() || u.Cannon || u.AreaAmmo(useSmoke) == 0 {
			continue
		}
		if queue {
			planned := u.AfterRoute()
			for _, o := range u.Queue {
				planned.PreviewMove(o)
			}
			u = &planned
		}
		if !u.AreaInRange(point) {
			continue
		}
		count++
		if p := u.AreaProfile(point, useSmoke); p.Radius() > area.Radius() {
			area = p
		}
	}
	return area, count
}

func (w *World) MapArea(group []int, point Vec, queue bool) {
	w.mapArea(group, point, queue, w.AreaSmoke())
}

func (w *World) mapArea(group []int, point Vec, queue, useSmoke bool) {
	accepted, empty := false, false
	for _, i := range group {
		if i < 0 || i >= w.Pilots() {
			continue
		}
		u := w.Units[i]
		if u.CanFireArea() && w.OnMap(point) {
			if u.AreaAmmo(useSmoke) == 0 {
				empty = true
				continue
			}
			order := MapOrder{Kind: AreaFire, Point: point, Smoke: useSmoke}
			if w.issue(i, order, queue) {
				accepted = true
			}
		}
	}
	if accepted {
		w.Notify("Area fire · One round per gun")
	} else if empty {
		w.Notify("Area fire · Selected ammunition empty")
	} else {
		w.Notify("Area fire · M21, M8, M4 (105) or AVRE · 65–1200 m")
	}
}

func (u *Unit) busy() bool {
	return len(u.Path) > 0 || u.Directive != (Directive{}) || u.CurrentOrder != nil
}

func (w *World) issue(i int, order MapOrder, queue bool) bool {
	if i < 0 || i >= w.Pilots() {
		return false
	}
	u := w.Units[i]
	if !w.present(u) || u.Enemy {
		return false
	}
	if queue && (u.busy() || len(u.Queue) > 0) {
		u.Queue = append(u.Queue, order)
		w.Notify("Order queued · " + u.Label())
		return true
	}
	switch order.Kind {
	case Engage:
		d := Directive{EnemyTarget: order.Enemy}
		if w.enemyByID(order.Enemy) == nil {
			return false
		}
		w.Stop(i)
		u.Directive = d
		w.direct(i)
	case AreaFire:
		if !u.AreaInRange(order.Point) || u.Cannon || u.AreaAmmo(order.Smoke) == 0 {
			return false
		}
		w.Stop(i)
		u.CurrentOrder = &order
	default:
		return w.planOrder(i, order.Point, &order)
	}
	return true
}

// Complete an attack or follow directive without discarding later orders.
func (w *World) finishDirective(i int) {
	u := w.Units[i]
	queue := u.Queue
	w.Stop(i)
	u.Queue = queue
}

func (w *World) nextOrder(i int) {
	u := w.Units[i]
	if u.busy() || len(u.Queue) == 0 {
		return
	}
	order, rest := u.Queue[0], u.Queue[1:]
	if !w.issue(i, order, false) {
		w.Notify("Order skipped · " + u.Label())
	}
	u.Queue = rest
}

func (u *Unit) Advancing() bool {
	return u.CurrentOrder != nil && u.CurrentOrder.Kind == AttackMove
}

// Keep the route intact while the gunner engages. Resume as soon as the
// last clear shot is gone, including when a contact disappears into cover.
func (w *World) holdForContact(u *Unit) bool {
	if !u.Advancing() || u.Cannon || !u.hasCombatRounds() {
		return false
	}
	target, visible := w.nearestContact(u)
	if !visible {
		return false
	}
	_, clear, _ := w.assignedLine(u, Contact{Unit: target})
	return clear
}

func (w *World) completeMapOrder(u *Unit) {
	order := u.CurrentOrder
	if order == nil || len(u.Path) > 0 {
		return
	}
	if order.Kind == AreaFire {
		if !u.AreaInRange(order.Point) || u.Cannon || u.AreaAmmo(order.Smoke) == 0 {
			w.Notify("Area fire unavailable · " + u.Label())
		} else {
			if u.Reload > 0 || u.Suppressed(w.Tick) || !w.stationary(u) {
				return
			}
			w.fireIndirect(u, order.Point, order)
		}
	} else if order.Facing != (Vec{}) {
		angle := Delta(order.Facing.Heading(), u.Yaw)
		rate := u.turnRate()
		w.turnHull(u, max(-rate, min(rate, angle/DT)))
		if u.Gunner.Track == 0 {
			u.layGun(order.Facing.Heading(), w.Tick)
		}
		if math.Abs(angle) > rate*DT {
			return
		}
	}
	u.CurrentOrder = nil
}
