package sim

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestBeachBreakthrough(t *testing.T) {
	for n := 1; n <= LastLanding; n++ {
		w := Deploy(n, 1, Campaign, 0, nil)
		b := w.Battle
		if b.Next() != 0 || !b.Required(0) || w.Flag.Sub(b.Landfall).Len() < 150 {
			t.Fatalf("M%02d missing inland exit", n)
		}
		// Neither the assault infantry nor a tank still on its craft can win.
		squad := w.Units[len(w.Units)-1]
		squad.Pos, squad.Landing = w.Flag, false
		w.Player().Pos = w.Flag
		w.evaluate()
		if w.Won || w.Lost || b.Done[0] {
			t.Fatalf("M%02d premature breakthrough", n)
		}
		// A single tank can slip past a live garrison, even at Juno.
		for _, u := range w.Units[1:w.Pilots()] {
			u.HP = 0
		}
		w.spawn(Pillbox, w.Flag.X+15, w.Flag.Z, true)
		w.Player().Landing = false
		w.evaluate()
		if !w.Won || w.Lost || !b.Done[0] || b.Done[len(b.Done)-1] || !w.CanContinueCampaign() {
			t.Fatalf("M%02d required additional kills or tanks", n)
		}
		if next := w.Advance(); next.Battle.Number != 6 || len(next.Battle.TroopCraft) != 0 || len(next.Objects) != 0 {
			t.Fatalf("M%02d landing forces or defenses followed the platoon inland", n)
		}
	}
}

func TestBeachRoutes(t *testing.T) {
	for n := 1; n <= LastLanding; n++ {
		w := Deploy(n, 1, Single, 1, nil)
		counts := map[Kind]int{}
		for _, o := range w.Objects {
			counts[o.Kind]++
			if Sea(o.Vec) || o.Kind != BarbedWire && w.Passable(o.Vec, w.Player()) {
				t.Fatalf("M%02d misplaced obstacle %v", n, o)
			}
		}
		if counts[DragonTeeth] < 8 || counts[Hedgehog] < 8 || counts[BarbedWire] < 15 || len(w.Battle.TroopCraft) < 8 {
			t.Fatalf("M%02d insufficient landing forces or obstacles %v", n, counts)
		}
		for i := range w.Pilots() {
			if !w.Order(i, w.Flag) {
				t.Fatalf("M%02d no passage from ramp %d", n, i)
			}
		}
		// Drive the whole formation, including traffic at the first gap.
		w.Formation(w.Flag)
		exit := w.Flag
		for range 100 * 60 {
			w.Step(Input{})
			w.ClearEvents()
			if w.Won && w.Units[0].Pos.Sub(exit).Len() < 45 {
				break
			}
		}
		if !w.Won || w.Units[0].Pos.Sub(exit).Len() >= 45 {
			t.Fatalf("M%02d command tank failed to clear the beach", n)
		}
	}
}

func TestWireBreach(t *testing.T) {
	w := Deploy(4, 1, Single, 0, nil)
	u := w.Player()
	u.Landing = false
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Kind != BarbedWire {
			continue
		}
		u.Pos = o.Vec
		if !w.inWire(u.Pos) || !w.Passable(u.Pos, u) {
			t.Fatal("wire should slow infantry and admit tanks")
		}
		w.advanceHull(u, 1, acceleration)
		if o.HP != 0 || w.inWire(u.Pos) {
			t.Fatal("tracks did not open a passage")
		}
		return
	}
	t.Fatal("no wire")
}

func TestJunoInfantryWaves(t *testing.T) {
	w := Deploy(4, 1, Campaign, 0, nil)
	crews := w.Pilots()
	for i, u := range w.Units {
		if u.Enemy || !u.Infantry() {
			continue
		}
		if i < crews || !u.Landing || !Sea(u.Pos) || w.Select(i) || w.Order(i, w.Flag) || w.FireError(i, u.Pos, LightArtillery) == "" {
			t.Fatal("support team was ashore or under player control")
		}
	}
	for range 16 * 60 {
		w.Step(Input{})
		w.ClearEvents()
	}
	w = reloadOperation(t, w)
	afloat, ashore := 0, 0
	for _, u := range w.Units {
		if !u.Enemy && u.Infantry() {
			if u.Landing {
				afloat++
			} else {
				ashore++
			}
		}
	}
	if afloat == 0 || ashore == 0 || w.Pilots() != crews {
		t.Fatal("lost staggered waves on reload")
	}
	// Isolate the infantry's contribution from the platoon's guns.
	for _, u := range w.Units[1:crews] {
		u.HP = 0
	}
	fired, hit, advanced, lost := false, false, false, false
	for range 24 * 60 {
		w.Step(Input{})
		for _, e := range w.Events {
			if e.Weapon == rifle {
				fired = fired || e.Shooter != nil
				hit = hit || e.Soft
			}
		}
		w.ClearEvents()
	}
	for _, u := range w.Units {
		if !u.Enemy && u.Infantry() {
			lost = lost || u.HP == 0
			c := w.Battle.TroopCraft[u.Group-1]
			advanced = advanced || u.Pos.Sub(c.Ramp).dot(c.Dir) > 20
		}
	}
	if !fired || !hit || !lost || !advanced || w.Won || w.Result().Losses != crews-1 {
		t.Fatalf("support fire %t hits %t casualties %t advance %t", fired, hit, lost, advanced)
	}
}

func TestLegacyBeachObjectives(t *testing.T) {
	for _, won := range []bool{false, true} {
		w := Deploy(4, 1, Campaign, 0, nil)
		b := w.Battle
		b.Logistics.Sites = nil
		b.loadSites() // Version 3 still included service depots.
		b.Done = []bool{true, won, won, false, true}
		b.Held = make([]int, len(b.Done))
		w.Won = won
		w.Objects, b.TroopCraft = nil, nil
		w.Units = slices.DeleteFunc(w.Units, func(u *Unit) bool { return !u.Enemy && u.Infantry() || u.Enemy && u.Group == 0 })
		data, err := json.Marshal(snapshot{Version: 3, World: *w, Streets: true, Batteries: true, Countryside: true, MappedRoads: true})
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := Restore(data)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.Won != won || !slices.Equal(loaded.Battle.Done, []bool{won, won, won, false, true, true}) || loaded.Flag != loaded.Target() {
			t.Fatal("legacy WN31, radar or victory status changed")
		}
		reloadOperation(t, loaded)
	}
}
