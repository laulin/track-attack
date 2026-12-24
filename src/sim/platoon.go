package sim

import "slices"

// References are one-based within each side. Inserting a friendly
// reinforcement ahead of the enemy roster does not change a target.
type Directive struct {
	Leader, EnemyTarget int
	BunkerTarget        int `json:",omitempty"`
}

func (d Directive) Attacking() bool { return d.EnemyTarget != 0 || d.BunkerTarget != 0 }

func (w *World) assigned(u *Unit) Contact {
	if u.BunkerTarget != 0 {
		return Contact{Bunker: w.bunker(u.BunkerTarget)}
	}
	return Contact{Unit: w.AttackTarget(u)}
}

func (w *World) AttackTarget(u *Unit) *Unit {
	return w.enemyByID(u.EnemyTarget)
}

func (w *World) enemyByID(id int) *Unit {
	if id <= 0 {
		return nil
	}
	first := w.Pilots()
	if id > len(w.Units)-first {
		return nil
	}
	t := w.Units[first+id-1]
	if !t.Enemy || t.Escaped || t.HP <= 0 || t.Arrival > w.Tick {
		return nil
	}
	return t
}

func (w *World) FollowMe(group []int) {
	// Taking the lead must break any previous chain back to this group.
	if w.Player().Leader != 0 {
		w.Stop(w.Active)
	}
	for _, i := range group {
		if i < 0 || i >= w.Pilots() || i == w.Active || w.Units[i].HP <= 0 {
			continue
		}
		w.Stop(i)
		w.Units[i].Leader = w.Active + 1
		w.direct(i)
	}
	w.Notify("Forming up")
}

func (w *World) Attack(group []int, target *Unit) bool {
	index := slices.Index(w.Units[w.Pilots():], target)
	if index < 0 || target == nil || !target.Enemy || target.HP <= 0 || !target.Seen || target.Escaped || target.Arrival > w.Tick {
		w.Notify("No target spotted")
		return false
	}
	return w.assignAttack(group, Directive{EnemyTarget: index + 1}, Contact{Unit: target}.Label())
}

func (w *World) assignAttack(group []int, order Directive, label string) bool {
	for _, i := range group {
		if i < 0 || i >= w.Pilots() || w.Units[i].HP <= 0 {
			continue
		}
		w.Stop(i)
		w.Units[i].Directive = order
		w.direct(i)
	}
	w.Notify("Target designated · " + label)
	return true
}

// Replan moving orders at most once per second per driver, staggered across ticks.
func (w *World) direct(i int) {
	u := w.Units[i]
	if u.Landing {
		return
	}
	var dest Vec
	if u.Leader != 0 {
		j := u.Leader - 1
		if j < 0 || j >= w.Pilots() || j == i || w.Units[j].HP <= 0 {
			w.finishDirective(i)
			return
		}
		lead := w.Units[j]
		if lead.Landing {
			return
		}
		slot := i
		if i > j {
			slot--
		}
		dir := Forward(lead.Yaw)
		dest = formationSlot(lead.Pos.Sub(dir.Mul(12)), dir, slot, 10)
		if !w.Passable(dest, u) {
			dest = lead.Pos
		}
	} else {
		c := w.assigned(u)
		t := c.Unit
		fixed := c.fortified()
		if c == (Contact{}) || !fixed && !t.Seen && w.Tick-t.SeenAt > 900 {
			w.finishDirective(i)
			return
		}
		if u.Role == "M21" && c.Position().Sub(u.SightPosition(Mounted)).Len() < mortarMinRange {
			w.finishDirective(i)
			w.Notify("81 mm · Target inside 65 m")
			return
		}
		// Hold position with a clear shot, sidestep a friendly tank
		// masking the gun, otherwise approach the last known position.
		dir := c.Position().Sub(u.Pos).Unit()
		_, clear, masked := w.assignedLine(u, c)
		if clear {
			u.Path = nil
			u.Speed = 0
			return
		}
		if masked {
			side := V(-dir.Z, dir.X).Mul(10)
			if i%2 == 0 {
				side = side.Mul(-1)
			}
			dest = u.Pos.Add(side)
			if !w.Passable(dest, u) {
				dest = u.Pos.Sub(side)
			}
		} else {
			dest = c.Position()
			if !fixed && !t.Seen {
				dest = t.Last
			}
			dir := dest.Sub(u.Pos).Unit()
			near := formationSlot(dest.Sub(dir.Mul(9)), dir, i, 10)
			if w.Passable(near, u) && u.Pos.Sub(dest).Len() > 28 {
				dest = near
			}
		}
	}
	if len(u.Path) > 0 && dest.Sub(u.Goal).Len() < 6 || len(u.Path) == 0 && dest.Sub(u.Pos).Len() < 4 {
		return
	}
	if path := w.path(u, dest); len(path) > 0 {
		u.Path, u.Goal, u.Wait, u.PlanVersion = path, dest, 0, w.Revision
	}
}

func formationSlot(target, dir Vec, i int, spacing float64) Vec {
	right := V(-dir.Z, dir.X)
	return target.Sub(dir.Mul(12 * float64(i/3))).Add(right.Mul(float64((i+1)%3-1) * spacing))
}
