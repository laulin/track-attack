package sim

import "testing"

func TestArdennesWeatherFront(t *testing.T) {
	w := DeployArdennes(31, 1, nil)
	snow, sight := w.Weather(), w.Visibility()
	if snow.Snow <= 0 || snow.Blizzard != 0 || w.AircraftReady() {
		t.Fatal("expected snowfall at Lutrebois", snow)
	}
	target := w.Player().Pos.Add(V(60, 0))
	if w.CallFire(0, target, Strafe) {
		t.Fatal("aircraft accepted a call in snow")
	}

	w.Tick = 3 * minute
	if a := w.Weather(); a.Blizzard != 0 || a.Snow <= 0 || w.Visibility() != sight {
		t.Fatal("opening snow changed too soon", a)
	}
	if w.CallFire(0, target, Strafe) || w.Salvos(Strafe) != airLoad[Strafe] {
		t.Fatal("a grounded aircraft spent ammunition")
	}

	w.Tick = 12 * minute
	clear := w.Weather()
	if clear.Snow != 0 || clear.Cloud >= .2 || clear.Fog != 0 || w.Visibility() <= sight {
		t.Fatal("expected clear skies and improved visibility", clear, w.Visibility())
	}
	if !w.AircraftReady() || !w.CallFire(0, target, Strafe) || w.Flight == nil {
		t.Fatal("aircraft could not attack in a clearing", w.Message)
	}
}

func TestArdennesBlizzard(t *testing.T) {
	w := DeployArdennes(25, 1, nil)
	snow, sight := w.Weather(), w.Visibility()
	w.Tick = 40 * minute
	storm := w.Weather()
	if storm.Blizzard != 1 || storm.Snow <= snow.Snow || w.Visibility() >= sight || storm.Rain != 0 || storm.Storm != 0 {
		t.Fatal("expected a snowstorm with reduced visibility", storm, w.Visibility())
	}
	w = reloadOperation(t, w)
	if w.Weather() != storm {
		t.Fatal("storm or drifting snow changed on reload")
	}
}

func TestNovilleFogLifts(t *testing.T) {
	w := ArdennesMission(22, 1)
	fog, sight := w.Weather().Fog, w.Visibility()
	for w.Tick = minute; w.Tick <= 12*minute; w.Tick += minute {
		a, visible := w.Weather(), w.Visibility()
		if a.Fog > fog || visible < sight || visible-sight > 200 {
			t.Fatalf("abrupt change in morning fog at minute %d", w.Tick/minute)
		}
		fog, sight = a.Fog, visible
	}
	if sight < 1200 || fog >= .4 {
		t.Fatal("morning fog did not lift", sight, fog)
	}
}

func TestArdennesFlyingConditions(t *testing.T) {
	for n := 1; n < len(winterPlans); n++ {
		w := ArdennesMission(n, 1)
		ready := false
		for w.Tick = 0; w.Tick <= 12*minute; w.Tick += 15 * 60 {
			a := w.Weather()
			if a.Snow < 0 || a.Snow > 1 || a.Rain != 0 || a.Storm != 0 {
				t.Fatalf("A%02d: invalid precipitation %+v", n, a)
			}
			if w.AircraftReady() != (w.HasAircraft() && !w.Night() && a.Snow == 0) {
				t.Fatalf("A%02d: air support disagrees with conditions at tick %d", n, w.Tick)
			}
			ready = ready || w.AircraftReady()
		}
		if w.HasAircraft() && !ready {
			t.Errorf("A%02d: no daylight flying window", n)
		}
	}

	w := ArdennesMission(38, 1)
	w.Tick = 36 * minute
	if !w.Night() || w.Weather().Snow != 0 || w.AircraftReady() {
		t.Fatal("expected a clear night with aircraft grounded", w.Hour(), w.Weather())
	}
}
