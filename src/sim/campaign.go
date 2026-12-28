package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
)

const Training = "training"

func Mission(index, difficulty int) *World {
	if index < 0 || index >= len(Missions) || difficulty < 0 || difficulty > 2 {
		return nil
	}
	b := &Battle{Mode: Training, Damage: map[int]int{}, BridgeHP: 300, Fast: 1}
	w := &World{Battle: b, Mission: index, Difficulty: difficulty, seed: uint32(1944 + index)}
	roles := trainingRoster(index)
	w.trainingField(roles)
	b.Done = make([]bool, len(b.Op().Objectives))
	b.Held = make([]int, len(b.Op().Objectives))
	b.inherit()
	b.initDepots()
	w.initCamps()
	b.setSupport()
	if index == airLesson {
		b.loadAircraft()
	}
	w.Flag = w.Target()

	b.Count = len(roles)
	for i, role := range roles {
		pos := b.Op().Start.Pos().Add(V(0, 12*float64(i)))
		if index == convoyLesson && role == "M5" {
			pos = b.Op().Start.Pos().Add(V(0, -15))
		}
		w.spawnAlly(role, pos)
	}
	enemy := func(k Vehicle, role string, x, z float64) *Unit {
		p := trainingPoint(x, z)
		u := w.spawn(k, p.X, p.Z, true)
		u.Role = role
		u.HP = u.Spec().MaxHP
		w.place(u, p)
		return u
	}
	// Keep firing range targets on the same points as their map markers.
	target := func(i int, role string, offset float64) *Unit {
		task := Missions[index].tasks[i]
		return enemy(enemyType(role), role, task.x+offset, task.z)
	}
	switch index {
	case crossingLesson:
		enemy(PanzerII, "", 0, -60)
		enemy(Pillbox, "CAS", 65, -90)
		enemy(PanzerIV, "PZ4", -60, -420)
	case convoyLesson:
		w.Active = 5
		enemy(Truck, "TRUCK", -410, -160)
		enemy(Truck, "TRUCK", -430, -160)
		w.convoy()
		enemy(PanzerIV, "PZ4", -340, -100)
		enemy(PanzerII, "", 95, -110)
		enemy(Pillbox, "CAS", -180, -45)
	case tigerLesson:
		target(1, "TIGER", 0)
		enemy(PanzerIV, "PZ4", 225, -420)
		enemy(PanzerII, "", 0, -80)
		enemy(Pillbox, "CAS", 380, -60)
	case machineGunLesson:
		target(0, "INF", 0)
		target(1, "TRUCK", 0)
	case scoutLesson:
		tank := w.Units[1]
		tank.Pos, tank.Engine = w.goal(1), true
		tank.HP -= 40
		enemy(Truck, "TRUCK", 0, -150)
	case mortarLesson:
		target(0, "PAK", 0)
	case artilleryLesson:
		for _, x := range []float64{-18, 0, 18} {
			target(0, "ART", x)
		}
		target(1, "PZ4", 0)
	case airLesson:
		for _, x := range []float64{-30, 0, 30} {
			target(0, "TRUCK", x)
		}
		target(1, "CAS", 0)
	case objectivesLesson:
		for _, x := range []float64{-5, 5} {
			target(1, "ART", x).Group = 1
		}
	}
	return w
}

func trainingPoint(x, z float64) Vec { return V(21000+x, 15000+z) }

func trainingRoster(index int) []string {
	return strings.Fields(Missions[index].roster)
}

