package sim

import (
	"iter"
	"math"
	"slices"
)

// Terrain bunkers can be marked just like units, without counting them
// as extra defenders in the mission objectives.
type Contact struct {
	Unit   *Unit
	Bunker *Object
}

func (c Contact) Hostile() bool {
	return c.Bunker != nil || c.Unit != nil && c.Unit.Enemy
}

func (c Contact) Position() Vec {
	if c.Bunker != nil {
		return c.Bunker.Vec
	}
	return c.Unit.Pos
}

func (c Contact) Label() string {
	if c.Bunker != nil || c.Unit.Role == "CAS" {
		return "Pillbox"
	}
	if c.Unit.Role == "BUNK" {
		return "Bunker"
	}
	return c.Unit.Label()
}

func (c Contact) fortified() bool {
	return c.Bunker != nil || c.Unit != nil && c.Unit.Type == Pillbox && !c.Unit.Infantry()
}

func (c Contact) height(tick int) float64 {
	if c.Unit != nil {
		return c.Unit.hitHeight(tick)
	}
	return bunkerHeight
}

// Sample the centre, roof and edges independently. The commander and every
// gunner need their own clear line, even after the position has been marked.
func (w *World) bunkerLine(u *Unit, view int, c Contact, limit float64) (Sight, bool) {
	from, height := u.SightPosition(view), u.EyeHeight(view)
	to := c.Position()
	delta := to.Sub(from)
	if delta.Len() > limit || w.obscured(from, to) {
		return Sight{}, false
	}
	f := delta.Unit()
	side := V(-f.Z, f.X)
	top := c.height(w.Tick)
	for _, offset := range [...]float64{0, -3, 3} {
		d := delta.Add(side.Mul(offset))
		for _, y := range [...]float64{top / 2, top - .08} {
			s := Sight{d.Heading(), math.Atan2(y-height, d.Len())}
			h := w.castRay(u, from, s, height, min(limit, d.Len()+.01))
			if c.Unit != nil && h.Unit == c.Unit || c.Bunker != nil && h.Object == c.Bunker {
				return s, true
			}
		}
	}
	return Sight{}, false
}

func (w *World) SightTarget(s Sight, view int) *Unit {
	return w.SightContact(s, view).Unit
}

// SightContact is shared by the HUD and the manual attack order. The player
// may identify a visible silhouette beyond the crew's automatic sight radius.
func (w *World) SightContact(s Sight, view int) Contact {
	return w.sightContact(s, view, w.Inspect(s, view))
}

func (w *World) sightContact(s Sight, view int, hit Hit) Contact {
	u := w.Player()
	if u.HP <= 0 || u.Arrival > w.Tick {
		return Contact{}
	}
	from := u.SightPosition(view)
	limit := w.sightLimit(u, from)
	var target Contact
	if t := hit.Unit; t != nil {
		if t.HP <= 0 || t.Pos.Sub(from).Len() > limit || w.obscured(from, t.Pos) {
			return Contact{}
		}
		target.Unit = t
		if t.Enemy {
			return target
		}
	}
	if o := hit.Object; o != nil && o.Kind == Bunker && o.HP > 0 && !w.obscured(from, o.Vec) {
		return Contact{Bunker: o}
	}

	// A friendly tank or hedge can cover the slit while leaving part of
	// the concrete visible. Allow a small angular margin at long range.
	dir, slope := Forward(s.Yaw), math.Tan(s.Pitch)
	best := limit
	consider := func(c Contact, r Rect) {
		margin := min(2.5, .003*r.Vec.Sub(from).Len())
		r.W += 2 * margin
		r.D += 2 * margin
		d := rayBox(from, dir, r, best)
		y := u.EyeHeight(view) + slope*d
		if d >= best || y < -margin || y > c.height(w.Tick)+margin {
			return
		}
		if _, ok := w.bunkerLine(u, view, c, limit); ok {
			target, best = c, d
		}
	}
	for _, t := range w.Units {
		if t == u || t.HP <= 0 || t.Arrival > w.Tick || t.Landing || t.Escaped {
			continue
		}
		r := Rect{t.Pos, t.width(), t.width()}
		c := Contact{Unit: t}
		if c.fortified() {
			consider(c, r)
			continue
		}
		if hit.Object == nil {
			continue
		}
		d := rayBox(from, dir, r, best)
		y := u.EyeHeight(view) + slope*d
		if d < best && y >= 0 && y <= t.hitHeight(w.Tick) && w.exposed(u, t, view) {
			target, best = c, d
		}
	}
	if w.Battle != nil {
		for o := range w.Near(from, from.Add(dir.Mul(best)), 3) {
			if o.Kind == Bunker && o.HP > 0 {
				consider(Contact{Bunker: o}, o.Rect)
			}
		}
	}
	return target
}

// An offset sight can cross a forest boundary. Stay within both its
// local range and the vehicle's rendering distance.
func (w *World) sightLimit(u *Unit, from Vec) float64 {
	limit := w.visibilityAt(from)
	if from != u.Pos {
		limit = min(limit, w.visibilityAt(u.Pos))
	}
	return limit
}

func (w *World) exposed(u, t *Unit, view int) bool {
	from := u.SightPosition(view)
	limit := w.sightLimit(u, from)
	if !w.present(u) || !w.present(t) || t.Pos.Sub(from).Len() > limit || w.obscured(from, t.Pos) {
		return false
	}
	c := Contact{Unit: t}
	if c.fortified() {
		_, ok := w.bunkerLine(u, view, c, limit)
		return ok
	}
	_, clear, _ := w.unitLine(u, view, c)
	return clear
}

