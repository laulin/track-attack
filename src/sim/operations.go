package sim

import (
	"fmt"
	"math"
	"slices"
)

func (w *World) Visibility() float64 { return w.visibilityAt(w.Player().Pos) }
func (w *World) visibilityAt(pos Vec) float64 {
	if w.Winter() {
		return w.winterVisibility()
	}
	rangeLimit := 180 + 1920*w.Daylight() + 240*w.Flare()
	a := w.weather()
	rangeLimit = min(rangeLimit, 2100-1955*ease(0, 1, a.Fog))
	if w.Battle == nil {
		return min(325, rangeLimit)
	}
	rainLimit := 2100 - 1720*ease(0, .85, a.Rain) - 30*ease(.85, 1, a.Rain)
	if w.Battle.Number == 19 || w.Battle.Number == 20 {
		rainLimit = 2100 - 1000*a.Rain
	}
	rangeLimit = min(rangeLimit, rainLimit)
	m := w.scenarioMinutes()
	switch w.Battle.Number {
	case 10:
		rangeLimit = min(300, rangeLimit)
	case 18, 34:
		rangeLimit = min(rangeLimit, 150+1950*ease(10, 11, m))
	case 32:
		rangeLimit = min(rangeLimit, 100+2000*ease(18, 19, m))
	case 38:
		rangeLimit = min(rangeLimit, 80+2020*ease(8, 9, m))
	case 44:
		if Terrain(pos) == "forest" {
			rangeLimit = min(150, rangeLimit)
		}
	}
	return rangeLimit
}
func (w *World) Sight(u *Unit) float64 {
	return w.sightAgainst(u, nil)
}

func (w *World) sightAgainst(u, target *Unit) float64 {
	r := u.Spec().Sight
	if w.Battle != nil {
		r = u.CampaignSight()
	}
	// Difficulty affects independent recognition, before weather and cover.
	// Scouts and deliberate identification through the player's sights keep
	// their reach, as do orders to engage an already identified target.
	if u.IsTank() && w.Difficulty > 0 {
		switch {
		case !u.Enemy && target != nil && target.IsTank() && !w.human(u):
			r *= [...]float64{1, .9, .75}[w.Difficulty]
		case u.Enemy && u.Type == Tiger:
			r *= [...]float64{1, 1.25, 1.65}[w.Difficulty]
		case u.Enemy && u.Type == PanzerIV && w.Battle != nil:
			if u.Role == "STUG" || u.Role == "JPZ4" {
				r = [...]float64{280, 420, 600}[w.Difficulty]
			} else if w.Difficulty == 2 {
				r = 440
			}
		}
	}
	if w.Battle == nil {
		return u.opticalRange(r)
	}
	if l, ok := w.Atlas().Site(u.Pos); ok && l.Type == "CT" {
		r *= 1.5
	}
	if u.Encounter == hiddenGun || u.Encounter == tankAmbush {
		r = [...]float64{900, 1150, 1300}[w.Difficulty]
	}
	// Only the player's optics extend independent tank recognition.
	if target != nil && target.Enemy && target.IsTank() && u.IsTank() && !u.Enemy && w.human(u) {
		r = max(r, 1000)
	}
	// Scouts can pick out a concealed position before the first shot.
	// Manual inspection through the sights remains unrestricted.
	if target != nil && target.ambusher() && !target.Reported && !u.Enemy {
		limit := 55.
		if u.IsJeep() || u.Role == "AC" {
			limit = 600
		}
		r = min(r, limit)
	}
	if u.Encounter == hedgeAmbush {
		r = 85
	}
	// Give the defenders first sight of the Krinkelt column. The two
	// supporting M10s wait for the fight to reach the village outskirts.
	if w.Battle.WinterMission == 2 {
		switch {
		case u.Enemy && u.Group == 1:
			r = min(r, 340)
		case !u.Enemy && u.Role == "M10" && u.Group > 0:
			r = min(r, 480)
		}
	}
	// Rain on the optics costs AI crews some contrast even at short
	// ranges where the atmospheric visibility ceiling has no effect.
	r = min(r, w.visibilityAt(u.Pos))
	if !w.human(u) {
		r *= 1 - .15*w.Rain()
	}
	return u.opticalRange(r)
}

func (u *Unit) opticalRange(r float64) float64 {
	if u.Enemy && u.Scope {
		return r * .4
	}
	return r
}

// Proximity uses the same chassis rankings on both map scales.
func (u *Unit) CampaignDetection() float64 { return u.Spec().Detection * 2.5 }

