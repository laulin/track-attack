package sim

import (
	"fmt"
	"math"
)

type encounterKind int

const (
	hedgeAmbush encounterKind = iota + 1
	hiddenGun
	withdrawal
	roadblock
	vehicleColumn
	tankAmbush
	bombCrater
	urbanDefense
)

type travelState struct {
	Last      [9]Vec
	Remaining float64
	Previous  encounterKind
	Count     int
}

// Sample the whole platoon at the objective cadence. A column covers the
// same distance as its lead vehicle, regardless of how many crews follow.
func (w *World) travelStep() {
	b := w.Battle
	if b.Travel == nil {
		b.Travel = &travelState{Remaining: 120 + 200*w.random()}
	}
	t := b.Travel
	var lead *Unit
	var motion Vec
	for i, u := range w.Units[:b.Count] {
		delta := u.Pos.Sub(t.Last[i])
		t.Last[i] = u.Pos
		// Ignore deployment, replacements and other discontinuities.
		if !w.present(u) || u.Landing || delta.Len() > 4 || delta.Len() <= motion.Len() {
			continue
		}
		lead, motion = u, delta
	}
	if lead == nil {
		return
	}
	t.Remaining -= motion.Len()
	if t.Remaining > 0 {
		return
	}
	t.Remaining = 90
	// A nearby follower's short order ends at its leader's tracks.
	// Look beyond that position along the leader's route.
	if lead.Leader > 0 && lead.Leader <= b.Count {
		if front := w.Units[lead.Leader-1]; w.present(front) && front.Pos.Sub(lead.Pos).Len() < 100 {
			lead, motion = front, Forward(front.Yaw)
		}
	}
	if lead.Pos.Sub(w.Flag).Len() < 280 || w.threats(lead.Pos, 160) > 0 {
		return
	}
	// Try each alternative at most once. A failed search in a town or
	// at the coast must not generate a gun in the water or a hedge on asphalt.
	choices := []encounterKind{hedgeAmbush, hiddenGun, withdrawal, roadblock, vehicleColumn, tankAmbush, bombCrater}
	ahead := w.travelAhead(lead, motion.Unit(), 190+120*w.random())
	for len(choices) > 0 {
		i := int(w.random() * float64(len(choices)))
		kind := choices[i]
		choices[i] = choices[len(choices)-1]
		choices = choices[:len(choices)-1]
		if kind == t.Previous || !w.encounter(kind, lead.Pos, ahead) {
			continue
		}
		t.Previous, t.Count = kind, t.Count+1
		t.Remaining = 650 + 600*w.random() - 100*float64(w.Difficulty)
		return
	}
}

// Follow an order through bends. For manual driving, take the straightest
// continuation of the current road at each fork.
func (w *World) travelAhead(u *Unit, dir Vec, distance float64) Vec {
	p := u.Pos
	for _, q := range u.Path {
		d := q.Sub(p)
		if d.Len() >= distance {
			return p.Add(d.Unit().Mul(distance))
		}
		distance -= d.Len()
		p = q
	}
	if len(u.Path) > 0 {
		return p
	}
	s, ok := w.travelRoad(p, 5)
	if !ok {
		return p.Add(dir.Mul(distance))
	}
	for range 40 {
		next := s.B
		if s.B.Sub(s.A).dot(dir) < 0 {
			next = s.A
		}
		d := next.Sub(p)
		if d.Len() >= distance {
			return p.Add(d.Unit().Mul(distance))
		}
		if d.Len() > 1 {
			dir = d.Unit()
		}
		p, distance = next, distance-d.Len()
		best := 0.
		for _, q := range w.Atlas().links[p] {
			if score := q.Sub(p).Unit().dot(dir); score > best {
				best, s = score, Strip{A: p, B: q}
			}
		}
		if best == 0 {
			break
		}
	}
	return p
}

func (w *World) travelRoad(p Vec, radius float64) (Strip, bool) {
	var best Strip
	roads, _ := w.Atlas().Strips(TileAt(p))
	for _, s := range roads {
		if d := s.Distance(p); d < radius {
			best, radius = s, d
		}
	}
	return best, best.Width > 0
}

func (w *World) encounterSite(p Vec) bool {
	b := w.Battle
	if !w.Atlas().Inside(p) || w.Atlas().sea(p) || p.Sub(w.Flag).Len() < 140 || w.allies(p, 130, "") > 0 {
		return false
	}
	for _, d := range b.Logistics.Sites {
		if d.XY.Pos().Sub(p).Len() < 90 {
			return false
		}
	}
	return true
}

func (w *World) encounterUnit(kind encounterKind, role string, p, facing Vec) *Unit {
	if !w.encounterSite(p) || !w.Passable(p, &Unit{Type: Jeep}) {
		return nil
	}
	for _, u := range w.Units {
		if !u.Escaped && u.Pos.Sub(p).Len() < 8 {
			return nil
		}
	}
	u := w.spawn(enemyType(role), p.X, p.Z, true)
	// Negative groups never overlap the operation's numbered objectives.
	u.Role, u.Encounter, u.Group = role, kind, -1-w.Battle.Travel.Count
	u.Yaw = facing.Sub(p).Heading()
	u.Aim = u.Yaw
	if kind == hiddenGun || kind == tankAmbush {
		u.Experience, u.Reload = veteran, 2.5
	}
	return u
}

