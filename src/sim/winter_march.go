package sim

import "math"

func (u *Unit) Uncertain() bool { return u.Detail != nil && u.Detail.Uncertain }
func (u *Unit) winterLabel() string {
	a := u.Detail
	switch {
	case a.Uncertain:
		return "Unidentified"
	case a.Towed:
		return "Under tow"
	case a.Disabled:
		return "Awaiting recovery"
	case a.Finished:
		return "In position"
	case a.Blocked:
		return "Pinned"
	}
	switch a.Name {
	case "engineer":
		return "Engineers"
	case "radio":
		return "Command post"
	case "guard":
		return "Rear guard"
	case "ambulance":
		return "Ambulance"
	case "hogan":
		return "Hogan"
	case "foy", "exit":
		return "Withdrawal"
	case "relief":
		return "Relief column"
	case "post":
		return "Garrison"
	case "salm", "supply", "bridge", "battery", "ammo":
		return "Convoy"
	}
	return ""
}

func (w *World) nearPlatoon(p Vec, r float64, role string) bool {
	for _, u := range w.Units[:w.Pilots()] {
		if !w.present(u) || u.Pos.Sub(p).Len() > r {
			continue
		}
		if role == "" || role == "tank" && u.IsTank() || role == "jeep" && u.IsJeep() || role == "radio" && u.IsJeep() && !u.Radio || role == u.Role {
			return true
		}
	}
	return false
}

func (w *World) winterStep() {
	b := w.Battle
	f := b.Winter
	n := b.WinterMission
	if w.Won && n == 28 && !f.Relief {
		f.Relief = true
		w.winterColumn("relief", "TRUCK", 3, w.Atlas().Places["assenois"], w.goal(0))
		w.winterColumn("ambulance", "AMBULANCE", 2, w.goal(0), w.Atlas().Places["assenois"])
		w.Notify("Corridor open · Ambulances heading south")
	}
	if f.Alert && w.Tick >= 120 {
		f.Alert = false
		w.Cues.Radio = true
		w.Notify("Neffe reports armor on the flank")
		for _, u := range w.Units {
			if u.Enemy && u.IsTank() && w.present(u) {
				u.Seen = true
				u.Last = u.Pos
				u.SeenAt = w.Tick
			}
		}
	}
	if n == 10 && w.Tick == 45*60 {
		w.fieldRadio("Poteau · Armor approaching from the east", w.Atlas().Places["poteau"])
	}
	if n == 22 && w.Tick == 10*60 {
		w.fieldRadio("Foy · No reply", w.Atlas().Places["foy"])
	}
	if n == 10 && !f.Repaired {
		if w.tally("engineer").Alive > 0 || w.nearPlatoon(winterDeck(10), 85, "") {
			f.Work += objectiveTicks
		}
		if f.Work >= 1800 {
			f.Repaired = true
			w.Notify("Charges ready · Keep the deck clear")
		}
	}
	if n == 10 && w.Tick == 60*8 {
		w.fieldRadio("Commanster · First packet moving", w.goal(0))
	}
	if n == 14 && b.Done[0] && f.Via == (Vec{}) {
		for _, u := range w.Units[:b.Count] {
			if !u.IsJeep() || !w.present(u) || u.Pos.Sub(w.goal(0)).Len() < 70 || u.Pos.Sub(w.goal(0)).Len() > 350 {
				continue
			}
			f.Alternate = u.Pos.X < w.goal(0).X-45
			f.Via = w.Atlas().Places["beffe"]
			if f.Alternate {
				f.Via = w.Atlas().Places["hotton"]
			}
			w.Notify("Hogan · " + winterData().names[map[bool]string{true: "hotton", false: "beffe"}[f.Alternate]])
			break
		}
	}
	for _, u := range w.Units[b.Count:] {
		a := u.Detail
		if a == nil || u.HP <= 0 {
			continue
		}
		if a.Name == "" {
			if w.present(u) && !a.Finished {
				w.updateDetail(u)
			} else if a.Finished && w.Tick%60 == 0 && w.trafficCadence(u) > 1 {
				u.Escaped = true
			}
			continue
		}
		if a.Carrier != 0 {
			w.updatePassenger(u)
			continue
		}
		if a.Finished && (len(a.Route) == 0 || u.Wait > 60) {
			u.Moving = false
			u.March = Vec{}
		}
		if !w.present(u) || a.Finished {
			continue
		}
		if u.Uncertain() && (f.Challenge > 0 && w.Tick >= f.Challenge || u.Pos.Sub(w.goal(0)).Len() < 185 || u.HP < u.Spec().MaxHP) {
			w.identify(u)
		}
		if a.Name == "check" && a.Uncertain && u.Pos.Sub(w.goal(0)).Len() < 270 && w.Player().Radio {
			w.fieldRadio("Checkpoint · Inspect with binoculars", u.Pos)
		}
		if a.Name == "retreat" && u.Type == Truck && w.nearPlatoon(u.Pos, 110, "tank") && !w.escortNear(u) {
			a.Hold += objectiveTicks
			if a.Hold >= 300 {
				a.Surrender = true
				u.Escaped = true
			}
			u.Moving = false
			continue
		}
		if w.Won && (u.Enemy || n == 10 && !a.Cleared && (a.Name == "guard" || a.Name == "salm")) {
			u.March = Vec{}
			u.Moving = false
			continue
		}
		w.marchParty(u)
	}
}

