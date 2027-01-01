package sim

import (
	"fmt"
	"math"
	"slices"
)

func (t winterTask) matches(u *Unit) bool {
	switch t.role {
	case "armor":
		return u.armoured() && u.Role != "DECOY"
	case "vehicles":
		return u.armoured() || u.Type == Truck
	}
	return u.Role == t.role
}

// Units with the same arrival time form one assault. Keep those timestamps
// in the save as the single source for the simulation and the countdown.
type winterWaves struct {
	current, total, next, latest int
	active                       *Unit
}

func (w *World) winterWaves(t winterTask) winterWaves {
	var waves winterWaves
	times := make([]int, 0, 8)
	for _, u := range w.Units {
		if u.Detail != nil && u.Detail.Duty == patrol || !u.Enemy || !t.matches(u) || u.Escaped {
			continue
		}
		if w.present(u) && (waves.active == nil || u.Arrival > waves.active.Arrival) {
			waves.active = u
		}
		if slices.Contains(times, u.Arrival) {
			continue
		}
		times = append(times, u.Arrival)
		waves.total++
		if u.Arrival <= w.Tick {
			waves.current++
			waves.latest = max(waves.latest, u.Arrival)
		} else if waves.next == 0 || u.Arrival < waves.next {
			waves.next = u.Arrival
		}
	}
	return waves
}

// The garrison covers the eastern approach. Send the StuGs down two
// open lanes north-east of the flag, then along the southern road.
// Bring only undeployed reserves forward, including on an older save.
func (w *World) stageHofen() {
	center := w.goal(0)
	bearings := [...]float64{35, 65, 180, 170}
	index := 0
	for _, u := range w.Units {
		if !u.Enemy || u.Role != "STUG" || index >= len(bearings) {
			continue
		}
		bearing := bearings[index]
		index++
		if u.Arrival <= w.Tick {
			continue
		}
		axis := Forward(bearing * math.Pi / 180)
		w.placeIf(u, center.Add(axis.Mul(520)), nil)
		u.Assault = center
		u.Yaw = center.Sub(u.Pos).Heading()
		u.Aim = u.Yaw
	}
}

// Two Panzer IVs lead three Panthers into Krinkelt. Keep each vehicle's
// slot, damage fraction and orders on older saves. Leave wrecks alone.
func (w *World) prepareKrinkelt() {
	slot := 0
	for _, u := range w.Units {
		if !u.Enemy || u.Group != 1 {
			continue
		}
		slot++
		role := "PANTHER"
		if slot <= 2 {
			role = "PZ4"
		}
		if u.Role != role && u.HP > 0 {
			hp := float64(u.HP) / float64(u.Spec().MaxHP)
			u.Role, u.Type = role, enemyType(role)
			u.HP = max(1, int(math.Round(hp*float64(u.Spec().MaxHP))))
		}
	}
	if w.Battle.Secured && !w.Battle.Done[0] {
		w.supportKrinkelt()
	}
}

// Buildings block fire from the Wolverines' initial positions.
// Drive around the north side of the village to cover the eastern approach.
func (w *World) supportKrinkelt() bool {
	positions := []Vec{V(0, -180), V(35, -125)}
	moving := false
	for _, u := range w.Units[w.Pilots():] {
		if u.Enemy || u.Role != "M10" || len(positions) == 0 {
			continue
		}
		goal := w.goal(0).Add(positions[0])
		positions = positions[1:]
		if !w.present(u) || u.Goal != (Vec{}) {
			continue
		}
		// Avoid the faster road through the flag where the player deploys.
		if path := w.localRoute(u, goal, 5000); len(path) > 0 {
			u.Goal, u.Path = goal, path
			moving = true
		}
	}
	return moving
}

func (w *World) krinkeltReport(target *Unit) bool {
	if w.Battle == nil || w.Battle.WinterMission != 2 || !target.IsTank() {
		return false
	}
	for _, u := range w.Units[w.Pilots():] {
		if !u.Enemy && u.Role == "M10" && !u.Radio && w.Visible(u, target) {
			return true
		}
	}
	return false
}