func (w *World) Detection(u *Unit) float64 {
	if w.Battle == nil {
		return u.Spec().Detection
	}
	// Below 240 m of visibility, scale all classes together so the scouts
	// retain their advantage without ever reaching visual range.
	return math.Floor(u.CampaignDetection() * min(1, w.Sight(u)/240))
}

const ScoutSight = 2000

// CampaignSight is the nominal observation range before terrain and weather.
func (u *Unit) CampaignSight() float64 {
	if !u.Enemy && (u.IsJeep() || u.Role == "AC") {
		return ScoutSight
	}
	if u.Type == Tiger {
		return 540
	}
	r := 480.
	if u.Enemy {
		r = 280
	}
	switch u.Role {
	case "M24", "M36", "M18", "FIREFLY", "M10", "ACHILLES":
		r = 1050
	case "AC":
		r = 820
	case "FLAK88":
		r = 1150
	case "AT3":
		// Leave the long-range engagement to the platoon. Towed guns
		// cover the last stretch of the approach.
		r = 400
	case "CAS", "ART", "PAK", "AT57", "AT6":
		r = 540
	case "RIFLES", "INF", "PZG", "PSK", "MG", "SNP":
		r = 140
	case "TRUCK", "FUEL", "CONVOY", "GOLIATH":
		r = 0
	}
	return r
}
func (w *World) enemyCount(role string, dead bool) int {
	n := 0
	for _, u := range w.Units {
		if !u.Enemy || u.Encounter != 0 || u.Escaped || u.Arrival > w.Tick || (u.HP <= 0) != dead {
			continue
		}
		if role == u.Role || role == "armour" && (u.Type == PanzerIV || u.Type == Tiger) || role == "" {
			n++
		}
	}
	return n
}
func (w *World) groupDown(group int) bool {
	for _, u := range w.Units {
		if u.Enemy && !u.Escort && u.Group == group && u.HP > 0 {
			return false
		}
	}
	return true
}
func (w *World) allies(p Vec, r float64, role string) int {
	n := 0
	for _, u := range w.Units[:w.Battle.Count] {
		if u.HP > 0 && !u.Landing && (role == "" || role == u.Role) && u.Pos.Sub(p).Len() <= r {
			n++
		}
	}
	return n
}
func (w *World) survivingTanks() int {
	n := 0
	for _, u := range w.Units[:w.Pilots()] {
		if u.HP > 0 {
			n++
		}
	}
	return n
}
func (w *World) threats(p Vec, r float64) int {
	n := 0
	for _, u := range w.Units {
		// Incidental road patrols can fire on the column without holding
		// up a scripted capture or starting an occupation countdown.
		if u.Detail != nil && u.Detail.Duty == patrol {
			continue
		}
		if u.Enemy && !(u.Escort && u.Type == Truck) && w.present(u) && u.Pos.Sub(p).Len() <= r {
			n++
		}
	}
	return n
}
func (w *World) fail(reason string) { w.Lost = true; w.Battle.Reason = reason }

const (
	holdRadius      = 70
	contestedRadius = 70
)

func (w *World) defending(p Vec) bool {
	return w.allies(p, DefenseRadius, "") > 0
}

