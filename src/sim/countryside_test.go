package sim

import (
	"bytes"
	"math"
	"testing"
)

func TestCountryPlots(t *testing.T) {
	w := Deploy(6, 1, Single, 0, nil)
	seen := map[RuralModel]bool{}
	var drives int
	// Sample the western bocage, the plain around Caen and the eastern fields.
	for _, corner := range []TileID{{25, 48}, {94, 43}, {127, 52}} {
		for x := range 10 {
			for z := range 10 {
				id := TileID{corner.X + x, corner.Z + z}
				tile := w.Tile(id)
				p := tile.Plot
				if p == nil {
					continue
				}
				if tile.Sea || Normandy.Coastal(id) || tile.Terrain == "marsh" || tile.Terrain == "forest" {
					t.Fatalf("invalid plot on %v", id)
				}
				if f := Normandy.index[id]; f != nil {
					for _, v := range f.approaches {
						if v.Sub(p.Vec).Len() < 100 {
							t.Fatalf("plot overlaps mission approach at %v", v)
						}
					}
				}
				ids := map[int]bool{}
				for _, o := range tile.Objects {
					if ids[o.ID] {
						t.Fatalf("duplicate object %d", o.ID)
					}
					ids[o.ID] = true
					if o.Rural == 0 {
						continue
					}
					seen[o.Rural] = true
					pad := math.Hypot(o.W, o.D) / 2
					if _, local := Normandy.Site(o.Vec); local || TileAt(o.Vec) != id || Normandy.road(o.Vec, pad+4) || Normandy.river(o.Vec, pad+4) {
						t.Fatalf("obstructed plot at %v", o.Vec)
					}
				}
				if p.Drive > 0 {
					drives++
					if !Normandy.road(p.Vec.Sub(p.Axis.Mul(p.Drive)), 0) {
						t.Fatalf("drive misses road at %v", id)
					}
					for d := 0.; d < p.Drive; d++ {
						if !w.Passable(p.Vec.Sub(p.Axis.Mul(d)), &Unit{Type: Jeep}) {
							t.Fatalf("blocked drive at %v", id)
						}
					}
				}
			}
		}
	}
	if drives == 0 || len(seen) != 5 {
		t.Fatalf("missing rural features: %d drives, models %v", drives, seen)
	}
}

func TestFarmPersistence(t *testing.T) {
	w := Deploy(6, 1, Single, 0, nil)
	// Farm locations depend on the road verges in this sector.
	id := TileID{25, 51}
	for ; id.X < 35; id.X++ {
		if p := w.Tile(id).Plot; p != nil && p.Use == Farm {
			break
		}
	}
	tile := w.Tile(id)
	for i := range tile.Objects {
		o := &tile.Objects[i]
		if o.Rural != Farmhouse {
			continue
		}
		u := w.Player()
		u.Pos = o.Vec
		if w.Passable(u.Pos, u) {
			t.Fatal("farmhouse did not block movement")
		}
		// Simulate a pre-farm save with a tank in what used to be open space.
		data, err := w.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		old, err := Restore(bytes.Replace(data, []byte(`"Countryside":true,`), nil, 1))
		if err != nil {
			t.Fatal(err)
		}
		if v := old.Player(); !old.Passable(v.Pos, v) || v.Pos.Sub(o.Vec).Len() > 25 {
			t.Fatal("could not recover vehicle near farm")
		}
		u.Pos = tile.Plot.Vec
		w.damageObject(o, o.HP)
		if !w.Passable(o.Vec, u) {
			t.Fatal("ruin still blocks the entire lot")
		}
		delete(w.cache, id)
		for _, world := range []*World{w, reloadOperation(t, w)} {
			rebuilt := world.Tile(id)
			if rebuilt.Plot == nil || *rebuilt.Plot != *tile.Plot || len(rebuilt.Objects) != len(tile.Objects) {
				t.Fatal("layout changed on reload")
			}
			for j, initial := range tile.Objects {
				initial.Destroyed = 0
				if initial != rebuilt.Objects[j] {
					t.Fatalf("object %d changed on reload", initial.ID)
				}
			}
		}
		return
	}
	t.Fatal("missing test farmhouse")
}
