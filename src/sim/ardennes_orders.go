package sim

import "fmt"

type winterTask struct {
	kind, place, role string
	count             int
}
type winterPlan struct {
	title, date             string
	phase, hour, visibility int
	roster, reserves        string
	tasks                   []winterTask
}

func capture(id string) winterTask                 { return winterTask{"capture", id, "", 1} }
func holdSite(id string, seconds int) winterTask   { return winterTask{"hold", id, "", seconds} }
func destroy(role string, count int) winterTask    { return winterTask{"destroy", "", role, count} }
func arrive(id, role string, count int) winterTask { return winterTask{"reach", id, role, count} }

// Sort January after December when carrying damage between sectors.
var winterDays = [...]int{0, 1216, 1217, 1219, 1217, 1218, 1219, 1222, 1221, 1217, 1218,
	1223, 1224, 1221, 1221, 1224, 1224, 1225, 1223, 1216, 1216, 1218, 1219, 1218, 1220, 1225, 1222,
	1223, 1226, 1222, 1216, 1230, 1302, 1230, 1303, 1303, 1313, 1320, 1322}

// Use the original place IDs and share thresholds between orders and scoring.
var winterPlans = []winterPlan{
	{},
	{"The Monschau line", "16–18 Dec 1944", 1, 6, 500, "M4 M4 JEEP", "", []winterTask{destroy("armor", 6), holdSite("hofen", 30)}},
	{"The twin villages", "17–19 Dec 1944", 1, 9, 400, "M4 M4 M4 JEEP", "", []winterTask{destroy("armor", 8), arrive("elsenborn", "tank", 2)}},
	{"Dom Bütgenbach", "19–22 Dec 1944", 2, 6, 500, "M4 M4 M105", "HETZER BRUMMBAR", []winterTask{destroy("armor", 12), capture("")}},
	{"Contact at Ligneuville", "17 Dec 1944", 1, 14, 900, "M4 M4 JEEP", "", []winterTask{destroy("PANTHER", 1), arrive("recht", "tank", 1)}},
	{"Stavelot fuel dump", "18–19 Dec 1944", 1, 9, 700, "M4 M4 M4 JEEP JEEP", "", []winterTask{capture("depot_franco"), {"demolish", "stavelot", "", 30}}},
	{"Stoumont station", "19 Dec 1944", 2, 10, 250, "M4 M4 M36 JEEP", "", []winterTask{destroy("PANTHER", 3)}},
	{"The La Gleize pocket", "22–24 Dec 1944", 2, 11, 1500, "M4 M4 M4 M4 JEEP", "", []winterTask{destroy("armor", 8), capture("")}},
	{"Disguised Panthers", "21 Dec 1944", 2, 6, 500, "M4 M4 JEEP", "", []winterTask{destroy("ERSATZ", 5)}},
	{"The Saint-Vith horseshoe", "17–21 Dec 1944", 1, 10, 550, "M4A1 M4A1 M4A1 M4A1 JEEP JEEP", "PZ4 STUG HETZER PZ4 STUG PANTHER", []winterTask{destroy("armor", 15), arrive("vielsalm", "tank", 2)}},
	{"The Salm crossing", "18–23 Dec 1944", 2, 15, 650, "M4A1 M4A1 M4A1 JEEP", "", []winterTask{capture("poteau"), {"demolish", "vielsalm", "", 30}}},
	{"Parker's Crossroads", "23 Dec 1944", 2, 11, 1500, "M4 M4 M4 JEEP", "", []winterTask{destroy("armor", 6), holdSite("", 600)}},
	{"Christmas at Manhay", "24–27 Dec 1944", 3, 6, 650, "M4A1 M4A1 M4A1 M4A1 JEEP", "", []winterTask{capture("grandmenil"), capture("manhay"), destroy("armor", 8)}},
	{"Hotton bridge", "21 Dec 1944", 2, 7, 400, "M4 M5 JEEP", "", []winterTask{destroy("armor", 4), capture("")}},
	{"Relieve Task Force Hogan", "21–25 Dec 1944", 2, 19, 300, "M4 M4 JEEP JEEP M5", "", []winterTask{{"pickup", "marcouray", "jeep", 1}, {"return", "soy", "jeep", 1}}},
	{"The Verdenne pocket", "24–26 Dec 1944", 3, 12, 1200, "M4 M4 M4 JEEP", "WESPE", []winterTask{destroy("armor", 9), capture("")}},
	{"Three villages", "24–27 Dec 1944", 3, 10, 1500, "M4A1 M4A1 M4A1 M4A1 JEEP", "", []winterTask{capture("buissonville"), capture("humain"), capture("havrenne")}},
	{"Short of the Meuse", "25–26 Dec 1944", 3, 11, 2000, "M4A1 M4A1 M4A1 M4A1 JEEP JEEP", "", []winterTask{{"destroy", "conneux", "TRUCK", 8}, destroy("armor", 10), capture("")}},
	{"A Firefly at Dinant", "23–24 Dec 1944", 2, 6, 800, "FIREFLY M4 M4 JEEP", "", []winterTask{destroy("DECOY", 1), destroy("armor", 3)}},
	{"Hold Clervaux", "16–18 Dec 1944", 1, 8, 500, "M4 M4 M4 M5 JEEP", "", []winterTask{destroy("armor", 6), arrive("allerborn", "tank", 1)}},
	{"Skyline Drive", "16–18 Dec 1944", 1, 6, 500, "M4 M4 JEEP", "", []winterTask{arrive("hosingen", "vehicle", 1), arrive("marnach", "vehicle", 1), destroy("armor", 5)}},
	{"Roadblocks on the N12", "18–19 Dec 1944", 1, 16, 300, "M4 M4 M4 JEEP", "", []winterTask{holdSite("", 480), arrive("bastogne", "tank", 1)}},
	{"Team Desobry at Noville", "19–20 Dec 1944", 2, 8, 1200, "M4A1 M4A1 M4A1 M4A1 M18 JEEP", "", []winterTask{destroy("armor", 9), arrive("foy", "vehicle", 2)}},
	{"Magéret and Neffe", "18–20 Dec 1944", 1, 9, 500, "M4A1 M4A1 M4A1 JEEP", "", []winterTask{capture("mageret"), capture("neffe"), arrive("bastogne", "vehicle", 1)}},
	{"Marvie and Hill 500", "20–24 Dec 1944", 2, 15, 900, "M4A1 M4A1 M4A1", "", []winterTask{destroy("PZ4", 10), capture("")}},
	{"Christmas at Hemroulle", "25 Dec 1944", 3, 6, 600, "M4A1 M4A1 M4A1 M18", "", []winterTask{destroy("PZ4", 9), capture("champs")}},
	{"The relief corridor", "22–24 Dec 1944", 2, 10, 1200, "M4 M4 M4 M4 JEEP", "", []winterTask{capture("martelange"), capture("warnach"), capture("bigonville")}},
	{"The Chaumont trap", "23–25 Dec 1944", 2, 12, 950, "M4 M4 M4 M4 JEEP", "GRILLE", []winterTask{destroy("STUG", 5), holdSite("", 60)}},
	{"Cobra King breaks through", "26 Dec 1944", 3, 16, 1400, "JUMBO M4 M4 M4", "", []winterTask{arrive("bastogne", "JUMBO", 1)}},
	{"The frozen Sûre", "22–26 Dec 1944", 2, 11, 1200, "M4 M4 M4 JEEP", "", []winterTask{destroy("armor", 7), capture("heiderscheid"), capture("eschdorf")}},
	{"Little Switzerland", "16–20 Dec 1944", 1, 9, 300, "M4 M4 M4 M5 JEEP", "", []winterTask{capture("berdorf"), capture("echternach")}},
	{"Ambush at Lutrebois", "30 Dec 1944", 4, 9, 950, "M4A1 M4A1 M4A1 JEEP", "", []winterTask{destroy("armor", 8)}},
	{"Tigers at Wardin", "2–4 Jan 1945", 4, 11, 700, "M4A1 M4A1 M4A1 M24 JEEP", "HUMMEL", []winterTask{destroy("TIGER2", 2), capture("")}},
	{"First action at Chenogne", "30 Dec 1944 – 2 Jan 1945", 4, 10, 600, "M4 M4 M4 M24 JEEP", "", []winterTask{capture("chenogne"), capture("mande"), destroy("armor", 5)}},
	{"Bure with the British", "3–5 Jan 1945", 4, 10, 450, "FIREFLY M4 M4 M4", "", []winterTask{destroy("armor", 5), holdSite("", 600)}},
	{"North to La Roche", "3–11 Jan 1945", 4, 10, 400, "M4A1 M4A1 M4A1 M24 JEEP", "", []winterTask{capture("dochamps"), capture("samree"), capture("laroche")}},
	{"Link up at Houffalize", "13–16 Jan 1945", 4, 9, 800, "M4A1 M4A1 M4A1 M24 JEEP JEEP", "", []winterTask{{"link", "", "", 1}}},
	{"Back to Saint-Vith", "20–23 Jan 1945", 5, 11, 900, "M4A1 M4A1 M4A1 M24 JEEP", "", []winterTask{capture("ondenval"), capture("")}},
	{"The Dasburg bottleneck", "22–28 Jan 1945", 5, 11, 2000, "M4A1 M4A1 M4A1 M24 JEEP JEEP", "", []winterTask{destroy("vehicles", 20)}},
}

