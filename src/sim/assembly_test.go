package sim

import (
	"slices"
	"testing"
)

func TestPreparedCampaign(t *testing.T) {
	for n := 1; n <= len(Normandy.Missions); n++ {
		w := Prepare(n, 1, nil)
		if err := w.Battle.Assembly.Check(n); err != "" {
			t.Errorf("%d: %s", n, err)
			continue
		}
		if n > LastLanding && w.Player().Pos.Sub(AssemblySite(n).XY.Pos()).Len() <= 50 {
			t.Errorf("camp captured on deployment %d", n)
		}
		w = reloadOperation(t, w)
		next := w.DeployDraft()
		if !slices.Equal(next.SquadRoster(), Issue(n).Standard) {
			t.Errorf("roster %d", n)
		}
		for i, u := range next.Units[:next.Pilots()] {
			if n > LastLanding && !next.Passable(u.Pos, u) {
				t.Errorf("blocked %d #%d", n, i)
			}
		}
		for range 20 {
			next.Step(Input{})
		}
		if next.Lost {
			t.Errorf("lost %d: %s", n, next.Battle.Reason)
		}
		reloadOperation(t, next)
	}
}

func TestCrewReserveAndCampTransfer(t *testing.T) {
	w := Prepare(6, 1, nil).DeployDraft()
	w.Units[3].Experience = veteran
	w.Player().Fuel = 1
	secureOperation(t, w)
	goal := w.TravelTarget()
	w.Transfer()
	w.Player().Pos = goal
	if !w.Arrived() {
		t.Fatal("missed camp")
	}
	draft := w.Muster()
	d := draft.Battle.Assembly
	d.Roles = []string{"M4", "M4"}
	d.Lead = 1
	next := reloadOperation(t, draft).DeployDraft()
	if next.Pilots() != 2 || next.Active != 1 || next.Player().Fuel != 100 {
		t.Fatal("wrong draft")
	}
	secureOperation(t, next)
	again := next.Muster()
	if again.Battle.Assembly.Experience[3] != veteran {
		t.Fatal("lost crew")
	}
	again.Battle.Assembly.Roles = []string{"M4", "M4"}
	if reloadOperation(t, again).DeployDraft() != nil {
		t.Fatal("accepted missing mortar")
	}
}

func TestUnopposedColumn(t *testing.T) {
	for _, n := range []int{7, 8, 15, 20, 26, 28, 34, 41} {
		w := Prepare(n, 1, nil).DeployDraft()
		b := w.Battle
		f := b.Field
		f.Serial = 6
		for _, u := range w.Units {
			if u.Enemy {
				u.HP = 0
			}
		}
		for i := range fieldBriefs[n].task {
			b.Done[i] = true
		}
		b.Raids = 4
		f.Released = 1
		for i := 1; i < 18000 && f.Arrived < f.Required; i++ {
			w.Tick = i
			w.march()
			if i%15 == 0 {
				w.fieldStep()
			}
		}
		if f.Arrived < f.Required {
			t.Errorf("M%d moved %d/%d", n, f.Arrived, f.Required)
			for _, u := range w.Units {
				if a := u.Detail; a != nil {
					t.Log(u.Role, u.Pos, a.Destination, len(a.Route), a.Blocked, u.Wait, u.Moving)
				}
			}
		}
	}
}

func TestNamedPassengers(t *testing.T) {
	w := Prepare(11, 1, nil).DeployDraft()
	for _, u := range w.Units {
		if u.Detail == nil || u.Detail.Duty != passenger {
			continue
		}
		w.Player().Pos = u.Pos.Add(V(5, 0))
		w.TogglePassengers()
		if !u.Escaped {
			t.Fatal("pickup")
		}
		w = reloadOperation(t, w)
		w.Player().Pos = w.Battle.Field.Drop
		w.TogglePassengers()
		if w.Battle.Field.Arrived != 1 {
			t.Fatal("delivery")
		}
		w.TogglePassengers()
		if w.Battle.Field.Arrived != 1 || w.objectiveMet(0) {
			t.Fatal("duplicate delivery")
		}
		for _, group := range w.Units {
			if a := group.Detail; a != nil && a.Duty == passenger && !a.Finished {
				w.Player().Pos = group.Pos.Add(V(5, 0))
				w.TogglePassengers()
				w.Player().Pos = w.Battle.Field.Drop
				w.TogglePassengers()
			}
		}
		if !w.objectiveMet(0) || !w.objectiveMet(2) {
			t.Fatal("return trips did not rescue everyone")
		}
		return
	}
	t.Fatal("missing groups")
}

