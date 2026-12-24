package sim

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestSupportVehicleDeployments(t *testing.T) {
	for _, v := range []struct {
		role                   string
		normandy, normandySlot int
		ardennes, ardennesSlot int
	}{
		{"M8", 25, 7, 20, 4},
		{"M3", 11, 9, 26, 6},
		{"M21", 8, 7, 11, 5},
		{"M16", 33, 7, 5, 6},
	} {
		t.Run(v.role, func(t *testing.T) {
			for _, w := range []*World{
				Deploy(v.normandy, 1, Single, 0, nil),
				Deploy(v.normandy, 1, Campaign, 0, nil),
				ArdennesMission(v.ardennes, 1),
				DeployArdennes(v.ardennes, 1, nil),
			} {
				slot := v.normandySlot
				if w.Winter() {
					slot = v.ardennesSlot
				}
				if !w.Select(slot-1) || w.Player().VehicleCode() != v.role || !strings.Contains(w.Battle.Op().Allies, w.Player().Label()) {
					t.Fatalf("%s: wrong deployment %s", w.Battle.Op().ID, w.Battle.Op().Allies)
				}
				u := w.Player()
				if u.IsTank() != (v.role == "M8") || u.HasCoax() || u.IsJeep() || u.HP != u.Spec().MaxHP || !w.Passable(u.Pos, u) {
					t.Fatal("invalid starting vehicle", u)
				}
				w.Step(Input{Gas: 1})
				if u.Speed <= 0 || reloadOperation(t, w).Player().VehicleCode() != v.role {
					t.Fatal("unable to drive or resume")
				}
				if w.Battle.Mode == Campaign {
					secureOperation(t, w)
					if next := reloadOperation(t, w.Advance()); next.Player().VehicleCode() != v.role {
						t.Fatal("vehicle did not transfer to next operation")
					}
				}
			}
		})
	}
}

func TestCarrierRosterAndPassengers(t *testing.T) {
	for _, c := range []SkirmishConfig{DefaultSkirmish(14), DefaultWinterSkirmish(14)} {
		c.Vehicles = []string{"M3", "M8", "M21", "M16"}
		w := NewSkirmish(c, 1)
		if w == nil {
			t.Fatal("skirmish unavailable")
		}
		for i, role := range c.Vehicles {
			if w.Units[i].VehicleCode() != role || !slices.Contains(w.CampVehicles(), role) {
				t.Fatal(role)
			}
		}
		w.Player().Speed = 2
		w.TogglePassengers()
		if w.RifleTeam(0) != nil {
			t.Fatal("moving dismount")
		}
		w.Player().Speed = 0
		w.TogglePassengers()
		team := w.RifleTeam(0)
		if team == nil || team.Escaped || team.Gun() != rifle || !team.Infantry() || w.Pilots() != 4 {
			t.Fatal(w.Message)
		}
		team.HP = 17
		w = reloadOperation(t, w)
		team = w.RifleTeam(0)
		w.TogglePassengers()
		if !team.Escaped {
			t.Fatal("failed to reboard")
		}
		w = reloadOperation(t, w)
		n := len(w.Units)
		w.TogglePassengers()
		if team = w.RifleTeam(0); team.Escaped || team.HP != 17 || len(w.Units) != n {
			t.Fatal("replacement squad spawned")
		}
		team.Pos = team.Pos.Add(V(40, 0))
		w.TogglePassengers()
		if team.Escaped {
			t.Fatal("boarded at a distance")
		}
		team.HP = 0
		w.TogglePassengers()
		if w.RifleTeam(0).HP != 0 || len(w.Units) != n {
			t.Fatal("lost team respawned")
		}
	}
}

func TestWinterSupportVehiclesAndLegacySlots(t *testing.T) {
	for _, n := range []int{5, 11, 20, 26} {
		w := ArdennesMission(n, 1)
		w.Battle.Count--
		w.Units = slices.Delete(w.Units, w.Pilots(), w.Pilots()+1)
		if reloadOperation(t, w).Pilots() != w.Pilots() {
			t.Fatal("legacy roster changed")
		}
	}
	w := ArdennesMission(1, 1)
	if w.ReformSquad(0, []string{"M3", "M16", "M21"}) == nil {
		t.Fatal("half-tracks counted as tanks")
	}
	if err := w.ReformSquad(0, []string{"M8", "M3", "JEEP"}); err != nil {
		t.Fatal(err)
	}
	w = ArdennesMission(36, 1)
	for _, u := range w.Units[:w.Pilots()] {
		if u.IsJeep() {
			*u = *newAlly("M3", u.Pos)
		}
	}
	w.evaluate()
	if !w.Lost {
		t.Fatal("transport counted as a radio Jeep")
	}
}

func TestPrimaryMachineGuns(t *testing.T) {
	for role, shots := range map[string]int{"M3": 1, "M16": 4} {
		w := &World{Tick: 1}
		u := w.spawnAlly(role, Vec{})
		u.Cannon = true
		w.operate(u, Input{Fire: true})
		if len(w.Shots) != 0 {
			t.Fatal("damaged primary MG fired")
		}
		u.Cannon = false
		w.operate(u, Input{Fire: true})
		w.operate(u, Input{Fire: true})
		if len(w.Shots) != shots || u.Belts[Main].Used != 1 || u.Belts[Mounted].Used != 0 || u.Ammo != FullAmmo {
			t.Fatal(role, "wrong belt, cooldown or shot count")
		}
		for _, p := range w.Shots {
			offset := p.From.Sub(u.SightPosition(Main)).Len()
			if !p.MG || p.Gun != u.Gun() || role == "M16" && math.Abs(offset-QuadOffsetX) > .001 || role == "M3" && offset != 0 {
				t.Fatal(role, "incorrect projectile")
			}
		}
		w.ReloadMG(Main)
		if !w.Cues.Belt || u.Belts[Main].Used != BeltSize {
			t.Fatal("cannot reload primary belt")
		}
		u.cycle(2, nil)
		w.Shots = nil
		enemy := w.spawn(Truck, 0, -55, true)
		w.autoFire(u)
		for range 6 {
			w.advanceShots()
		}
		if enemy.HP == enemy.Spec().MaxHP {
			t.Fatal(role, "AI missed truck")
		}
	}
}

