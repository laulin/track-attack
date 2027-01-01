package sim

import "math"

// Keep independent formations outside the numbered roster. Each unit owns its
// itinerary so insertions of playable reinforcements cannot change its orders.
func (w *World) detail(d fieldDuty, k Vehicle, role string, from, to Vec) *Unit {
	u := w.spawn(k, from.X, from.Z, d == mobileMortar || d == summitPatrol)
	u.Role = role
	u.Detail = &detachment{Duty: d, Destination: to, Origin: from, Start: w.Tick}
	u.Group = -600 - int(d)
	if d == mobileMortar {
		u.Group = -700
	}
	if w.Winter() {
		w.winterPlace(u, from)
	} else {
		w.place(u, from)
	}
	u.Yaw = to.Sub(u.Pos).Heading()
	u.Aim = u.Yaw
	return u
}

func dayGap(from, to int) int {
	if from/100 == to/100 {
		return to - from
	}
	if from/100+1 == to/100 {
		days := 31
		if from/100 == 6 {
			days = 30
		}
		return to%100 + days - from%100
	}
	return 365
}

func (w *World) startField() {
	b := w.Battle
	f := b.Field
	if len(b.History) > 0 {
		last := b.History[len(b.History)-1]
		if last.FieldScore > 0 && last.Day <= b.Day && dayGap(last.Day, b.Day) <= 5 && last.DeliverySite.Sub(AssemblySite(b.Number).XY.Pos()).Len() < 6500 {
			for _, u := range w.Units[:b.Count] {
				u.Spares++
			}
			f.SpareBonus = true
		}
	}
	if b.Number <= LastLanding {
		return
	}
	origin := w.Player().Pos
	f.LastStop = origin
	f.NextTraffic = w.Tick + 60*25
	info, ok := fieldBriefs[b.Number]
	if !ok {
		w.passingColumn(origin)
		return
	}
	target := w.goal(info.task)
	dir := origin.Sub(target).Unit()
	side := V(-dir.Z, dir.X)
	switch b.Number {
	case 8, 20:
		f.Required = 2
		// The original nests overlook the other side of the battery. Move
		// one section onto the approach the rifle teams actually cross.
		if b.Number == 8 {
			for _, e := range w.Units {
				if e.Enemy && e.Role == "MG" && e.Group == 1 {
					w.place(e, target.Add(dir.Mul(38)))
					e.Yaw = dir.Heading()
					e.Aim = e.Yaw
					break
				}
			}
		}
		for i := range 5 {
			p := target.Add(dir.Mul(230 + float64(i%2)*18)).Add(side.Mul(float64(i-2) * 18))
			u := w.detail(assaultTeam, Jeep, "INF", p, target)
			u.Detail.Ready = i * 65
		}
	case 11, 12:
		f.Drop = w.goal(0)
		count := 3
		f.Required = 2
		if b.Number == 12 {
			count = 1
			f.Required = 1
			f.Drop = w.goal(2)
		}
		for i := range count {
			p := target.Add(dir.Mul(235)).Add(side.Mul(float64(i-1) * 105))
			if b.Number == 12 {
				p = target.Add(dir.Mul(430)).Sub(side.Mul(350))
			}
			team := w.detail(passenger, Jeep, "INF", p, f.Drop)
			team.Detail.Team = i + 1
			if b.Number == 12 {
				team.Arrival = pendingWave
			}
		}
	case 7, 15, 28, 34, 41:
		f.Required = 2
		start := target.Add(dir.Mul(310))
		if b.Number == 41 {
			start = w.goal(0)
			target = w.goal(2)
			f.Required = 1
		}
		if b.Number == 28 {
			for i := range 15 {
				point := target.Add(dir.Mul(90 + float64(i)*10))
				if w.placeClosure(roadblock, point, dir) {
					break
				}
			}
		}
		if b.Number == 7 {
			start = w.goal(0).Add(w.goal(1).Sub(w.goal(0)).Unit().Mul(180))
		}
		for i := range 3 {
			u := w.detail(supply, Truck, "CONVOY", start.Add(side.Mul(float64(i-1)*16)), target)
			u.Detail.Ready = i * 120
			if b.Number == 41 {
				u.Arrival = pendingWave
			}
		}
	case 26:
		f.Required = 1
		for i := range 2 {
			w.detail(flank, Sherman, "M4", target.Add(dir.Mul(250)).Add(side.Mul(110+float64(i)*18)), target).Arrival = pendingWave
		}
	case 14:
		w.detail(mobileMortar, Jeep, "MORT", target.Add(side.Mul(85)), target.Sub(side.Mul(100)))
	case 32:
		for i := range 3 {
			p := w.goal(1)
			w.detail(summitPatrol, Jeep, "INF", p.Sub(side.Mul(45)).Add(dir.Mul(float64(i)*12)), p.Add(side.Mul(45)))
		}
	}
}

