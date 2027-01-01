package main

import (
	"math"
	"testing"
	"trackattack/src/sim"
)

func TestSpatterWithoutDamage(t *testing.T) {
	for _, test := range []struct {
		name  string
		slope float64
		metal bool
	}{
		{"ground short of the hull", -.16, false},
		{"bullet stopped by armor", 0, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := sim.Mission(0, 1)
			u := w.Player()
			hp := u.HP
			var o optics
			o.reset(u)
			forward := sim.Forward(u.Yaw)
			w.Shots = append(w.Shots, sim.Projectile{
				From: u.Pos.Add(forward.Mul(12)), Dir: forward.Mul(-1), Height: 1.2, Slope: test.slope,
				Enemy: true, MG: true, Gun: sim.Light, Damage: sim.Light.Damage, Speed: 870, Limit: 100,
			})
			w.Step(sim.Input{})
			var s scene
			s.updateEffects(w, o, sim.DT)
			if u.HP != hp || len(s.glass.spatter.marks) == 0 {
				t.Fatalf("HP %d -> %d, events %+v", hp, u.HP, w.Events)
			}
			for _, m := range s.glass.spatter.marks {
				if m.kind != driverLens || (m.metal != 0) != test.metal {
					t.Fatalf("incorrect material or lens: %+v", m)
				}
			}
		})
	}
}

func TestSpatterCoverAndRange(t *testing.T) {
	w := sim.Mission(0, 1)
	u := w.Player()
	p := u.Pos.Add(sim.V(0, -6))
	var d lensSpatter
	for _, e := range []sim.Event{
		{To: p, Heavy: true}, // Muzzle flash
		{To: p, Impact: true, Water: true},
		{To: p, Impact: true, Phosphorus: true},
		{To: p, Impact: true, Soft: true},
		{To: u.Pos.Add(sim.V(0, -50)), Blast: true, Artillery: true},
		{To: u.Pos, Impact: true, EndY: 50},
	} {
		d.impact(w, e, gunLens, 0, 0)
	}
	if len(d.marks) != 0 {
		t.Fatal("unrelated effects dirtied the glass")
	}
	w.Objects = append(w.Objects, sim.Object{Kind: sim.House, HP: 100, Rect: sim.Rect{Vec: u.Pos.Add(sim.V(0, -4)), W: 5, D: 2}})
	d.impact(w, sim.Event{Impact: true, To: p, Heavy: true}, gunLens, 0, 0)
	if len(d.marks) != 0 {
		t.Fatal("debris crossed a wall")
	}
	d.impact(w, sim.Event{Impact: true, To: u.Pos.Add(sim.V(0, -3)), Heavy: true}, gunLens, 0, 0)
	if len(d.marks) == 0 {
		t.Fatal("no spatter from the near face of a wall")
	}
}

func TestSpatterUnderFire(t *testing.T) {
	w := sim.Mission(0, 1)
	u := w.Player()
	var o optics
	o.reset(u)
	var s scene
	d := &s.glass.spatter
	e := sim.Event{To: u.Pos.Add(sim.V(4, 0)), Impact: true, Heavy: true}
	w.Events = []sim.Event{e}
	s.observing = true
	s.updateEffects(w, o, 0)
	if len(d.marks) != 0 {
		t.Fatal("observer inherited dust")
	}
	s.observing = false
	for _, kind := range []int{driverLens, gunLens, commanderGoggles, binocularLens} {
		switch kind {
		case gunLens:
			o.gunner = true
		case commanderGoggles:
			o.post(u, sim.Mounted)
		case binocularLens:
			o.post(u, sim.Glasses)
		}
		s.updateEffects(w, o, 0)
		if len(d.marks) == 0 || d.marks[len(d.marks)-1].kind != kind {
			t.Fatal("missing spatter on station", kind)
		}
	}
	for range 30 {
		w.Tick++
		s.updateEffects(w, o, sim.DT)
	}
	if len(d.marks) != maxFlecks {
		t.Fatal("unexpected mark count", len(d.marks))
	}
	var horizontal float64
	for _, m := range d.marks {
		horizontal += m.x
		if math.Hypot(m.x, m.y) < .31 {
			t.Fatal("clump deposited on sight line", m)
		}
	}
	if horizontal <= 0 {
		t.Fatal("spray came from the wrong side")
	}
	w.ClearEvents()
	w.Tick += 480
	s.updateEffects(w, o, 0)
	if len(d.marks) != 0 {
		t.Fatal("old spatter did not clear")
	}
	w.Events = []sim.Event{e}
	s.updateEffects(w, o, 0)
	w.ClearEvents()
	w.Active = 1
	s.updateEffects(w, o, 0)
	if len(d.marks) != 0 {
		t.Fatal("spatter followed the player to another vehicle")
	}
}