func (t winterTask) label(name string) string {
	switch t.kind {
	case "destroy":
		noun := map[string]string{"armor": "armored vehicles", "PANTHER": "Panthers", "STUG": "StuG IIIs", "TIGER2": "Tiger IIs", "PZ4": "Panzer IVs", "TRUCK": "trucks", "ERSATZ": "disguised Panthers", "vehicles": "vehicles"}[t.role]
		if t.role == "DECOY" {
			return "Stop the disguised Jeep"
		}
		if t.count == 1 {
			return "Destroy one Panther"
		}
		return fmt.Sprintf("Destroy %d %s", t.count, noun)
	case "hold":
		if t.count < 60 {
			return fmt.Sprintf("Hold %s for %d s with a tank", name, t.count)
		}
		return fmt.Sprintf("Hold %s for %d min", name, t.count/60)
	case "reach":
		if t.role == "JUMBO" {
			return "Reach Bastogne with Cobra King in under five minutes"
		}
		role := t.role
		if role == "jeep" {
			role = "Jeep"
		}
		if t.count == 1 {
			return "Reach " + name + " with a " + role
		}
		return fmt.Sprintf("Reach %s with %d %ss", name, t.count, role)
	case "pickup":
		return "Meet the garrison at Marcouray with a Jeep"
	case "return":
		return "Lead the garrison to Soy with the same Jeep"
	case "link":
		return "Link up at Houffalize with a tank and a radio Jeep"
	case "demolish":
		return "Hold " + name + " for 30 s to demolish the crossing"
	}
	return "Secure " + name + " with a tank"
}

