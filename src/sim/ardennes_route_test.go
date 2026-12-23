package sim

import "testing"

func TestArdennesRoutes(t *testing.T) {
	for n := 1; n <= 38; n++ {
		w := DeployArdennes(n, 1, nil)
		u := w.Player()
		for i := range w.Battle.Done {
			p := w.goal(i)
			if u.Pos == p {
				continue
			}
			path := w.roadRoute(u, p)
			if len(path) == 0 {
				t.Errorf("%d: no road %v -> %v", n, u.Pos, p)
			}
			u.Pos = p
		}
	}
}
func TestWinterDriver(t *testing.T) {
	for n, place := range map[int]string{22: "foy", 28: "bastogne"} {
		w := DeployArdennes(n, 1, nil)
		w.Units = w.Units[:1]
		w.Battle.Count = 1
		u := w.Player()
		p := w.atlas.Places[place]
		if !w.Order(0, p) {
			t.Fatal(n, "order refused")
		}
		for w.Tick < 300*60 && len(u.Path) > 0 && u.Pos.Sub(p).Len() > 58 {
			w.Tick++
			w.follow(u)
			if w.Tick%4 == 0 {
				w.recordTracks()
			}
		}
		t.Log(n, u.Pos, p, w.Tick/60, len(u.Path), u.Speed, len(w.SnowTracks()))
		if u.Pos.Sub(p).Len() > 58 || len(w.SnowTracks()) == 0 {
			t.Error(n, "did not arrive with tracks")
		}
		w.Tick += SnowTrackLife
		w.recordTracks()
		if len(w.SnowTracks()) > 1 {
			t.Error("tracks did not expire")
		}
	}
}
