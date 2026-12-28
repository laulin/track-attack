package main

import (
	"testing"
	"trackattack/src/sim"
)

func TestPhosphorusBurst(t *testing.T) {
	w := sim.Village()
	e := sim.Event{Weapon: sim.Guns[sim.Sherman], Impact: true, Heavy: true, Phosphorus: true,
		To: sim.V(30, -85), EndY: 1.5, Metal: true}
	w.Events = []sim.Event{e}
	var f effects
	f.update(w, 0)
	w.ClearEvents()
	if len(f.phosphorus) != 1 || len(f.blasts)+len(f.scars)+len(f.particles)+len(f.flashes) > 0 {
		t.Fatal("smoke impact produced the wrong effect")
	}
	if v := f.phosphorus[0]; v.at.x != e.To.X || v.at.z != e.To.Z || v.at.y < e.EndY {
		t.Fatal("burst did not start at the strike point")
	}
	if f.lighting(e.To)[3] <= 0 {
		t.Fatal("missing initial flash")
	}
	f.update(w, .4)
	f.phosphorusBurst(f.phosphorus[0])
	if len(f.embers) < 20 || len(f.haze) < 50 {
		t.Fatal("missing burning fragments or smoke trails")
	}
	f.haze, f.embers = f.haze[:0], f.embers[:0]
	f.update(w, 1.65)
	f.phosphorusBurst(f.phosphorus[0])
	if len(f.embers) > 0 || len(f.haze) == 0 {
		t.Fatal("the smoke must linger after the bright tips fade")
	}
	f.update(w, phosphorusLife)
	if len(f.phosphorus) != 0 {
		t.Fatal("burst did not expire")
	}
}

func TestPhosphorusScreen(t *testing.T) {
	center := sim.V(0, -50)
	var f effects
	f.phosphorus = []eruption{{at: p(0, 0, -50)}}
	f.smokeScreen(center, 45*60)
	if len(f.haze) > 0 {
		t.Fatal("screen hides the initial burst")
	}
	f.phosphorus = nil
	f.smokeScreen(center, 40*60)
	if len(f.haze) == 0 {
		t.Fatal("existing screen invisible after loading a game")
	}
	f.haze = f.haze[:0]
	f.smokeScreen(center, 0)
	if len(f.haze) > 0 {
		t.Fatal("screen did not fade out")
	}
}