// Send the column into Krinkelt when the platoon arrives or clears the JPZ4 ambush.
func (w *World) attackKrinkelt() {
	center := w.goal(0)
	if w.Battle.Secured || !w.defending(center) && !w.groupDown(2) {
		return
	}
	w.Battle.Secured = true
	support := w.supportKrinkelt()
	n := 0
	for _, u := range w.Units {
		if !u.Enemy || u.Group != 1 || !w.present(u) {
			continue
		}
		if n == 0 {
			w.resumeNormalSpeed()
			w.Cues.Radio = true
			message := "Krinkelt · Armor from " + w.waveDirection(u)
			if support {
				message += " · M10 support to the north"
			}
			w.Notify(message)
		}
		u.Moving, u.Assault = true, center.Add(Forward(float64(n)*2.4).Mul(28))
		n++
	}
}

func (w *World) updateWinterWaves() {
	b := w.Battle
	t := winterPlans[b.WinterMission].tasks[0]
	if t.kind != "destroy" || b.Done[0] {
		return
	}
	if b.WinterMission == 2 {
		w.attackKrinkelt()
		return
	}
	wave := w.winterWaves(t)
	if wave.total < 2 {
		return
	}

	// Keep the scenario timetable as a fallback. Marvie's second
	// assault must still follow nightfall.
	if b.WinterMission != 24 && wave.next != 0 && (b.Secured || w.defending(w.goal(0))) {
		first := !b.Secured
		if first && b.WinterMission == 1 {
			w.stageHofen()
			w.resumeNormalSpeed()
			w.Cues.Radio = true
			w.Notify("Höfen · " + w.waveReport(t, wave.next))
		}
		b.Secured = true
		delay := 90 * 60
		if first && wave.current == 1 {
			delay = 15 * 60
		}
		if wave.active == nil {
			delay = 10 * 60
		}
		// Advance the entire next group, including its accompanying
		// infantry. Never delay a wave, or move an active unit.
		if wave.next > w.Tick+delay {
			for _, u := range w.Units {
				if u.Enemy && u.Arrival == wave.next {
					u.Arrival = w.Tick + delay
				}
			}
		}
	}
	if wave.latest == w.Tick && wave.current > 1 {
		w.resumeNormalSpeed()
		w.Cues.Radio = true
		w.Notify(fmt.Sprintf("Wave %d/%d · %s", wave.current, wave.total, w.waveReport(t, wave.latest)))
	}
}

func (w *World) waveReport(t winterTask, arrival int) string {
	for _, u := range w.Units {
		if u.Enemy && t.matches(u) && u.Arrival == arrival {
			return u.Label() + " approaching from " + w.waveDirection(u)
		}
	}
	return "Armor approaching"
}

// Report the approach relative to the objective, even when the player
// switches vehicles. Leave precise target positions to the spotting system.
func (w *World) waveDirection(u *Unit) string {
	bearing := u.Pos.Sub(w.goal(0)).Heading()
	return [...]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}[(int(math.Round(4*bearing/math.Pi))+8)%8]
}

func (w *World) armorLocation(u *Unit) string {
	if u.Pos.Sub(w.goal(0)).Len() <= 58 {
		return "Armor at flag"
	}
	return "Armor " + w.waveDirection(u)
}

func (w *World) waveStatus(wave winterWaves) string {
	b := w.Battle
	status := fmt.Sprintf("Wave %d/%d", wave.current, wave.total)
	seconds := (wave.next - w.Tick + 59) / 60
	if wave.next > 0 && b.WinterMission == 1 && !b.Secured {
		return fmt.Sprintf("%s · Reach Höfen or wait %d:%02d", status, seconds/60, seconds%60)
	}
	if u := wave.active; u != nil {
		status += " · " + w.armorLocation(u)
	}
	if wave.next > 0 {
		status += fmt.Sprintf(" · Next in %d:%02d", seconds/60, seconds%60)
	}
	return status
}
