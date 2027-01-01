package sim

import (
	"fmt"
	"slices"
	"strings"
)

var rifle = Weapon{"Rifle", 4, .72, .071}

func (u *Unit) Gun() Weapon {
	if (u.Role == "INF" || u.Role == "RIFLES") && !u.Enemy {
		return rifle
	}
	if u.Escort && u.Role == "HT" {
		return Guns[Pillbox]
	}
	switch u.Role {
	case "M8":
		return scottHowitzer
	case "M16":
		return QuadHeavy
	case "M21":
		return carrierMortar
	case "M24":
		return Weapon{"75 mm M6", 64, 2.4, .003}
	case "M105":
		return Weapon{"105 mm", 110, 4.5, .005}
	case "M36":
		return Weapon{"90 mm", 119, 3.8, .002}
	case "M18":
		return Weapon{"76 mm", 87, 2.85, .0024}
	case "BRUMMBAR":
		return Weapon{"150 mm", 84, 7, .025}
	case "HETZER":
		return Weapon{"75 mm PaK 39", 38, 4, .013}
	case "WIRBELWIND":
		return Weapon{"Quad 20 mm", 6, .21, .03}
	case "WESPE":
		return Weapon{"105 mm", 35, 12, .04}
	case "GRILLE", "HUMMEL":
		return Weapon{"150 mm", 55, 16, .04}
	case "ERSATZ", "PANTHER":
		return pantherGun
	case "FIREFLY", "ACHILLES":
		return seventeenPounder
	case "M10", "M4A1", "M4A2":
		return Weapon{"76 mm", 87, 2.85, .0024}
	case "AVRE":
		return Petard
	case "PSK":
		return rocket
	case "AT3":
		return Weapon{"3-inch", 32, 4, .02}
	case "AT57":
		return Weapon{"57 mm", 32, 4, .02}
	case "AT6":
		return Weapon{"6-pounder", 32, 4, .02}
	case "PAK", "ART", "CAS":
		return Weapon{"75 mm", 32, 4, .02}
	case "FLAK88":
		return Weapon{"88 mm", 46, 4, .016}
	case "FLAK20":
		return Guns[PanzerII]
	case "NEB", "MORT":
		return mortar
	}
	return Guns[u.Type]
}

// Reinforcements arrive at a secured point. Keep playable crews contiguous
// so that adding the Omaha reserve cannot renumber existing player orders.
func (w *World) relief(at Vec, role string, count int) {
	b := w.Battle
	if b.Assembly != nil {
		// A custom platoon can already occupy some or all reserve slots.
		count = min(count, len(b.Assembly.Crews)-b.Count)
		if count <= 0 {
			return
		}
	} else {
		// Older saves can include the relief tanks without the new scouts.
		tanks := 0
		for _, u := range w.Units[:b.Count] {
			if u.IsTank() {
				tanks++
			}
		}
		if tanks > len(strings.Fields(formations[b.Number])) || b.Count+count > 9 {
			return
		}
	}
	for range count {
		u := w.spawn(Sherman, at.X, at.Z, false)
		u.Role = role
		if a := b.Assembly; a != nil {
			u.Experience = a.Experience[a.Crews[b.Count]]
		}
		w.place(u, at)
		copy(w.Units[b.Count+1:], w.Units[b.Count:len(w.Units)-1])
		w.Units[b.Count] = u
		b.Count++
	}
	w.Notify(fmt.Sprintf("Reinforcements · %d × %s", count, role))
}

const (
	ranvilleAttack = "Ranville · Attack from the east!"
	brevilleOrder  = "Ranville held · Take Bréville-les-Monts"
)