// A checkpoint is credited by actual position. A failed search leaves the
// order pending. Each leg can be rerouted without losing the cargo.
func (w *World) marchParty(u *Unit) {
	a := u.Detail
	if !w.releaseParty(u) {
		u.Moving = false
		u.March = Vec{}
		return
	}
	d := a.Destination.Sub(u.Pos).Len()
	radius := 58.
	if len(a.Stops) > 0 && !u.Infantry() && w.Battle.WinterMission != 37 {
		radius = 14
	}
	if a.Cleared {
		radius = 65
	} else if a.Name == "salm" || a.Name == "bridge" || a.Name == "pursuit" && w.Battle.WinterMission == 10 {
		radius = 11
	}
	if a.Name == "engineer" {
		radius = 8
	}
	if d < radius {
		u.Moving = false
		u.March = Vec{}
		a.Route = nil
		if !u.Enemy && !u.Uncertain() {
			w.notePassage(u, false)
		}
		if len(a.Stops) > 0 {
			a.Leg++
			a.Destination = a.Stops[0]
			a.Stops = a.Stops[1:]
			a.Retry = 0
			return
		}
		a.Finished = true
		// Continue through the arrival circle so the following truck can
		// cross its boundary. Parking never moves the completion threshold.
		if !u.Infantry() && !u.Enemy && !a.Cleared && a.Name != "salm" && a.Name != "ambulance" && d > 12 {
			if w.clearLine(u, u.Pos, a.Destination) {
				a.Route = []Vec{a.Destination}
				u.Moving = true
			}
		}
		if a.Name == "retreat" {
			u.Escaped = true
		}
		if !a.Cleared && (a.Name == "salm" || a.Name == "ambulance" && w.Battle.WinterMission == 10 || a.Name == "guard") {
			// Leave room for following vehicles before parking.
			a.Destination = XY{17051, 16650}.Pos()
			if a.Name != "guard" {
				a.Leg++
				a.Cleared = true
				a.Finished = false
			}
		}
		if a.Name == "bridge" && a.Leg == 1 {
			// The first two vehicles follow separate roads after the crossing.
			if a.Team < 2 {
				id := "warnach"
				if a.Team == 1 {
					id = "bigonville"
				}
				a.Leg++
				a.Cleared = true
				a.Finished = false
				a.Destination = w.Atlas().Places[id]
				a.Route = nil
				a.Retry = 0
			}
		}
		if a.Name == "battery" || a.Name == "ammo" {
			w.winterColumn("gun", "M10", 1, u.Pos, u.Pos.Add(V(80, 0)))
			w.fieldRadio("Battery resupplied", u.Pos)
		}
		return
	}
	if a.Name == "salm" && !a.Cleared && (u.Engine || u.Left || u.Right || u.Transmission || a.Disabled) {
		a.Disabled = true
		if (w.detailThreat(u) == nil || w.Battle.SmokeUntil > w.Tick && u.Pos.Sub(w.Battle.Smoke).Len() < 45) && (w.tally("engineer").Alive > 0 || w.nearPlatoon(u.Pos, 55, "")) {
			a.Hold += objectiveTicks
			if a.Hold >= 900 {
				a.Disabled = false
				// Engineers winch a casualty on the deck towards the far
				// bank. It remains vulnerable and follows the bridge geometry.
				a.Towed = u.Pos.Sub(winterDeck(10)).Len() < deckRadius
				if a.Towed {
					w.fieldRadio("Engineers towing the truck", u.Pos)
				}
				u.Engine = false
				u.Left = false
				u.Right = false
				u.Transmission = false
				a.Hold = 0
				if !a.Towed {
					w.fieldRadio("Truck back on the road", u.Pos)
				}
			}
		}
		u.Moving = false
		u.March = Vec{}
		return
	}
	if a.Towed && u.Pos.X < winterDeck(10).X-deckRadius {
		a.Towed = false
	}
	blocked := !a.Towed && !u.Enemy && !u.IsTank() && !u.Uncertain() && a.Name != "guard" && a.Name != "engineer" && !a.Cleared && w.detailThreat(u) != nil
	if w.Battle.WinterMission == 31 && a.Name == "supply" {
		if blocked && a.Ready == 0 {
			a.Hold += objectiveTicks
			if a.Hold >= 60*12 {
				q := u.Pos.Sub(Forward(u.Yaw).Mul(40))
				if path := w.localRoute(u, q, 450); len(path) > 0 {
					a.Route = path
					a.Ready = w.Tick + 60*12
				}
			}
		}
		if a.Ready > w.Tick {
			blocked = false
		} else if a.Ready != 0 {
			a.Route = nil
			a.Ready = 0
			a.Hold = 0
		}
	}
	if a.Blocked != blocked {
		a.Blocked = blocked
		w.notePassage(u, blocked)
		if blocked {
			w.fieldRadio("Road cut · Cover the column", u.Pos)
		} else {
			w.fieldRadio("Road reopened", u.Pos)
		}
	}
	if blocked || u.Suppressed(w.Tick) {
		u.Moving = false
		u.March = Vec{}
		return
	}
	a.Cadence = w.trafficCadence(u)
	if len(a.Route) == 0 && w.Tick >= a.Retry {
		a.Retry = w.Tick + 300
		if d > 120 && u.Spec().Road > 0 {
			a.Route = w.roadRoute(u, a.Destination)
		}
		if len(a.Route) == 0 {
			if d < 300 {
				w.planDetail(u, min(35, radius*.8))
			} else {
				// A road may be isolated by a crater. Try a short, passable
				// approach to the next junction before another full search.
				q := u.Pos.Add(a.Destination.Sub(u.Pos).Unit().Mul(140))
				a.Route = w.localRoute(u, q, 1300)
			}
		}
	}
	u.Moving = len(a.Route) > 0
}

