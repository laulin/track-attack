package sim

import (
	"bytes"
	"testing"
)

func TestMappedRoadNetwork(t *testing.T) {
	a := Normandy
	seen := map[[2]Vec]bool{}
	for _, r := range a.Roads {
		if r.A == r.B || seen[[2]Vec{r.A, r.B}] || seen[[2]Vec{r.B, r.A}] {
			t.Fatalf("empty or duplicate road %v", r)
		}
		seen[[2]Vec{r.A, r.B}] = true
		if r.Width >= 5 && (!Inside(r.A) || !Inside(r.B) || Sea(r.A) || Sea(r.B) || Sea(r.A.Add(r.B).Mul(.5))) {
			t.Fatalf("road outside the mainland %v", r)
		}
	}
	todo := []Vec{a.Places["BURON"]}
	visited := map[Vec]bool{}
	for len(todo) > 0 {
		p := todo[0]
		todo = todo[1:]
		if !visited[p] {
			visited[p] = true
			todo = append(todo, a.links[p]...)
		}
	}
	for id, p := range a.Places {
		if id != "STMARCOUF" && !visited[p] {
			t.Errorf("no road to %s", id)
		}
	}
}

func TestAuthieBuron(t *testing.T) {
	a := Normandy.Places["AUTHIE"]
	b := Normandy.Places["BURON"]
	d := b.Sub(a)
	side := V(-d.Z, d.X).Unit()
	// Sample across the D220 on either side of the Gruchy crossroads.
	for _, f := range []float64{.3, .65} {
		center := a.Add(d.Mul(f))
		crossings := 0
		on := false
		for i := -90; i <= 90; i++ {
			road := Normandy.road(center.Add(side.Mul(float64(i))), 0)
			if road && !on {
				crossings++
			}
			on = road
		}
		if crossings != 1 {
			t.Errorf("found %d roads across the Authie–Buron corridor at %.0f%%", crossings, 100*f)
		}
	}
	if n := len(Normandy.links[XY{24962, 18478}.Pos()]); n != 4 {
		t.Errorf("expected four arms at the D126 crossroads, got %d", n)
	}
	w := Deploy(7, 1, Campaign, 0, nil)
	u := w.Player()
	// Simulate restoring a previous campaign with an obsolete detour.
	u.Pos, u.Yaw, u.Goal = a, d.Heading(), b
	u.Path = []Vec{a.Add(V(500, 500)), b}
	data, err := w.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	w, err = Restore(bytes.Replace(data, []byte(`"MappedRoads":true,`), nil, 1))
	if err != nil {
		t.Fatal(err)
	}
	u = w.Player()
	if u.Pos != a || u.Goal != b || len(u.Path) < 3 {
		t.Fatal("failed to restore the route on the new network")
	}
	for tick := 0; len(u.Path) > 0 && tick < 75*60; tick++ {
		w.Tick++
		w.follow(u)
		if !w.Road(u.Pos) || u.Speed == 0 && u.Pos.Sub(b).Len() > arrivalRadius {
			t.Fatalf("stopped or left the road at %v", u.Pos)
		}
	}
	if len(u.Path) > 0 || u.Pos.Sub(b).Len() > arrivalRadius {
		t.Fatal("failed to reach Buron")
	}
}

func TestMissionCrossings(t *testing.T) {
	for _, test := range []struct {
		number, unlock int
		at             Vec
	}{
		{41, 1, XY{41830, 11450}.Pos()},
		{43, 0, Normandy.Places["VERNON"]},
	} {
		w := Deploy(test.number, 1, Single, 0, nil)
		u := w.Player()
		if !w.OpenWater(test.at) || w.Passable(test.at, u) {
			t.Fatalf("M%d crossing already open", test.number)
		}
		w.Battle.Done[test.unlock] = true
		u.Pos = w.goal(0)
		if w.OpenWater(test.at) || !w.Passable(test.at, u) || len(w.path(u, w.goal(2))) == 0 {
			t.Fatalf("M%d crossing unavailable", test.number)
		}
		w.Battle.BridgeHP = 0
		if !w.OpenWater(test.at) || w.Passable(test.at, u) {
			t.Fatalf("M%d destroyed bridge still open", test.number)
		}
	}
	w := Deploy(22, 1, Single, 0, nil)
	if !w.Order(0, w.goal(0)) {
		t.Fatal("no crossing of the Vire to Saint-Jean-de-Daye")
	}
}
