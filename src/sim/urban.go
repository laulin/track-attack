package sim

// Several short road segments can describe the same junction. Index one
// position per crossing, in map order, without changing the routing graph.
func (a *Atlas) indexCrossroads() {
	for _, road := range a.Roads {
		for _, p := range [...]Vec{road.A, road.B} {
			if len(a.links[p]) < 3 {
				continue
			}
			site, ok := a.Site(p)
			if !ok || site.Type != "GV" && site.Type != "VM" || a.river(p, 8) || a.sea(p) {
				continue
			}
			if !a.nearCrossroads(p) {
				f := a.features(TileAt(p))
				f.crossroads = append(f.crossroads, p)
			}
		}
	}
}

func (a *Atlas) nearCrossroads(p Vec) bool {
	for _, id := range tiles(p, p, 40) {
		if f := a.index[id]; f != nil {
			for _, q := range f.crossroads {
				if q.Sub(p).Len() < 40 {
					return true
				}
			}
		}
	}
	return false
}

// Activate streets ahead of any crew, including during manual transfers.
// Remember even skipped positions so a retreat never spawns enemies behind us.
func (w *World) defendStreets() {
	b := w.Battle
	if b.Skirmish != nil {
		return
	}
	const reach = 245
	a := w.Atlas()
	for _, crew := range w.Units[:b.Count] {
		if !w.present(crew) || crew.Landing {
			continue
		}
		for _, id := range tiles(crew.Pos, crew.Pos, reach) {
			f := a.index[id]
			if f == nil {
				continue
			}
			for _, p := range f.crossroads {
				key := int(p.Z)*Width + int(p.X)
				if b.Urban[key] || p.Sub(crew.Pos).Len() > reach {
					continue
				}
				if b.Urban == nil {
					b.Urban = make(map[int]bool)
				}
				b.Urban[key] = true
				w.defendJunction(p, key)
			}
		}
	}
}

func (w *World) defendJunction(p Vec, key int) {
	if w.allies(p, 90, "") > 0 {
		return
	}
	for i, done := range w.Battle.Done {
		if done && p.Sub(w.goal(i)).Len() < 150 {
			return
		}
	}
	for _, site := range w.Battle.Logistics.Sites {
		if p.Sub(site.XY.Pos()).Len() < BlockRadius+35 {
			return
		}
	}
	// Vary posts without consuming the combat or travel random sequence.
	variant := (key*37 + int(p.Z)*13) % 101
	var at Vec
	var house *Object
	if variant%3 != 0 {
		at, house = w.windowOverlooking(p)
	}
	if house == nil {
		at = w.streetCorner(p)
		if at == (Vec{}) {
			return
		}
	}
	u := w.spawn(Jeep, at.X, at.Z, true)
	u.Role, u.Encounter, u.Group = "INF", urbanDefense, -key
	u.Aim = p.Sub(at).Heading()
	u.Yaw = u.Aim
	if house != nil {
		u.Garrison = house.ID
		u.Yaw = house.Axis.Mul(-1).Heading()
	}
	if variant%4 == 0 {
		w.barricadeStreet(p)
	}
}

func (w *World) freePost(at, crossing Vec) bool {
	for _, unit := range w.Units {
		if !unit.Escaped && unit.Pos.Sub(at).Len() < 7 {
			return false
		}
	}
	d := crossing.Sub(at)
	_, wall := w.obstacle(at, d.Unit(), d.Len())
	return wall == nil
}

// Local -X is the road-facing wall. The centre window is never boarded
// up. Keep the muzzle outside the wall so the house screens the rear.
func (w *World) windowOverlooking(p Vec) (Vec, *Object) {
	var at Vec
	var house *Object
	best := 34.
	for o := range w.Near(p, p, best) {
		if o.Kind != House || o.ID == 0 || o.HP <= 0 || o.Protected || o.Axis == (Vec{}) || o.Rural != 0 {
			continue
		}
		q := o.Vec.Sub(o.Axis.Mul(o.W/2 + .24))
		d := p.Sub(q)
		if d.Len() < best && d.dot(o.Axis) < -1 && w.freePost(q, p) {
			at, house, best = q, o, d.Len()
		}
	}
	return at, house
}

func (w *World) streetCorner(p Vec) Vec {
	for _, end := range w.Atlas().links[p] {
		dir := end.Sub(p).Unit()
		side := V(-dir.Z, dir.X)
		for _, offset := range [...]float64{5, -5, 7, -7} {
			q := p.Add(dir.Mul(9)).Add(side.Mul(offset))
			if !w.Road(q) && w.Passable(q, &Unit{Type: Jeep}) && w.freePost(q, p) {
				return q
			}
		}
	}
	return Vec{}
}

func (w *World) barricadeStreet(p Vec) {
	for _, end := range w.Atlas().links[p] {
		if end.Sub(p).Len() < 24 {
			continue
		}
		dir := end.Sub(p).Unit()
		q := p.Add(dir.Mul(12))
		if !w.Atlas().river(q, 20) && w.freePost(q, p) && w.placeClosure(roadblock, q, dir) {
			return
		}
	}
}
