package sim

import (
	"math"
	"slices"
	"testing"
)

// A stretch of the Juno approach, with an open field to the east.
func travelWorld(t *testing.T) *World {
	t.Helper()
	w := Deploy(7, 1, Campaign, 0, nil)
	w.Battle.Count = 1
	w.Units = w.Units[:1]
	w.Player().Pos = V(25148, 7639)
	w.Player().Yaw = V(-.04, 1).Heading()
	secureOperation(t, w)
	w.Transfer()
	w.travelStep()
	return w
}

func TestTravelDistance(t *testing.T) {
	w := travelWorld(t)
	w.Battle.Liaison = false
	w.Battle.Travel = nil
	for range 60 {
		w.Step(Input{Gas: 1})
	}
	if w.Battle.Travel != nil {
		t.Fatal("travel began without a transfer")
	}
	w.Transfer()
	w = reloadOperation(t, w) // A saved drive from before encounters existed.
	for range 300 {
		w.Step(Input{})
	}
	before := *w.Battle.Travel
	w.Transfer()
	for range 300 {
		w.Step(Input{})
	}
	if before != *w.Battle.Travel || before.Count != 0 {
		t.Fatal("standing still or reopening travel changed the next encounter")
	}
	w.Player().Pos = V(25148, 7639)
	if !w.Order(0, Normandy.Places["BRETTEVILLE"]) {
		t.Fatal("missing route")
	}
	w.Battle.Travel.Remaining = 15
	resumed := reloadOperation(t, w)
	for range 5 * 60 {
		w.Step(Input{})
		resumed.Step(Input{})
	}
	if w.Battle.Travel.Count != 1 || *w.Battle.Travel != *resumed.Battle.Travel || w.seed != resumed.seed {
		t.Fatal("map order did not reproduce the next encounter after reload")
	}
	if next := w.Advance(); next.Battle.Travel != nil || len(next.Objects) != 0 {
		t.Fatal("the next operation inherited travel hazards")
	}
}

func TestTravelEncounters(t *testing.T) {
	for kind := hedgeAmbush; kind <= bombCrater; kind++ {
		w := travelWorld(t)
		u := w.Player()
		ahead := w.travelAhead(u, Forward(u.Yaw), 240)
		w.seed = 37
		if !w.encounter(kind, u.Pos, ahead) {
			t.Fatalf("could not stage encounter %d", kind)
		}
		w = reloadOperation(t, w)
		if kind == roadblock || kind == bombCrater {
			if len(w.Objects) != 1 || w.Passable(ahead, &Unit{Type: Jeep}) {
				t.Fatalf("closure %d lost on reload", kind)
			}
			continue
		}
		if len(w.Units) < 2 || w.enemyCount("", false) != 0 {
			t.Fatalf("encounter %d missing or counted as a mission target", kind)
		}
		for _, v := range w.Units[1:] {
			if !v.Enemy || v.Encounter != kind || v.Group >= 0 || !w.Passable(v.Pos, v) || v.Pos.Sub(u.Pos).Len() < 130 {
				t.Fatalf("bad deployment for encounter %d at %v", kind, v.Pos)
			}
		}
		first := w.Units[1]
		switch kind {
		case hedgeAmbush:
			bank := false
			for o := range w.Near(first.Pos, first.Pos, 6) {
				if o.Kind == Hedge && o.HP > 0 && o.Vec.Sub(first.Pos).Len() < 6 {
					bank = true
				}
			}
			if !bank || first.Role != "PSK" || first.Reported {
				t.Fatal("missing concealed rocket team")
			}
		case hiddenGun, tankAmbush:
			if _, wall := w.obstacle(first.Pos, ahead.Sub(first.Pos).Unit(), ahead.Sub(first.Pos).Len()); wall != nil {
				t.Fatal("ambush has no firing lane")
			}
		case withdrawal, vehicleColumn:
			if len(w.Units) < 3 {
				t.Fatal("incomplete formation")
			}
			positions := make([]Vec, len(w.Units))
			for i, v := range w.Units {
				positions[i] = v.Pos
			}
			for range 3 * 60 {
				w.Step(Input{})
			}
			for i, v := range w.Units[1:] {
				before := positions[i+1].Sub(u.Pos).Len()
				after := v.Pos.Sub(u.Pos).Len()
				if kind == withdrawal && after <= before || kind == vehicleColumn && (after >= before || !w.Road(v.Pos)) {
					t.Fatalf("%s moved from %.1f to %.1f m", v.Role, before, after)
				}
			}
		}
	}
}

