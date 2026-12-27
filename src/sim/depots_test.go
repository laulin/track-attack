package sim

import (
	"encoding/json"
	"testing"
)

func depotByID(t *testing.T, w *World, id string) *Depot {
	t.Helper()
	for i := range w.Battle.Logistics.Sites {
		d := &w.Battle.Logistics.Sites[i]
		if d.ID == id {
			return d
		}
	}
	t.Fatalf("missing depot %s", id)
	return nil
}

func TestCampaignCamps(t *testing.T) {
	w := Deploy(7, 1, Campaign, 0, nil)
	if len(w.Camps().Sites) != 55 {
		t.Fatal("missing campaign camps")
	}
	d := depotByID(t, w, "M07-B")
	u := w.Player()
	u.Pos, u.Fuel, u.HP, u.Engine, u.Ammo = d.XY.Pos(), 8, 50, true, 3
	for range 120 {
		w.tickDepots()
	}
	enemy := w.Units[w.Pilots()]
	enemy.Arrival, enemy.Pos = 0, u.Pos
	w.tickDepots()
	if d.Held != 0 {
		t.Fatal("enemy failed to interrupt capture")
	}
	enemy.HP = 0
	for range CaptureTicks - 1 {
		w.tickDepots()
	}
	w = reloadOperation(t, w)
	if w.CampOpen(0) {
		t.Fatal("early capture")
	}
	w.tickDepots()
	u = w.Player()
	if !w.CampOpen(0) || u.Fuel != 8 || u.HP != 50 || !u.Engine || u.Ammo != 3 {
		t.Fatal("camp changed vehicle condition")
	}
	secureOperation(t, w)
	next := reloadOperation(t, w.Advance())
	if !depotByID(t, next, d.ID).Captured() || !depotByID(t, next.Restart(), d.ID).Captured() {
		t.Fatal("lost capture")
	}
	if depotByID(t, Deploy(7, 1, Campaign, 0, nil), d.ID).Captured() {
		t.Fatal("capture leaked into fresh campaign")
	}
}

func TestLegacyCamps(t *testing.T) {
	for _, version := range []int{2, 4} {
		w := Deploy(17, 1, Campaign, 0, nil)
		b := w.Battle
		b.Logistics.Sites = nil
		b.loadSites()
		var old []Depot
		for _, d := range b.Logistics.Sites {
			if version < 3 && d.Kind == FuelDepot {
				continue
			}
			d.Held = CaptureTicks
			if version < 3 {
				d.Held *= 4
			}
			old = append(old, d)
		}
		local := len(depotSites[17])
		if version < 3 {
			local--
		}
		for _, sites := range [][]Depot{old, old[:local]} {
			b.Logistics.Sites = sites
			data, err := json.Marshal(snapshot{Version: version, Streets: true, Countryside: true, Batteries: true, MappedRoads: true, World: *w})
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := Restore(data)
			if err != nil {
				t.Fatal(err)
			}
			if !depotByID(t, loaded, "M17-A").Captured() || depotByID(t, loaded, "M17-C").Captured() != (version >= 3) || len(loaded.Camps().Sites) != 55 {
				t.Fatal("legacy captures lost or misassigned")
			}
		}
	}
}

func TestCampaignCampAccess(t *testing.T) {
	for n := 1; n <= len(Normandy.Missions); n++ {
		w := Deploy(n, 1, Campaign, 0, nil)
		found := false
		for index, d := range w.Battle.Logistics.Sites {
			if d.Kind != VehiclePark {
				t.Fatal("unexpected service depot")
			}
			if d.Operation != n || d.After > 0 && n > LastLanding {
				continue
			}
			found = true
			if len(d.Tents) == 0 {
				t.Errorf("M%02d: missing tents", n)
			}
			if n <= LastLanding {
				w.Battle.Done[0] = true
			}
			if !w.CampUnlocked(d) {
				t.Errorf("M%02d: camp locked", n)
			}
			u := w.Player()
			if n <= LastLanding {
				u.Landing, u.Craft, u.Pos = false, nil, w.goal(0)
			}
			p := d.XY.Pos()
			if !Normandy.road(p, 15) || Normandy.road(p, 2) || Normandy.river(p, CaptureRadius) || Sea(p) || w.DepotContested(d) || !w.Order(0, p) {
				t.Errorf("M%02d: unreachable or unsafe camp at %v", n, p)
			}
			// Drive the order without traffic or combat.
			w.Units, w.Battle.Count = []*Unit{u}, 1
			for tick := 0; len(u.Path) > 0 && tick < 45*minute; tick++ {
				w.Tick++
				w.follow(u)
				if u.Wait > 50 {
					break
				}
			}
			if !w.Parked(u, p, CaptureRadius) {
				t.Errorf("M%02d: failed to park at %v", n, p)
			}
			for range CaptureTicks {
				w.tickDepots()
			}
			if !w.CampOpen(index) {
				t.Errorf("M%02d: camp failed to open", n)
			}
			u.Type = Jeep
			if !w.Passable(p, u) {
				t.Errorf("M%02d: blocked Jeep parking", n)
			}
		}
		if !found {
			t.Errorf("M%02d: no camp", n)
		}
	}
}