func (w *World) encounter(kind encounterKind, from, ahead Vec) bool {
	if !w.encounterSite(ahead) || w.threats(ahead, 100) > 0 {
		return false
	}
	dir := ahead.Sub(from).Unit()
	side := V(-dir.Z, dir.X)
	switch kind {
	case hiddenGun, tankAmbush:
		return w.coverApproach(kind, ahead, dir)
	case hedgeAmbush:
		// Find the near face of an intact bank with a clear lane into the route.
		for o := range w.Near(ahead, ahead, 80) {
			if o.Kind != Hedge || o.HP <= 0 || o.Vec.Sub(ahead).Len() > 80 {
				continue
			}
			p := o.Vec.Add(ahead.Sub(o.Vec).Unit().Mul(5))
			if w.Road(p) || p.Sub(ahead).Len() < 6 {
				continue
			}
			if _, wall := w.obstacle(p, ahead.Sub(p).Unit(), p.Sub(ahead).Len()); wall != nil {
				continue
			}
			if w.encounterUnit(kind, "PSK", p, ahead) != nil {
				w.encounterUnit(kind, "INF", p.Add(side.Mul(10)), ahead)
				return true
			}
		}
	case withdrawal:
		end := ahead.Add(dir.Mul(230)).Add(side.Mul(75))
		if !w.Passable(end, &Unit{Type: Jeep}) {
			return false
		}
		count := 0
		for i, role := range []string{"INF", "PSK", "PZG"} {
			p := ahead.Add(side.Mul(float64(i-1) * 11))
			if u := w.encounterUnit(kind, role, p, end); u != nil {
				u.Assault, u.Moving = end, true
				count++
			}
		}
		return count > 0
	case roadblock, bombCrater, vehicleColumn:
		road, ok := w.travelRoad(ahead, 14)
		if !ok {
			return false
		}
		p := road.Closest(ahead)
		along := road.B.Sub(road.A).Unit()
		if along.dot(dir) < 0 {
			along = along.Mul(-1)
		}
		if kind == vehicleColumn {
			return w.oncomingColumn(p, from, along)
		}
		return w.closeRoad(kind, p, along)
	}
	return false
}

// Range on a point the platoon is approaching. The normal gunner must
// still acquire an actual vehicle, in sight and in range, before firing.
func (w *World) coverApproach(kind encounterKind, ahead, dir Vec) bool {
	role := "PAK"
	if kind == tankAmbush {
		role = "PANTHER"
	}
	count := 0
	visibility := w.visibilityAt(ahead)
	for i := range 48 {
		distance := 600 + 400*w.random()
		if i >= 32 {
			distance = 230 + 350*w.random()
		}
		distance = min(distance, visibility*(.6+.2*w.random()))
		angle := dir.Heading() + (w.random()-.5)*2.8
		p := ahead.Add(Forward(angle).Mul(distance))
		if !Inside(p) || !w.Atlas().ClearVerge(p) {
			continue
		}
		if _, wall := w.obstacle(p, ahead.Sub(p).Unit(), distance); wall != nil {
			continue
		}
		if w.encounterUnit(kind, role, p, ahead) != nil {
			count++
			if kind == hiddenGun || count == 2 || w.Difficulty == 0 {
				break
			}
			role = "PZ4"
		}
	}
	return count > 0
}

func (w *World) oncomingColumn(p, from, along Vec) bool {
	first := len(w.Units)
	for i, role := range []string{"HT", "TRUCK", "TRUCK"} {
		slot := p.Add(along.Mul(float64(i) * 17))
		s, ok := w.travelRoad(slot, 8)
		if !ok {
			break
		}
		q := s.Closest(slot)
		u := w.encounterUnit(vehicleColumn, role, q, from)
		if u == nil {
			break
		}
		u.Goal = from
		u.Path = w.roadRoute(u, from)
		if len(u.Path) == 0 {
			w.Units = w.Units[:len(w.Units)-1]
			break
		}
	}
	if len(w.Units)-first < 2 {
		w.Units = w.Units[:first]
		return false
	}
	return true
}

func (u *Unit) ambusher() bool {
	return u.Encounter == hiddenGun || u.Encounter == tankAmbush || u.Encounter == hedgeAmbush
}

func (w *World) travelWarning(message string, p Vec) {
	w.Cues.Radio = true
	w.resumeNormalSpeed()
	crew := w.Active
	offset := p.Sub(w.Player().Pos)
	for i, u := range w.Units[:w.Pilots()] {
		if w.present(u) && !u.Landing && p.Sub(u.Pos).Len() < offset.Len() {
			crew, offset = i, p.Sub(u.Pos)
		}
	}
	bearing := (int(math.Round(offset.Heading()*180/math.Pi)) + 360) % 360
	w.Notify(fmt.Sprintf("%s · #%d · %03d° · %.0f m", message, crew+1, bearing, offset.Len()))
	w.Until = w.Tick + 5*60
}

// Report a formation once, on first observation or gunfire. The radio
// does not grant visual contact or a target lock through cover.
func (w *World) reportEncounter(u *Unit) {
	if u.Encounter == 0 || u.Reported {
		return
	}
	for _, v := range w.Units {
		if v.Group == u.Group {
			v.Reported = true
		}
	}
	switch u.Encounter {
	case hedgeAmbush:
		w.travelWarning("Hedgerow ambush", u.Pos)
	case hiddenGun:
		w.travelWarning("Concealed anti-tank gun", u.Pos)
	case tankAmbush:
		w.travelWarning("Tank ambush", u.Pos)
	case withdrawal:
		w.travelWarning("German patrol withdrawing", u.Pos)
	case vehicleColumn:
		w.travelWarning("Enemy column approaching", u.Pos)
	}
}