func (w *World) objectiveMet(i int) bool {
	b := w.Battle
	if b.Mode == Training {
		return w.trainingObjective(i)
	}
	if done, handled := w.fieldGoal(i); handled {
		return done
	}
	if targets := destructionTargets[b.Number*10+i]; targets != nil {
		return w.targetsDestroyed(targets)
	}
	area := w.objectiveArea(i)
	p := area.Center
	near := area.Radius > 0 && w.allies(p, area.Radius, "") > 0
	safe := near && w.threats(p, contestedRadius) == 0
	clock := w.scenarioMinutes()
	down := w.groupDown
	switch b.Number*10 + i {
	case 10, 20, 30, 40, 50:
		return near
	case 14:
		return down(4) && b.LCT == 0
	case 21:
		return safe && down(1)
	case 32:
		return safe && w.threats(p, 220) == 0 && w.repelled(5, p)
	case 42:
		return w.allies(p, area.Radius, "") >= 2
	case 44, 374:
		return near
	case 52:
		return safe && b.Waves == 2
	case 55:
		return down(5) && b.Breaches == 0
	case 60:
		return near && w.threats(p, 120) == 0
	case 62:
		return down(3)
	case 70, 80, 110, 120, 190, 250, 251, 260, 261, 280, 300, 320, 350, 380, 420, 430:
		return near
	case 71:
		return near && w.enemyCount("PZ4", true) >= 6
	case 72:
		return w.enemyCount("PZ4", true) >= 6
	case 73:
		return near && b.Waves >= 1
	case 90:
		// The covering tanks can defend Bretteville from its outskirts.
		return safe && (clock >= 10 || w.repelled(1, p))
	case 91:
		return down(2)
	case 100:
		return down(1) || near && w.repelled(1, p) && w.threats(p, 150) == 0
	case 150:
		if b.BridgeHP == 0 {
			return near
		}
		return safe
	case 111:
		return safe && w.repelled(1, p)
	case 112:
		return w.enemyCount("STUG", true) >= 5
	case 121:
		return w.enemyCount("TIGER", true) >= 2
	case 122:
		return near
	case 141:
		return down(2)
	case 152:
		return down(2)
	case 160, 450:
		return len(b.Mines) == 0
	case 161, 451:
		return safe && w.allies(p, area.Outer, "AVRE") >= 2
	case 162:
		return down(3) && w.allies(p, Width*2, "AVRE") >= 4
	case 182:
		return w.enemyCount("PANTHER", true) > 0 && w.enemyCount("PANTHER", false) == 0
	case 191, 192:
		return near
	case 193:
		return near && w.threats(p, 150) == 0 && w.repelled(5, p) && w.repelled(6, p)
	case 131, 221, 271, 291:
		return safe && w.repelled(2, p)
	case 241, 322:
		return safe && w.repelled(3, p)
	case 253:
		return safe && b.Held[i] >= 60*60
	case 262:
		return down(1) || near
	case 292:
		return down(1)
	case 302:
		return near && b.BridgeHP > 0
	case 303:
		return down(2)
	case 344:
		return b.Smoke.Sub(p).Len() < area.Radius
	case 351:
		return down(2)
	case 360:
		return near && w.enemyCount("armour", true) >= 4
	case 361:
		return w.enemyCount("armour", true) >= 4
	case 391:
		return b.Waves == 3 && safe && b.Breaches < 10
	case 393:
		return b.Prisoners >= 50
	case 402:
		return b.Waves == 3 && near && w.threats(p, 120) == 0
	case 403:
		return w.Fire.Fired > 0 && w.Fire.Target.Sub(p).Len() < area.Radius
	case 411:
		return b.Raids == 4 && b.BridgeHP > 0
	case 412:
		return near && b.Done[1]
	case 432:
		return near && w.repelled(2, p)
	case 443:
		return down(3)
	}
	return safe
}

const pontaubaultDeadline = 20 * minute

func (w *World) evaluate() {
	b := w.Battle
	if w.Lost {
		return
	}
	if !w.transferCrew() && !w.Won {
		w.fail("Platoon lost")
		return
	}
	if b.WinterMission > 0 {
		w.evaluateWinter()
		return
	}
	if b.Skirmish != nil {
		w.evaluateSkirmish()
		return
	}
	if !w.Won {
		if w.inLesson(scoutLesson) {
			if w.Units[0].HP <= 0 || w.Units[1].HP <= 0 {
				w.fail("The Jeep and Sherman must survive")
			} else if !b.Done[0] && w.remaining(Truck) == 0 {
				w.fail("Truck destroyed before observation")
			}
		}
		switch b.Number {
		case 16, 45:
			if len(b.Mines) > 0 && w.allies(w.Player().Pos, Width*2, "CRAB") == 0 {
				w.fail("No Crab left to clear the way")
			}
			if w.allies(w.Player().Pos, Width*2, "AVRE") < 2 {
				w.fail("Fewer than two AVREs left")
			}
		case 29:
			if b.Breaches > 4 {
				w.fail("Roadblock overrun")
			}
		case 30:
			if w.Tick >= pontaubaultDeadline && !b.Done[2] {
				b.BridgeHP = 0
			}
			if b.BridgeHP <= 0 {
				w.fail("Pontaubault bridge destroyed")
			}
		case 39:
			if b.Breaches >= 10 {
				w.fail("Village overrun")
			}
		case 41, 43:
			if b.BridgeHP <= 0 {
				w.fail("Bridge destroyed")
			}
		}
		if w.Lost {
			return
		}
	}
	// A confirmed kill counts even before the column reaches that stage.
	allow := true
	for i := range b.Op().Objectives {
		if b.Done[i] {
			continue
		}
		key := b.Number*10 + i
		remote := destructionTargets[key] != nil || key == 72 || key == 262 && w.groupDown(1)
		if b.Required(i) && !allow && b.Number > LastLanding && !remote {
			continue
		}
		if w.allies(w.goal(i), holdRadius, "") > 0 {
			b.Held[i] += objectiveTicks
		} else {
			b.Held[i] = 0
		}
		if w.objectiveMet(i) {
			b.Done[i] = true
			w.captured(i)
		} else if b.Required(i) {
			allow = false
		}
	}
	w.Won = allow
	w.Flag = w.Target()
}