func (w *World) Designate(group []int, s Sight, view int) bool {
	c := w.SightContact(s, view)
	if c.Bunker != nil {
		w.reportBunker(c.Bunker)
		return w.assignAttack(group, Directive{BunkerTarget: c.Bunker.ID}, c.Label())
	}
	t := c.Unit
	if t == nil || !t.Enemy {
		w.Notify("No target spotted")
		return false
	}
	w.spotEnemy(t, false)
	return w.Attack(group, t)
}

// Drivers without a direct-fire sight in the main view can always
// identify a contact with binoculars, even inside mortar minimum range.
func (u *Unit) spottingView() int {
	if u.IsJeep() || u.Role == "M21" {
		return Glasses
	}
	return u.gunView()
}

func (w *World) platoonMember(u *Unit) bool {
	return slices.Contains(w.Units[:w.Pilots()], u)
}

// A visible muzzle flash gives the platoon a short chance to designate a
// distant gun. Never share a position through cover or from indirect fire.
func (w *World) reportDirectFire(u, target *Unit) {
	w.reportEncounter(u)
	if u.Enemy && target != nil && w.platoonMember(target) && w.exposed(target, u, target.spottingView()) {
		u.FireSeenUntil = w.Tick + 6*60
		w.spotEnemy(u, false)
	}
}

func (w *World) spotEnemy(t *Unit, proximityOnly bool) {
	if !t.Seen {
		w.resumeNormalSpeed()
	}
	t.Seen, t.ProximityOnly, t.SeenAt, t.Last = true, proximityOnly, max(1, w.Tick), t.Pos
}

// A silhouette under the reticle can be beyond automatic spotting range.
// Slow down without sharing its position until the player designates it.
func (w *World) observeSight(in Input) {
	u := w.Player()
	if w.Battle == nil || in.Sight == nil || in.View == Main && u.HasDriver() || u.Scope && in.View == u.gunView() {
		w.sighted = Contact{}
		return
	}
	s := *in.Sight
	if in.Iron || in.View == Main && !in.Periscope && !u.HasDriver() {
		s = u.Bore(in.View)
	}
	c := w.SightContact(s, in.View)
	if w.inLesson(scoutLesson) && u.IsJeep() && in.View == Glasses && c.Unit != nil && c.Unit.Type == Truck {
		w.trainingHit(0, u.Pos)
	}
	if c == w.sighted {
		return
	}
	w.sighted = c
	if c.Unit != nil && c.Unit.Enemy && !c.Unit.Seen || c.Bunker != nil && !w.seenBunkers[c.Bunker.Vec] {
		w.resumeNormalSpeed()
	}
}

func (w *World) reportBunker(o *Object) {
	if w.seenBunkers == nil {
		w.seenBunkers = make(map[Vec]bool)
	}
	// Observation clears the flags each pass but keeps previous contacts
	// in the map until all crews have checked their lines of sight.
	if _, known := w.seenBunkers[o.Vec]; !known {
		w.resumeNormalSpeed()
	}
	w.seenBunkers[o.Vec] = true
}

func (w *World) station(slot, hostView int) int {
	if slot > 0 {
		return w.team[slot].input.View
	}
	if slot == 0 {
		return hostView
	}
	return Main
}

// Terrain casemates are not Units. Sample them at the same cadence as
// the crews' other contacts, keeping positions independent of tile eviction.
func (w *World) observeBunkers(crews []*Unit, view int) {
	for pos := range w.seenBunkers {
		w.seenBunkers[pos] = false
	}
	for i, u := range crews {
		if !w.present(u) {
			continue
		}
		station := w.station(w.driver(i), view)
		limit := w.Sight(u)
		detection := w.Detection(u)
		check := func(o *Object) {
			if o.Kind != Bunker || o.HP <= 0 || w.seenBunkers[o.Vec] {
				return
			}
			if !u.Landing && detection > 0 && o.Vec.Sub(u.Pos).Len() <= detection {
				w.reportBunker(o)
				return
			}
			if _, ok := w.bunkerLine(u, station, Contact{Bunker: o}, limit); ok {
				w.reportBunker(o)
			}
		}
		for i := range w.Objects {
			check(&w.Objects[i])
		}
		if w.Battle == nil {
			continue
		}
		// Only battery sites generate concrete emplacements. Avoid loading
		// every terrain tile in the spotting radius of each tank.
		for _, site := range w.Atlas().Locations {
			if site.Type != "BT" || site.Pos().Sub(u.Pos).Len() > limit+radius("BT")+1 {
				continue
			}
			for o := range w.Near(site.Pos(), site.Pos(), radius("BT")) {
				check(o)
			}
		}
		// As for units, a long-range designation can maintain a visible
		// contact but cannot reacquire it after the line of sight breaks.
		o := w.bunker(u.BunkerTarget)
		if o == nil {
			continue
		}
		if seen, known := w.seenBunkers[o.Vec]; known && !seen {
			for slot, observer := range w.drivers() {
				if _, ok := w.bunkerLine(observer, w.station(slot, view), Contact{Bunker: o}, w.visibilityAt(observer.Pos)); ok {
					w.seenBunkers[o.Vec] = true
					break
				}
			}
		}
	}
	for pos, seen := range w.seenBunkers {
		if !seen {
			delete(w.seenBunkers, pos)
		}
	}
}

// A bunker identified in the sight can already be in the platoon report.
func (w *World) SpottedBunkers(sighted *Object) iter.Seq[Vec] {
	return func(yield func(Vec) bool) {
		for pos := range w.seenBunkers {
			if !yield(pos) {
				return
			}
		}
		if sighted != nil && sighted.Kind == Bunker && sighted.HP > 0 && !w.seenBunkers[sighted.Vec] {
			yield(sighted.Vec)
		}
	}
}
