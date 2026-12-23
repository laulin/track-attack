package sim

import "testing"

func TestRecoveryCycle(t *testing.T) {
	for _, w := range []*World{Mission(0, 1), NewSkirmish(DefaultSkirmish(43), 1), Deploy(7, 1, Campaign, 0, nil)} {
		for _, u := range w.Units[w.Pilots():] {
			u.HP = 0
		}
		if !w.CallRecovery(0) || w.CallRecovery(1) {
			t.Fatal("dispatch failed or duplicated", w.Message)
		}
		tick := func(n int) {
			for range n {
				w.tickRecovery()
			}
		}
		pos := w.Recovery.Pos
		for _, u := range w.Units[:w.Pilots()] {
			u.Pos = pos.Add(V(80, 0))
		}
		a, b := w.Units[0], w.Units[1]
		a.Pos, b.Pos = pos.Add(V(8, 0)), pos.Add(V(50, 0))
		a.HP, a.Engine, a.Ammo, a.Fuel = 11, true, 1, 10
		a.Belts[Mounted].Used = 12
		b.Fuel = 17
		tick(RecoveryLeg - 1)
		if w.Recovery.Phase != Inbound || w.Recovery.Remaining != 1 {
			t.Fatal("wrong arrival time")
		}
		tick(2)
		if kind, active := w.ServiceIcon(0); kind != Workshop || !active {
			t.Fatal("missing active job")
		}
		if kind, active := w.ServiceIcon(1); kind != FuelDepot || active {
			t.Fatal("missing queued job")
		}
		if w.Battle != nil {
			saved := w.Recovery
			w = reloadOperation(t, w)
			a, b = w.Units[0], w.Units[1]
			if w.Recovery != saved {
				t.Fatal("job changed on load")
			}
		}
		tick(ServiceTicks - 2)
		if a.HP != 11 || b.Fuel != 17 {
			t.Fatal("early service")
		}
		tick(1)
		if a.HP != a.Spec().MaxHP || a.Engine || a.Ammo != 1 || a.Fuel != 10 || b.Fuel != 17 {
			t.Fatal("repair did not run alone")
		}
		tick(ServiceTicks)
		if b.Fuel != 100 || a.Ammo != 1 {
			t.Fatal("second crew skipped")
		}
		tick(ServiceTicks)
		if a.Ammo != w.ammoCapacity() || a.Belts[Mounted].Used != 0 || a.Fuel != 10 {
			t.Fatal("ammo and belts")
		}
		tick(ServiceTicks)
		if a.Fuel != 100 {
			t.Fatal("missing fuel")
		}
		a.Pos = pos.Add(V(51, 0))
		tick(1)
		if w.Recovery.Phase != OnSite {
			t.Fatal("left before last vehicle")
		}
		b.HP = 0
		tick(1)
		if w.Recovery.Phase != Returning || w.CallRecovery(0) {
			t.Fatal("return")
		}
		tick(RecoveryLeg)
		if w.Recovery.Phase != CoolingDown || w.Recovery.Remaining != RecoveryCooldown {
			t.Fatal("cooldown")
		}
		tick(RecoveryCooldown - 1)
		if w.CallRecovery(0) {
			t.Fatal("early dispatch")
		}
		tick(1)
		if w.Recovery.Phase != Ready || !w.CallRecovery(0) {
			t.Fatal("not ready", w.Message)
		}
	}
}

func TestRecoverySafetyAndDeparture(t *testing.T) {
	w := Mission(0, 0)
	for _, u := range w.Units[w.Pilots():] {
		u.HP = 0
	}
	e := w.Units[w.Pilots()]
	e.HP, e.Pos = 1, w.Player().Pos.Add(V(0, -14))
	if w.CallRecovery(0) {
		t.Fatal("enemy in firing range")
	}
	e.Arrival = 55
	if !w.CallRecovery(0) {
		t.Fatal(w.Message)
	}
	for _, u := range w.Units[:w.Pilots()] {
		u.Pos = w.Recovery.Pos.Add(V(51, 0))
	}
	for range RecoveryLeg + 1 {
		w.tickRecovery()
	}
	if w.Recovery.Phase != Returning {
		t.Fatal("empty site")
	}
}

func TestTrainingAndSkirmishCamps(t *testing.T) {
	for _, w := range []*World{Mission(0, 0), Mission(1, 0), Mission(2, 0), NewSkirmish(DefaultSkirmish(31), 1)} {
		if len(w.Camps().Sites) != 1 || w.Camps().Sites[0].Kind != VehiclePark {
			t.Fatal("missing camp")
		}
		center := w.Camps().Sites[0].XY.Pos()
		if !w.Order(0, center) {
			t.Fatalf("no route to camp in mission %d", w.Mission)
		}
		w.Stop(0)
		w.Units[0].Pos = center
		for range CaptureTicks {
			w.tickDepots()
		}
		roles := make([]string, w.Pilots())
		for i := range roles {
			roles[i] = w.Units[i].VehicleCode()
		}
		roles[0] = "JEEP"
		if err := w.ReformSquad(0, roles); err != nil || !w.Units[0].IsJeep() {
			t.Fatal("camp unavailable", err)
		}
	}
}

