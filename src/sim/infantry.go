package sim

// Approach from the previous waypoint on the route, including the actual
// beach landing lane. At a quick start the player may be much closer.
func (w *World) approach(p Vec) Vec {
	from := w.DeployPoint()
	if w.Battle.Plan != nil {
		return from
	}
	best := from.Sub(p).Len()
	previous := from
	for _, g := range w.Battle.Op().Objectives {
		q := g.XY.Pos()
		if d := q.Sub(p).Len(); d < best && previous.Sub(p).Len() > 40 {
			best, from = d, previous
		}
		previous = q
	}
	return from
}

// Keep a lane wider than the gun itself. Destroying a casemate does not
// remove the concrete, so it must never be the crew's only firing lane.
func (w *World) clearNest(p, approach Vec) bool {
	dir := approach.Sub(p).Unit()
	distance := min(180., approach.Sub(p).Len())
	blocked := func(r Rect) bool {
		r.W += 8
		r.D += 8
		return r.Contains(p, 7) || rayBox(p, dir, r, distance) < distance
	}
	for _, u := range w.Units {
		if u.Fortification() && !u.Escaped && blocked(Rect{u.Pos, u.width(), u.width()}) {
			return false
		}
	}
	for obj := range w.Near(p, p.Add(dir.Mul(distance)), 15) {
		if obj.Kind == Bunker && blocked(obj.Rect) {
			return false
		}
	}
	return true
}

func (w *World) siteNests() {
	for _, u := range w.Units {
		if u.Role != "MG" || u.Escaped || u.Moving {
			continue
		}
		approach := w.approach(u.Pos)
		start := w.Player().Pos
		// The last turn into a nearby objective can expose the opposite
		// side of a casemate. Check that bearing as well as the approach.
		goal, distance := approach, u.CampaignSight()
		for _, g := range w.Battle.Op().Objectives {
			if d := g.XY.Pos().Sub(u.Pos).Len(); d < distance {
				goal, distance = g.XY.Pos(), d
			}
		}
		clear := func(p Vec) bool {
			return w.clearNest(p, approach) && w.clearNest(p, start)
		}
		// Prefer a firing lane that does not immediately end at a house.
		groups := w.Battle.Op().Enemies
		battery := u.Group > 0 && u.Group <= len(groups) && groups[u.Group-1].battery()
		lane := func(p Vec) bool {
			if battery && !offRoad(p) {
				return false
			}
			for _, at := range []Vec{approach, goal, w.approach(p)} {
				v := at.Sub(p)
				if _, wall := w.obstacle(p, v.Unit(), min(45., v.Len())); wall != nil || !w.clearNest(p, at) {
					return false
				}
			}
			return w.clearNest(p, start)
		}
		if lane(u.Pos) {
			continue
		}
		w.placeIf(u, u.Pos, lane)
		if !clear(u.Pos) {
			w.placeIf(u, u.Pos, clear)
		}
		u.Yaw = approach.Sub(u.Pos).Heading()
		u.Aim = u.Yaw
	}
}

// One carrier per rifle group. Join the same reserve wave as the infantry
// without changing the scripted strength of convoys and breakthrough waves.
func (w *World) motorise() {
	supplied := map[int]bool{}
	for _, u := range w.Units {
		if u.Enemy && (u.Role == "HT" || u.Type == Truck) {
			supplied[u.Group] = true
		}
	}
	for _, u := range w.Units {
		if !u.Enemy || u.Escaped || u.Group == 0 || supplied[u.Group] || (u.Role != "INF" && u.Role != "PZG" && u.Role != "PSK") {
			continue
		}
		if u.Moving && (w.Battle.Number == 29 || w.Battle.Number == 39) {
			continue
		}
		role := "TRUCK"
		if u.Role == "PZG" {
			role = "HT"
		}
		axis := Forward(u.Yaw)
		side := V(-axis.Z, axis.X)
		p := u.Pos.Sub(axis.Mul(12)).Add(side.Mul(float64(2*(u.Group%2)-1) * 16))
		carrier := w.spawn(enemyType(role), p.X, p.Z, true)
		carrier.Role, carrier.Group, carrier.Escort = role, u.Group, true
		carrier.Yaw, carrier.Aim = u.Yaw, u.Aim
		carrier.Assault, carrier.Moving, carrier.Arrival = u.Assault, u.Moving, u.Arrival
		w.place(carrier, p)
		if !w.Passable(carrier.Pos, carrier) {
			w.place(carrier, u.Pos)
		}
		supplied[u.Group] = true
	}
}
