package sim

func (w *World) roadClosed(p Vec, radius float64, u *Unit) bool {
	for _, o := range w.Objects {
		if (o.Kind == Barricade && !u.IsTank() || o.Kind == Crater) && o.Blocks(p, radius) {
			return true
		}
	}
	return false
}

func (w *World) closeRoad(kind encounterKind, p, along Vec) bool {
	if !w.encounterSite(p) || w.Atlas().river(p, 30) || !w.Road(p) {
		return false
	}
	for _, o := range w.Objects {
		if o.Vec.Sub(p).Len() < 150 {
			return false
		}
	}
	if !w.placeClosure(kind, p, along) {
		return false
	}
	if kind == bombCrater {
		w.travelWarning("Bomb crater · Road impassable", p)
	} else {
		across := V(-along.Z, along.X)
		for _, sign := range []float64{-1, 1} {
			q := p.Add(across.Mul(sign * 11)).Add(along.Mul(5))
			w.encounterUnit(kind, "PSK", q, p.Sub(along.Mul(20)))
		}
		w.travelWarning("Roadblock · Crush with tracks or bypass", p)
	}
	return true
}

func (w *World) placeClosure(kind encounterKind, p, along Vec) bool {
	for o := range w.Near(p, p, 8) {
		if o.Blocks(p, 7) {
			return false
		}
	}
	across := V(-along.Z, along.X)
	o := Object{Kind: Barricade, Rect: Rect{p, 12, 2}, Axis: across, HP: 55}
	if kind == bombCrater {
		o = Object{Kind: Crater, Rect: Rect{p, 12, 12}, HP: 1, Protected: true}
	}
	w.Objects = append(w.Objects, o)
	// Keep a way around the obstruction, even for the scouts. The shared
	// atlas remains unchanged for subsequent operations and fresh games.
	start, end := p.Sub(along.Mul(20)), p.Add(along.Mul(20))
	scout := &Unit{Type: Jeep, Pos: start}
	if !w.Passable(start, scout) || len(w.localRoute(scout, end, 300)) == 0 {
		w.Objects = w.Objects[:len(w.Objects)-1]
		return false
	}
	for _, u := range w.Units[:w.Pilots()] {
		if u.HP > 0 && len(u.Path) > 0 && (kind == bombCrater || !u.IsTank()) {
			w.bypass(u, p)
		}
	}
	return true
}

// Splice a local detour into an existing order without replanning a
// theatre-wide route for every vehicle when a road closes.
func (w *World) bypass(u *Unit, center Vec) {
	prev := u.Pos
	for i, p := range u.Path {
		if (Strip{A: prev, B: p}).Distance(center) < 9 {
			j := i
			for j < len(u.Path) && u.Path[j].Sub(center).Len() < 9 {
				j++
			}
			if j == len(u.Path) {
				j--
				if w.roadClosed(u.Path[j], Radius, u) {
					u.Speed, u.Path = 0, nil
					return
				}
			}
			start := *u
			start.Pos = prev
			if part := w.localRoute(&start, u.Path[j], 1100); len(part) > 0 {
				u.Path = append(u.Path[:i:i], append(part, u.Path[j+1:]...)...)
			}
			return
		}
		prev = p
	}
}

// Route queries may cross a barricade, but only actual track contact breaks it.
func (w *World) crushBarricades(u *Unit) {
	if !u.IsTank() {
		return
	}
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Kind == Barricade && o.HP > 0 && o.Blocks(u.Pos, Radius) {
			w.damageObject(o, o.HP)
		}
	}
}
