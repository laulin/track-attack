package sim

import (
	"slices"
	"testing"
)

func secureOperation(t *testing.T, w *World) {
	t.Helper()
	for i := range w.Battle.Done {
		w.Battle.Done[i] = true
	}
	w.evaluate()
	if !w.Won || w.Lost {
		t.Fatalf("M%02d could not finish: %s", w.Battle.Number, w.Battle.Reason)
	}
}

func reloadOperation(t *testing.T, w *World) *World {
	t.Helper()
	data, err := w.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Restore(data)
	if err != nil {
		t.Fatalf("M%02d: %v", w.Battle.Number, err)
	}
	return loaded
}

func TestCampaignRoute(t *testing.T) {
	for beach := 1; beach <= LastLanding; beach++ {
		w := Deploy(beach, 1, Campaign, 0, nil)
		if w.Advance() != nil {
			t.Fatal("advanced without winning")
		}
		secureOperation(t, w)
		if w.ReadyForDebrief() || w.DepotClosed() || w.Battle.NextMission() != 6 {
			t.Fatalf("M%02d: expected time for camps before M06", beach)
		}
		w = reloadOperation(t, w.Advance())
		if w.Battle.Number != 6 || len(w.Battle.History) != 1 || w.Battle.History[0].Number != beach {
			t.Fatalf("M%02d: wrong first inland mission or history", beach)
		}
		for n := 6; n <= 45; n++ {
			if w == nil || w.Battle.Number != n || w.Pilots() > 9 || w.Player().HP <= 0 {
				t.Fatalf("invalid deployment for M%02d", n)
			}
			if n == 16 && w.Battle.Recon != (beach == 4) {
				t.Fatal("incorrect Juno reconnaissance bonus")
			}
			if n == 16 || n == 45 {
				if !w.Battle.Flail || len(w.Battle.Mines) == 0 || w.allies(w.Player().Pos, Width, "AVRE") < 2 || w.allies(w.Player().Pos, Width, "CRAB") == 0 {
					t.Fatalf("missing engineers or minefield on M%02d", n)
				}
			}
			for range 15 {
				w.Step(Input{})
			}
			secureOperation(t, w)
			w = reloadOperation(t, w)
			if n < 45 && (!w.CanContinueCampaign() || w.ReadyForDebrief() || w.DepotClosed()) {
				t.Fatalf("M%02d: campaign interrupted", n)
			}
			w = w.Advance()
		}
		if w != nil {
			t.Fatal("campaign should end after Le Havre")
		}
	}
}

func TestCarrySquadAndRebuild(t *testing.T) {
	w := Deploy(1, 2, Campaign, 0, nil)
	w.Tick = 1200
	w.Units[0].HP = 0
	w.Active = 2
	u := w.Player()
	u.Ammo, u.HP, u.Experience = 23, 71, veteran
	u.Engine, u.Scope, u.ReplaceAt, u.Fuel = true, true, w.Tick+120, 35
	u.Belts[Mounted].Used, u.Belts[Mounted].TracerPhase = 19, 1
	u.Path, u.EnemyTarget = []Vec{w.Flag}, 2
	want := vehicleState(u, w.Tick)
	secureOperation(t, w)
	w = reloadOperation(t, w.Advance())
	for _, next := range []*World{w, w.Restart()} {
		u := next.Player()
		if next.Active != 2 || next.Difficulty != 2 || vehicleState(u, 0) != want || u.Craft != nil || u.Landing || len(u.Path) > 0 || u.Attacking() {
			t.Fatal("vehicle state or orders incorrect after redeployment")
		}
		if next.Units[0].HP != 0 || next.Result().Losses != 0 || next.Battle.History[0].Losses != 1 {
			t.Fatal("loss was replaced or counted twice")
		}
	}
	secureOperation(t, w)
	site := &w.Battle.Logistics.Sites[0]
	w.Player().Pos = site.XY.Pos()
	for _, enemy := range w.Units[w.Pilots():] {
		enemy.HP = 0
	}
	for range CaptureTicks {
		w.tickDepots()
	}
	if !w.CampOpen(0) || vehicleState(w.Player(), 0) != want {
		t.Fatal("camp unavailable or changed the parked vehicle")
	}
	if err := w.ReformSquad(0, []string{"JEEP", "DD", "FIREFLY", "DD"}); err != nil {
		t.Fatal(err)
	}
	if w.Result().Losses != 0 {
		t.Fatal("rebuilding a lost slot created a second wreck")
	}
	next := reloadOperation(t, w.Advance())
	if !next.Units[0].IsJeep() || next.Player().Role != "FIREFLY" || next.Player().Experience != veteran {
		t.Fatal("reformed squad did not carry over")
	}
}

