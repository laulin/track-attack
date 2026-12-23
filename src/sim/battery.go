package sim

import (
	"math"
	"strings"
)

// Some batteries (notably the guns moved inland at Pointe du Hoc) are
// several hundred metres from the map label. Use the actual gun group.
func (g Group) battery() bool {
	if strings.Contains(g.Composition, "ART") || strings.Contains(g.Composition, "FLAK") {
		return true
	}
	site, ok := Normandy.Site(g.XY.Pos())
	return ok && site.Type == "BT" && (strings.Contains(g.Composition, "CAS") || strings.Contains(g.Composition, "BUNK"))
}

// A scripted bombardment needs at least one operational gun. Escorting
// infantry and MG teams cannot continue the barrage on their own.
func (w *World) batteryReady(group int) bool {
	for _, u := range w.Units {
		if u.Enemy && u.Group == group && (u.Role == "ART" || u.Role == "CAS") && w.present(u) && !u.Suppressed(w.Tick) {
			return true
		}
	}
	return false
}

// Put the guns in staggered rows with a central passage. The MG teams
// cover the two flanks, subject to the same lane checks as other nests.
func batterySlot(center, front Vec, slot int, nest bool) Vec {
	side := float64(2*(slot%2) - 1)
	x, z := side*(9+float64(slot%4/2)*19), float64(slot%4/2)*6-19*float64(slot/4)
	if nest {
		x, z = side*(21+float64(slot/2)*15), 25
	}
	return center.Add(front.Mul(z)).Add(V(-front.Z, front.X).Mul(x))
}

func offRoad(at Vec) bool { return !Normandy.road(at, 4) && !Normandy.river(at, 4) }

func (w *World) guardBatteries() {
	for i, g := range w.Battle.Op().Enemies {
		if !g.battery() {
			continue
		}
		guns, nests := 0, 0
		for _, u := range w.Units {
			if !u.Enemy || u.Group != i+1 || u.Escaped || u.Moving || u.Type != Pillbox {
				continue
			}
			if u.Role == "MG" {
				nests++
			} else {
				guns++
			}
		}
		if nests != 0 || guns < 3 {
			continue
		}
		center := g.XY.Pos()
		front := w.approach(center).Sub(center).Unit()
		for j := range min(2, 1+w.Difficulty) {
			at := batterySlot(center, front, j, true)
			u := w.spawn(Pillbox, at.X, at.Z, true)
			// Like the infantry's escort, these teams are not extra targets for
			// objectives which specifically require destroying the batteries.
			u.Role, u.Group, u.Escort = "MG", i+1, true
			u.Yaw, u.Aim = front.Heading(), front.Heading()
			w.placeIf(u, at, offRoad)
		}
	}
}

// Field works are low scenery, passable by tracked vehicles. Keep roads
// open and avoid placing a length of wire through an existing emplacement.
type FieldWork struct {
	Vec
	Yaw  float64
	Wire bool
}

func (w *World) BatteryWorks() []FieldWork {
	var works []FieldWork
	for i, g := range w.Battle.Op().Enemies {
		if !g.battery() {
			continue
		}
		var axis Vec
		for _, u := range w.Units {
			if u.Enemy && u.Group == i+1 && u.Type == Pillbox && !u.Moving {
				axis = Forward(u.Yaw)
				break
			}
		}
		if axis == (Vec{}) {
			continue
		}
		center := g.XY.Pos()
		place := func(angle, radius float64, wire bool) {
			yaw := axis.Heading() + angle
			at := center.Add(Forward(yaw).Mul(radius))
			half := 5.
			if wire {
				half = 7
			}
			tangent := Forward(yaw + math.Pi/2)
			for _, d := range []float64{-half, 0, half} {
				q := at.Add(tangent.Mul(d))
				if !Inside(q) || Sea(q) || Normandy.road(q, 3) || Normandy.river(q, 3) {
					return
				}
			}
			for o := range w.Near(at, at, half+2) {
				if o.Kind != Hedge && o.Contains(at, half+2) {
					return
				}
			}
			for _, u := range w.Units {
				if u.Type == Pillbox && u.Pos.Sub(at).Len() < half+4 {
					return
				}
			}
			works = append(works, FieldWork{at, yaw, wire})
		}
		for j := -10; j <= 10; j++ {
			if (j+10)%5 != 2 {
				place(float64(j)*.235, 60, true)
			}
			if j%3 == 0 {
				place(float64(j)*.26+.09, 43, false)
			}
		}
	}
	return works
}