func TestRoadClosures(t *testing.T) {
	for _, kind := range []encounterKind{roadblock, bombCrater} {
		w := travelWorld(t)
		u := w.Player()
		u.Type, u.Role = Jeep, ""
		goal := Normandy.Places["BRETTEVILLE"]
		if !w.Order(0, goal) {
			t.Fatal("missing order")
		}
		original := slices.Clone(u.Path)
		at := w.travelAhead(u, Forward(u.Yaw), 240)
		if !w.encounter(kind, u.Pos, at) {
			t.Fatalf("no closure at %v", at)
		}
		o := &w.Objects[0]
		if w.Passable(o.Vec, u) || w.Passable(o.Vec, &Unit{Type: Stuart, Role: "AC"}) || u.Goal != goal || slices.Equal(u.Path, original) {
			t.Fatal("closure did not block traffic and divert existing orders")
		}
		for _, path := range [][]Vec{u.Path, w.path(u, goal)} {
			if len(path) == 0 || path[len(path)-1] != goal {
				t.Fatal("lost destination")
			}
			prev := u.Pos
			for _, p := range path {
				if !w.clearLine(u, prev, p) {
					t.Fatalf("path still blocked from %v to %v", prev, p)
				}
				prev = p
			}
		}
		// Fire a zero-dispersion shell at the base of the obstruction.
		u.Type = Sherman
		d := o.Vec.Sub(u.Pos)
		gun := u.Gun()
		gun.Spread = 0
		w.shoot(u, gun, Sight{d.Heading(), math.Atan2(.3-u.EyeHeight(Main), d.Len())}, u.EyeHeight(Main), false)
		for range 60 {
			w.advanceShots()
		}
		if w.Passable(o.Vec, &Unit{Type: Jeep}) != (kind == roadblock) {
			t.Fatal("only the barricade should be destructible")
		}
	}
}

func TestLongRangeAmbush(t *testing.T) {
	for _, role := range []string{"PAK", "PANTHER"} {
		w := travelWorld(t)
		// The driver under fire is not the active player.
		driver := w.Player()
		w.spawn(Sherman, driver.Pos.X-1500, driver.Pos.Z, false)
		w.Battle.Count, w.Active = 2, 1
		kind := hiddenGun
		if role == "PANTHER" {
			kind = tankAmbush
		}
		gun := w.encounterUnit(kind, role, driver.Pos.Add(V(810, 0)), driver.Pos)
		if gun == nil || !w.Visible(gun, driver) || w.Visible(driver, gun) {
			t.Fatalf("expected concealed %s at 810 m", role)
		}
		w.Battle.Smoke = driver.Pos.Add(V(400, 0))
		w.Battle.SmokeUntil = 360
		for range 330 {
			w.Step(Input{})
		}
		if gun.Reported || len(w.Shots) != 0 {
			t.Fatal("ambusher fired through smoke")
		}
		w.Battle.Fast = 16
		driver.Speed = w.speedLimit(driver)
		driver.Goal = driver.Pos.Add(V(0, 90))
		driver.Path = []Vec{driver.Goal}
		driver.Yaw = driver.Goal.Sub(driver.Pos).Heading()
		w.seed = 1234
		for range 5 * 60 {
			w.Step(Input{})
		}
		if !gun.Reported || w.TimeScale() != 1 || driver.HP == driver.Spec().MaxHP {
			t.Fatalf("%s failed to engage moving crew at range, HP %d, reported %v", role, driver.HP, gun.Reported)
		}
	}
}

func TestTravelPlatoon(t *testing.T) {
	w := travelWorld(t)
	lead := w.Player()
	dir := Forward(lead.Yaw)
	for i := 1; i <= 2; i++ {
		p := lead.Pos.Sub(dir.Mul(float64(i) * 12))
		w.spawn(Sherman, p.X, p.Z, false)
		w.Battle.Count++
	}
	w.travelStep()
	w.Battle.Travel.Remaining = 120
	for range 30 {
		for _, u := range w.Units {
			u.Pos = u.Pos.Add(dir.Mul(2))
		}
		w.travelStep()
	}
	if d := w.Battle.Travel.Remaining; d < 59.99 || d > 60.01 {
		t.Fatalf("three crews should cover 60 m together, %.2f remaining", d)
	}
	// A driver sent ahead can encounter opposition while the player waits.
	w.Units[1].Pos = lead.Pos.Add(dir.Mul(140))
	w.travelStep()
	w.Battle.Travel.Remaining = 1
	w.Units[1].Pos = w.Units[1].Pos.Add(dir.Mul(2))
	w.travelStep()
	if w.Battle.Travel.Count != 1 {
		t.Fatal("only the active vehicle triggered encounters")
	}
}