func (w *World) winterCount(t winterTask, p Vec) int {
	count := 0
	units := w.Units
	if t.kind != "destroy" {
		units = units[:w.Pilots()]
	}
	for _, u := range units {
		if t.kind == "destroy" {
			if u.Detail != nil && u.Detail.Duty == patrol || !u.Enemy || u.HP > 0 || u.Escaped || u.Arrival > w.Tick {
				continue
			}
			if t.matches(u) {
				count++
			}
		} else if !u.Enemy && u.HP > 0 && u.Pos.Sub(p).Len() <= 58 {
			if t.role == "vehicle" || t.role == "tank" && u.IsTank() || t.role == "jeep" && u.IsJeep() || u.Role == t.role {
				count++
			}
		}
	}
	return count
}

// Supply columns are released off-map once the road is secure. Until
// then these unarmed vehicles use the normal damage and spotting rules.
func (w *World) protectedGroup() (string, int) {
	switch w.Battle.WinterMission {
	case 5:
		return "FUEL", 8
	case 10:
		return "CONVOY", 10
	case 14:
		return "INF", 6
	case 23:
		return "CONVOY", 4
	}
	return "", 0
}

func (w *World) checkWinterDefense() {
	b := w.Battle
	if b.WinterMission == 1 {
		p := w.goal(1)
		if w.threats(p, OccupationRadius) > 0 && !w.defending(p) {
			b.Occupation += objectiveTicks
			if b.Occupation == objectiveTicks {
				w.resumeNormalSpeed()
				w.Notify("Höfen under attack · Return within one minute")
			}
			if b.Occupation >= OccupationTicks {
				w.fail("Höfen overrun")
			}
		} else {
			b.Occupation = 0
		}
	}
	if b.Winter != nil && b.WinterMission == 3 && w.gunCrews() == 0 {
		w.fail(b.Op().Defeat)
	}
	if b.Winter != nil && b.WinterMission == 12 && !b.Done[1] && w.survivingTanks() < 2 {
		w.fail(b.Op().Defeat)
	}
	if b.Winter != nil && b.WinterMission != 5 {
		return
	}
	role, minimum := w.protectedGroup()
	if minimum == 0 || b.Done[0] && role != "FUEL" {
		return
	}
	alive := 0
	for _, u := range w.Units[b.Count:] {
		if !u.Enemy && u.Role == role && w.present(u) {
			alive++
		}
	}
	if alive < minimum {
		w.fail("Too many losses · " + b.Op().Defeat)
	}
}

