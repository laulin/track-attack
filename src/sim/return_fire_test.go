package sim

import (
	"fmt"
	"math"
	"testing"
)

func TestMalmedyReturnFire(t *testing.T) {
	draft := PrepareArdennes(8, 1, Ardennes, nil)
	draft.Battle.Assembly.Roles[0] = "M4"
	w := draft.DeployDraft()
	p := w.Player()
	var stug *Unit
	for _, u := range w.Units {
		if u.Role == "STUG" {
			stug = u
			break
		}
	}
	if stug == nil {
		t.Fatal("missing StuG at Malmedy")
	}
	// The Sherman and the StuG's forward gun pivot used to sample
	// different gaps in the same belt of trees on this approach.
	const bearing = .792
	p.Pos = stug.Pos.Add(Forward(bearing).Mul(140))
	stug.Aim, stug.Yaw = bearing, bearing
	for range 4 * 60 {
		w.ClearEvents()
		w.Step(Input{})
		for _, e := range w.Events {
			if e.Shooter != stug || stug.Gunner.Track != w.Active+1 {
				continue
			}
			if !stug.Seen || stug.ProximityOnly || stug.Last != stug.Pos {
				t.Fatal("firing StuG missing from the map")
			}
			for _, view := range []int{Main, Glasses} {
				d := stug.Pos.Sub(p.SightPosition(view))
				s := Sight{d.Heading(), math.Atan2(1.5-p.EyeHeight(view), d.Len())}
				if w.SightTarget(s, view) != stug || !w.Designate([]int{w.Active}, s, view) {
					t.Fatalf("cannot designate firing StuG from station %d", view)
				}
			}
			if _, clear, _ := w.assignedLine(p, w.assigned(p)); !clear {
				t.Fatal("no return shot")
			}
			return
		}
	}
	t.Fatal("StuG never engaged the Sherman")
}

func TestAmbushFlashRequiresSight(t *testing.T) {
	w := travelWorld(t)
	p := w.Player()
	gun := w.encounterUnit(hiddenGun, "PAK", p.Pos.Add(V(810, 0)), p.Pos)
	if gun == nil || w.Visible(p, gun) || !w.Visible(gun, p) {
		t.Fatal("expected a concealed gun outside automatic recognition range")
	}
	gun.Reload = 0
	w.autoFire(gun)
	if !gun.Seen || gun.ProximityOnly || gun.Reload <= 0 {
		t.Fatal("visible muzzle flash did not immediately reveal the gun")
	}
	w.Tick += 60
	w.observe(Main)
	if !gun.Seen {
		t.Fatal("contact lost on the next scan")
	}
	w.Battle.Smoke = p.Pos.Add(V(400, 0))
	w.Battle.SmokeUntil = w.Tick + 60
	w.observe(Main)
	if gun.Seen {
		t.Fatal("contact retained through smoke")
	}
	w.Tick += 60
	w.observe(Main)
	if gun.Seen {
		t.Fatal("old flash reacquired a concealed target")
	}
	w.reportDirectFire(gun, p)
	w.Tick += 7 * 60
	w.observe(Main)
	if gun.Seen {
		t.Fatal("flash permanently extended the crew's range")
	}
}

func TestMissionReturnFire(t *testing.T) {
	for n := 1; n <= len(ArdennesAtlas().Missions); n++ {
		t.Run(fmt.Sprintf("A%02d", n), func(t *testing.T) {
			checkReturnFire(t, PrepareArdennes(n, 2, Ardennes, nil).DeployDraft())
		})
	}
	for n := 1; n <= len(Normandy.Missions); n++ {
		t.Run(fmt.Sprintf("M%02d", n), func(t *testing.T) {
			checkReturnFire(t, Prepare(n, 2, nil).DeployDraft())
		})
	}
	for i := range Missions {
		t.Run(fmt.Sprintf("Training%02d", i+1), func(t *testing.T) {
			checkReturnFire(t, Mission(i, 2))
		})
	}
	for _, cfg := range []SkirmishConfig{DefaultSkirmish(43), DefaultWinterSkirmish(43)} {
		for _, weather := range cfg.WeatherChoices() {
			cfg.Weather = weather
			t.Run(fmt.Sprintf("Skirmish-%t-%s", cfg.Winter, weather), func(t *testing.T) {
				checkReturnFire(t, NewSkirmish(cfg, 2))
			})
		}
	}
}

// Isolate a duel on each mission's own terrain, with its issued vehicle,
// weather and lighting. Test the edge of visual range where the StuG's
// gun pivot can be inside the limit even when its hull is outside.
func checkReturnFire(t *testing.T, w *World) {
	t.Helper()
	p := w.Player()
	p.Landing = false
	w.Battle.Count, w.Active = 1, 0
	w.Units = []*Unit{p}
	gun := w.spawn(PanzerIV, 0, 0, true)
	gun.Role = "STUG"
	for _, m := range []int{0, 12, 40} {
		w.Tick = m * minute
		fired := false
		for i := range 12 {
			a := float64(i) * math.Pi / 6
			gun.Yaw, gun.Aim = a, a
			for _, r := range []float64{w.Visibility() + 1, w.Visibility() - 2, 95, 22} {
				gun.Pos = p.Pos.Sub(Forward(a).Mul(r))
				gun.Seen, gun.Reload = false, 0
				gun.Belts = [2]Belt{}
				gun.Gunner = gunner{Track: 1, Steady: 100}
				gun.Pitch = math.Atan2(1.5-gun.EyeHeight(Main), r-StuGPivot)
				w.ClearEvents()
				w.autoFire(gun)
				if len(w.Events) == 0 {
					continue
				}
				fired = true
				view := p.spottingView()
				d := gun.Pos.Sub(p.SightPosition(view))
				aim, clear, _ := w.unitLine(p, view, Contact{Unit: gun})
				if d.Len() > w.Visibility() || !gun.Seen || gun.ProximityOnly || !clear || w.SightTarget(aim, view) != gun {
					t.Fatalf("unanswerable shot at minute %d from %.2f m, limit %.2f m, position %v", m, d.Len(), w.Visibility(), gun.Pos)
				}
			}
		}
		if !fired {
			t.Fatalf("no clear shot at minute %d", m)
		}
	}
}