func (w *World) captured(i int) {
	w.Cues.Radio = true
	if w.Battle.Number >= 1 && w.Battle.Number <= LastLanding && i == 0 {
		w.Notify("Beach crossed · Remaining objectives optional")
	} else if w.Battle.Required(i) {
		w.Notify(fmt.Sprintf("Objective %d complete", i+1))
	} else {
		w.Notify("Secondary objective complete")
	}
	switch w.Battle.Number*10 + i {
	case 21:
		w.relief(w.goal(1), "M4", 3)
	case 60:
		w.Battle.Smoke = w.goal(1)
		w.Battle.SmokeUntil = w.Tick + 60*60
	case 90:
		if w.repelled(1, w.goal(0)) {
			w.withdraw(1)
		}
		w.advancePhase(10)
	case 100:
		w.withdraw(1)
		w.Notify(brevilleOrder)
	case 190, 191, 192:
		w.advancePhase((i + 1) * 10)
	case 270:
		w.Notify("Shafts sealed")
	case 290:
		w.advancePhase(10)
	case 291:
		w.advancePhase(24)
	case 321:
		w.advancePhase(18)
	case 401:
		w.advancePhase(12)
	case 402:
		w.advancePhase(36)
		w.relief(w.goal(0), "M4", 2)
	case 410:
		w.Battle.NextRaid = w.Tick + raidInterval
		w.Notify("Mantes · Defend the bridge against four raids")
	case 411:
		w.Notify("Bridge open · Reach the east bank")
	case 430:
		if w.Battle.Done[1] {
			w.Notify("Bailey bridge open · Cross and repel the counterattack")
		} else {
			w.Notify("Bailey bridge open · Silence the machine guns")
		}
	}
}

func (w *World) script() {
	b := w.Battle
	if w.inLesson(objectivesLesson) {
		w.trainingBarrage()
		return
	}
	w.updateDefense()
	if w.Tick%minute != 0 {
		return
	}
	t := w.Tick / minute
	switch b.Number {
	case 3:
		if w.batteryReady(2) {
			w.strike(w.goal(0), 25, 25)
		}
	case 8, 14:
		group := 4
		if b.Number == 14 {
			group = 2
		}
		if w.batteryReady(group) {
			if target := w.closestDriver(b.Op().Enemies[group-1].XY.Pos(), 2000); target != nil {
				w.strike(target.Pos.Add(V(60*w.random()-30, 60*w.random()-30)), 18, 18)
			}
		}
	case 27:
		if !b.Done[0] && t%2 == 0 {
			for _, u := range w.Units {
				if u.Enemy && u.Group == 1 && u.HP <= 0 {
					b.Replaced = append(b.Replaced, u.wreckMarker())
					u.HP = u.Spec().MaxHP
					w.place(u, b.Op().Enemies[0].XY.Pos())
					w.Notify("Reinforcements emerging from the shafts")
					break
				}
			}
		}
	case 43:
		area := w.objectiveArea(2)
		if area.Outer > 0 && w.allies(area.Center, area.Outer, "") == 0 {
			b.BridgeHP -= 50
			w.Notify(fmt.Sprintf("Bailey bridge under fire · %d HP", max(0, b.BridgeHP)))
		}
	}
}
func (w *World) sweep(i int) {
	b := w.Battle
	p := b.Mines[0]
	if i%2 == 0 {
		p = b.Mines[len(b.Mines)-1]
	}
	queue := w.Units[i].Queue
	if w.Order(i, p) {
		w.Units[i].Queue = queue
		w.Units[i].Sweeping = true
	}
}
func (w *World) detour() Vec {
	return w.goal(0).Add(V(-120, 135))
}
func (w *World) CanTransfer() bool {
	return w.CanContinueCampaign() || w.Won && w.Battle != nil && w.Battle.Number == 28 && w.Battle.NextMission() == 29
}

func (w *World) CanContinueCampaign() bool {
	return w.Won && w.Battle != nil && (w.Battle.Mode == Campaign || w.Battle.WinterDrive()) && w.Battle.NextMission() != 0
}

// Keep the field open for resupply, even after the last optional objective.
func (w *World) ReadyForDebrief() bool {
	if w.Won && w.Battle != nil && w.Battle.Winter != nil && w.Battle.WinterMission == 28 {
		return false
	}
	if w.CanContinueCampaign() {
		return w.survivingTanks() == 0
	}
	return w.Won && w.Battle != nil && !w.CanTransfer() && !slices.Contains(w.Battle.Done, false)
}