func TestScottAndCarrierMortar(t *testing.T) {
	w := &World{Tick: 1}
	u := w.spawnAlly("M8", Vec{})
	w.operate(u, Input{Fire: true})
	if len(w.Shots) != 1 || w.Shots[0].Round != highExplosive || w.Shots[0].Gun != scottHowitzer || u.Ammo != FullAmmo-1 {
		t.Fatal("Scott howitzer")
	}
	w.operate(u, Input{View: Mounted, Fire: true})
	if u.Belts[Mounted].Used != 1 {
		t.Fatal("Scott roof gun")
	}

	w = &World{Tick: 1}
	u = w.spawnAlly("M21", Vec{})
	target := w.spawn(Jeep, 0, -160, true)
	target.Role = "INF"
	w.add(House, 0, -55, 15, 12)
	marker := V(0, -25)
	w.Waypoint = &marker
	w.operate(u, Input{FireAtMarker: true})
	marker = V(0, -1300)
	w.operate(u, Input{FireAtMarker: true})
	marker = target.Pos
	u.Speed = 1
	w.operate(u, Input{FireAtMarker: true})
	if u.Ammo != FullAmmo {
		t.Fatal("mortar ignored speed or range")
	}
	u.Speed = 0
	w.operate(u, Input{FireAtMarker: true})
	if len(w.Shots) != 1 || !w.Shots[0].Indirect || u.Ammo != FullAmmo-1 {
		t.Fatal("mortar did not fire")
	}
	_, height := w.Shots[0].At(55)
	if height < 10 {
		t.Fatal("mortar did not clear house")
	}
	marker = Vec{}
	for range 360 {
		w.advanceShots()
	}
	if target.HP != 0 || w.Cues.Incoming || len(w.Shots) != 0 {
		t.Fatal("incorrect indirect impact")
	}
	w.Objects = nil
	u.Reload = 0
	u.Pitch = -math.Atan2(u.EyeHeight(Main), 100)
	w.operate(u, Input{Fire: true})
	if len(w.Shots) != 1 || math.Abs(w.Shots[0].Limit-100) > 1 {
		t.Fatal("incorrect sight range")
	}
}

func TestCarrierSmokeInFlight(t *testing.T) {
	for _, c := range []SkirmishConfig{DefaultSkirmish(14), DefaultWinterSkirmish(14)} {
		c.Vehicles = []string{"M21", "M8"}
		w := NewSkirmish(c, 1)
		w.Battle.Round = smoke
		marker := w.Player().Pos.Add(Forward(w.Player().Yaw).Mul(190))
		w.Waypoint = &marker
		w.Step(Input{FireAtMarker: true})
		if len(w.Shots) != 1 || w.Shots[0].Round != smoke {
			t.Fatal("no smoke shell in flight")
		}
		w = reloadOperation(t, w)
		w.Select(1)
		w.Waypoint = nil
		for range 300 {
			w.advanceShots()
		}
		if w.Battle.SmokeUntil <= w.Tick || w.Battle.Smoke.Sub(marker).Len() > 4 || w.Units[0].Ammo != FullAmmo-1 {
			t.Fatal("smoke failed after changing crew", w.Battle.Smoke, marker)
		}
	}
}

func TestMortarAttackOrder(t *testing.T) {
	w := &World{Tick: 1}
	observer := w.spawnAlly("JEEP", V(40, -90))
	u := w.spawnAlly("M21", Vec{})
	w.add(House, 0, -55, 15, 12)
	enemy := w.spawn(Jeep, 0, -140, true)
	enemy.Role = "INF"
	w.observe(Main)
	if !enemy.Seen || w.Visible(u, enemy) || !w.Attack([]int{1}, enemy) || len(u.Path) > 0 {
		t.Fatal("mortar did not accept a spotted target from cover")
	}
	observer.Pos = enemy.Pos.Add(V(5, 0))
	w.autoFire(u)
	if len(w.Shots) != 0 {
		t.Fatal("AI fired too close to observer")
	}
	observer.Pos = V(40, -90)
	w.autoFire(u)
	if len(w.Shots) != 1 || !w.Shots[0].Indirect {
		t.Fatal("mortar did not engage")
	}
}

func TestTrainingCampCarriers(t *testing.T) {
	w := Mission(0, 0)
	d := &w.Camps().Sites[0]
	d.Held = CaptureTicks
	w.Player().Pos = d.XY.Pos()
	for _, role := range []string{"M16", "M21", "M8", "M3"} {
		if err := w.ReformSquad(0, []string{role, "M4", "JEEP"}); err != nil || w.Player().VehicleCode() != role {
			t.Fatal("cannot issue", role, err)
		}
	}
	w.TogglePassengers()
	if w.RifleTeam(0) == nil || w.Pilots() != 3 || w.Select(len(w.Units)-1) {
		t.Fatal("rifle team changed the training roster")
	}
}