func (w *World) releaseParty(u *Unit) bool {
	a := u.Detail
	b := w.Battle
	f := b.Winter
	n := b.WinterMission
	if w.Tick < a.Start && !(n == 10 && a.Name == "pursuit" && f.Recall) {
		return false
	}
	switch a.Name {
	case "ammo":
		if w.nearPlatoon(a.Destination, 350, "") {
			a.Ready = 1
		}
		return a.Ready != 0
	case "guard":
		return f.Recall
	case "salm":
		// Wait on the approach when a stationary vehicle occupies the
		// bridge or the unloading point. Never send the next packet into it.
		if a.Leg == 1 {
			for _, v := range w.Units {
				if v == u || !w.blocksTraffic(v) || v.Moving && v.March.Len() > .5 {
					continue
				}
				if v.Pos.Sub(winterDeck(10)).Len() < deckRadius || v.Pos.Sub(salmExit).Len() < 8 {
					return false
				}
			}
		}
		for _, other := range w.Units[b.Count:] {
			o := other.Detail
			if o == nil || o.Name != "salm" || o.Cleared || !w.present(other) || o.Team >= a.Team {
				continue
			}
			if o.Team/4 < a.Team/4 && a.Leg == 1 {
				return false
			}
			if other.Pos.Sub(u.Pos).Len() < 14 && o.Leg >= a.Leg && other.Pos.Sub(a.Destination).Len() <= u.Pos.Sub(a.Destination).Len() {
				return false
			}
		}
	case "hogan":
		if f.Via == (Vec{}) || !w.nearPlatoon(u.Pos, 350, "jeep") {
			return false
		}
		if a.Leg == 0 {
			a.Destination = f.Via
		}
	case "foy":
		if !f.Released {
			return false
		}
		if u.Role == "M18" && a.Team == 1 && w.Tick < f.Start+160*60 {
			return false
		}
		return w.Tick >= f.Start+a.Start
	case "post":
		return false
	case "exit":
		if n == 13 {
			return true
		}
		return f.Released && w.Tick >= f.Start+a.Start
	case "supply":
		if n == 23 && u.Pos.Sub(w.goal(0)).Len() < 650 && a.Leg == 0 && w.threats(w.goal(0), 450) > 0 && !w.nearPlatoon(w.goal(0), 650, "") {
			return false
		}
	case "radio":
		return f.Released
	case "bridge":
		return f.Repaired
	case "attack":
		return n != 27 || f.Released
	case "dry":
		return w.tally("fuel").Arrived > 0
	case "relief":
		switch n {
		case 15, 16, 29, 32, 33, 35, 36, 37:
			return f.Released
		}
	}
	return true
}
func (w *World) notePassage(u *Unit, blocked bool) {
	f := w.Battle.Winter
	a := u.Detail
	from := a.Origin
	if a.Leg > 0 || from.Sub(u.Pos).Len() < 5 {
		from = u.Pos.Sub(Forward(u.Yaw).Mul(140))
	}
	r := Passage{From: from, To: u.Pos, Tick: w.Tick, Unit: u.VehicleCode(), Blocked: blocked}
	for i, old := range f.Roads {
		if old.Unit == r.Unit && old.To.Sub(r.To).Len() < 160 {
			f.Roads = append(f.Roads[:i], f.Roads[i+1:]...)
			break
		}
	}
	f.Roads = append(f.Roads, r)
	if len(f.Roads) > 8 {
		f.Roads = f.Roads[1:]
	}
}

