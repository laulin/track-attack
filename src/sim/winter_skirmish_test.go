package sim

import (
	"slices"
	"testing"
)

func TestWinterSkirmish(t *testing.T) {
	for seed := range 36 {
		c := DefaultWinterSkirmish(uint64(seed))
		c.Kind = SkirmishKinds[seed%3]
		c.Weather = c.WeatherChoices()[seed%4]
		c.Hour = seed % 24
		c.Objectives = 3 + seed/3%3
		w := NewSkirmish(c, seed/9%3)
		if w == nil || !w.Winter() || !w.Atlas().Generated || w.Hour() != float64(c.Hour) || w.Battle.WinterMission != 0 {
			t.Fatalf("seed %d: winter skirmish setup", seed)
		}
		lo, hi := w.Atlas().Bounds()
		if hi.Sub(lo) != V(5000, 5000) || len(w.Atlas().Zones) == 0 || w.Atlas().Sector(lo) != "A10" {
			t.Fatalf("seed %d: unexpected map", seed)
		}
		if !slices.Contains(w.CampVehicles(), "M24") || w.Units[2].Role != "M24" || slices.Contains(w.Batteries(), Naval) {
			t.Fatal("winter loadout")
		}
		weather := w.Weather()
		if weather.Rain != 0 || weather.Storm != 0 || weather.Temperature >= 0 || (weather.Snow > 0) != (c.Weather == Snow || c.Weather == Blizzard) || w.Visibility() <= 0 {
			t.Fatal(seed, "weather", weather)
		}
		for _, u := range w.Units {
			if !w.Passable(u.Pos, u) {
				t.Errorf("seed %d: blocked %s %v", seed, u.Label(), u.Pos)
			}
		}
		for i := range w.Battle.Done {
			if len(w.roadRoute(w.Player(), w.goal(i))) == 0 {
				t.Errorf("seed %d: no road to %d", seed, i)
			}
			w.Perimeter(i)
		}
		for range 60 {
			w.Step(Input{Gas: 1})
		}
		if w.Dispatch() == "" || w.Lost || w.Won {
			t.Fatal(seed, "skirmish rules")
		}
		data, err := w.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		resumed, err := Restore(data)
		if err != nil {
			t.Fatal(seed, err)
		}
		for _, copy := range []*World{resumed, w.Restart()} {
			if !copy.Winter() || !slices.Equal(copy.Atlas().Roads, w.Atlas().Roads) || copy.Battle.Skirmish.Weather != c.Weather || copy.Target() != w.Target() {
				t.Fatal(seed, "skirmish changed after reload")
			}
		}
	}
}

func TestSkirmishSettingsByTheater(t *testing.T) {
	c := DefaultWinterSkirmish(14)
	c.Weather = Rain
	if c.valid() {
		t.Fatal("rain available in winter")
	}
	c = DefaultSkirmish(14)
	c.Weather = Snow
	if c.valid() {
		t.Fatal("snow available in Normandy")
	}
	c.Weather = Clear
	c.Vehicles[0] = "M24"
	if c.valid() {
		t.Fatal("winter roster in Normandy")
	}
}
