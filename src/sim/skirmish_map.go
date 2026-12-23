package sim

import (
	"math"
	"math/rand/v2"
)

// Recreate pre-generator saved sectors on the campaign atlas.
// Start near a road junction. The first three sites occupy separate arms,
// so the column can turn towards either flank without crossing another site.
// Use the same roads for all loadouts, mission types and difficulty levels.
func (w *World) skirmishSector(r *rand.Rand, n int) *skirmishRoad {
	roads := Normandy.axes
	safe := func(p Vec) bool {
		return p.X > 400 && p.X < Width-400 && p.Z > 400 && p.Z < Depth-400 && !Sea(p) && !Normandy.river(p, 50)
	}
	for _, j := range r.Perm(len(roads)) {
		axis := roads[j]
		for _, hub := range []Vec{axis.A, axis.B} {
			start := float64(120 + r.IntN(181))
			first := start + float64(750+r.IntN(181))
			if axis.B.Sub(axis.A).Len() < first || !axis.dry(hub, first) {
				continue
			}
			origin, a := axis.at(hub, start), axis.at(hub, first)
			if !safe(origin) || !safe(a) {
				continue
			}
			var arms []roadAxis
			for k, other := range roads {
				if k != j && (other.A == hub || other.B == hub) {
					arms = append(arms, other)
				}
			}
			if len(arms) < 2 {
				continue
			}
			r.Shuffle(len(arms), func(i, j int) { arms[i], arms[j] = arms[j], arms[i] })
			road := &skirmishRoad{points: []Vec{origin, a}}
			var ammo Vec
			for _, arm := range arms {
				distance := float64(670 + r.IntN(241))
				if arm.B.Sub(arm.A).Len() < distance || !arm.dry(hub, distance) {
					continue
				}
				p := arm.at(hub, distance)
				if !safe(p) || !separateSite(road.points, p) {
					continue
				}
				// Avoid a pair of opposing roads that still reads as a line.
				if len(road.points) == 2 {
					if math.Abs(cross(a.Sub(origin).Unit(), p.Sub(origin).Unit())) < .5 {
						continue
					}
					ammo = arm.at(hub, 285)
				}
				if len(road.points) == 3 && math.Abs(cross(road.points[2].Sub(a).Unit(), p.Sub(a))) < 330 {
					continue
				}
				road.points = append(road.points, p)
				if len(road.points) == n+1 {
					break
				}
			}
			if len(road.points) < 4 {
				continue
			}
			// A deeper position on a long arm can also be reached cross-country.
			for _, arm := range append(arms, axis) {
				if len(road.points) == n+1 {
					break
				}
				distance := float64(1510 + r.IntN(151))
				if arm.B.Sub(arm.A).Len() < distance || !arm.dry(hub, distance) {
					continue
				}
				p := arm.at(hub, distance)
				if safe(p) && separateSite(road.points, p) {
					road.points = append(road.points, p)
				}
			}
			if len(road.points) != n+1 {
				continue
			}
			road.sites = []DepotSite{
				{"Forward workshop", atlasXY(axis.at(hub, first-170)), Workshop, 1},
				{"Ammunition depot", atlasXY(ammo), AmmoDepot, 0},
				{"Army camp", atlasXY(axis.at(hub, start+210)), VehiclePark, 0},
			}
			for i := range road.column {
				road.column[i] = axis.at(hub, start-10*float64(i))
			}
			ahead := origin.Add(a.Sub(origin).Unit().Mul(280))
			clear := true
			for _, at := range road.column[:2] {
				if _, wall := w.obstacle(at, ahead.Sub(at).Unit(), ahead.Sub(at).Len()); wall != nil {
					clear = false
				}
			}
			if clear {
				return road
			}
		}
	}
	return nil
}

func separateSite(points []Vec, p Vec) bool {
	for _, v := range points {
		if v.Sub(p).Len() < 610 {
			return false
		}
	}
	return true
}