// Navigation decisions stay at 4 Hz, but movement and hit boxes advance at 60 Hz.
const marchTicks = 15
const raidInterval = 10 * 60

func (w *World) planMarch(u *Unit) Vec {
	delta := u.Assault.Sub(u.Pos)
	distance := delta.Len()
	// Vehicles breaking through to the beach leave the map as a column.
	// Stopping each half-track at the exact same point blocks the tanks behind.
	b := w.Battle
	beach := b != nil && b.Number == 5 && u.Enemy && u.Group == 5
	// Transports stop in support of the dismounted squad, leaving the
	// final approach clear for the assault tanks.
	if u.Escort && distance < 90 {
		u.Moving = false
		return Vec{}
	}
	if distance <= 8 || beach && distance <= 15 {
		u.Moving = false
		if !u.Enemy || b == nil {
			return Vec{}
		}
		switch {
		case u.Encounter == withdrawal:
			// A retreating patrol is unrelated to any scripted breakthrough.
		case u.Role == "GOLIATH":
			w.sinkCraft(u.Pos)
		case beach:
			if u.Role == "PZ4" {
				b.Breaches++
			}
		case b.Number == 39:
			if u.Assault == w.goal(1) { // withdrawing infantry do not count
				b.Breaches++
			}
		case b.Number == 29 && u.Type != Jeep:
			b.Breaches++
		default:
			return Vec{}
		}
		u.HP, u.Escaped = 0, true
		return Vec{}
	}
	speed := 4.6
	if u.Type == Jeep || u.Escort {
		speed = 3.28
	}
	if u.Infantry() && w.inWire(u.Pos) {
		speed *= .22
	}
	if u.hasEquipment() {
		speed = u.equipmentSpeed(speed)
	}
	heading := delta.Heading()
	if !u.IsTank() {
		u.Yaw = heading
	} else {
		heading = w.assaultHeading(u, delta)
	}
	for _, turn := range [...]float64{0, 1, -1, 1.52, -1.52, 1.8, -1.8, 2.2, -2.2} {
		velocity := Forward(heading + turn).Mul(speed)
		// A shallow turn may clear the neighbour at the next planning
		// sample while the first few centimetres still hit its tracks.
		if u.IsTank() && w.blocker(u, u.Pos, u.Pos.Add(velocity.Mul(DT))) != nil {
			continue
		}
		next := u.Pos.Add(velocity.Mul(marchTicks * DT))
		if w.clearLine(u, u.Pos, next) && (!u.armoured() || w.blocker(u, u.Pos, next) == nil) {
			return velocity
		}
	}
	return Vec{}
}

func (w *World) march() {
	for _, u := range w.Units {
		if u.Detail != nil {
			if w.present(u) {
				w.marchDetail(u)
			}
			continue
		}
		if !u.Moving || u.HP <= 0 || u.Escaped || u.Landing || u.Arrival > w.Tick || u.Suppressed(w.Tick) {
			continue
		}
		if u.IsTank() && u.Tactics.Action != hold {
			u.March = Vec{}
			continue
		}
		if w.Tick%marchTicks == 1 {
			u.March = w.planMarch(u)
		}
		if u.IsTank() {
			u.Speed = 0
			if u.March == (Vec{}) || u.haltToFire(w.Tick) {
				continue
			}
			diff := Delta(u.March.Heading(), u.Yaw)
			turn := max(-u.turnRate()*DT, min(u.turnRate()*DT, diff))
			u.Yaw += turn
			u.Aim += turn
			if diff != turn {
				continue
			}
			u.Speed = u.March.Len()
		}
		step := u.March.Mul(DT)
		if u.armoured() && w.blocker(u, u.Pos, u.Pos.Add(step)) != nil {
			u.March = Vec{}
			continue
		}
		u.Pos = u.Pos.Add(step)
		w.crushBarricades(u)
		if u.Type == Jeep {
			u.Stride += min(step.Len()/2, 2.2*DT)
		}
	}
}

const objectiveTicks = 15