func TestUtahCampAfterBreakthrough(t *testing.T) {
	for _, mode := range []string{Single, Sequence, Campaign} {
		t.Run(mode, func(t *testing.T) {
			w := Deploy(1, 1, mode, 0, nil)
			d := depotByID(t, w, "M01-B")
			if w.CampUnlocked(*d) {
				t.Fatal("road camp open before the beach exit")
			}
			u := w.Player()
			u.Pos, u.Landing, u.Speed = w.Flag, false, 0
			w.evaluate()
			if !w.Won || w.ReadyForDebrief() || !w.CampUnlocked(*d) {
				t.Fatal("expected optional objectives after the beach exit")
			}
			w.Join(1)
			u.Pos = d.XY.Pos()
			for range CaptureTicks {
				w.tickDepots()
			}
			if !w.CampOpen(0) {
				t.Fatalf("camp closed during optional objectives, held %d ticks", d.Held)
			}
			guest := w.Units[w.Vehicle(1)]
			roles := []string{"FIREFLY", "M5", "DD", "DD"}
			if w.ReformSquad(0, roles) == nil || u.VehicleCode() != "DD" {
				t.Fatal("allowed swapping a guest away from camp or partially applied the order")
			}
			guest.Pos, guest.Landing, guest.Speed = u.Pos.Add(V(15, 0)), false, 0
			if err := w.ReformSquad(0, roles); err != nil {
				t.Fatal(err)
			}
			if w.Vehicle(0) != 0 || w.Vehicle(1) != 1 || u.VehicleCode() != roles[0] || guest.VehicleCode() != roles[1] {
				t.Fatal("rebuild changed driver assignments or failed to swap vehicles")
			}
			loaded := reloadOperation(t, w)
			if !loaded.CampOpen(0) || loaded.Units[1].VehicleCode() != roles[1] {
				t.Fatal("camp or replacement lost on resume")
			}
		})
	}
}

func TestSoloAndCoopCampPrerequisites(t *testing.T) {
	w := Deploy(1, 1, Campaign, 0, nil)
	d := depotByID(t, w, "M01-B")
	u := w.Player()
	u.Pos, u.Landing, u.Speed = d.XY.Pos(), false, 0
	w.tickDepots()
	if d.Held != 0 || !w.Join(1) {
		t.Fatal("solo prerequisite or guest join failed")
	}
	data, err := json.Marshal(w.Replica(nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	var packet Replica
	if err := json.Unmarshal(data, &packet); err != nil {
		t.Fatal(err)
	}
	guest, err := packet.Apply(nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	solo := Deploy(1, 1, Campaign, 0, nil)
	for _, world := range []*World{w, guest} {
		for _, camp := range world.Camps().Sites {
			want := solo.CampUnlocked(*depotByID(t, solo, camp.ID))
			if world.CampUnlocked(camp) != want || camp.Captured() {
				t.Fatalf("camp %s differs from solo", camp.ID)
			}
		}
	}
	for range CaptureTicks {
		w.tickDepots()
	}
	if d.Held != 0 {
		t.Fatal("joining bypassed the beach exit objective")
	}
	w.Battle.Done[0] = true
	for range CaptureTicks - 1 {
		w.tickDepots()
	}
	if w.CampOpen(0) {
		t.Fatal("co-op skipped the capture timer")
	}
	w.tickDepots()
	if !w.CampOpen(0) {
		t.Fatal("camp still locked after completing the objective")
	}
	w.Leave(1)
	for _, solo := range []*World{w, reloadOperation(t, w)} {
		if !solo.CampOpen(0) || solo.CampUnlocked(*depotByID(t, solo, "M19-B")) {
			t.Fatal("solo should keep captures and restore other prerequisites")
		}
	}
}
