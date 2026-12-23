package sim

import (
	"bytes"
	"math"
	"testing"
)

// Include town streets, short bends and roads that cross a tile boundary.
func TestMappedBridgeDecks(t *testing.T) {
	for id, f := range Normandy.index {
		if len(f.water) == 0 {
			continue
		}
		for _, road := range f.roads {
			for span := range road.Sections(id) {
				if span.SpansWater(f.water) {
					continue
				}
				for i := range 13 {
					p := span.A.Add(span.B.Sub(span.A).Mul(float64(i) / 12))
					if Normandy.river(p, 0) {
						t.Fatalf("unbridged road at %v", p)
					}
				}
			}
		}
	}
}

func TestBridgeAccess(t *testing.T) {
	w := Deploy(19, 1, Single, 0, nil)
	u := w.Player()
	p := Normandy.Places["TOURMAUVILLE"]
	across, ok := w.travelRoad(p, .1)
	if !ok {
		t.Fatal("missing approach to Tourmauville")
	}
	dir := across.B.Sub(across.A).Unit()
	side := V(-dir.Z, dir.X)
	if !Normandy.river(p, 0) || !w.Passable(p, u) {
		t.Fatal("Tourmauville bridge is missing")
	}
	for _, offset := range []float64{across.Width/2 + 1, 25} {
		q := p.Add(side.Mul(offset))
		l, _ := Normandy.Site(q)
		if l.Type != "PT" || !Normandy.river(q, 0) || w.Road(q) || w.Passable(q, u) {
			t.Fatalf("unexpected access beside the bridge at %v", q)
		}
	}
	// A save from before bridge decks could put a vehicle in the river.
	u.Pos = p.Add(side.Mul(25))
	data, err := w.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	w, err = Restore(bytes.Replace(data, []byte(`"Bridges":true,`), nil, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !w.Passable(w.Player().Pos, w.Player()) {
		t.Fatal("restored a vehicle in open water")
	}
}

func TestWaterOnGeneratedField(t *testing.T) {
	w := &World{Battle: &Battle{Skirmish: &SkirmishConfig{}}}
	a := &Atlas{Generated: true, index: map[TileID]*features{}}
	w.atlas = a
	center := V(21000, 15000)
	river := Strip{center.Sub(V(300, 0)), center.Add(V(300, 0)), 16}
	road := Strip{center.Sub(V(30, 40)), center.Add(V(30, 40)), 6}
	a.add(river, "river")
	a.add(road, "road")
	// Oblique crossing at the corner of four tiles.
	deck := 0.
	for _, id := range tiles(road.A, road.B, 0) {
		_, water := a.Strips(id)
		for s := range road.Sections(id) {
			if s.SpansWater(water) {
				deck += s.B.Sub(s.A).Len()
			}
		}
	}
	if deck < 20 || deck > 52 {
		t.Fatalf("bridge length %g", deck)
	}
	dry := center.Add(V(0, 12))
	if (Strip{dry, dry.Add(V(12, 0)), 6}).SpansWater(a.Water) {
		t.Fatal("dry bank road became a bridge")
	}
	u := &Unit{Pos: road.A}
	if !w.clearLine(u, road.A, road.B) || w.OpenWater(center) || !w.OpenWater(center.Add(V(12, 0))) || w.Passable(center.Add(V(12, 0)), u) {
		t.Fatal("crossing does not follow the road")
	}
	for _, offset := range []float64{0, 8, 15, 100} {
		sea, bank := w.WaterDistances(center.Add(V(0, offset)))
		if !math.IsInf(sea, 1) || bank != max(0, offset-8) {
			t.Fatalf("unexpected distances at %g m: coast %g, river %g", offset, sea, bank)
		}
	}
}

func TestWaterImpacts(t *testing.T) {
	w := Village()
	for _, gun := range []Weapon{Light, Heavy, Guns[Sherman]} {
		for _, tc := range []struct {
			pos   Vec
			water bool
		}{{V(28, River), true}, {V(0, River), false}, {V(28, River+14), false}} {
			w.ClearEvents()
			p := Projectile{From: tc.pos.Add(V(0, 2)), Height: 1, Dir: V(0, -1), Speed: 540, Slope: -.5, Limit: 5, Gun: gun, MG: gun.machineGun()}
			if w.fly(&p, nil) || len(w.Events) != 1 || !w.Events[0].Impact || w.Events[0].Water != tc.water {
				t.Fatalf("%s at %v: unexpected impact %v", gun.Name, tc.pos, w.Events)
			}
		}
	}
	w = Deploy(1, 1, Single, 0, nil)
	sea := w.Player().Pos.Add(V(40, 0))
	for _, mode := range []FireMode{Strafe, LightArtillery, Bomb} {
		w.ClearEvents()
		w.Fire = FireOrder{Mode: mode, Points: []Vec{sea}, Start: w.Tick}
		w.bombard()
		if len(w.Events) == 0 || !w.Events[0].Water || w.Events[0].Heavy != (mode != Strafe) {
			t.Fatalf("unexpected %s impact at sea: %v", mode.Profile().Name, w.Events)
		}
	}
	w.ClearEvents()
	w.impact(Projectile{Gun: Light, MG: true}, Hit{Pos: sea, Unit: w.Player()})
	if w.Events[0].Water || !w.Events[0].Metal {
		t.Fatal("water replaced a direct hit on armour")
	}
}