func (b *Battle) hasColumnOrders() bool {
	_, ok := winterChanges[10*b.WinterMission]
	_, second := winterChanges[10*b.WinterMission+1]
	return b.Winter != nil && (ok || second)
}

func (w *World) evaluateWinter() {
	if w.Won && w.Battle.Winter != nil && w.Battle.WinterMission == 23 && !w.Battle.Liaison {
		// Returning with one party is enough. An escort can still bring
		// the other party through before accepting the next assignment.
		w.evaluateRescues()
	}
	if w.Won {
		return
	}
	b := w.Battle
	n := b.WinterMission
	tasks := winterPlans[n].tasks
	tanks, jeeps, losses := 0, 0, 0
	for _, u := range w.Units[:b.Count] {
		if u.IsTank() {
			if u.HP > 0 {
				tanks++
			} else {
				losses++
			}
		} else if u.IsJeep() && u.HP > 0 {
			jeeps++
		}
	}
	w.checkWinterDefense()
	switch {
	case b.Winter == nil && n == 14 && b.EscortSlot > 0 && w.Units[b.EscortSlot-1].HP <= 0:
		w.fail("The escort Jeep was lost")
	case n == 28 && w.Units[0].HP <= 0:
		w.fail("Cobra King destroyed")
	case n == 28 && w.Tick >= 5*minute:
		w.fail("Cobra King failed to reach Bastogne in five minutes")
	case (n == 14 || n == 36) && jeeps == 0:
		w.fail("No Jeep left for the rendezvous")
	case tanks == 0 || (n == 2 || n == 9) && tanks < 2 || (n == 7 || n == 12 || n == 32) && losses >= 3 || n == 30 && losses >= 2:
		w.fail("Insufficient armor")
	}
	if w.Lost {
		return
	}
	if b.hasColumnOrders() {
		w.evaluateFront()
		return
	}
	w.updateWinterWaves()
	for i, t := range tasks {
		if b.Done[i] {
			continue
		}
		p := w.goal(i)
		inPlace := w.winterCount(winterTask{role: "tank"}, p) > 0
		done := false
		switch t.kind {
		case "pickup":
			for j, u := range w.Units[:b.Count] {
				if u.IsJeep() && w.present(u) && u.Pos.Sub(p).Len() <= 58 {
					b.EscortSlot = j + 1
					done = true
					break
				}
			}
		case "return":
			done = b.EscortSlot > 0 && w.Units[b.EscortSlot-1].Pos.Sub(p).Len() <= 58
		case "destroy", "reach":
			done = w.winterCount(t, p) >= t.count
		case "link":
			for _, u := range w.Units[:b.Count] {
				if inPlace && u.IsJeep() && u.HP > 0 && !u.Radio && u.Pos.Sub(p).Len() <= 58 {
					done = true
				}
			}
		case "hold", "demolish":
			if inPlace && w.threats(p, 58) == 0 {
				b.Held[i] += objectiveTicks
			} else {
				b.Held[i] = 0
			}
			done = b.Held[i] >= t.count*60
			if done && t.kind == "demolish" {
				b.BridgeHP = 0
				w.Revision++
			}
		default:
			done = inPlace && w.threats(p, 150) == 0
		}
		if !done {
			break
		}
		if role, _ := w.protectedGroup(); i == 0 && (role == "CONVOY" || role == "INF") {
			for _, u := range w.Units[b.Count:] {
				if !u.Enemy && u.Role == role && w.present(u) {
					u.Escaped = true
				}
			}
		}
		b.Done[i] = true
		w.captured(i)
	}
	w.Won = b.Done[len(tasks)-1]
	w.Flag = w.Target()
}

