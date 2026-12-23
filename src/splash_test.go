package main

import (
	"testing"
	"trackattack/src/sim"
)

func TestSplashEffects(t *testing.T) {
	w := sim.Village()
	var f effects
	for _, tc := range []struct {
		gun  sim.Weapon
		clip string
	}{{sim.Light, "splash"}, {sim.Heavy, "splash"}, {sim.Guns[sim.Sherman], "plume"}} {
		heavy := tc.clip == "plume"
		e := sim.Event{Impact: true, Water: true, To: sim.V(25, sim.River), Weapon: tc.gun, Heavy: heavy, Blast: heavy}
		w.Events = append(w.Events, e)
		got := ""
		playImpact(e, func(name string, gain, pitch float64) {
			if name == "soil" {
				t.Error("soil sound on water")
			}
			if name != "explosion" {
				got = name
			}
		})
		if got != tc.clip {
			t.Errorf("%s: got %q, want %q", tc.gun.Name, got, tc.clip)
		}
	}
	f.update(w, 0)
	if len(f.splashes) != 3 || len(f.flashes)+len(f.blasts)+len(f.scars)+len(f.particles) != 0 {
		t.Fatal("expected only water effects")
	}
	if f.splashes[0].power >= f.splashes[1].power || f.splashes[1].power >= f.splashes[2].power {
		t.Fatal("splash size should increase with calibre")
	}
	w.ClearEvents()
	f.update(w, 1.2)
	if len(f.splashes) != 1 {
		t.Fatal("only the shell splash should remain")
	}
	f.update(w, 2)
	if len(f.splashes) != 0 {
		t.Fatal("water effect did not expire")
	}
}
