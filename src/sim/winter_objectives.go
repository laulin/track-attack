package sim

import "fmt"

// Checkpoint and demolition commands are available from either view.
func (w *World) WinterAction() bool {
	b := w.Battle
	return b != nil && b.Winter != nil && !w.Won && (b.WinterMission == 5 || b.WinterMission == 8 || b.WinterMission == 10)
}
func (w *World) deckBusy() bool {
	p := winterDeck(w.Battle.WinterMission)
	for _, u := range w.Units {
		if w.present(u) && u.Pos.Sub(p).Len() <= deckRadius {
			return true
		}
	}
	return false
}
func (w *World) westBank() bool {
	for _, u := range w.Units[:w.Pilots()] {
		if w.present(u) && u.IsTank() && u.Pos.X < winterDeck(10).X-deckRadius && u.Pos.Sub(salmExit).Len() < 500 {
			return true
		}
	}
	return false
}
func (w *World) IssueWinterOrder() {
	if !w.WinterAction() || w.replica || w.Battle.Assembly.Editing {
		return
	}
	b := w.Battle
	f := b.Winter
	n := b.WinterMission
	if w.Lost || !w.present(w.Player()) {
		return
	}
	if n == 8 {
		if w.Player().Radio {
			w.Notify("Radio damaged · Inspect with binoculars")
			return
		}
		if f.Challenge != 0 && w.Tick >= f.Challenge {
			w.Notify("Checkpoint · Identification complete")
			return
		}
		if f.Challenge == 0 {
			f.Challenge = w.Tick + 8*60
		}
		w.Notify("Checkpoint · Challenge pending")
		return
	}
	if n == 10 && !f.Recall {
		if w.Player().Radio && w.Player().Pos.Sub(winterDeck(10)).Len() > 85 {
			w.Notify("Radio damaged · Move within 85 m of the bridge")
			return
		}
		f.Recall = true
		w.Notify("Rear guard falling back · Armor in pursuit")
		return
	}
	switch {
	case n == 10 && !b.Done[0]:
		w.Notify("Wait for ten trucks to cross")
	case !b.Done[0] || !f.Repaired:
		w.Notify("Charges not ready")
	case n == 10 && !w.westBank():
		w.Notify("Move a tank to the west bank")
	case w.deckBusy():
		w.Notify("Deck occupied · Hold demolition")
	case w.Player().Radio && w.Player().Pos.Sub(winterDeck(n)).Len() > 85:
		w.Notify("Radio damaged · Move within 85 m of the bridge")
	case n == 10 && !f.Warned && w.eastBank() > 0:
		f.Warned = true
		w.Notify("Allies still east · Repeat to confirm demolition")
	default:
		b.BridgeHP = 0
		w.Revision++
		p := winterDeck(n)
		w.gunfire(Event{From: p, To: p, Heavy: true, Blast: true})
		for _, u := range w.Units {
			if u.Detail != nil {
				u.Detail.Route = nil
				u.Moving = false
			}
		}
		w.evaluateWinter()
	}
}
func (w *World) eastBank() int {
	count := 0
	for i, u := range w.Units {
		if w.present(u) && !u.Enemy && u.Pos.X > winterDeck(10).X && (i < w.Pilots() || u.Detail != nil && (u.Detail.Name == "guard" || u.Detail.Name == "salm")) {
			count++
		}
	}
	return count
}