func (w *World) winterDispatch() string {
	b := w.Battle
	if b.WinterMission == 1 && b.Occupation > 0 {
		return fmt.Sprintf("Return to Höfen · %d s left", (OccupationTicks-b.Occupation+59)/60)
	}
	if b.hasColumnOrders() {
		return w.frontDispatch()
	}
	i := b.Next()
	t := winterPlans[b.WinterMission].tasks[i]
	text := b.Op().Objectives[i].Text
	switch t.kind {
	case "destroy":
		if wave := w.winterWaves(t); wave.total > 1 {
			return fmt.Sprintf("%s · %d/%d", w.waveStatus(wave), w.winterCount(t, w.goal(i)), t.count)
		} else if b.WinterMission == 2 && wave.active != nil {
			if b.Secured {
				text = "Krinkelt · " + w.armorLocation(wave.active)
			} else {
				text = "Move within 120 m of Krinkelt"
			}
		}
		return fmt.Sprintf("%s   ·   %d/%d", text, w.winterCount(t, w.goal(i)), t.count)
	case "reach":
		if t.role == "JUMBO" {
			seconds := max(0, 5*minute-w.Tick+59) / 60
			return fmt.Sprintf("Cobra King to Bastogne · %d:%02d left", seconds/60, seconds%60)
		}
	case "capture":
		return fmt.Sprintf("%s   ·   Hostiles within 150 m: %d", text, w.threats(w.goal(i), 150))
	case "hold", "demolish":
		if w.winterCount(winterTask{role: "tank"}, w.goal(i)) == 0 {
			return "Move a tank within 58 m of the flag"
		}
		if w.threats(w.goal(i), 58) > 0 {
			return "Hold contested · Clear the flag"
		}
		action := "Hold the flag"
		if t.kind == "demolish" {
			action = "Demolish crossing"
		} else if t.place != "" {
			action = "Hold " + winterData().names[t.place]
		}
		return fmt.Sprintf("%s · %d s left", action, t.count-b.Held[i]/60)
	}
	return text
}

func winterDefeat(n int) string {
	switch n {
	case 1:
		return "The enemy holds Höfen unopposed for 60 s or all tanks are lost."
	case 5:
		return "Fewer than eight fuel stocks survive or all tanks are lost."
	case 10:
		return "All tanks are lost or fewer than ten trucks survive until Poteau is secure."
	case 23:
		return "All tanks are lost or fewer than four trucks survive until Magéret is secure."
	case 2, 9:
		return "Fewer than two tanks survive."
	case 7, 12, 32:
		return "Three tanks are lost."
	case 14:
		return "Fewer than six groups survive to pickup, the escort Jeep is lost, or you run out of tanks or Jeeps."
	case 36:
		return "All Jeeps or all tanks are lost."
	case 28:
		return "Cobra King is lost or the five minutes expire."
	case 30:
		return "Two tanks are lost."
	}
	return "All tanks are lost."
}