func TestHostileFlight(t *testing.T) {
	for _, defend := range []bool{false, true} {
		w := Prepare(41, 1, nil).DeployDraft()
		b := w.Battle
		for _, u := range w.Units {
			if u.Enemy {
				u.HP = 0
			}
		}
		b.Field.Serial = 6
		b.Done[0] = true
		b.NextRaid = 15
		for i := range 2 {
			u := w.Units[i]
			u.Pos = w.goal(1).Add(V(-130, float64(i)*30))
			if !defend {
				u.HP = 0
			}
		}
		w.Active = 2
		for range 13000 {
			w.Step(Input{})
			if w.Tick == 120 || w.Tick == 840 {
				w = reloadOperation(t, w)
				b = w.Battle
			}
			if b.Raids == 4 || w.Lost {
				break
			}
		}
		if defend && w.objectiveMet(1) {
			t.Fatal("raids alone opened the route without a truck")
		}
		if w.Lost == defend || defend && b.Field.Repulsed < 2 {
			t.Errorf("defend %v lost %v reason %s raids %d repulsed %d HP %d", defend, w.Lost, b.Reason, b.Raids, b.Field.Repulsed, b.BridgeHP)
		}
	}
}

func TestFrontStart(t *testing.T) {
	for _, n := range []int{7, 8, 11, 12, 14, 15, 20, 26, 28, 29, 32, 34, 36, 37, 41} {
		w := Prepare(n, 1, nil).DeployDraft()
		for range 3600 {
			w.Step(Input{})
			if w.Lost {
				t.Errorf("M%d lost at %d: %s", n, w.Tick, w.Battle.Reason)
				break
			}
		}
		if w.survivingTanks() != w.Pilots() {
			t.Errorf("M%d lost vehicles before leaving camp", n)
		}
		if n == 28 && !slices.ContainsFunc(w.Objects, func(o Object) bool { return o.Kind == Barricade }) {
			t.Error("roadblock missing")
		}
		reloadOperation(t, w)
	}
}

func TestPreparedHandoverChain(t *testing.T) {
	w := Prepare(1, 1, nil)
	for w != nil {
		n := w.Battle.Number
		m := Normandy.FieldOpening(n)
		if m.Target == (Vec{}) || m.Start == (Vec{}) {
			t.Fatalf("missing orders for M%02d", n)
		}
		w = reloadOperation(t, w).DeployDraft()
		if n == 2 || n == 7 || n == 36 || n == 40 {
			count := 2
			if n == 2 {
				count = 3
			}
			before := w.Pilots()
			w.relief(w.Player().Pos, "M4", count)
			if w.Pilots() != before+count {
				t.Fatal("missing reinforcements", n)
			}
		}
		secureOperation(t, w)
		if n == 45 && len(w.Battle.History) != 40 {
			t.Fatal("campaign history")
		}
		if n < 45 {
			if route := w.TransferRoute(); len(route) == 0 || route[len(route)-1] != w.TravelTarget() {
				t.Errorf("M%d route to assembly point", n)
			}
		}
		if n < 45 && !w.CanContinueCampaign() {
			t.Fatal("unexpected end", n)
		}
		w = w.Muster()
	}
}