// Fixed roads make the exercises repeatable. Settlements, crossings and
// terrain use the same atlas and tile builders as a generated skirmish.
func (w *World) trainingField(roles []string) {
	a := &Atlas{Generated: true, index: map[TileID]*features{}, Places: map[string]Vec{}}
	w.atlas = a
	p := trainingPoint
	start, camp := p(0, 600), p(-185, 650)
	a.scatterTerrain(rand.New(rand.NewPCG(uint64(1944+w.Mission), 0xF1E1D)), start)
	river := p(-2500, 160)
	for x := -2400.; x <= 2500; x += 100 {
		end := p(x, 160+55*math.Sin(x/193)+22*math.Sin(x/76))
		a.add(Strip{river, end, 16}, "river")
		river = end
	}
	// Keep the initial sight line and the trucks' route straight.
	a.add(Strip{p(0, 750), p(0, -160), 8}, "road")
	a.highway(Strip{p(0, 750), p(-305, 1500), 6})
	a.highway(Strip{p(0, -160), p(0, -420), 7})
	a.highway(Strip{p(0, -420), p(-230, -1240), 6})
	a.highway(Strip{camp, p(0, 650), 6})
	a.highway(Strip{p(0, 650), p(440, 650), 6})
	a.add(Strip{p(-470, -160), p(470, -160), 7}, "road")
	a.highway(Strip{p(-470, -160), p(-1380, -625), 6})
	a.highway(Strip{p(470, -160), p(1240, -310), 6})
	a.highway(Strip{p(-340, -420), p(0, -420), 5})
	a.highway(Strip{p(0, -420), p(440, -420), 6})
	a.highway(Strip{p(-340, -160), p(-340, -420), 5})
	name, town := "Vire", p(0, -420)
	switch w.Mission {
	case convoyLesson:
		name, town = "Les Ormes", p(0, -160)
		a.highway(Strip{camp, p(-340, -160), 6})
	case tigerLesson:
		name, town = "Saint-Aubin", p(440, -420)
		a.highway(Strip{p(440, 650), p(440, -300), 6})
		a.highway(Strip{p(440, -300), town, 6})
	case machineGunLesson:
		a.add(Strip{start, p(28, 380), 8}, "road")
	}
	a.addSettlement("T", name, "VL", town)
	a.finishRoads()

	m := Missions[w.Mission]
	op := &Operation{ID: fmt.Sprintf("T%02d", w.Mission+1), Title: m.Title, Date: m.Area,
		Start: atlasXY(start), Victory: m.Goal, Defeat: "Platoon lost"}
	for i, task := range m.tasks {
		kind := "P"
		if w.Mission == objectivesLesson && i == 1 {
			kind = "S"
		}
		op.Objectives = append(op.Objectives, Goal{kind, task.text, atlasXY(p(task.x, task.z))})
	}
	if w.Mission == scoutLesson {
		op.Defeat = "Lose either vehicle or destroy the truck before spotting it."
	}
	b := w.Battle
	b.operation = op
	b.skirmishSites = []DepotSite{{"Training camp", atlasXY(camp), VehiclePark, 0}}
	op.Allies = deploymentList(*b, roles)
	if w.Mission == airLesson {
		op.Allies += " · Air support"
	}
}

func (w *World) remaining(k Vehicle) int {
	count := 0
	for _, u := range w.Units {
		if u.Type == k && u.HP > 0 {
			count++
		}
	}
	return count
}

func (w *World) convoy() {
	// Shuttle on the supply road, keeping the trucks in separate lanes
	// when they turn back. Derive position from time for save continuity.
	for i, u := range w.Units {
		if u.Type != Truck || u.HP <= 0 {
			continue
		}
		lane := float64(i - w.Pilots())
		t := math.Mod(float64(w.Tick)*DT*5+40-lane*20, 1800)
		if speed := u.equipmentSpeed(5); speed < 5 {
			// A damaged truck falls behind its schedule. Continue from
			// the saved position without jumping back along the road.
			x := u.Pos.X - w.goal(0).X
			t = 450 + x
			if u.Yaw < 0 {
				t = 1350 - x
			}
			t = math.Mod(t+speed*DT, 1800)
		}
		u.Pos = w.goal(0).Add(V(450-math.Abs(t-900), 3*lane-1.5))
		u.Yaw = math.Copysign(math.Pi/2, 900-t)
	}
}