func TestCampaignRestartResupply(t *testing.T) {
	w := Deploy(4, 2, Campaign, 0, nil)
	w.Active = 2
	w.Units[0].HP = 0
	for _, u := range w.Units[1:w.Pilots()] {
		u.HP, u.Ammo, u.Experience = 9, 0, veteran
		u.Equipment = Equipment{Fuel: 2, Engine: true, Left: true, Scope: true, ReplaceAt: 120, Cannon: true}
		u.Belts[Main].Used, u.Belts[Mounted].Used = 19, 40
	}
	secureOperation(t, w)
	w = reloadOperation(t, w.Advance())
	arrival := w.campaignSquad()
	w.Player().HP = 3
	w.Lost = true
	start := w.Restart()
	start.ResupplyPlatoon()
	start = reloadOperation(t, start)
	if start.Lost || start.Active != 2 || start.Battle.Number != 6 || start.Difficulty != 2 || w.Player().HP != 3 {
		t.Fatal("restart changed deployment or modified the previous attempt")
	}
	if !start.Units[0].Escaped || start.Units[0].HP != 0 || start.Result().Losses != 0 {
		t.Fatal("resupply replaced or counted an earlier loss")
	}
	for i, u := range start.Units[:start.Pilots()] {
		if i == 0 {
			continue
		}
		if u.VehicleCode() != arrival[i].Code || u.Experience != veteran || u.HP != u.Spec().MaxHP ||
			u.Equipment != stocked() || u.Ammo != FullAmmo || u.Belts[Main].Used != 0 || u.Belts[Mounted].Used != 0 {
			t.Fatalf("vehicle %d was not fully serviced or lost its crew", i+1)
		}
	}
	if !slices.Equal(start.Restart().campaignSquad(), arrival) {
		t.Fatal("resupply overwrote the original arrival state")
	}
}

func TestEngineerReserves(t *testing.T) {
	w := Deploy(15, 1, Campaign, 0, nil)
	w.relief(w.Player().Pos, "M4", 9-w.Pilots())
	w.Units[8].Ammo = 3
	before := w.campaignSquad()
	secureOperation(t, w)
	w = reloadOperation(t, w.Advance())
	if len(w.Battle.Reserve) != 5 || w.allies(w.Player().Pos, Width, "AVRE") != 4 {
		t.Fatal("expected temporary engineers for a full platoon")
	}
	serviced := w.Restart()
	serviced.ResupplyPlatoon()
	if serviced.Battle.Reserve[8].Ammo != FullAmmo || w.Battle.Reserve[8].Ammo != 3 {
		t.Fatal("restart must resupply the reserve only in the new attempt")
	}
	secureOperation(t, w)
	if next := w.Advance(); !slices.Equal(before, next.campaignSquad()) {
		t.Fatal("reserve vehicles did not return intact")
	}
}

func TestOtherModesAndLegacyHistory(t *testing.T) {
	for _, mode := range []string{Single, Sequence} {
		w := Deploy(2, 1, mode, 0, nil)
		secureOperation(t, w)
		if w.CanContinueCampaign() || !w.DepotClosed() || !w.ReadyForDebrief() {
			t.Fatalf("unexpected campaign options in %s", mode)
		}
		next := w.Advance()
		if mode == Single && next != nil || mode == Sequence && (next == nil || next.Battle.Number != 3) {
			t.Fatalf("incorrect progression in %s", mode)
		}
	}
	var history []Result
	for n := 1; n <= 6; n++ {
		w := Deploy(n, 1, Single, 0, nil)
		secureOperation(t, w)
		history = append(history, w.Result())
	}
	w := reloadOperation(t, Deploy(7, 1, Campaign, 0, history))
	if w.Restart().Pilots() != len(formation(7)) {
		t.Fatal("legacy restart lost the default formation")
	}
	w.Battle.History = history[:5]
	data, _ := w.Snapshot()
	if _, err := Restore(data); err == nil {
		t.Fatal("accepted a missing inland operation")
	}
}