func TestRecoveryInMotion(t *testing.T) {
	w := Mission(0, 0)
	for _, enemy := range w.Units[w.Pilots():] {
		enemy.HP = 0
	}
	u := w.Player()
	u.Ammo, u.Fuel = 2, 12
	if !w.CallRecovery(w.Active) {
		t.Fatal(w.Message)
	}
	for range RecoveryLeg + ServiceTicks - 1 {
		w.Step(Input{})
	}
	if u.Ammo != 2 || w.Recovery.Action != AmmoDepot || w.Recovery.Progress != ServiceTicks-1 {
		t.Fatal("unexpected service progress", w.Recovery)
	}
	w.Step(Input{})
	if u.Ammo != trainingAmmo || w.Recovery.Action != FuelDepot {
		t.Fatal("training magazine or task incorrect")
	}
	if w.Passable(w.Recovery.Pos, u) {
		t.Fatal("can drive through the half-track")
	}
	// Reverse clear of the service area before the fuel delivery finishes.
	u.Pos = w.Recovery.Pos.Add(V(0, 46))
	u.Yaw = w.Recovery.Pos.Sub(u.Pos).Heading()
	for range ServiceTicks {
		w.Step(Input{Gas: -1})
	}
	if w.inRecoveryZone(u) {
		t.Fatal("failed to leave service area", u.Pos, w.Recovery.Pos)
	}
	if u.Fuel >= 12 || w.Recovery.Progress != 0 || w.Recovery.Phase != OnSite {
		t.Fatal("unfinished job was credited or other crew abandoned", w.Recovery)
	}
}

func TestRecoveryInterrupted(t *testing.T) {
	w := Mission(0, 0)
	a, b := w.Units[0], w.Units[1]
	a.HP, b.HP = 15, 7
	w.Recovery = Recovery{Phase: OnSite, Pos: a.Pos, Action: Workshop, Progress: ServiceTicks - 1}
	a.Pos = a.Pos.Add(V(55, 0))
	w.tickRecovery()
	if w.Recovery.Crew != 1 || w.Recovery.Progress != 1 || a.HP != 15 || b.HP != 7 {
		t.Fatal("work leaked between crews")
	}
}

func TestRecoveryDispatchAndResume(t *testing.T) {
	w := Deploy(7, 1, Campaign, 0, nil)
	for _, u := range w.Units[w.Pilots():] {
		u.HP = 0
	}
	u := w.Player()
	u.Landing = true
	if w.CallRecovery(w.Active) {
		t.Fatal("called while landing")
	}
	u.Landing = false
	if !w.CallRecovery(w.Active) {
		t.Fatal(w.Message)
	}
	for _, phase := range []RecoveryPhase{Inbound, Returning, CoolingDown} {
		if w.Recovery.Phase != phase {
			t.Fatal("unexpected phase", w.Recovery)
		}
		before := w.Recovery
		w = reloadOperation(t, w)
		if w.Recovery != before || w.CallRecovery(w.Active) {
			t.Fatal("dispatch changed on load")
		}
		for _, ally := range w.Units[:w.Pilots()] {
			ally.Pos = w.Recovery.Pos.Add(V(80, 0))
		}
		for range before.Remaining {
			w.tickRecovery()
		}
	}
	if w.Recovery.Phase != Ready {
		t.Fatal("new call still blocked")
	}
}

func TestRecoveryFiringLine(t *testing.T) {
	w := Mission(0, 0)
	w.Objects = nil
	for _, u := range w.Units[w.Pilots():] {
		u.HP = 0
	}
	e := w.Units[w.Pilots()]
	e.HP = 1
	u := w.Player()
	e.Pos = u.Pos.Sub(V(0, w.gunRange(u.Pos)))
	if w.CallRecovery(0) {
		t.Fatal("unobserved contact at maximum range")
	}
	e.Pos.Z--
	if !w.CallRecovery(0) {
		t.Fatal("enemy beyond firing range", w.Message)
	}
	w.Recovery = Recovery{}
	e.Pos = u.Pos.Sub(V(0, 42))
	w.add(House, u.Pos.X, u.Pos.Z-21, 10, 10)
	if !w.CallRecovery(0) {
		t.Fatal("building blocks the shot", w.Message)
	}
}