func TestDeploymentRange(t *testing.T) {
	for n := 1; n <= len(Normandy.Missions); n++ {
		draft := PrepareSingle(n, 1)
		e := Issue(n)
		if e.Maximum != 9 {
			t.Fatalf("M%02d allows only %d vehicles", n, e.Maximum)
		}
		for _, size := range []int{e.Minimum, e.Maximum} {
			a := draft.Battle.Assembly
			a.Reset(n)
			a.Resize(n, size)
			switch {
			case size == e.Minimum && n == 11:
				a.Roles[1] = "M4"
			case size == e.Minimum && (n == 16 || n == 45):
				a.Roles[0], a.Roles[1], a.Roles[2] = "CRAB", "AVRE", "AVRE"
			}
			a.Lead = size - 1
			w := draft.DeployDraft()
			if w == nil {
				t.Errorf("M%d %d: %s", n, size, a.Check(n))
				continue
			}
			if w.Battle.Mode != Single || w.Pilots() != size || w.Active != size-1 {
				t.Fatal(n, size)
			}
			for _, u := range w.Units[:size] {
				if n > LastLanding && (!w.Passable(u.Pos, u) || u.Pos.Sub(AssemblySite(n).XY.Pos()).Len() <= CaptureRadius) {
					t.Errorf("M%d %d blocked or inside camp", n, size)
				}
			}
			reloadOperation(t, w)
		}
	}
}

func TestFullLandingPlatoon(t *testing.T) {
	for n := 1; n <= LastLanding; n++ {
		draft := Prepare(n, 1, nil)
		a := draft.Battle.Assembly
		a.Resize(n, 10)
		a.Lead = 8
		w := reloadOperation(t, draft).DeployDraft()
		if w == nil || w.Pilots() != 9 || w.Active != 8 {
			t.Fatalf("M%02d failed to deploy nine vehicles", n)
		}
		for i, u := range w.Units[:w.Pilots()] {
			if !u.Landing || u.Craft == nil || !Sea(u.Pos) || !w.Order(i, w.Flag) {
				t.Fatalf("M%02d vehicle %d has no landing route", n, i+1)
			}
			for _, boat := range w.Battle.TroopCraft {
				if boat.Ramp.Sub(u.Craft.Ramp).Len() < 6 {
					t.Fatalf("M%02d vehicle %d shares an infantry ramp", n, i+1)
				}
			}
		}
		a.Reset(n)
		if a.Lead != 0 || !slices.Equal(a.Roles, Issue(n).Standard) || n == 1 && len(a.Roles) != 4 {
			t.Fatalf("M%02d failed to restore default platoon", n)
		}
	}
}

func TestReliefFillsFreeSlots(t *testing.T) {
	for _, size := range []int{7, 8, 9} {
		draft := Prepare(2, 1, nil)
		draft.Battle.Assembly.Resize(2, size)
		w := draft.DeployDraft()
		w.captured(1)
		w = reloadOperation(t, w)
		if w.Pilots() != 9 {
			t.Fatalf("Omaha relief brought platoon from %d to %d", size, w.Pilots())
		}
		for _, u := range w.Units[size:9] {
			if u.Role != "M4" || u.Craft != nil {
				t.Fatal("expected M4 reinforcements on land")
			}
		}
	}
}

func TestCoveredAssault(t *testing.T) {
	w := Prepare(20, 1, nil).DeployDraft()
	b := w.Battle
	var teams []*Unit
	for _, u := range w.Units {
		if u.Enemy {
			u.HP = 0
		}
		if u.Detail != nil && u.Detail.Duty == assaultTeam {
			teams = append(teams, u)
		}
	}
	w.Player().Pos = w.goal(0)
	if w.objectiveMet(0) {
		t.Fatal("tank took the infantry objective alone")
	}
	u := teams[0]
	p := u.Pos
	e := w.spawn(Jeep, p.X+15, p.Z, true)
	e.Role = "MG"
	w.Tick = 60
	w.updateDetail(u)
	if !u.Detail.Blocked || !u.Suppressed(w.Tick) {
		t.Fatal("no covering fire needed")
	}
	b.Smoke, b.SmokeUntil = p, 300
	w.Tick += 45
	w.updateDetail(u)
	if u.Detail.Blocked || !u.Moving {
		t.Fatal("section stayed pinned behind smoke")
	}
	for _, team := range teams[:2] {
		team.Pos = w.goal(0)
		w.updateDetail(team)
	}
	teams[0].HP = 0
	w.fieldStep()
	if w.objectiveMet(0) {
		t.Fatal("counted dead rifle team")
	}
	teams[2].Pos = w.goal(0)
	w.updateDetail(teams[2])
	w.Player().Pos = p
	if !w.objectiveMet(0) {
		t.Fatal("assault required a tank on the objective")
	}
}

