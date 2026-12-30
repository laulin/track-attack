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
	for _, role := range []string{"M3", "M16"} {
		w := &World{Tick: 1}
		u := w.spawnAlly(role, Vec{})
		u.Cannon = true
		w.operate(u, Input{View: Mounted, Fire: true})
		if len(w.Shots) != 0 {
			t.Fatal("damaged primary MG fired")
		}
		u.Cannon = false
		w.operate(u, Input{View: Mounted, Fire: true})
		w.operate(u, Input{View: Mounted, Fire: true})
		if len(w.Shots) != 1 || u.Belts[Main].Used != 1 || u.Belts[Mounted].Used != 0 || u.Ammo != FullAmmo {
			t.Fatal(role, "wrong belt, cooldown or shot count")
		}
		for _, p := range w.Shots {
			offset := p.From.Sub(u.SightPosition(Mounted)).Len()
			if !p.MG || p.Gun != u.Gun() || role == "M16" && math.Abs(offset-QuadOffsetX) > .001 || role == "M3" && offset != 0 {
				t.Fatal(role, "incorrect projectile")
			}
		}
		w.ReloadMG(Mounted)
		if !w.Cues.Belt || u.Belts[Main].Used != u.BeltCapacity() {
			t.Fatal("cannot reload primary belt")
		}
		u.cycle(beltTime, nil)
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
	w.fireCarrierMortar(u, V(0, -25))
	w.fireCarrierMortar(u, V(0, -1300))
	u.Speed = 1
	w.fireCarrierMortar(u, target.Pos)
	if u.Ammo != FullAmmo {
		t.Fatal("mortar ignored speed or range")
	}
	u.Speed = 0
	w.fireCarrierMortar(u, target.Pos)
	if len(w.Shots) != 1 || !w.Shots[0].Indirect || u.Ammo != FullAmmo-1 {
		t.Fatal("mortar did not fire")
	}
	_, height := w.Shots[0].At(55)
	if height < 10 {
		t.Fatal("mortar did not clear house")
	}
	for range 360 {
		w.advanceShots()
	}
	if target.HP != 0 || w.Cues.Incoming || len(w.Shots) != 0 {
		t.Fatal("incorrect indirect impact")
	}
	w.Objects = nil
	u.Reload = 0
	u.Pitch = -math.Atan2(u.EyeHeight(Mounted), 100)
	if d, ok := w.MortarRange(); !ok || math.Abs(d-100) > .001 {
		t.Fatal("wrong sight readout", d)
	}
	w.operate(u, Input{View: Mounted, Fire: true})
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
		w.MapArea([]int{0}, marker, false)
		w.Step(Input{})
		if len(w.Shots) != 1 || w.Shots[0].Round != smoke {
			t.Fatal("no smoke shell in flight")
		}
		w = reloadOperation(t, w)
		if center, area := w.Shots[0].ImpactArea(); center != marker || area != w.Player().AreaProfile(marker, true) {
			t.Fatal("smoke aiming circle changed after loading", center, area)
		}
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

func TestHalfTrackStations(t *testing.T) {
	for _, role := range []string{"M3", "M21", "M16"} {
		c := DefaultSkirmish(14)
		c.Vehicles = []string{role}
		w := NewSkirmish(c, 1)
		u := w.Player()
		goal := Sight{Yaw: u.Yaw + 1, Pitch: -.01}
		marker := u.Pos.Add(Forward(u.Yaw).Mul(120))
		w.Waypoint = &marker
		before := u.Bore(Mounted)
		w.Step(Input{Gas: 1, Sight: &goal, Fire: true, MG: true})
		if u.Speed <= 0 || u.Bore(Mounted) != before || u.Ammo != FullAmmo || u.Belts[Main].Used != 0 {
			t.Fatal(role, "driver controlled the weapon")
		}
		pos := u.Pos
		w.Step(Input{View: Mounted, Gas: 1, Turn: 1, Sight: &goal})
		if u.Speed != 0 || u.Pos != pos || u.Bore(Mounted) == before {
			t.Fatal(role, "gunner moved the half-track or could not aim")
		}
		if role == "M21" {
			for _, part := range u.Components() {
				if part.Fault == &u.MountFault || part.Fault == &u.Coax {
					t.Fatal("M21 still has a machine gun")
				}
			}
			w.Step(Input{View: Mounted, MG: true})
			if u.weaponAt(Mounted, false) != carrierMortar || u.Belts != [2]Belt{} || u.Ammo != FullAmmo {
				t.Fatal("M21 secondary trigger fired")
			}
		}
	}
}

func TestQuadCadence(t *testing.T) {
	for _, fps := range []int{30, 60, 120} {
		c := DefaultSkirmish(14)
		c.Vehicles = []string{"M16"}
		w := NewSkirmish(c, 1)
		w.Player().Pitch = .4
		var clock Clock
		for range 2 * fps {
			for range clock.Steps(1 / float64(fps)) {
				w.Step(Input{View: Mounted, Fire: true})
			}
		}
		if used := w.Player().Belts[Main].Used; used != 30 {
			t.Fatalf("%d fps: fired %d rounds in two seconds", fps, used)
		}
	}
}

func TestQuadFireCycle(t *testing.T) {
	w := &World{Tick: 1}
	u := w.spawnAlly("M16", Vec{})
	b := &u.Belts[Main]
	in := Input{View: Mounted, Fire: true}
	counts := map[[2]int]int{}
	for i := range 500 {
		w.operate(u, in)
		if len(w.Shots) != 1 || b.Shots[i%4] != w.Tick || b.Used != i+1 || w.Cues.Belt != (i == 499) {
			t.Fatal("unexpected shot count or early reload", i, b)
		}
		p := w.Shots[0]
		x, y := p.From.X, p.Height-u.EyeHeight(Mounted)
		if math.Abs(math.Abs(x)-QuadOffsetX) > .001 || math.Abs(math.Abs(y)-QuadOffsetY) > .001 || (x > 0) != (i%2 == 1) {
			t.Fatal("wrong firing barrel", i, x, y)
		}
		counts[[2]int{int(x * 100), int(y * 100)}]++
		w.Shots = nil
		for range 4 {
			w.operate(u, in)
			if len(w.Shots) != 0 {
				t.Fatal("simultaneous fire")
			}
			u.cycle(DT, &w.Cues)
			w.Tick++
		}
	}
	if len(counts) != 4 {
		t.Fatal(counts)
	}
	for _, n := range counts {
		if n != 125 {
			t.Fatal(counts)
		}
	}
	w.operate(u, in)
	if b.Used != 500 || len(w.Shots) != 0 {
		t.Fatal("fired while reloading")
	}
	u.cycle(beltTime, &w.Cues)
	w.operate(u, in)
	if b.Used != 1 || !w.Cues.Cock || len(w.Shots) != 1 {
		t.Fatal("failed automatic reload")
	}
}

func TestQuadSaveAndTransfer(t *testing.T) {
	w := Deploy(33, 1, Campaign, 0, nil)
	w.Select(6)
	u := w.Player()
	u.Pitch = .35
	u.Belts[Main].Used = 315
	trigger := Input{View: Mounted, Fire: true}
	w.Step(trigger)
	w = reloadOperation(t, w)
	b := &w.Player().Belts[Main]
	if b.Used != 316 || b.Shots[3] != w.Tick {
		t.Fatal("quad ammo or last barrel lost on restore")
	}
	for range 3 {
		w.Step(trigger)
		if b.Used != 316 {
			t.Fatal("quad cooldown lost on restore")
		}
	}
	w.Step(trigger)
	if b.Used != 317 || b.Shots[0] != w.Tick {
		t.Fatal("quad sequence did not resume")
	}
	secureOperation(t, w)
	w = reloadOperation(t, w.Advance())
	u = w.Player()
	if u.Role != "M16" || u.Belts[Main].Used != 317 {
		t.Fatal("ammo lost between operations")
	}
	w.ReloadMG(Mounted)
	w = reloadOperation(t, w)
	u = w.Player()
	if u.Belts[Main].Used != 500 || u.Belts[Main].Wait <= 0 {
		t.Fatal("reload lost on restore")
	}
	u.cycle(beltTime, nil)
	if u.Belts[Main].Used != 0 {
		t.Fatal("quad reload never finished")
	}
}

func TestMortarBuildingSight(t *testing.T) {
	for _, test := range []struct {
		kind   Kind
		height float64
		axis   Vec
	}{
		{House, 3, Vec{}}, {House, 8, Vec{}}, {House, 9, Forward(.7)}, {Church, 10, Vec{}},
		{Bunker, 2, Vec{}}, {Hangar, 5.5, Vec{}},
	} {
		w := &World{Tick: 1}
		u := w.spawnAlly("M21", Vec{})
		w.add(test.kind, 0, -68, 14, 14)
		o := &w.Objects[0]
		o.Axis = test.axis
		hp := o.HP
		// The facade is closer than 65 m but the center is in range.
		d := o.Vec.Sub(u.SightPosition(Mounted)).Len()
		u.Pitch = math.Atan2(test.height-u.EyeHeight(Mounted), d)
		if got, ok := w.MortarRange(); !ok || math.Abs(got-d) > .001 {
			t.Fatalf("building %v: range %.2f, want %.2f", test.kind, got, d)
		}
		w.operate(u, Input{View: Mounted, Fire: true})
		if len(w.Shots) != 1 || math.Abs(w.Shots[0].Limit-d) > 1 {
			t.Fatal("round did not target the building center")
		}
		for range 300 {
			w.advanceShots()
		}
		if o.HP != max(0, hp-96) {
			t.Fatalf("building %v: HP %d after direct mortar hit", test.kind, o.HP)
		}
	}
}

func TestMortarSightObstructions(t *testing.T) {
	w := &World{Tick: 1}
	u := w.spawnAlly("M21", Vec{})
	w.add(Hangar, 0, -120, 14, 14)
	u.Pitch = 0
	if _, ok := w.MortarRange(); ok {
		t.Fatal("mortar locked onto an open doorway")
	}
	w.add(House, 0, -180, 12, 12)
	ally := w.spawn(Sherman, 0, -80, false)
	w.operate(u, Input{View: Mounted, Fire: true})
	if u.Ammo != FullAmmo {
		t.Fatal("sight targeted a building through a friendly vehicle")
	}
	ally.Pos = V(20, -80)
	garrison := w.spawn(Jeep, 0, -173.76, true)
	garrison.Role, garrison.Garrison, w.Objects[1].ID = "INF", 42, 42
	u.Pitch = math.Atan2(1.6-u.EyeHeight(Mounted), 175)
	if point, ok := w.carrierTarget(u, u.Bore(Mounted)); !ok || point != w.Objects[1].Vec {
		t.Fatal("sight did not range on the occupied house")
	}
}