func (w *World) evaluateFront() {
	b := w.Battle
	f := b.Winter
	n := b.WinterMission
	p := w.Atlas().Places
	g := w.goal
	near := func(i int) bool { return w.nearPlatoon(g(i), 120, "") }
	tank := func(i int) bool { return w.nearPlatoon(g(i), 58, "tank") }
	secure := func(i int) bool { return tank(i) && w.threats(g(i), 150) == 0 }
	done := func(i int, yes bool) {
		if yes && !b.Done[i] {
			b.Done[i] = true
			w.captured(i)
		}
	}
	release := func(ok bool) {
		if ok && !f.Released {
			f.Released = true
			f.Start = w.Tick
			w.fieldRadio("Moving out · Cover our advance", g(0))
		}
	}
	hold := func(i, seconds int, ok bool) bool {
		if ok {
			b.Held[i] += objectiveTicks
		} else {
			b.Held[i] = 0
		}
		return b.Held[i] >= seconds*60
	}
	delivered := func(name string, minimum int) bool {
		t := w.tally(name)
		if t.Alive < minimum {
			w.fail(b.Op().Defeat)
		}
		return t.Arrived >= minimum
	}
	switch n {
	case 4, 9, 11, 19, 21:
		release(near(0))
		minimum := 1
		if n == 11 || n == 9 {
			minimum = 2
		}
		ok := delivered("exit", minimum)
		if n == 9 {
			w.updateWinterWaves()
		}
		if n == 21 {
			t := w.tally("exit")
			ok = t.Arrived == t.Alive
		}
		if n == 9 {
			done(0, ok)
			done(1, b.Done[0] && w.winterCount(winterTask{role: "tank"}, g(1)) >= 2)
		} else {
			done(0, f.Released)
			done(1, b.Done[0] && ok)
		}
	case 5:
		done(0, secure(0))
		if b.Done[0] && !f.Repaired && hold(1, 30, w.nearPlatoon(g(1), 85, "tank") && w.threats(g(1), 58) == 0) {
			f.Repaired = true
			w.Notify("Charges ready · Keep the deck clear")
		}
		done(1, b.BridgeHP <= 0)
	case 6, 25:
		t := w.tally("spear")
		if t.Arrived > 0 {
			w.fail(b.Op().Defeat)
		}
		done(0, t.Alive == 0)
		if n == 25 {
			done(1, b.Done[0] && tank(1))
		}
	case 7:
		done(0, delivered("relief", 1))
		done(1, b.Done[0] && tank(1))
	case 8:
		stopped, passed := 0, 0
		for _, u := range w.Units {
			if a := u.Detail; a != nil && a.Name == "check" {
				if a.Infiltrator {
					if a.Finished {
						w.fail(b.Op().Defeat)
					}
					if u.HP <= 0 {
						stopped++
					}
				} else if a.Finished || u.HP <= 0 {
					passed++
				}
			}
		}
		done(0, stopped == 5 && passed == 2)
	case 10:
		done(0, delivered("salm", 10))
		done(1, b.BridgeHP <= 0)
	case 12:
		done(0, near(0))
		if b.Done[0] && !b.Done[1] && w.winterCount(winterTask{role: "vehicle"}, g(1)) >= 2 {
			done(1, true)
			w.advancePhase(16)
		}
		done(2, b.Done[1] && secure(2))
	case 13:
		done(0, near(0))
		done(1, delivered("exit", 2) && b.Done[0])
	case 14:
		done(0, w.nearPlatoon(g(0), 58, "jeep"))
		done(1, delivered("hogan", 6) && b.Done[0])
	case 15:
		gun, observers := false, false
		for _, u := range w.Units {
			if u.Enemy && w.present(u) && u.Group > 0 {
				gun = gun || u.Role == "WESPE"
				observers = observers || u.Infantry() && u.Pos.Sub(g(0)).Len() < 250
			}
		}
		done(0, !gun || !observers)
		release(b.Done[0])
		done(1, delivered("relief", 1))
	case 16, 17:
		t := w.tally("fuel")
		done(0, t.Alive == 0 || t.Arrived+t.Lost == t.Total || near(1))
		if n == 16 {
			release(b.Done[0])
			done(1, delivered("relief", 1))
			done(2, b.Done[1] && secure(2))
		} else {
			done(1, b.Done[0] && tank(1))
			done(2, b.Done[1] && secure(2))
		}
	case 18:
		done(0, hold(0, 90, w.threats(g(0), 100) == 0 && near(0)))
		done(1, delivered("relief", 1) && b.Done[0])
	case 20, 30:
		for i := range 2 {
			if b.Done[i] {
				continue
			}
			if n == 20 {
				supplied := false
				for _, u := range w.Units {
					if a := u.Detail; a != nil && a.Name == "ammo" && a.Destination == g(i) {
						// A player vehicle can take over a destroyed truck's load at camp.
						supplied = a.Finished
						if u.HP <= 0 && !a.Finished {
							if a.Hold > b.Count || a.Hold > 0 && !w.present(w.Units[a.Hold-1]) {
								a.Hold = 0
							}
							if a.Hold == 0 {
								for j, v := range w.Units[:b.Count] {
									if w.Parked(v, b.Op().Start.Pos(), 60) {
										a.Hold = j + 1
										break
									}
								}
							}
							supplied = a.Hold > 0 && w.Units[a.Hold-1].Pos.Sub(g(i)).Len() <= 120
							if supplied {
								w.winterColumn("gun", "M10", 1, g(i), g(i).Add(V(80, 0)))
							}
						}
					}
				}
				if !supplied {
					continue
				}
			} else if !near(i) {
				continue
			}
			done(i, true)
			for _, u := range w.Units {
				if a := u.Detail; a != nil && a.Name == "post" && a.Origin.Sub(g(i)).Len() < 400 {
					if n == 20 {
						a.Finished = true
					} else {
						a.Name = "withdraw"
					}
				}
			}
			if n == 20 {
				w.Notify("Garrison resupplied")
				w.fieldRadio("Battery resupplied", g(i))
			}
		}
		if n == 20 {
			done(2, b.Done[0] && b.Done[1] && near(2))
		}
	case 22:
		release(w.nearPlatoon(g(0), 220, ""))
		alive, arrived, vehicles := 0, 0, 0
		for i, u := range w.Units {
			if i < b.Count && w.present(u) {
				vehicles++
			}
			if a := u.Detail; a != nil && a.Name == "foy" && u.Infantry() {
				if a.Finished || u.HP > 0 {
					alive++
				}
				if a.Finished {
					arrived++
				}
			}
		}
		if alive < 2 || vehicles < 2 {
			w.fail(b.Op().Defeat)
		}
		done(0, arrived >= 2)
		done(1, b.Done[0] && tank(1) && w.winterCount(winterTask{role: "vehicle"}, g(1)) >= 2)
	case 23:
		w.evaluateRescues()
		if w.tally("supply").Alive < 4 && w.tally("radio").Alive == 0 {
			w.fail(b.Op().Defeat)
		}
		done(2, (b.Done[0] || b.Done[1]) && near(2))
	case 24:
		w.updateWinterWaves()
		done(0, w.winterCount(destroy("PZ4", 10), g(0)) >= 10)
		done(1, b.Done[0] && hold(1, 45, near(1) && w.threats(g(1), 90) == 0))
	case 26:
		if !f.Repaired && hold(0, 45, w.nearPlatoon(g(0), 100, "") && w.threats(g(0), 100) == 0) {
			f.Repaired = true
			b.BridgeHP = 300
			w.Revision++
			w.Notify("Martelange open · Column crossing")
		}
		done(0, delivered("bridge", 1))
		for i := 1; i <= 2; i++ {
			done(i, f.Repaired && secure(i))
		}
	case 27:
		done(0, tank(0))
		release(b.Done[0])
		done(1, delivered("exit", 1))
	case 29:
		done(0, near(0))
		release(b.Done[0])
		for _, u := range w.Units {
			if a := u.Detail; a != nil && a.Name == "relief" {
				done(1, a.Leg >= 1)
			}
		}
		done(2, delivered("relief", 1))
	case 31:
		if w.threats(p["assenois"], 180) > 0 {
			f.CutTicks += objectiveTicks
		} else {
			f.CutTicks = 0
		}
		if f.CutTicks >= minute {
			w.fail("Supply road overrun")
		}
		done(0, delivered("supply", 2) && f.CutTicks == 0 && hold(0, 30, w.threats(p["assenois"], 300) == 0))
	case 32, 33, 35, 37:
		if n == 37 && !b.Done[0] && w.nearPlatoon(BornStaging, 150, "") {
			for _, u := range w.Units {
				if a := u.Detail; a != nil && a.Name == "relief" {
					a.Destination = BornStaging
				}
			}
			done(0, true)
		}
		done(0, near(0) || w.nearPlatoon(g(0), 280, "M24"))
		if n == 33 {
			done(1, b.Done[0] && (near(1) || w.nearPlatoon(g(1), 280, "M24")))
		}
		if n == 35 {
			done(1, b.Done[0] && hold(1, 20, near(1)))
			if b.Done[1] {
				for _, u := range w.Units {
					if a := u.Detail; a != nil && a.Name == "relief" {
						a.Disabled = false
					}
				}
			}
		}
		last := len(b.Done) - 1
		release(b.Done[last-1])
		done(last, delivered("relief", 1))
	case 34:
		w.updateWinterWaves()
		inf := 0
		for _, u := range w.Units {
			if u.Group > 0 && !u.Enemy && u.Infantry() && w.present(u) {
				inf++
			}
		}
		if inf == 0 {
			w.fail(b.Op().Defeat)
		}
		done(0, w.winterCount(destroy("armor", 5), g(0)) >= 5)
		done(1, b.Done[0] && inf > 0 && near(1))
	case 36:
		release(w.nearPlatoon(g(0), 500, "radio"))
		done(0, delivered("relief", 1) && tank(0) && w.nearPlatoon(g(0), 58, "radio"))
	case 38:
		t := w.tally("retreat")
		if t.Total-t.Escaped < 20 {
			w.fail(b.Op().Defeat)
		}
		done(0, t.Lost+t.Surrendered >= 20)
	}
	if w.Lost {
		return
	}
	w.Won = true
	for i, d := range b.Done {
		if b.Required(i) && !d {
			w.Won = false
		}
	}
	w.Flag = w.Target()
}

