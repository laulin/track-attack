package sim

import "fmt"

// These indices are also the mission numbers in saved worlds and profiles.
// Append new exercises so existing progress and terrain seeds stay valid.
const (
	crossingLesson = iota
	convoyLesson
	tigerLesson
	machineGunLesson
	scoutLesson
	mortarLesson
	artilleryLesson
	airLesson
	objectivesLesson
)

type Brief struct {
	Title, Area, Goal, Hint string
	roster                  string
	tasks                   []trainingTask
}

type trainingTask struct {
	text, tip    string
	x, z, radius float64
}

var Missions = [...]Brief{
	crossingLesson: {
		"The church depot", "Vire hedgerows", "Reach the flag with any vehicle.",
		"Stop and right-click to enter the gun sight. Zoom with the wheel. Center the crosshair on the Panzer II and use {fire} to fire AP. Wait for READY. Press {ammo} to cycle through HE, smoke, the coaxial gun and back to AP. Right-click to return to the driver and follow the road north into Vire.",
		"M4 M4 JEEP", []trainingTask{
			{"Reach the flag with any vehicle.", "Cross the bridge and follow the road north", 0, -420, 58},
		},
	},
	convoyLesson: {
		"The convoy route", "Les Ormes crossroads", "Destroy both trucks in the convoy.",
		"Use the Stuart's speed to reach the east-west supply road. Stop short of the junction. Aim ahead of each moving truck so it drives into your shot. A machine gun can destroy a truck. Switch to AP for the Panzer IV escort.",
		"M4 M4 JEEP M4 M4 M5", []trainingTask{
			{"Destroy both trucks in the convoy.", "Lead the trucks on the east-west road", 0, -160, 0},
		},
	},
	tigerLesson: {
		"The last square", "Saint-Aubin village", "Destroy the Tiger and take the square.",
		"The Tiger has 190 HP. On Standard its 88 mm gun deals 52 damage per hit and it can spot you at 675 m in clear terrain. Its front halves Sherman AP damage. On Veteran it can spot you at 891 m. Scout both bridges with Jeep 3 and approach from the side.",
		"M4 M4 JEEP M4 M4 M5", []trainingTask{
			{"Take the square", "Move a vehicle into the village square", 440, -420, 58},
			{"Destroy the Tiger", "Flank the Tiger · Aim AP at its side", 440, -300, 0},
		},
	},
	machineGunLesson: {
		"Machine gun bursts", "M16 firing range", "Suppress infantry and destroy a light vehicle.",
		"Switch to the M16 gunner. Hold right-click to aim and use {fire} in short bursts. Near misses make exposed infantry stop moving and firing for 2.5 seconds. Sweep the squad ahead, then hit the truck to its right. The quad .50 cannot penetrate tanks.",
		"M16", []trainingTask{
			{"Suppress the infantry with the quad .50", "Burst near the squad straight ahead", 0, 430, 0},
			{"Destroy the truck with the quad .50", "Aim at the truck on the right", 28, 380, 0},
		},
	},
	scoutLesson: {
		"Jeep reconnaissance", "Observation post", "Spot a truck and return to the damaged Sherman.",
		"Take Jeep 1 north to the post. Zoom in on the truck to the north with binoculars. Green shows sight range on the map. Blue shows proximity. A hollow contact needs a clear view. Leave the truck intact. Return south and park within 15 m of Sherman 2 for 20 seconds.",
		"JEEP M4", []trainingTask{
			{"Identify the truck through binoculars at post 1", "Drive Jeep 1 north to post 1", 0, 305, 35},
			{"Rejoin Sherman 2 and complete repairs", "Park within 15 m of Sherman 2 for 20 s", 0, 690, JeepRepairRadius},
		},
	},
	mortarLesson: {
		"Indirect fire", "M21 mortar range", "Land HE on the gun position and screen the bridge.",
		"Stop the M21 between 65 and 1200 m from the target. On the map, select the M21 and hold {area} while left-clicking marker 1. The HE shell arcs over cover. Keep {area} held and press {formation} for smoke, then left-click bridge 2. Each order fires one round. Allow for flight time.",
		"M21", []trainingTask{
			{"Land an 81 mm HE round at the gun position", "Map · M21 HE · {area} + click on 1", 170, -160, 25},
			{"Land an 81 mm smoke round on the bridge", "Map · Smoke · {area} + click on 2", 0, 160, 25},
		},
	},
	artilleryLesson: {
		"Artillery observer", "Fire support range", "Direct two different batteries onto their targets.",
		"On the map, select the Jeep as radio observer. Click 105 mm, then click marker 1 to cover the dispersed crews. Wait for the last impact. Use the tighter 155 mm salvo on armor at 2. Only the center needs to be in spotting range. Keep allies outside the blast.",
		"JEEP", []trainingTask{
			{"Call a 105 mm barrage on the gun line", "Map · Select 105 mm, then click 1", 0, -160, 25},
			{"Call 155 mm fire on the Panzer IV", "Map · Select 155 mm, then click 2", 210, -160, 15},
		},
	},
	airLesson: {
		"Air support", "Fighter-bomber range", "Strafe the truck line and bomb the pillbox.",
		"Select the Jeep on the map. Choose 12.7 mm and line up the pass across the trucks at 1. The aircraft turns for 20 seconds. Use rockets against armor or the single 500 kg bomb on the pillbox at 2. Recall replenishes all weapons in three minutes.",
		"JEEP", []trainingTask{
			{"Strafe the trucks with 12.7 mm guns", "Map · Select 12.7 mm, then click 1", 0, -160, 15},
			{"Drop the 500 kg bomb on the pillbox", "Map · Select 500 kg, then click 2", 210, -160, 25},
		},
	},
	objectivesLesson: {
		"Under bombardment", "North bridgehead", "Hold the north bank for 20 seconds.",
		"Red [M] orders decide victory. Brown [O] orders give extra points. Battery 2 shells the approach every 10 seconds. Use Jeep 3 to call 155 mm fire on the guns before moving a Sherman across. Leaving the circle resets the hold timer.",
		"M4 M4 JEEP", []trainingTask{
			{"Hold the north bank for 20 seconds", "Hold marker 1 for 20 s", 0, 40, holdRadius},
			{"Destroy both guns of the eastern battery", "Map · Jeep 3 · Call 155 mm fire on 2", 210, -160, 0},
		},
	},
}

