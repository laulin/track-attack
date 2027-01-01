package sim

import "slices"

// The route, cargo and casualties live on the participating units. Only
// decisions shared by a formation belong here.
type WinterFront struct {
	Recovery, Recall, Warned, Released, Alternate, Repaired, Relief, Alert bool
	Challenge, Work, Start, CutTicks                                       int
	Via                                                                    Vec
	Roads                                                                  []Passage
}
type Passage struct {
	From, To Vec
	Tick     int
	Unit     string
	Blocked  bool
}
type WinterRelief struct {
	Sector                  string
	From, Until             int
	Supply, Radio, Recovery bool
}

func (w *World) winterRelief() WinterRelief {
	b := w.Battle
	switch b.WinterMission {
	case 10:
		return WinterRelief{Sector: "salm", From: b.Day, Until: 1225, Recovery: w.tally("salm").Arrived == 12}
	case 23:
		return WinterRelief{Sector: "bastogne", From: b.Day, Until: 1225, Supply: b.Done[0], Radio: b.Done[1]}
	case 25:
		return WinterRelief{Sector: "bastogne", From: b.Day, Until: 1230, Recovery: w.tally("hellcat").Alive > 0 && w.Won}
	}
	return WinterRelief{}
}
func (b *Battle) winterAid() WinterRelief {
	var aid WinterRelief
	for _, r := range b.History {
		h := r.Relief
		if b.Day < h.From || b.Day > h.Until || r.Day > b.Day {
			continue
		}
		switch b.WinterMission {
		case 11, 12:
			if h.Sector == "salm" {
				aid.Recovery = aid.Recovery || h.Recovery
			}
		case 24, 25, 28, 31:
			if h.Sector == "bastogne" {
				aid.Supply = aid.Supply || h.Supply
				aid.Radio = aid.Radio || h.Radio
				aid.Recovery = aid.Recovery || h.Recovery
			}
		}
	}
	return aid
}

func winterDeck(n int) Vec {
	switch n {
	case 5:
		return XY{17858, 19322}.Pos()
	case 10:
		return XY{17276, 16587}.Pos()
	case 26:
		return XY{14519, 5366}.Pos()
	}
	return Vec{}
}

const deckRadius = 27

var salmExit = XY{17179, 16608}.Pos()
var salmGate = XY{17356, 16597}.Pos()

// Born lies on the approach between Ondenval and Saint-Vith.
var BornStaging = XY{20990, 17700}.Pos()

func (b *Battle) winterOrders() {
	n := b.WinterMission
	op := *b.operation
	op.Objectives = slices.Clone(op.Objectives)
	if n == 10 {
		op.Start = atlasXY(salmGate.Add(V(29, 0)))
	}
	for i := range op.Objectives {
		if change, ok := winterChanges[10*n+i]; ok {
			p := ArdennesAtlas().Places[change.place]
			if change.place == "deck" {
				p = winterDeck(n)
			}
			op.Objectives[i] = Goal{"P", change.text, atlasXY(p)}
		}
	}
	switch n {
	case 3:
		op.Defeat = "All gun crews and tank destroyers are lost, or no player tank remains."
	case 23:
		op.Objectives[0].Type = "S"
		op.Objectives[1].Type = "S"
		op.Defeat = "Both rescue parties are lost or no tank remains."
	case 10:
		op.Defeat = "Fewer than ten trucks can cross or no tank remains."
	case 14:
		op.Defeat = "Fewer than six groups, no Jeep or no tank remains."
	case 12:
		op.Defeat = "Three tanks are lost, no tank remains or two vehicles cannot regroup."
	case 22:
		op.Defeat = "Fewer than two sections, two vehicles or one tank remain."
	case 6, 8, 25, 38:
		op.Defeat = "Enemy breakthrough or loss of all tanks."
	case 31:
		op.Defeat = "Assenois is cut for 60 s, fewer than two trucks survive or all tanks are lost."
	case 9:
		op.Defeat = "Fewer than two tanks or two rear guard vehicles survive."
	case 7, 32:
		op.Defeat = "Three tanks are lost, no tank remains or the assault force is lost."
	case 36:
		op.Defeat = "The incoming column, all Jeeps or all tanks are lost."
	case 4, 11, 13, 15, 16, 18, 19, 21, 26, 27, 29, 33, 34, 35, 37:
		op.Defeat = "The required escort force or all player tanks are lost."
	}
	op.Victory = op.Objectives[0].Text
	b.operation = &op
}