func (w *World) fieldRadio(text string, at Vec) {
	f := w.Battle.Field
	if w.Tick < f.NextRadio || w.Tick < w.Until {
		return
	}
	w.Cues.Radio = true
	w.Notify(text + " · " + w.Atlas().Sector(at))
	w.Until = w.Tick + 300
	f.NextRadio = w.Tick + 900
}

// Scout for a passable destination near the actual flag. Houses and river
// banks can occupy its exact center. Replan if the road changes.
func (w *World) planDetail(u *Unit, radius float64) {
	a := u.Detail
	a.Retry = w.Tick + 300
	for j := range 16 {
		dest := a.Destination.Add(Forward(float64(j) * 2.4).Mul(radius * float64(j) / 17))
		if !w.Passable(dest, u) {
			continue
		}
		if path := w.localRoute(u, dest, 2500); len(path) > 0 {
			a.Route = path
			return
		}
	}
}

func (w *World) detailThreat(u *Unit) *Unit {
	for _, e := range w.Units {
		if !e.Enemy || !w.present(e) || e.Suppressed(w.Tick) || e.Type == Truck {
			continue
		}
		if e.Pos.Sub(u.Pos).Len() > 165 || !w.Visible(e, u) {
			continue
		}
		if u.Detail.Duty == assaultTeam && e.Role != "MG" && e.Type != Pillbox && e.Pos.Sub(u.Pos).Len() > 95 {
			continue
		}
		if e.Infantry() || e.Type == Pillbox || e.IsTank() {
			return e
		}
	}
	return nil
}