func (w *World) inLesson(index int) bool {
	return w.Battle != nil && w.Battle.Mode == Training && w.Mission == index
}

// Only the crews on the field provide firepower during vehicle drills.
func (w *World) trainingRange() bool {
	return w.inLesson(machineGunLesson) || w.inLesson(scoutLesson) || w.inLesson(mortarLesson)
}

func (w *World) trainingObjective(i int) bool {
	b := w.Battle
	area := w.objectiveArea(i)
	switch w.Mission {
	case convoyLesson:
		return w.remaining(Truck) == 0
	case tigerLesson:
		if i == 1 {
			return w.remaining(Tiger) == 0
		}
	case machineGunLesson:
		if i == 0 {
			for _, u := range w.Units[w.Pilots():] {
				if u.Enemy && u.Infantry() && u.SuppressedUntil > 0 {
					return true
				}
			}
			return false
		}
		return w.remaining(Truck) == 0
	case scoutLesson:
		jeep, tank := w.Units[0], w.Units[1]
		if i == 0 {
			// The player must identify the truck through the binoculars.
			return false
		}
		return b.Done[0] && jeep.Pos.Sub(tank.Pos).Len() <= JeepRepairRadius && tank.HP == tank.Spec().MaxHP && !tank.needsRepair()
	case mortarLesson, artilleryLesson, airLesson:
		// Impacts are credited as they happen, including between objective checks.
		return false
	case objectivesLesson:
		if i == 1 {
			return w.groupDown(1)
		}
		return b.Held[i] >= 20*60
	}
	return w.allies(area.Center, area.Radius, "") > 0
}

