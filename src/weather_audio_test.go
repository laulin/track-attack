package main

import (
	"testing"
	"trackattack/src/sim"
)

func TestWaterMix(t *testing.T) {
	for n := 1; n <= sim.LastLanding; n++ {
		w := sim.Deploy(n, 1, sim.Single, 0, nil)
		surf, _ := waterMix(w, w.Player().Pos, false)
		inside, _ := waterMix(w, w.Player().Pos, true)
		if inside <= 0 || inside >= surf {
			t.Fatalf("M%02d missing surf or cabin attenuation", n)
		}
	}
	w := sim.Deploy(1, 1, sim.Single, 0, nil)
	// The stretch between the two headlands is horizontal here.
	loud, _ := waterMix(w, sim.V(6500, 690), false)
	quieter, _ := waterMix(w, sim.V(6500, 890), false)
	silent, _ := waterMix(w, sim.V(6500, 1100), false)
	if loud <= quieter || quieter <= 0 || silent != 0 {
		t.Fatalf("surf levels %g, %g, %g", loud, quieter, silent)
	}
	w = sim.Village()
	sea, bridge := waterMix(w, sim.V(0, sim.River), false)
	_, bank := waterMix(w, sim.V(0, sim.River+10), false)
	_, field := waterMix(w, sim.V(0, sim.River+65), false)
	_, far := waterMix(w, sim.V(0, sim.River-120), false)
	if sea != 0 || bridge != bank || bank <= field || field <= 0 || far != 0 {
		t.Fatalf("training water mix %g, %g, %g, %g, %g", sea, bridge, bank, field, far)
	}
}