func (w *World) battleStep() {
	w.march()
	b := w.Battle
	if w.Tick%objectiveTicks != 0 {
		// A transfer should not wait for the next objective check.
		w.transferCrew()
		return
	}
	w.defendStreets()
	if !w.Won {
		w.script()
	}
	if b.Number == 15 && w.Tick >= 8*minute && !b.Done[0] {
		b.BridgeHP = 0
	}
	if b.Field != nil {
		w.fieldStep()
	}
	if b.Field == nil && b.Number == 41 && b.Done[0] && !b.Done[1] && b.Raids < 4 && w.Tick >= b.NextRaid {
		b.Raids++
		b.NextRaid = w.Tick + raidInterval
		w.Cues.Radio = true
		area := w.objectiveArea(1)
		p := area.Center
		if w.allies(p, area.Radius, "") == 0 {
			b.BridgeHP -= 80
		}
		w.Events = append(w.Events, Event{From: p, To: p, Blast: true, Heavy: true})
		w.Notify(fmt.Sprintf("Air raid %d/4 · Bridge %d HP", b.Raids, max(0, b.BridgeHP)))
	}
	if b.Number == 1 && w.Tick%(90*60) == 0 && w.batteryReady(7) {
		p := w.goal(0).Add(V(50*w.random(), 40*w.random()))
		w.strike(p, 28, 55)
	}
	for i, u := range w.Units[:b.Count] {
		if u.HP <= 0 || u.Landing {
			continue
		}
		cleared := false
		for j := len(b.Mines) - 1; j >= 0; j-- {
			if b.Mines[j].Sub(u.Pos).Len() < 20 && b.Flail && u.Role == "CRAB" {
				cleared = true
				b.Mines = append(b.Mines[:j], b.Mines[j+1:]...)
				w.Notify(fmt.Sprintf("Clearing mines · %d remaining", len(b.Mines)))
			} else if b.Mines[j].Sub(u.Pos).Len() < 5 {
				w.markFault(u, &u.Left)
			}
		}
		if cleared && len(b.Mines) > 0 && u.Sweeping && b.Flail {
			w.sweep(i)
		}
	}
	w.evaluate()
	if b.Liaison && w.CanContinueCampaign() && !w.Arrived() {
		w.travelStep()
	}
	if !w.Lost && (!w.Won || b.Number >= 1 && b.Number <= LastLanding && !b.Liaison) {
		w.triggerAssaults()
	}
}
func (w *World) strike(p Vec, r float64, damage int) {
	w.warnBarrage(p, r, w.Tick)
	w.gunfire(Event{From: p, To: p, Blast: true, Heavy: true, Artillery: true})
	for _, u := range w.Units {
		if u.Arrival <= w.Tick && u.Pos.Sub(p).Len() < r {
			w.damage(u, damage)
		}
	}
}

// Target follows the action rather than the caption on a map (notably for
// multi-day defences where the last order is to return to a previous site).
func (w *World) Target() Vec {
	b := w.Battle
	i := b.Next()
	if w.inLesson(scoutLesson) && i == 1 {
		return w.Units[1].Pos
	}
	if b.Liaison {
		return w.Flag
	}
	if b.Field != nil && !b.Done[i] && (b.Number == 11 && (i == 0 || i == 2) || b.Number == 12 && i == 3) {
		if p, ok := w.PassengerTarget(); ok {
			return p
		}
	}
	if b.Number == 32 && b.Field != nil && i == 2 && !slices.Contains(b.Field.Observed[:], true) {
		return w.goal(1)
	}
	switch b.Number*10 + i {
	case 72, 150, 193, 402:
		return w.objectiveArea(i).Center
	case 160, 450:
		if len(b.Mines) > 0 {
			return b.Mines[len(b.Mines)-1]
		}
	case 411:
		if !b.Done[1] {
			return w.goal(0)
		}
	}
	return w.goal(i)
}
func (w *World) Formation(target Vec) {
	b := w.Battle
	if b == nil {
		return
	}
	var group []int
	for i := range b.Count {
		if w.driver(i) <= 0 {
			group = append(group, i)
		}
	}
	w.MoveGroup(group, target)
}
func (w *World) MoveGroup(group []int, target Vec) {
	for _, site := range w.Camps().Sites {
		if target == site.XY.Pos() {
			w.parkGroup(group, target)
			return
		}
	}
	w.MapMove(group, target, Vec{}, false, false)
	// The full platoon shortcut also sends an active flail into the minefield.
	if b := w.Battle; b != nil && b.Flail && len(b.Mines) > 0 && target.Sub(w.goal(0)).Len() < 110 {
		for _, i := range group {
			if i >= 0 && i < w.Pilots() && w.Units[i].Role == "CRAB" && w.Units[i].HP > 0 {
				w.sweep(i)
			}
		}
	}
}
