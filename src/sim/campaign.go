package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
)

const Training = "training"

type Brief struct{ Title, Area, Goal, Hint string }

var Missions = []Brief{
	{"The church depot", "Vire hedgerows", "Reach the flag with any vehicle.", "Cross the bridge. Follow the main road into Vire or turn west and approach the depot from the side."},
	{"The convoy route", "Les Ormes crossroads", "Destroy both trucks in the convoy.", "Watch the east-west road through Les Ormes. The Stuart can cut across the fields."},
	{"The last square", "Saint-Aubin village", "Destroy the Tiger and take the square.", "Head for the eastern district. Use the second bridge to flank the Tiger."},
}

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
	w.Flag = w.Target()

	b.Count = len(roles)
	for i, role := range roles {
		pos := b.Op().Start.Pos().Add(V(0, 12*float64(i)))
		if index == 1 && role == "M5" {
			pos = b.Op().Start.Pos().Add(V(0, -15))
		}
		w.spawnAlly(role, pos)
	}
	enemy := func(k Vehicle, role string, x, z float64) {
		p := trainingPoint(x, z)
		u := w.spawn(k, p.X, p.Z, true)
		u.Role = role
		u.HP = u.Spec().MaxHP
		w.place(u, p)
	}
	switch index {
	case 0:
		enemy(PanzerII, "", 0, -60)
		enemy(Pillbox, "CAS", 65, -90)
		enemy(PanzerIV, "PZ4", -60, -420)
	case 1:
		w.Active = 5
		enemy(Truck, "TRUCK", -410, -160)
		enemy(Truck, "TRUCK", -430, -160)
		w.convoy()
		enemy(PanzerIV, "PZ4", -340, -100)
		enemy(PanzerII, "", 95, -110)
		enemy(Pillbox, "CAS", -180, -45)
	case 2:
		enemy(Tiger, "TIGER", 440, -300)
		enemy(PanzerIV, "PZ4", 225, -420)
		enemy(PanzerII, "", 0, -80)
		enemy(Pillbox, "CAS", 380, -60)
	}
	return w
}

func trainingPoint(x, z float64) Vec { return V(21000+x, 15000+z) }

func trainingRoster(index int) []string {
	roles := []string{"M4", "M4", "JEEP", "M4", "M4", "M5"}
	if index == 0 {
		roles = roles[:3]
	}
	return roles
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
	case 1:
		name, town = "Les Ormes", p(0, -160)
		a.highway(Strip{camp, p(-340, -160), 6})
	case 2:
		name, town = "Saint-Aubin", p(440, -420)
		a.highway(Strip{p(440, 650), p(440, -300), 6})
		a.highway(Strip{p(440, -300), town, 6})
	}
	a.addSettlement("T", name, "VL", town)
	a.finishRoads()

	m := Missions[w.Mission]
	op := &Operation{ID: fmt.Sprintf("T%02d", w.Mission+1), Title: m.Title, Date: m.Area,
		Start: atlasXY(start), Victory: m.Goal, Defeat: "Platoon lost", Objectives: []Goal{{"P", m.Goal, atlasXY(town)}}}
	if w.Mission == 2 {
		op.Objectives[0].Text = "Take the square"
		op.Objectives = append(op.Objectives, Goal{"P", "Destroy the Tiger", atlasXY(p(440, -300))})
	}
	b := w.Battle
	b.operation = op
	b.skirmishSites = []DepotSite{{"Training camp", atlasXY(camp), VehiclePark, 0}}
	op.Allies = deploymentList(*b, roles)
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
		u.Pos = w.goal(0).Add(V(450-math.Abs(t-900), 3*lane-1.5))
		u.Yaw = math.Copysign(math.Pi/2, 900-t)
	}
}
