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

func TestThunderByDistance(t *testing.T) {
	var mix weatherAudio
	tick := 100
	for _, tc := range []struct {
		delay int
		want  string
	}{
		{90, "thunder_clap"}, {190, "thunder_roll"}, {300, "thunder_distant"},
		{90, "thunder_strike"}, {190, "thunder_peals"}, {300, "thunder_gentle"},
		{90, "thunder_clap"},
	} {
		bolt := sim.Lightning{Tick: tick, ThunderTick: tick + tc.delay}
		if mix.thunder(bolt.ThunderTick-1, bolt) != "" {
			t.Fatal("thunder preceded the sound wave")
		}
		// Frames can skip the precise tick of arrival.
		got := mix.thunder(bolt.ThunderTick+1, bolt)
		if got != tc.want || pools[got] == 0 || len(recording(got)) == 0 {
			t.Fatalf("delay %d: got %q, want %q", tc.delay, got, tc.want)
		}
		if mix.thunder(bolt.ThunderTick+2, bolt) != "" {
			t.Fatal("repeated thunder for the same strike")
		}
		tick += 1020
	}
}