func TestCampaignResupplyAfterPrimaryObjectives(t *testing.T) {
	w := Deploy(1, 1, Campaign, 0, nil)
	for i := range w.Battle.Done {
		w.Battle.Done[i] = w.Battle.Required(i)
	}
	for _, enemy := range w.Units[w.Pilots():] {
		enemy.HP = 0
	}
	w.Battle.LCT = 1 // Keep the landing craft objective unfinished.
	w.evaluate()
	if !w.CanContinueCampaign() || !slices.Contains(w.Battle.Done, false) {
		t.Fatal("secondary objectives should be optional")
	}
	u := w.Player()
	u.Craft, u.Landing, u.Speed = nil, false, 0
	u.Ammo, u.Belts[Main].Used, u.Fuel = 1, 23, 18
	u.Pos = w.Camps().Sites[0].XY.Pos()
	if !w.CallRecovery(w.Active) {
		t.Fatal(w.Message)
	}
	for range RecoveryLeg + ServiceTicks {
		w.tickRecovery()
	}
	next := reloadOperation(t, w.Advance())
	if next.Player().Ammo != FullAmmo || next.Player().Belts[Main].Used != 0 || next.Player().Fuel != 18 {
		t.Fatal("ammunition service not preserved")
	}
	secureOperation(t, next)
	for _, u := range next.Units[:next.Pilots()] {
		u.HP = 0
	}
	if !next.ReadyForDebrief() || next.Advance().survivingTanks() != 1 {
		t.Fatal("post-victory losses blocked the next mission")
	}
}

func TestMontOrmelSupply(t *testing.T) {
	w := Deploy(40, 1, Campaign, 2, nil)
	if !w.SupplyCutOff() {
		t.Fatal("supply link should be cut during the siege")
	}
	secureOperation(t, w)
	if w.SupplyCutOff() || w.DepotClosed() {
		t.Fatal("supply link should reopen after relieving Mont-Ormel")
	}
}

func TestCampaignTravel(t *testing.T) {
	for n := 1; n <= len(Normandy.Missions); n++ {
		w := Deploy(n, 1, Campaign, 0, nil)
		w.Transfer()
		if w.Battle.Liaison || w.Arrived() {
			t.Fatalf("M%02d: travel before victory", n)
		}
		secureOperation(t, w)
		u := w.Player()
		u.Landing, u.Craft = false, nil
		start := u.Pos
		w.Transfer()
		if n == len(Normandy.Missions) {
			if w.Battle.Liaison || !w.ReadyForDebrief() {
				t.Fatal("final operation must end at the report")
			}
			continue
		}
		next := max(n+1, LastLanding+1)
		dest := Normandy.Missions[next-1].Start.Pos()
		if !w.Battle.Liaison || u.Pos != start || len(u.Path) != 0 || w.Flag != dest || !w.Passable(dest, u) {
			t.Fatalf("M%02d: manual travel should only mark the next deployment", n)
		}
		w = reloadOperation(t, w)
		if !w.Battle.Liaison || w.Flag != dest || w.Target() != dest || w.ReadyForDebrief() {
			t.Fatalf("M%02d: lost the destination after loading", n)
		}
		w.Player().Pos = dest.Add(V(RendezvousRadius+1, 0))
		if w.Arrived() {
			t.Fatalf("M%02d: arrived too early", n)
		}
		w.Player().Pos = dest.Add(V(RendezvousRadius, 0))
		if !w.Arrived() {
			t.Fatalf("M%02d: missed the rendezvous", n)
		}
		w.Player().Fuel = 28
		deployed := w.Advance()
		if deployed.Battle.Number != next || deployed.Battle.Liaison || deployed.Player().Fuel != 28 {
			t.Fatalf("M%02d: incorrect deployment on arrival", n)
		}
	}
}

func TestTravelModes(t *testing.T) {
	for _, mode := range []string{Single, Sequence} {
		w := Deploy(6, 1, mode, 0, nil)
		secureOperation(t, w)
		w.Transfer()
		if w.Battle.Liaison {
			t.Fatalf("unexpected transfer in %s", mode)
		}
		w.Battle.Liaison = true
		data, err := w.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Restore(data); err == nil {
			t.Fatalf("accepted invalid transfer in %s", mode)
		}
	}
	w := Deploy(28, 1, Sequence, 0, nil)
	secureOperation(t, w)
	w.Transfer()
	w = reloadOperation(t, w)
	if !w.Battle.Liaison || w.Flag != Normandy.Missions[28].Start.Pos() {
		t.Fatal("lost the Cobra to Roncey transfer")
	}
}