func (w *World) fieldStep() {
	b := w.Battle
	f := b.Field
	if w.Tick >= f.NextTraffic && (b.Number > LastLanding || b.Winter != nil || b.Liaison) && (!w.Won || b.Liaison) {
		limit := 6
		if b.Liaison {
			limit = 12
		}
		if f.Serial < limit {
			for _, driver := range w.drivers() {
				p := driver.Pos
				if p.Sub(f.LastStop).Len() > 600 || f.Serial == 0 || w.Tick-f.LastTraffic >= 90*60 {
					w.passingColumn(p)
					if f.LastTraffic == w.Tick {
						break
					}
				}
			}
		}
		f.NextTraffic = w.Tick + 1800
	}
	if b.Liaison && w.Tick%120 == 0 && w.threats(w.Flag, 90) > 0 {
		w.Flag = w.assemblyPoint(b.NextMission())
		w.fieldRadio("Assembly point moved", w.Flag)
	}
	if b.Winter != nil {
		w.winterStep()
		return
	}
	if b.Number == 41 && !w.Won {
		w.airDefense()
	}
	// Infantry must hold the objective together. A destroyed flanking
	// tank cannot complete a rendezvous. Delivered loads stay credited.
	if (b.Number == 8 || b.Number == 20 || b.Number == 26) && !b.Done[fieldBriefs[b.Number].task] {
		f.Arrived = 0
		for _, u := range w.Units[b.Count:] {
			if a := u.Detail; a != nil && (a.Duty == assaultTeam || a.Duty == flank) && a.Finished && w.present(u) {
				f.Arrived++
			}
		}
	}
	left := 0
	for _, u := range w.Units[b.Count:] {
		a := u.Detail
		if a == nil || u.HP <= 0 {
			continue
		}
		if a.Finished {
			// A delivered truck stays parked while anyone can see it. Keep
			// the same unit and outcome after it leaves the active battlefield.
			if !u.Escaped && (a.Duty == courier || a.Duty == patrol || a.Duty == supply) && w.Tick%60 == 0 && w.trafficCadence(u) > 1 {
				u.Escaped = true
			}
			continue
		}
		if u.Arrival == pendingWave && b.Done[0] && (a.Duty == supply || a.Duty == passenger || a.Duty == flank) {
			u.Arrival = w.Tick
			w.place(u, u.Pos)
		}
		if a.Duty == passenger && a.Carrier > 0 {
			w.updatePassenger(u)
		}
		if a.Duty == passenger || a.Duty == assaultTeam || a.Duty == supply || a.Duty == flank {
			left++
		}
		if a.Duty == passenger || !w.present(u) {
			continue
		}
		if a.Duty == mobileMortar {
			if w.Tick-a.Start < 1800 {
				continue
			}
			if u.Pos.Sub(a.Destination).Len() < 25 {
				a.Destination = w.goal(0).Add(Forward(float64(w.Tick)).Mul(120))
				a.Start = w.Tick
				a.Route = nil
				u.Moving = false
				continue
			}
		}
		if a.Duty == supply || a.Duty == flank || a.Duty == assaultTeam {
			if f.Released == 0 {
				release := w.allies(u.Pos, 580, "") > 0
				if a.Duty == assaultTeam {
					release = w.allies(u.Pos, 960, "") > 0
				}
				if a.Duty == supply || a.Duty == flank {
					release = b.Done[0] && release
				}
				if b.Number == 7 {
					release = b.Done[0]
				}
				if b.Number == 41 {
					release = b.Raids == 4 && b.BridgeHP > 0
				}
				if b.Number == 34 {
					release = b.Done[1] && release
				}
				if !release {
					continue
				}
				f.Released = w.Tick
				w.fieldRadio("Moving out · Cover our advance", u.Pos)
			}
			if w.Tick < f.Released+a.Ready {
				continue
			}
		}
		w.updateDetail(u)
	}
	if w.Won {
		return
	}
	info := fieldBriefs[b.Number]
	if f.Arrived+left < f.Required && b.Number != 12 && !b.Done[info.task] {
		w.fail(b.Op().Defeat)
		return
	}
	if b.Number == 32 && !b.Done[2] {
		w.observeSummit()
	}
	if b.Number == 11 && f.Arrived < 2 && w.allies(f.Drop, Width*2, "M3") == 0 {
		// A surviving escort can still exchange vehicles at a field camp.
		w.fieldRadio("Collect another M3 at camp", f.Drop)
	}
}

// Full fidelity in sight or in combat. Distant road traffic advances on
// the same path in longer steps without changing identity or resolving
// losses off the map. Any driver approaching the column restores detail.
func (w *World) trafficCadence(u *Unit) int {
	every := objectiveTicks
	for _, v := range w.Units {
		if !w.present(v) || v == u {
			continue
		}
		d := u.Pos.Sub(v.Pos).Len()
		if v.Enemy != u.Enemy && d <= 1300 {
			return 1
		}
		if v.Enemy || v.Detail != nil {
			continue
		}
		if d < max(1200., w.visibilityAt(v.Pos)+100) {
			return 1
		}
		if d < 3500 {
			every = 5
		}
	}
	return every
}