func (w *World) frontDispatch() string {
	b := w.Battle
	f := b.Winter
	n := b.WinterMission
	text := b.Op().Objectives[b.Next()].Text
	switch n {
	case 8:
		if f.Challenge == 0 {
			return WinterHint(8)
		} else if f.Challenge > w.Tick {
			return "Checkpoint · Challenge pending"
		}
	case 5, 10:
		if n == 5 && b.Done[0] && !f.Repaired {
			return fmt.Sprintf("Demolish crossing · %d s left", 30-b.Held[1]/60)
		}
		if n == 10 {
			if !f.Recall {
				return "{winter}   Recall the rear guard"
			}
			if !b.Done[0] {
				return "Rear guard falling back · Cover the crossing"
			}
			if !w.westBank() {
				return "Move a tank to the west bank"
			}
		}
		if f.Repaired {
			return "{winter}   Order demolition · Keep the deck clear"
		}
	case 14:
		if b.Done[0] {
			if f.Via == (Vec{}) {
				return "Drive west for Hotton or north for Beffe"
			}
			if tail := w.ColumnTail(); tail != nil && !w.nearPlatoon(tail.Pos, 350, "jeep") {
				return "Column halted · Bring a Jeep to the tail"
			}
			return fmt.Sprintf("%s · %d/6", text, w.tally("hogan").Arrived)
		}
	case 26:
		if !f.Repaired {
			return fmt.Sprintf("Protect the engineers · %d s left", 45-b.Held[0]/60)
		}
	case 20:
		for _, u := range w.Units {
			if a := u.Detail; a != nil && a.Name == "ammo" && !a.Finished && u.HP <= 0 && a.Hold == 0 {
				return "Truck lost · Collect ammunition at camp"
			}
		}
	case 31:
		if f.CutTicks > 0 {
			return "Clear Assenois within one minute"
		}
	case 22:
		if !f.Released {
			return "Move within 220 m of Noville"
		}
	case 23:
		return fmt.Sprintf("Convoy · %d/4 · Command post · %d/1", w.tally("supply").Arrived, min(1, w.tally("radio").Arrived))
	case 36:
		if !f.Released {
			return WinterHint(n)
		}
	}
	return text
}
func (w *World) CrossingStatus() string {
	t := w.tally("salm")
	return fmt.Sprintf("Across · %d/12 · Waiting · %d · Disabled · %d · Lost · %d", t.Arrived, t.Alive-t.Arrived-t.Disabled, t.Disabled, t.Lost)
}

func (w *World) evaluateRescues() {
	b := w.Battle
	if w.nearPlatoon(w.goal(1), 120, "") {
		b.Winter.Released = true
	}
	for i, safe := range []bool{w.tally("supply").Arrived >= 4, w.tally("radio").Arrived >= 1} {
		if safe && !b.Done[i] {
			b.Done[i] = true
			w.captured(i)
		}
	}
}