// Mark the rendezvous without issuing movement orders or replacing the current battle.
func (w *World) Transfer() {
	if w.CanTransfer() && w.survivingTanks() > 0 {
		w.Flag = w.TravelTarget()
		w.Battle.Liaison = true
	}
}

const RendezvousRadius = 45

func (w *World) Arrived() bool {
	return w.Battle != nil && w.Battle.Liaison && w.closestDriver(w.Flag, RendezvousRadius) != nil
}

func (w *World) Dispatch() string {
	b := w.Battle
	if b.Mode == Training && !w.Won {
		return w.trainingDispatch()
	}
	if b.WinterMission > 0 && !w.Won {
		return w.winterDispatch()
	}
	if b.Skirmish != nil && !w.Won {
		return w.skirmishDispatch()
	}
	if d, ok := w.Defense(); ok && d.State == LosingPosition {
		return fmt.Sprintf("%s lost in %d s · Return within %d m", d.Name, d.Seconds(), DefenseRadius)
	}
	if b.Liaison {
		if w.Guest() {
			return fmt.Sprintf("%s  ·  %d m to deployment", w.Atlas().Missions[b.NextMission()-1].ID, int(w.Player().Pos.Sub(w.Flag).Len()))
		}
		if w.CanContinueCampaign() {
			return fmt.Sprintf("%s  ·  %d m to deployment    {travel}   Travel options", w.Atlas().Missions[b.NextMission()-1].ID, int(w.Player().Pos.Sub(w.Flag).Len()))
		}
		return fmt.Sprintf("Road to Roncey · %d m · {confirm} to skip", int(w.Player().Pos.Sub(w.Flag).Len()))
	}
	if text := w.fieldDispatch(); text != "" {
		return text
	}
	if w.Won {
		if w.Guest() {
			if b.Number == 28 && w.CanTransfer() {
				return "{roncey}   Drive to Roncey"
			}
			return "Mission complete · Host manages the report"
		}
		if w.CanContinueCampaign() {
			return fmt.Sprintf("{travel}   Travel to %s    {confirm}   Report    Camps available", w.Atlas().Missions[b.NextMission()-1].ID)
		}
		if w.CanTransfer() {
			return "{roncey}   Drive to Roncey    {confirm}   Hand over now"
		}
		if b.Winter != nil && b.WinterMission == 28 {
			return "Corridor open · {confirm} for report"
		}
		if !w.ReadyForDebrief() {
			return "Secondary objective available · {confirm} to finish"
		}
		return "All objectives complete · {confirm} for report"
	}
	if b.Number >= 1 && b.Number <= LastLanding {
		return "Reach the red beach exit · Crush wire or steer through gaps in the concrete"
	}
	if b.Number == 13 && b.Done[0] {
		p := w.goal(0)
		switch {
		case !w.defending(p):
			return fmt.Sprintf("Return within %d m of Lingèvres", DefenseRadius)
		case w.threats(p, contestedRadius) > 0:
			return fmt.Sprintf("Clear enemies within %d m of Lingèvres", contestedRadius)
		default:
			return fmt.Sprintf("Hold Lingèvres · Panthers left: %d", w.enemyCount("PANTHER", false))
		}
	}
	if b.Number == 10 {
		switch {
		case b.Done[0]:
			return brevilleOrder
		case !b.Secured:
			return "Enter the Ranville perimeter"
		case !w.defending(w.goal(0)):
			return "Return to defend Ranville"
		default:
			return ranvilleAttack
		}
	}
	if b.Number == 9 {
		p := w.goal(0)
		switch {
		case b.Done[0]:
			return "Keep defending Bretteville · Stop the attack on Norrey"
		case !w.defending(p):
			return "Bretteville · Send a unit inside the perimeter"
		case w.threats(p, contestedRadius) > 0:
			return "Bretteville · Position contested"
		default:
			return "Bretteville · Repel the attack before 06:00"
		}
	}
	return ""
}