func (w *World) inspectColumn(in Input) {
	for slot, v := range w.drivers() {
		control := in
		if slot > 0 {
			control = w.team[slot].input
		}
		if control.View != Glasses || control.Sight == nil {
			continue
		}
		for _, u := range w.Units {
			if u.Uncertain() && w.present(u) && math.Abs(Delta(u.Pos.Sub(v.Pos).Heading(), control.Sight.Yaw)) < .035 && w.exposed(v, u, Glasses) {
				w.identify(u)
			}
		}
	}
}
func (w *World) identify(u *Unit) {
	u.Detail.Uncertain = false
	if u.Detail.Infiltrator {
		u.Enemy = true
		u.Role = "ERSATZ"
		u.Type = enemyType(u.Role)
		u.HP = max(1, u.Spec().MaxHP-(newAlly("M10", Vec{}).Spec().MaxHP-u.HP))
		u.Seen = true
		u.SeenAt = w.Tick
		u.Last = u.Pos
		w.Notify("Checkpoint · Hostile armor confirmed")
	} else {
		w.Notify("Checkpoint · Friendly M10 confirmed")
	}
	w.resumeNormalSpeed()
}

func (w *World) escortNear(truck *Unit) bool {
	for _, u := range w.Units {
		if u.Enemy && u.IsTank() && w.present(u) && !u.Suppressed(w.Tick) && u.Pos.Sub(truck.Pos).Len() < 130 {
			return true
		}
	}
	return false
}