func TestReconnaissanceReport(t *testing.T) {
	w := Prepare(32, 1, nil).DeployDraft()
	w.Battle.Done[0] = true
	var patrol *Unit
	for _, u := range w.Units {
		if u.Detail != nil && u.Detail.Duty == summitPatrol {
			patrol = u
			break
		}
	}
	if patrol == nil {
		t.Fatal("missing patrol")
	}
	w.Player().Pos = patrol.Pos.Add(V(5, 0))
	w.Battle.Smoke, w.Battle.SmokeUntil = patrol.Pos, 120
	w.observeSummit()
	if w.objectiveMet(1) {
		t.Fatal("reported through smoke")
	}
	w.Tick = 150
	w.observeSummit()
	if !w.objectiveMet(1) {
		t.Fatal("missed visible patrol")
	}
	w.Battle.Done[1] = true
	w = reloadOperation(t, w)
	w.Units[1].Pos = w.goal(0)
	if w.objectiveMet(2) {
		t.Fatal("wrong scout delivered report")
	}
	w.Units[0].Pos = w.goal(0)
	if !w.objectiveMet(2) {
		t.Fatal("report missing after reload")
	}
}

func TestSupplyTraffic(t *testing.T) {
	w := Prepare(6, 1, nil).DeployDraft()
	b := w.Battle
	f := b.Field
	if f.Serial == 0 {
		t.Fatal("no opening convoy")
	}
	var truck *Unit
	for _, u := range w.Units {
		if u.Detail != nil && u.Detail.Duty == courier {
			truck = u
			break
		}
	}
	if truck == nil {
		t.Fatal("no truck")
	}
	truck.Pos = truck.Detail.Destination
	w.Tick = 60
	w.fieldStep()
	w = reloadOperation(t, w)
	w.fieldStep()
	if w.Battle.Field.Delivered != 1 || w.Result().FieldScore != 1 {
		t.Fatal("delivery credited twice or lost")
	}
	if w.trafficSite(truck.Detail.Origin, truck.Detail.Destination) {
		t.Fatal("repeated encounter")
	}
	r := w.Result()
	r.DeliverySite = AssemblySite(7).XY.Pos()
	next := Prepare(7, 1, []Result{r}).DeployDraft()
	if !next.Battle.Field.SpareBonus || next.Player().Spares != w.Player().Spares+1 {
		t.Fatal("missing local bonus")
	}
	if dayGap(630, 702) != 2 {
		t.Fatal("month boundary")
	}
}

func TestPreparedTransferFallback(t *testing.T) {
	w := Prepare(6, 1, nil).DeployDraft()
	secureOperation(t, w)
	target := w.TravelTarget()
	w.spawn(PanzerIV, target.X, target.Z, true)
	w.Transfer()
	if w.Flag == target {
		t.Fatal("blocked rendezvous")
	}
	w = reloadOperation(t, w)
	quick := w.Muster()
	w.Player().Pos = w.Flag
	driven := w.Muster()
	if !w.Arrived() || !slices.Equal(quick.Battle.Assembly.Roles, driven.Battle.Assembly.Roles) {
		t.Fatal("inconsistent rosters")
	}
	for _, u := range w.Units[:w.Pilots()] {
		u.HP = 0
	}
	if !w.ReadyForDebrief() || w.Muster() == nil {
		t.Fatal("stranded after victory")
	}
}