func (w *World) updateDetail(u *Unit) {
	f := w.Battle.Field
	a := u.Detail
	if a.Duty == courier || a.Duty == patrol {
		a.Cadence = w.trafficCadence(u)
	}
	radius := 54.
	if a.Duty == courier || a.Duty == patrol || a.Duty == mobileMortar || a.Duty == summitPatrol {
		radius = 24
	}
	if u.Pos.Sub(a.Destination).Len() < radius {
		u.Moving = false
		u.March = Vec{}
		if a.Duty == summitPatrol {
			a.Destination = w.goal(1).Mul(2).Sub(a.Destination)
			a.Route = nil
			a.Retry = w.Tick
			return
		}
		if w.Battle.Number == 34 && a.Duty == supply {
			if w.threats(u.Pos, 65) > 0 {
				a.Hold = 0
				return
			}
			a.Hold += objectiveTicks
			if a.Hold < 300 {
				return
			}
			w.detail(assaultTeam, Jeep, "INF", u.Pos, w.goal(2)).Detail.Finished = true
			w.fieldRadio("Hill 314 · Ammunition received", u.Pos)
		}
		a.Finished = true
		switch a.Duty {
		case assaultTeam, flank, supply:
			if !w.Battle.Done[fieldBriefs[w.Battle.Number].task] {
				f.Arrived++
			}
			if f.Arrived == 1 {
				w.fieldRadio("First elements in position", u.Pos)
			}
		case courier:
			f.Delivered++
			f.DeliverySite = u.Pos
			w.fieldRadio("Supply truck through", u.Pos)
		}
		return
	}
	if a.Duty == courier && (w.Tick-a.Start > minute*3 || a.Hold >= minute) {
		a.Duty = patrol
		a.Route = nil
		a.Destination = a.Origin
		a.Retry = w.Tick
		w.fieldRadio("Road closed · Convoy turning back", u.Pos)
	}
	blocked := !u.Enemy && a.Duty != flank && a.Duty != patrol && w.detailThreat(u) != nil
	if blocked && a.Duty == assaultTeam {
		w.suppress(u)
		u.SuppressedUntil = w.Tick + 2*objectiveTicks
	}
	blocked = blocked || u.Suppressed(w.Tick)
	if a.Blocked && !blocked && !u.Enemy {
		switch a.Duty {
		case courier, supply:
			w.fieldRadio("Road clear · Convoy moving", u.Pos)
		case assaultTeam:
			w.fieldRadio("Moving out · Cover our advance", u.Pos)
		}
	}
	a.Blocked = blocked
	if blocked {
		u.Moving = false
		u.March = Vec{}
		if a.Duty == courier {
			a.Hold += objectiveTicks
			w.fieldRadio("Convoy pinned · Request covering fire", u.Pos)
		} else if !u.Enemy {
			w.fieldRadio("Pinned down · Request smoke or covering fire", u.Pos)
		}
		return
	}
	if a.Duty == courier {
		a.Hold = 0
	}
	if len(a.Route) == 0 && w.Tick >= a.Retry {
		w.planDetail(u, radius)
	}
	if len(a.Route) == 0 {
		u.Moving = false
		if !u.Enemy {
			w.fieldRadio("Route blocked · Trying a detour", u.Pos)
		}
		return
	}
	u.Moving = true
}

// Separate navigation from the player's order queues. Advance on the same
// world clock, with a bounded path search and no steering of player units.
func (w *World) marchDetail(u *Unit) {
	a := u.Detail
	if len(a.Route) == 0 || !u.Moving || u.Suppressed(w.Tick) {
		return
	}
	every := max(1, a.Cadence)
	if w.Tick%every != 0 {
		return
	}
	delta := a.Route[0].Sub(u.Pos)
	if delta.Len() < .25 {
		a.Route = a.Route[1:]
		return
	}
	speed := min(9., w.groundSpeed(u.Pos, u.Spec()))
	if a.Towed {
		speed = min(speed, 1.8)
	}
	if u.Infantry() {
		speed = 3.28
	}
	turn := .04 * float64(every)
	u.Yaw += max(-turn, min(turn, Delta(delta.Heading(), u.Yaw)))
	if math.Abs(Delta(delta.Heading(), u.Yaw)) > .45 {
		return
	}
	step := delta.Unit().Mul(min(delta.Len(), speed*DT*float64(every)))
	p := u.Pos.Add(step)
	if !w.Passable(p, u) || !u.Infantry() && w.blocker(u, u.Pos, p) != nil {
		u.Wait += every
		if u.Wait > 90 {
			a.Route = nil
			a.Retry = w.Tick
			u.Wait = 0
			w.detailDetour(u)
		}
		return
	}
	u.Wait = 0
	u.Pos = p
	u.March = delta.Unit().Mul(speed)
	u.Stride += step.Len() / 2
}
func (w *World) detailDetour(u *Unit) {
	for _, turn := range []float64{1.4, -1.4, 2.4, -2.4} {
		q := u.Pos.Add(Forward(u.Yaw + turn).Mul(13))
		if w.clearLine(u, u.Pos, q) && w.blocker(u, u.Pos, q) == nil {
			u.Detail.Route = []Vec{q}
			return
		}
	}
}