func (w *World) party(u *Unit, name string, index, delay int, route ...Vec) {
	u.Moving = false
	u.Detail = &detachment{Duty: winterParty, Name: name, Team: index, Origin: u.Pos, Destination: route[0], Stops: route[1:], Start: w.Tick + delay}
}
func (w *World) winterColumn(name, role string, count int, from Vec, route ...Vec) {
	dir := route[0].Sub(from).Unit()
	for i := range count {
		p := from.Sub(dir.Mul(16 * float64(i)))
		u := w.spawnAlly(role, p)
		if role == "TRUCK" || role == "AMBULANCE" {
			u.Type = Truck
			u.HP = u.Spec().MaxHP
		}
		if role == "INF" {
			u.Type = Jeep
			u.HP = u.Spec().MaxHP
		}
		w.winterPlace(u, p)
		u.Yaw = dir.Heading()
		u.Aim = u.Yaw
		w.party(u, name, i, i*4*60, route...)
	}
}

func (w *World) startWinterFront() {
	b := w.Battle
	n := b.WinterMission
	p := w.Atlas().Places
	m := winterData().missions[n-1]
	start, center := b.Op().Start.Pos(), p[m.Site]
	aid := b.winterAid()
	if aid.Recovery {
		b.Field.SpareBonus = true
		b.Winter.Recovery = true
		for _, u := range w.Units[:b.Count] {
			u.Spares++
		}
	}
	if aid.Supply {
		// The truck brings the field gun back into action on arrival.
		w.winterColumn("battery", "TRUCK", 1, start, center)
	}
	b.Winter.Alert = aid.Radio
	// Keep the scenario identities. Number packets within each role,
	// independently of the size and order of the human platoon.
	counts := map[string]int{}
	for _, u := range w.Units[b.Count:] {
		key := u.Role
		if u.Enemy {
			key = "enemy/" + key
		}
		j := counts[key]
		counts[key]++
		switch n {
		case 4:
			if u.Role == "M10" {
				w.party(u, "exit", j, 0, start)
			}
		case 6:
			if u.Role == "PANTHER" {
				w.party(u, "spear", j, (170+25*j)*60, center)
			}
		case 8:
			if u.Role == "ERSATZ" || u.Role == "M10" {
				infiltrator := u.Enemy
				delay := j * 12
				if infiltrator {
					delay += 55
				}
				u.Type, u.Role, u.Enemy = Sherman, "M10", false
				u.HP = u.Spec().MaxHP
				w.party(u, "check", j, delay*60, center)
				u.Detail.Uncertain = true
				u.Detail.Infiltrator = infiltrator
			}
		case 9:
			if !u.Enemy && u.Role == "M36" {
				w.party(u, "exit", 0, 0, start)
			}
		case 10:
			switch {
			case u.Role == "CONVOY":
				w.party(u, "salm", j, (j%4*5+j/4*24)*60, salmGate, winterDeck(10), salmExit)
			case !u.Enemy && u.Infantry():
				w.party(u, "guard", j, 0, salmGate, salmExit)
			case u.Enemy && u.IsTank():
				delay := 120 + 20*j
				if u.Role == "PZ4" {
					u.Arrival = 120 * 60
					delay += 65
				}
				w.party(u, "pursuit", j, delay*60, salmGate, winterDeck(10), salmExit)
			}
		case 11:
			if !u.Enemy && u.Role == "ART" {
				u.Type = Jeep
				u.Role = "INF"
				u.HP = u.Spec().MaxHP
				w.party(u, "exit", j, j*8*60, start)
			}
		case 14:
			if !u.Enemy && u.Infantry() {
				w.party(u, "hogan", j, 0, p["beffe"], p["soy"])
				u.Detail.Duty = passenger
				b.Field.Drop = p["soy"]
			}
		case 16, 17:
			if u.Role == "TRUCK" {
				w.party(u, "fuel", j, (100+j*6)*60, center)
			}
			if n == 17 && u.Role == "PANTHER" && j < 3 {
				w.party(u, "dry", j, 0, p["conneux"])
			}
		case 18:
			if u.Role == "DECOY" {
				w.party(u, "decoy", 0, 0, p["foynd"])
			} else if u.Enemy {
				w.party(u, "attack", j, 45*60, center)
			}
		case 19:
			if !u.Enemy && u.Infantry() {
				w.party(u, "exit", j, j*6*60, start)
			}
		case 20, 30:
			if !u.Enemy && u.Infantry() {
				w.party(u, "post", j, 0, start)
			}
		case 22:
			if !u.Enemy {
				delay := j * 35
				if u.Role == "M18" {
					delay = 80 + j*80
				}
				w.party(u, "foy", j, delay*60, p["foy"])
			} else if u.IsTank() && u.Role != "STUG" {
				w.party(u, "pursuit", j, (130+j*15)*60, center, p["foy"])
			}
		case 23:
			if u.Role == "CONVOY" {
				// Start under cover outside the Magéret ambush. The lead
				// truck advances as soon as the screen reaches the approach.
				w.winterPlace(u, p["longvilly"].Add(V(135+float64(j)*15, -40)))
				w.party(u, "supply", j, j*8*60, center, start)
			}
			if !u.Enemy && u.Infantry() {
				w.party(u, "radio", j, 0, start)
			}
		case 24:
			if u.Enemy && u.Role == "PZ4" && u.Arrival > 0 {
				u.Assault = p["marvie"].Add(V(-50, -45))
			}
		case 25:
			if u.Role == "PZ4" {
				w.party(u, "spear", j, (45+j*10)*60, start)
			}
			if u.Role == "M18" {
				w.party(u, "hellcat", j, 0, center)
			}
		case 27:
			if u.Role == "STUG" {
				w.party(u, "attack", j, 0, center)
			}
		case 31:
			if u.Enemy && u.IsTank() {
				w.party(u, "attack", j, (35+j*6)*60, p["assenois"])
			}
		case 38:
			if u.Enemy && (u.Role == "TRUCK" || u.Role == "HT" || u.Role == "PANTHER") {
				w.party(u, "retreat", j, (110+j*6)*60, center.Add(V(245, -205)))
			}
		}
	}
	switch n {
	case 1, 3:
		// A reserve section moves between the two exposed gun positions.
		var guns []Vec
		for _, u := range w.Units[b.Count:] {
			if !u.Enemy && (u.Role == "AT3" || u.Role == "AT57") {
				guns = append(guns, u.Pos)
			}
		}
		if len(guns) >= 2 {
			w.winterColumn("reserve", "INF", 1, start, guns[0], guns[1])
		}
	case 5:
		w.winterColumn("engineer", "INF", 2, center, winterDeck(5).Add(V(-40, 0)))
	case 7:
		for _, id := range []string{"stoumont", "coo", "cheneux"} {
			w.winterColumn("relief", "M4", 1, p[id], center)
		}
	case 9:
		w.winterColumn("exit", "TRUCK", 2, center, start)
	case 10:
		w.winterColumn("ambulance", "AMBULANCE", 1, salmGate, salmExit)
		w.winterColumn("engineer", "INF", 2, winterDeck(10).Add(V(-50, -18)), winterDeck(10).Add(V(-38, 6)))
	case 13:
		w.winterColumn("exit", "TRUCK", 3, center, start)
	case 15, 16, 32:
		w.winterColumn("relief", "M4", 3, start, center)
	case 18:
		w.winterColumn("relief", "M4", 2, p["yvoir"], center)
	case 20:
		w.winterColumn("ammo", "TRUCK", 1, start, p["hosingen"])
		w.winterColumn("ammo", "TRUCK", 1, start, p["marnach"])
	case 21:
		w.winterColumn("exit", "TRUCK", 4, center, p["longvilly"], p["bastogne"])
	case 24, 25:
		w.winterColumn("ambulance", "AMBULANCE", 1, center, start)
	case 26:
		b.BridgeHP = 0
		w.winterColumn("engineer", "INF", 2, p["martelange"], winterDeck(26).Add(V(0, 55)))
		w.winterColumn("bridge", "TRUCK", 3, p["martelange"], winterDeck(26), winterDeck(26).Add(V(0, -95)))
	case 27:
		w.winterColumn("exit", "M4", 2, center, center.Add(V(-430, 120)))
	case 29:
		w.winterColumn("relief", "M4", 3, start, center, p["eschdorf"])
	case 31:
		w.winterColumn("supply", "TRUCK", 5, p["villers"], p["bastogne"])
	case 33:
		w.winterColumn("relief", "M4", 3, start, center, p["mande"])
	case 35:
		w.winterColumn("relief", "M4", 2, center, p["laroche"])
		w.Units[len(w.Units)-2].Detail.Disabled = true
	case 36:
		w.winterColumn("relief", "M4", 2, p["cherain"], center)
	case 37:
		w.winterColumn("relief", "M4", 3, start, p["kaiserbaracke"], center)
	}
	b.Field.NextTraffic = 15 * 60
}

type winterTally struct{ Total, Alive, Arrived, Disabled, Lost, Escaped, Surrendered int }

func (w *World) tally(name string) winterTally {
	var t winterTally
	for _, u := range w.Units[w.Pilots():] {
		a := u.Detail
		if a == nil || a.Name != name {
			continue
		}
		t.Total++
		if a.Finished || a.Cleared {
			t.Arrived++
		}
		if u.HP <= 0 && !a.Finished && !a.Cleared {
			t.Lost++
		} else {
			t.Alive++
		}
		if a.Disabled && u.HP > 0 && !a.Cleared && !a.Finished {
			t.Disabled++
		}
		if a.Surrender {
			t.Surrendered++
		} else if u.Escaped && a.Carrier == 0 {
			t.Escaped++
		}
	}
	return t
}
