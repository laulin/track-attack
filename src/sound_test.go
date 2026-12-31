package main

import (
	"testing"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestMachineGunReloadDuration(t *testing.T) {
	data := recording("belt")
	wave := rl.LoadWaveFromMemory(".wav", data, int32(len(data)))
	defer rl.UnloadWave(wave)
	if wave.Channels != 2 || wave.SampleRate != 24000 || wave.FrameCount != 77760 {
		t.Fatal("expected the full stereo reload recording")
	}
	w := sim.Mission(0, 1)
	belt := &w.Player().Belts[sim.Mounted]
	belt.Used = 1
	w.ReloadMG(sim.Mounted)
	duration := float64(wave.FrameCount) / float64(wave.SampleRate)
	if !w.Cues.Belt || belt.Wait != duration {
		t.Fatalf("reload takes %g s, recording lasts %g s", belt.Wait, duration)
	}
}

func TestWeaponReports(t *testing.T) {
	jeep := &sim.Unit{Type: sim.Jeep}
	squad := &sim.Unit{Type: sim.Jeep, Role: "INF", Enemy: true}
	carrier := &sim.Unit{Type: sim.HalfTrack, Role: "M21"}
	team := &sim.Unit{Type: sim.Jeep, Role: "MORT", Enemy: true}
	battery := &sim.Unit{Type: sim.PanzerIV, Role: "WESPE", Enemy: true}
	for _, tc := range []struct {
		event sim.Event
		want  string
	}{
		{sim.Event{Weapon: sim.Heavy}, "heavy"},
		{sim.Event{Weapon: sim.QuadHeavy}, "heavy"},
		{sim.Event{Weapon: sim.Light}, "m1919"},
		{sim.Event{Shooter: jeep, Weapon: jeep.Gun()}, "m1919"},
		{sim.Event{Shooter: squad, Weapon: squad.Gun()}, "light"},
		{sim.Event{Shooter: carrier, Weapon: carrier.Gun(), Heavy: true}, "mortar"},
		{sim.Event{Shooter: team, Weapon: team.Gun(), Heavy: true}, "mortar"},
		{sim.Event{Shooter: battery, Weapon: team.Gun(), Heavy: true}, "howitzer_105"},
		{sim.Event{Weapon: team.Gun(), Impact: true, Heavy: true, Blast: true}, "explosion"},
		{sim.Event{Mode: sim.Mortars, Artillery: true, Heavy: true, Blast: true}, "artillery"},
		{sim.Event{Weapon: sim.Guns[sim.Pillbox], Impact: true}, "soil"},
	} {
		var got []string
		playReport(tc.event, 1, func(name string, _, _ float64) {
			got = append(got, name)
		})
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("%s: got %v, want %s", tc.event.Weapon.Name, got, tc.want)
		}
		if pools[tc.want] == 0 || len(recording(tc.want)) == 0 {
			t.Errorf("missing sound %s", tc.want)
		}
	}
}

func TestMG42BurstPitch(t *testing.T) {
	nest := &sim.Unit{Type: sim.Pillbox, Role: "MG", Enemy: true}
	event := sim.Event{Shooter: nest, Weapon: nest.Gun(), From: sim.V(-50, 25)}
	heard := map[string]bool{}
	for tick := 0; tick < 192; tick += 64 {
		playReport(event, tick, func(name string, _, pitch float64) {
			if pitch != 1 {
				t.Errorf("%s: pitch %g changes the burst cadence", name, pitch)
			}
			heard[name] = true
		})
	}
	for _, name := range []string{"mg42_7", "mg42_10", "mg42_13"} {
		if !heard[name] || pools[name] == 0 || len(recording(name)) == 0 {
			t.Errorf("missing burst %s", name)
		}
	}
}

func TestShellImpactEffects(t *testing.T) {
	w := sim.Village()
	for _, blast := range []bool{false, true} {
		e := sim.Event{Weapon: sim.Guns[sim.Sherman], Impact: true, Heavy: true, Metal: true, Blast: blast, To: sim.V(0, -50), EndY: 1.5}
		var reports []string
		playImpact(e, func(name string, _, _ float64) { reports = append(reports, name) })
		var f effects
		w.Events = []sim.Event{e}
		f.update(w, 0)
		if blast {
			if len(reports) != 1 || reports[0] != "explosion" || len(f.blasts) != 1 || len(f.flashes) != 0 {
				t.Fatal("HE must detonate on armor")
			}
		} else {
			sparks := 0
			for _, v := range f.particles {
				if v.spark {
					sparks++
				}
			}
			if len(reports) != 1 || reports[0] != "shell" || len(f.blasts) != 0 || len(f.flashes) != 1 || sparks == 0 {
				t.Fatal("AP must produce a sharp metal strike and sparks")
			}
		}
	}
}

func TestAmmoSelectorClick(t *testing.T) {
	if pools["selector"] == 0 || len(recording("selector")) == 0 {
		t.Fatal("missing ammunition selector sound")
	}
	g := game{w: sim.Mission(0, 1)}
	check := func(want bool) {
		t.Helper()
		if g.w.Cues.Selector != want {
			t.Fatalf("selector click for %s: got %v, want %v", g.w.Player().Label(), g.w.Cues.Selector, want)
		}
		g.w.ClearEvents()
		if g.w.Cues.Selector {
			t.Fatal("selector click repeated on the next frame")
		}
	}
	// AP, HE, smoke, coax, back to AP.
	for range 4 {
		g.cycleWeapon()
		check(true)
	}
	u := g.w.Player()
	// The AVRE can switch between its HE-only gun and the coax.
	u.Role = "AVRE"
	for range 2 {
		g.cycleWeapon()
		check(true)
	}
	// The M21 only fires HE through its sight, but can change the
	// area-fire payload on the map.
	u.Type, u.Role = sim.HalfTrack, "M21"
	g.cycleWeapon()
	check(false)
	g.w.ToggleAreaRound()
	check(true)
	u.Type, u.Role = sim.Jeep, ""
	g.cycleWeapon()
	check(false)
}

func TestHatchSounds(t *testing.T) {
	g := game{w: sim.Mission(0, 1), sc: &scene{}}
	u := g.w.Player()
	g.reset(u)
	check := func(want string) {
		t.Helper()
		got := g.switchPost()
		if got != want {
			t.Fatalf("%s: got %q, want %q", u.Label(), got, want)
		}
		if got != "" && (pools[got] == 0 || len(recording(got)) == 0) {
			t.Fatalf("missing sound %s", got)
		}
	}
	check("hatch_open")
	g.sc.transition.advance(.2)
	check("hatch_close")
	g.sc.transition.advance(1)

	// Changing posts from binoculars only opens the hatch from inside.
	g.post(u, sim.Glasses)
	check("hatch_open")
	g.sc.transition.advance(1)
	g.post(u, sim.Glasses)
	check("")

	for _, chassis := range []sim.Vehicle{sim.Jeep, sim.HalfTrack} {
		u.Type = chassis
		g.reset(u)
		g.sc.transition.advance(1)
		check("")
		g.sc.transition.advance(1)
		check("")
	}
}
