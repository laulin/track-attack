package main

import (
	"testing"
	"trackattack/src/sim"
)

func TestCatalogueAudio(t *testing.T) {
	for side, cards := range catalogue {
		for _, card := range cards {
			if card.kind == fighter || card.kind == barge {
				continue // These use their own flight and landing paths.
			}
			u := &sim.Unit{Type: card.kind, Role: card.role, Enemy: side == 1}
			id := engineFamily(u)
			if (id == silentMotor) != (card.kind == sim.Pillbox) {
				t.Errorf("%s: unexpected motor %d", card.name, id)
			}
			if id != silentMotor {
				idle, low := engineMix(u, 0, false)
				u.Speed = -u.Spec().Road
				gain, high := engineMix(u, 0, false)
				u.Engine = true
				damaged, rough := engineMix(u, 0, false)
				if !(idle > 0 && gain > idle && high > low && damaged < gain && rough < high) {
					t.Errorf("%s: engine does not respond to speed or damage", card.name)
				}
			}
			gun := u.Gun()
			if gun.Penetration() > 0 && gun != sim.Petard && cannonReport(sim.Event{Shooter: u, Weapon: gun}) == "cannon" {
				t.Errorf("%s: no dedicated report for %s", card.name, gun.Name)
			}
		}
	}
	for _, p := range motorProfiles {
		if len(recording("engine_"+p.clip)) == 0 {
			t.Errorf("missing loop for %s", p.clip)
		}
	}
}

func TestVehicleReports(t *testing.T) {
	mortar := (&sim.Unit{Type: sim.Jeep, Role: "MORT"}).Gun()
	for _, tc := range []struct {
		kind  sim.Vehicle
		role  string
		motor motorID
		clip  string
	}{
		{sim.Sherman, "", radial, "gun_75"},
		{sim.Sherman, "M4A1", radial, "gun_76"},
		{sim.Sherman, "M4A2", twinDiesel, "gun_76"},
		{sim.Sherman, "JUMBO", fordV8, "gun_75"},
		{sim.Sherman, "FIREFLY", multibank, "gun_17pdr"},
		{sim.Sherman, "ACHILLES", twinDiesel, "gun_17pdr"},
		{sim.Sherman, "M36", fordV8, "gun_90"},
		{sim.Sherman, "M105", radial, "howitzer_105"},
		{sim.Sherman, "AVRE", bedford, "cannon"},
		{sim.Stuart, "", twinCadillac, "gun_37"},
		{sim.Stuart, "M8", twinCadillac, "howitzer_75"},
		{sim.Stuart, "M24", twinCadillac, "gun_75"},
		{sim.PanzerII, "", maybachSix, "gun_20"},
		{sim.PanzerIV, "PZ4", maybach120, "gun_75_long"},
		{sim.PanzerIV, "WESPE", maybachSix, "howitzer_105"},
		{sim.PanzerIV, "GRILLE", praga, "howitzer_150"},
		{sim.PanzerIV, "HUMMEL", maybach120, "howitzer_150"},
		{sim.Tiger, "PANTHER", maybach230, "gun_75_panther"},
		{sim.Tiger, "TIGER", maybach230, "gun_88"},
		{sim.Tiger, "JPANTHER", maybach230, "gun_88_long"},
		{sim.Pillbox, "AT6", silentMotor, "gun_57"},
		{sim.HalfTrack, "M21", whiteSix, "mortar"},
		{sim.Jeep, "MORT", silentMotor, "mortar"},
	} {
		u := &sim.Unit{Type: tc.kind, Role: tc.role}
		if id := engineFamily(u); id != tc.motor {
			t.Errorf("%s: motor %d, want %d", u.Label(), id, tc.motor)
		}
		e := sim.Event{Shooter: u, Weapon: u.Gun(), Heavy: true}
		switch tc.role {
		case "WESPE", "HUMMEL", "GRILLE":
			e.Weapon = mortar
		}
		var got string
		playReport(e, 42, func(name string, _, _ float64) { got += name })
		if got != tc.clip || pools[got] == 0 || len(recording(got)) == 0 {
			t.Errorf("%s: report %q, want %q", u.Label(), got, tc.clip)
		}
	}
}

func TestMotorTargets(t *testing.T) {
	player := &sim.Unit{Type: sim.Sherman, HP: 100}
	w := &sim.World{Units: []*sim.Unit{
		player,
		{Type: sim.Tiger, Enemy: true, HP: 100, Pos: sim.V(18, 0)},
		{Type: sim.Truck, Moving: true, March: sim.V(4, 0), HP: 10, Pos: sim.V(-20, 0)},
		{Type: sim.Sherman, Role: "M4A2", HP: 0},
		{Type: sim.Stuart, HP: 5, Arrival: 10},
		{Type: sim.Jeep, HP: 5, Escaped: true},
		{Type: sim.Jeep, HP: 5, Role: "INF"},
		{Type: sim.HalfTrack, HP: 5, Pos: sim.V(60, 0)},
	}}
	m := motorTargets(w, optics{})
	if m[radial].gain <= m[maybach230].gain || m[maybach230].pan <= 0 || m[truckSix].pan >= 0 || m[truckSix].pitch <= 1 {
		t.Fatal("expected a local idle, a tank to the right and a moving truck to the left")
	}
	for _, id := range []motorID{twinDiesel, twinCadillac, willys, whiteSix, trackLinks} {
		if m[id].gain != 0 {
			t.Errorf("unexpected %s", motorProfiles[id].clip)
		}
	}
	player.Landing = true
	player.Craft = &sim.LandingCraft{}
	player.Speed = sim.SailingSpeed
	m = motorTargets(w, optics{})
	if m[marine].gain <= 0 || m[trackLinks].gain != 0 || m[radial].gain != 0 {
		t.Fatal("the craft propels the tank at sea")
	}
	player.Craft.Beached = true
	w.Recovery = sim.Recovery{Phase: sim.OnSite, Pos: sim.V(5, 0)}
	m = motorTargets(w, optics{})
	if m[marine].gain != 0 || m[trackLinks].gain <= 0 || m[radial].gain <= 0 || m[whiteSix].gain <= 0 {
		t.Fatal("expected a tank driving off the ramp and a parked recovery half-track")
	}
}
