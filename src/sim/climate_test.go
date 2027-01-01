package sim

import (
	"math"
	"testing"
)

func TestSkirmishDayNightCycle(t *testing.T) {
	for _, config := range []SkirmishConfig{DefaultSkirmish(1), DefaultWinterSkirmish(1)} {
		config.Hour = 5
		w := NewSkirmish(config, 1)
		for _, tc := range []struct {
			seconds int
			hour    float64
			night   bool
		}{
			{0, 5, true},
			{1, 5 + 1./60, true},
			{276, 9.6, false},
			{19 * 60, 0, true},
			{24 * 60, 5, true},
		} {
			w.Tick = tc.seconds * 60
			if math.Abs(w.Hour()-tc.hour) > 1e-9 || w.Night() != tc.night {
				t.Fatalf("winter=%t after %ds: hour=%v night=%t", config.Winter, tc.seconds, w.Hour(), w.Night())
			}
		}
	}
}

func TestClearSkirmishFronts(t *testing.T) {
	var dry, stormy bool
	for seed := range 64 {
		config := DefaultSkirmish(uint64(seed))
		w := World{Battle: &Battle{Skirmish: &config}}
		c := w.climate()
		previous := c.sample(0, w.Hour())
		rained := false
		for m := 1.; m <= 60; m++ {
			a := c.sample(m, w.hourAt(m))
			if m <= 25 && (a.Rain > 0 || a.Storm > 0) {
				t.Fatalf("seed %d: clear start turned wet after %.0f minutes", seed, m)
			}
			if a.Rain > .05 && previous.Cloud < .5 || a.Storm >= .5 && previous.Rain < .5 {
				t.Fatalf("seed %d: missing cloud or rain buildup at minute %.0f", seed, m)
			}
			if math.Abs(a.Rain-previous.Rain) > .25 || math.Abs(a.Storm-previous.Storm) > .4 {
				t.Fatalf("seed %d: abrupt front at minute %.0f", seed, m)
			}
			previous = a
			rained = rained || a.Rain > .05
			stormy = stormy || a.Storm >= .5
		}
		dry = dry || !rained
	}
	if !dry || !stormy {
		t.Fatal("expected both dry hours and passing storms across maps")
	}
}

func TestSkirmishOpeningWeather(t *testing.T) {
	for _, preset := range SkirmishWeather {
		c := DefaultSkirmish(18)
		c.Hour, c.Weather = 6, preset
		w := World{Battle: &Battle{Skirmish: &c}}
		for w.Tick = 0; w.Tick <= 10*minute; w.Tick += minute / 2 {
			a := w.Weather()
			if (a.Rain > .05) != (preset == Rain || preset == Storm) ||
				(a.Storm >= .5) != (preset == Storm) || (a.Fog >= .4) != (preset == Fog) {
				t.Fatalf("%s changed at tick %d: %+v", preset, w.Tick, a)
			}
		}
	}
}

func TestNormandyWeather(t *testing.T) {
	for n := 1; n <= len(Normandy.Missions); n++ {
		w := World{Battle: &Battle{Number: n}}
		for w.Tick = 0; w.Tick <= 5*minute; w.Tick += minute / 2 {
			a := w.Weather()
			if (a.Rain > .05) != (n == 19 || n == 20) || a.Storm >= .5 {
				t.Fatalf("M%02d: unexpected opening weather at tick %d: %+v", n, w.Tick, a)
			}
		}
	}

	w := Deploy(26, 1, Single, 0, nil)
	w.Tick = 22 * minute
	if a := w.Weather(); a.Cloud < .7 || a.Rain == 0 || a.Storm >= .5 {
		t.Fatal("expected rain ahead of the Goodwood storm", a)
	}
	w.Tick = 25*minute + 7
	storm := w.Weather()
	if storm.Storm < .5 || storm.Wetness == 0 || reloadOperation(t, w).Weather() != storm {
		t.Fatal("expected a reproducible storm and wet ground at Goodwood", storm)
	}
}