// Use the nearest road for a passing supply column or a contested patrol.
// Choose both ends before creating units. Unused intervals remain quiet.
func (w *World) passingColumn(origin Vec) {
	b := w.Battle
	f := b.Field
	if f.Serial >= 12 {
		return
	}
	t := w.Atlas().Territory(*b.Op(), b)
	best := math.Inf(1)
	var from, to Vec
	for _, r := range w.Atlas().Roads {
		minLength := 220.
		if w.Winter() {
			minLength = 105
		}
		if r.Width < 5 || r.B.Sub(r.A).Len() < minLength {
			continue
		}
		p := r.Closest(origin)
		distance := p.Sub(origin).Len()
		if distance > 800 || distance > best || distance < 115 {
			continue
		}
		dir := r.B.Sub(r.A).Unit()
		span := min(350., r.B.Sub(r.A).Len()-30)
		start := r.A.Add(dir.Mul(max(15., min(p.Sub(r.A).Len()-span/2, r.B.Sub(r.A).Len()-span-15))))
		end := start.Add(dir.Mul(span))
		if !w.trafficSite(start, end) {
			continue
		}
		if !w.Passable(start, &Unit{Type: Truck}) || !w.Passable(end, &Unit{Type: Truck}) {
			continue
		}
		best, from, to = distance, start, end
	}
	if from == to {
		return
	}
	f.Serial++
	f.LastStop = origin
	f.LastTraffic = w.Tick
	f.TrafficSites = append(f.TrafficSites, from.Add(to).Mul(.5))
	side := t.At(from)
	dir := to.Sub(from).Unit()
	fight := side == 'C' || side == 'D' && f.Serial%3 != 0 || f.Serial%4 == 2
	if fight {
		w.detail(courier, Truck, "TRUCK", from.Sub(dir.Mul(45)), to)
		for i := range 3 {
			w.detail(patrol, Jeep, "INF", from.Sub(dir.Mul(float64(i)*8)), to)
		}
		for i := range 2 {
			u := w.detail(patrol, Jeep, "INF", to.Add(dir.Mul(float64(i)*9)), from)
			u.Enemy = true
			u.Encounter = withdrawal
			u.Reported = true
		}
	} else if f.Serial%3 == 0 {
		w.detail(patrol, Stuart, "AC", from, to)
		w.detail(patrol, Jeep, "", from.Sub(dir.Mul(18)), to)
		w.fieldRadio("Scouts returning", from)
	} else {
		for i := range 2 {
			w.detail(courier, Truck, "TRUCK", from.Sub(dir.Mul(float64(i)*20)), to)
		}
		w.fieldRadio("Supply convoy on the road", from)
	}
}

// Never reuse a completed crossing. Keep new traffic clear of the camp
// entrance, mission objectives and the view ahead of every human driver.
func (w *World) trafficSite(start, end Vec) bool {
	mid := start.Add(end).Mul(.5)
	for _, p := range w.Battle.Field.TrafficSites {
		if p.Sub(mid).Len() < 250 {
			return false
		}
	}
	road := Strip{A: start, B: end}
	for _, d := range w.Battle.Logistics.Sites {
		if road.Distance(d.XY.Pos()) < 80 {
			return false
		}
	}
	for _, g := range w.Battle.Op().Objectives {
		if road.Distance(g.XY.Pos()) < 200 {
			return false
		}
	}
	for _, v := range w.drivers() {
		for _, p := range []Vec{start, end} {
			delta := p.Sub(v.Pos)
			if delta.Len() < 200 || w.Tick > 0 && delta.Unit().dot(Forward(v.Aim)) > .55 && delta.Len() < w.visibilityAt(v.Pos) {
				return false
			}
		}
	}
	return true
}

func (w *World) updatePassenger(u *Unit) {
	a := u.Detail
	v := w.Units[a.Carrier-1]
	u.Pos = v.Pos
	if v.HP <= 0 || v.Role != "M3" {
		u.Escaped = false
		a.Carrier = 0
		a.Route = nil
		w.place(u, v.Pos)
	}
}
