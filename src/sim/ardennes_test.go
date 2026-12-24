package sim

import (
	"fmt"
	"testing"
)

func TestArdennesAtlas(t *testing.T) {
	a := ArdennesAtlas()
	if len(a.Locations) != 173 || len(a.Zones) != 364 || len(a.Missions) != 38 || a.Sector(a.Places["bastogne"]) != "H9" || a.Sector(V(0, 4000)) != "A1" || a.Sector(V(28000, Depth)) != "N13" {
		t.Fatal("winter atlas or coordinates")
	}
	seen := map[Vec]bool{}
	todo := []Vec{a.Places["bastogne"]}
	for len(todo) > 0 {
		p := todo[0]
		todo = todo[1:]
		if !seen[p] {
			seen[p] = true
			todo = append(todo, a.links[p]...)
		}
	}
	for id, p := range a.Places {
		if !seen[p] {
			t.Errorf("unreachable: %s %v", id, p)
		}
	}
}
func TestArdennesMissions(t *testing.T) {
	for n := 1; n <= 38; n++ {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			w := DeployArdennes(n, 1, nil)
			if !w.Winter() || w.Rain() != 0 || w.Weather().Temperature >= 0 || w.Pilots() > 6 {
				t.Fatal("invalid winter start")
			}
			for _, u := range w.Units {
				if !w.Passable(u.Pos, u) {
					t.Errorf("blocked %s %v", u.Label(), u.Pos)
				}
			}
			for range 20 {
				w.Step(Input{})
			}
			data, err := w.Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			restored, err := Restore(data)
			if err != nil || !restored.Winter() || restored.Battle.Op().ID != w.Battle.Op().ID {
				t.Fatal("restore", err)
			}
			for _, u := range w.Units {
				if u.Enemy {
					u.Arrival = 0
					u.HP = 0
				}
			}
			for i, task := range winterPlans[n].tasks {
				for _, u := range w.Units[:w.Pilots()] {
					u.Pos = w.goal(i)
				}
				if task.kind == "hold" || task.kind == "demolish" {
					w.Battle.Held[i] = task.count*60 - objectiveTicks
				}
				w.evaluate()
				if !w.Battle.Done[i] {
					t.Fatal("unsatisfied", task)
				}
			}
			if !w.Won {
				t.Fatal("failed to win")
			}
			if next := w.Advance(); next != nil {
				data, _ := next.Snapshot()
				if _, err := Restore(data); err != nil {
					t.Fatal("advance", err)
				}
			} else if n != 38 {
				t.Fatal("campaign stopped")
			}
		})
	}
}

func TestArdennesArtilleryDelay(t *testing.T) {
	for _, mission := range []int{1, 3} {
		for mode, seconds := range map[FireMode]int{LightArtillery: 4, Barrage: 6, Concentrated: 8} {
			w := DeployArdennes(mission, 1, nil)
			target := w.Units[0].Pos.Add(V(50, 0))
			if !w.CallFire(0, target, mode) {
				t.Fatalf("A%02d %s: %s", mission, w.FireName(mode), w.FireError(0, target, mode))
			}
			if got := w.Fire.Next() - w.Tick; got != seconds*60 {
				t.Errorf("A%02d %s: first impact in %d ticks, want %d", mission, w.FireName(mode), got, seconds*60)
			}
		}
	}
}

func TestArdennesDefeat(t *testing.T) {
	w := DeployArdennes(28, 1, nil)
	w.Tick = 5 * minute
	w.evaluate()
	if !w.Lost {
		t.Fatal("Cobra King deadline ignored")
	}
	for _, n := range []int{5, 10, 14, 23} {
		w := DeployArdennes(n, 1, nil)
		role, minimum := w.protectedGroup()
		var survivors []*Unit
		for _, u := range w.Units {
			if !u.Enemy && u.Role == role {
				survivors = append(survivors, u)
			}
		}
		if len(survivors) < minimum {
			t.Fatal(n, "missing support")
		}
		for _, u := range survivors[minimum:] {
			u.HP = 0
		}
		w.evaluate()
		if w.Lost {
			t.Fatal(n, "lost before threshold")
		}
		survivors[0].HP = 0
		w.evaluate()
		if !w.Lost {
			t.Fatal(n, "protected group lost without defeat")
		}
	}
}

func TestArdennesEscort(t *testing.T) {
	w := DeployArdennes(14, 1, nil)
	w.Units[2].Pos = w.goal(0)
	w.Units[3].Pos = w.goal(1)
	w.evaluate()
	if w.Won || w.Battle.EscortSlot != 3 {
		t.Fatal("wrong Jeep credited")
	}
	data, err := w.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	w, err = Restore(data)
	if err != nil {
		t.Fatal(err)
	}
	w.Units[2].Pos = w.goal(1)
	w.evaluate()
	if !w.Won {
		t.Fatal("return with escort after resume")
	}
}

func TestArdennesVehicles(t *testing.T) {
	w := DeployArdennes(1, 1, nil)
	if err := w.ReformSquad(0, []string{"M24", "M4", "JEEP"}); err != nil {
		t.Fatal(err)
	}
	if w.Player().Gun().Name != "75 mm M6" || w.Player().Label() != "M24 Chaffee" {
		t.Fatal("camp did not issue the Chaffee")
	}
	for role, n := range map[string]int{"HETZER": 3, "BRUMMBAR": 3, "WIRBELWIND": 7, "NEB": 11, "WESPE": 15, "GRILLE": 27, "HUMMEL": 32} {
		found := false
		for _, u := range DeployArdennes(n, 1, nil).Units {
			if u.Enemy && u.Role == role && u.Gun().Damage > 0 && u.HP == u.Spec().MaxHP {
				found = true
			}
		}
		if !found {
			t.Error("missing or unarmed", role)
		}
	}
}

func TestArdennesVisibility(t *testing.T) {
	a := &Atlas{Winter: true, index: map[TileID]*features{}}
	p := V(100, 5100)
	f := a.features(TileAt(p))
	f.woods = [][]XY{{{80, 24920}, {200, 24920}, {200, 24880}, {80, 24880}}}
	if d := a.forestLimit(p, V(1, 0), 75); d != 30 {
		t.Fatal("forest visibility", d)
	}
	f.roads = []Strip{{p, p.Add(V(80, 0)), 5}}
	if d := a.forestLimit(p, V(1, 0), 75); d != 75 {
		t.Fatal("road corridor", d)
	}
}