func TestRecoveryDrivesForward(t *testing.T) {
	r := Recovery{Approach: V(300, 410), Pos: V(360, 330)}
	for _, phase := range []RecoveryPhase{Ready, CoolingDown} {
		r.Phase = phase
		if _, _, visible := r.Pose(0); visible {
			t.Fatal("inactive half-track visible", phase)
		}
	}
	r.Phase = OnSite
	at, parked, visible := r.Pose(0)
	if !visible || at != r.Pos || Forward(parked).dot(r.Pos.Sub(r.Approach).Unit()) < .999 {
		t.Fatal("wrong parked pose")
	}
	for _, leg := range []struct {
		phase      RecoveryPhase
		turn       int
		start, end Vec
	}{
		{Inbound, 0, r.Approach, r.Pos},
		{Returning, -1, r.Pos, r.Approach},
		{Returning, 1, r.Pos, r.Approach},
		{Returning, 0, r.Pos, r.Approach},
	} {
		r.Phase, r.Turn = leg.phase, leg.turn
		last, heading := leg.start, parked
		for r.Remaining = RecoveryLeg; r.Remaining >= 0; r.Remaining-- {
			pos, yaw, visible := r.Pose(0)
			step := pos.Sub(last)
			if !visible || step.Len() > .2 || Forward(heading).dot(Forward(yaw)) < .999 {
				t.Fatalf("discontinuous pose for %+v at %d", leg, r.Remaining)
			}
			if step.Len() > .000001 && Forward(yaw).dot(step.Unit()) < .999 {
				t.Fatalf("not moving nose first for %+v at %d", leg, r.Remaining)
			}
			last, heading = pos, yaw
		}
		if last.Sub(leg.end).Len() > .000001 {
			t.Fatal("missed destination", leg)
		}
	}
}

func TestRecoveryTurnClearance(t *testing.T) {
	w := &World{Recovery: Recovery{Phase: Returning, Pos: V(0, 0), Approach: V(0, 40)}}
	if w.departureTurn() != 1 {
		t.Fatal("expected a right turn on open ground")
	}
	w.add(House, 10, 0, 4, 4)
	if w.departureTurn() != -1 {
		t.Fatal("failed to turn away from a building")
	}
	w.add(House, -10, 0, 4, 4)
	if w.departureTurn() != 0 {
		t.Fatal("no room for a loop between buildings")
	}
}

func TestRecoveryBeyondEnemySight(t *testing.T) {
	// At Juno the inland positions remain after the beach defenders fall.
	beach := Deploy(4, 1, Single, 1, nil)
	caller := beach.Player()
	caller.Pos, caller.Landing = beach.Battle.Landfall.Add(V(36, 57)), false
	for _, enemy := range beach.Units {
		if enemy.Enemy && enemy.Group <= 1 {
			enemy.HP = 0
		}
	}
	if !beach.CallRecovery(beach.Active) {
		t.Errorf("cleared Juno beach: %s", beach.Message)
	}

	// The column starts in view of distant terrain on this clear day.
	skirmish := NewSkirmish(DefaultSkirmish(43), 1)
	if !skirmish.CallRecovery(skirmish.Active) {
		t.Errorf("skirmish assembly area: %s", skirmish.Message)
	}
}

func TestRecoveryUsesEnemyFiringLine(t *testing.T) {
	w := NewSkirmish(DefaultSkirmish(5), 1)
	w.Units = w.Units[:w.Pilots()]
	caller := w.Player()
	// The first 300 metres of the approach are clear.
	dir := Forward(caller.Yaw)
	pos := caller.Pos.Add(dir.Mul(200))
	enemy := w.spawn(Jeep, pos.X, pos.Z, true)
	enemy.Role = "INF"
	if !w.Visible(caller, enemy) || w.Visible(enemy, caller) || !w.CallRecovery(w.Active) {
		t.Fatal("distant infantry blocked dispatch")
	}
	w.Recovery = Recovery{}
	enemy.Pos = caller.Pos.Add(dir.Mul(100))
	if enemy.Seen || !w.Visible(enemy, caller) || w.CallRecovery(w.Active) {
		t.Fatal("an unspotted enemy with a clear shot should block recovery")
	}
	w.Battle.Smoke, w.Battle.SmokeUntil = caller.Pos.Add(dir.Mul(50)), w.Tick+60
	if w.Visible(enemy, caller) || !w.CallRecovery(w.Active) {
		t.Fatal("smoke did not screen the caller")
	}
	w.Recovery = Recovery{}
	w.Battle.SmokeUntil = 0
	enemy.Type, enemy.Role = Truck, "TRUCK"
	if !w.CallRecovery(w.Active) {
		t.Fatal("unarmed truck blocked dispatch")
	}
}

func TestRecoveryMortarRange(t *testing.T) {
	w := NewSkirmish(DefaultSkirmish(5), 1)
	caller := w.Player()
	dir := Forward(caller.Yaw)
	team := &Unit{Enemy: true, Type: Jeep, Role: "MORT", HP: 1, Pos: caller.Pos.Add(dir.Mul(40))}
	if w.recoveryThreat(team, caller) {
		t.Fatal("mortar blocked recovery inside its minimum range")
	}
	team.Pos = caller.Pos.Add(dir.Mul(100))
	if !w.recoveryThreat(team, caller) {
		t.Fatal("active mortar has a clear view of the caller")
	}
	w.Battle.Plan.effects[0], w.Battle.Done[0] = silenceMortar, true
	if w.recoveryThreat(team, caller) {
		t.Fatal("silenced mortar blocked recovery")
	}
}