func (w *World) trainingHit(i int, point Vec) {
	if w.Battle.Done[i] {
		return
	}
	area := w.objectiveArea(i)
	if point.Sub(area.Center).Len() <= area.Radius {
		w.Battle.Done[i] = true
		w.captured(i)
	} else if w.Mission != scoutLesson {
		w.Notify(fmt.Sprintf("Outside target %d · Aim at the center", i+1))
	}
}

// A support order is complete after the last round, even if the target has
// already been destroyed. This lets a crew correct a wrong weapon choice.
func (w *World) trainingSalvo(a FireOrder) {
	var modes [2]FireMode
	switch w.Mission {
	case artilleryLesson:
		modes = [2]FireMode{Barrage, Concentrated}
	case airLesson:
		modes = [2]FireMode{Strafe, Bomb}
	default:
		return
	}
	for i, mode := range modes {
		if a.Mode == mode {
			w.trainingHit(i, a.Target)
			return
		}
	}
	w.Notify("Check the weapon listed for each target")
}

func (w *World) PracticingGunnery() bool {
	return w.inLesson(crossingLesson) && w.Player().IsTank() && w.remaining(PanzerII) > 0
}

func (w *World) trainingDispatch() string {
	b := w.Battle
	tasks := Missions[w.Mission].tasks
	switch w.Mission {
	case crossingLesson:
		if w.PracticingGunnery() {
			if w.SelectedRound() != armourPiercing {
				return "{ammo}   Select AP against the Panzer II"
			}
			if w.Player().Reload > 0 {
				return "Reloading · Wait for READY"
			}
			return "Zoom · Center crosshair · {fire} AP"
		}
	case convoyLesson:
		return fmt.Sprintf("%s · %d left", tasks[0].tip, w.remaining(Truck))
	case tigerLesson:
		if !b.Done[1] {
			return tasks[1].tip
		}
	case machineGunLesson:
		for _, u := range w.Units[w.Pilots():] {
			if u.HP > 0 && u.Suppressed(w.Tick) {
				return fmt.Sprintf("Infantry pinned · %.1f s left", float64(u.SuppressedUntil-w.Tick)*DT)
			}
		}
	case scoutLesson:
		if !b.Done[0] && w.Units[0].Pos.Sub(w.goal(0)).Len() <= tasks[0].radius {
			return "Jeep 1 · Binoculars · Find truck to north"
		}
		if status := w.RepairStatus(0); status != "" {
			return status
		}
	case mortarLesson:
		for _, shot := range w.Shots {
			if shot.Indirect && !shot.Enemy {
				return "Mortar round in flight"
			}
		}
		if b.Next() == 1 && !w.AreaSmoke() {
			return "Map · Hold {area} and press {formation} for smoke"
		}
		if b.Next() == 0 && w.AreaSmoke() {
			return "Map · Hold {area} and press {formation} for HE"
		}
	case artilleryLesson, airLesson:
		if w.Fire.Active() {
			return "Keep clear until the last impact"
		}
		if w.Mission == airLesson {
			if w.RefuelUntil > w.Tick {
				return "Aircraft resupplying"
			}
			if !b.Done[1] && w.Salvos(Bomb) == 0 || !b.Done[0] && w.Salvos(Strafe) == 0 {
				return "Map · Recall aircraft to resupply"
			}
			if left := w.ReloadLeft(Strafe); left > 0 {
				return fmt.Sprintf("Aircraft turning · %d s", (left+59)/60)
			}
		}
	case objectivesLesson:
		if b.Held[0] > 0 {
			return fmt.Sprintf("Hold the north bank · %d / 20 s", b.Held[0]/60)
		}
		if !b.Done[1] {
			return tasks[1].tip
		}
	}
	return tasks[b.Next()].tip
}

func (w *World) trainingBarrage() {
	if w.Tick%(10*60) != 0 || !w.batteryReady(1) {
		return
	}
	for _, u := range w.Units[:w.Pilots()] {
		if u.HP > 0 && u.Pos.Sub(w.goal(0)).Len() <= 350 {
			w.strike(u.Pos, 22, 25)
			w.Notify("Under fire · Silence battery 2")
			return
		}
	}
}
