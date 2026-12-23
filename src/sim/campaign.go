package sim

import (
	"fmt"
	"math"
	"slices"
)

type Brief struct{ Title, Area, Goal, Hint string }

var Missions = []Brief{
	{"The church depot", "Vire hedgerows", "Reach the flag with any vehicle.", "Cross the bridge. Take the street to the depot or go around through the orchard."},
	{"The convoy route", "Les Ormes crossroads", "Destroy both trucks in the convoy.", "Watch the east-west road in D4. The Stuart can cut across the fields."},
	{"The last square", "Saint-Aubin village", "Destroy the Tiger and take the square.", "Head for the eastern district. Artillery can destroy the side bridge."},
}

func Mission(index, difficulty int) *World {
	w := createWorld(index > 0)
	w.Mission = index
	w.Difficulty = difficulty
	if index == 0 {
		return w
	}
	w.Units = w.Units[:6]
	if index == 1 {
		w.Active = 5
		w.Roads = append(w.Roads, Rect{V(-18, -31), 243, 11}, Rect{V(-73, 88), 9, 154})
		w.clear(Rect{V(-18, -31), 245, 15})
		w.clear(Rect{V(-73, 88), 12, 154})
		w.add(Bridge, -73, River, 11, 24)
		w.spawn(Truck, -116, -31, true)
		w.spawn(Truck, -132, -31, true)
		w.spawn(PanzerIV, -64, -13, true)
		w.spawn(PanzerII, 22, -23, true)
		w.spawn(Pillbox, -55, 19, true)
	} else {
		w.Flag = V(102, -66)
		w.Depot = V(122, -66)
		w.clear(Rect{V(102, 22), 14, 286})
		w.clear(Rect{V(87, -66), 92, 15})
		w.clear(Rect{V(52, 115), 115, 14})
		w.clear(Rect{V(118, -66), 32, 24})
		w.Roads = append(w.Roads, Rect{V(102, 22), 10, 286}, Rect{V(87, -66), 92, 10}, Rect{V(52, 115), 115, 10})
		w.add(Bridge, 102, River, 11, 24)
		w.add(Hangar, w.Depot.X, w.Depot.Z, 15, 14)
		for _, x := range []float64{84, 121} {
			for _, z := range []float64{-101, -85, -47, -25, 0} {
				w.clear(Rect{V(x, z), 16, 15})
				w.add(House, x, z, 12, 10)
			}
		}
		w.spawn(Tiger, 97, -81, true)
		w.spawn(PanzerIV, 47, -65, true)
		w.spawn(PanzerII, 0, 2, true)
		w.spawn(Pillbox, 89, 13, true)
	}
	return w
}
func (w *World) clear(area Rect) {
	w.Objects = slices.DeleteFunc(w.Objects, func(o Object) bool {
		return math.Abs(o.X-area.X) < (area.W+o.W)/2 && math.Abs(o.Z-area.Z) < (area.D+o.D)/2
	})
}
func (w *World) remaining(k Vehicle) int {
	count := 0
	for _, u := range w.Units {
		if u.Type == k && u.HP > 0 {
			count++
		}
	}
	return count
}
func (w *World) goalMet() bool {
	switch w.Mission {
	case 1:
		return w.remaining(Truck) == 0
	case 2:
		return w.Captured && w.remaining(Tiger) == 0
	default:
		return w.Captured
	}
}
func (w *World) Objective() string {
	if w.Battle != nil {
		return w.Battle.Op().Victory
	}
	if w.Won {
		return "Mission complete"
	}
	if w.Mission == 1 {
		return fmt.Sprintf("Trucks remaining    %d / 2", w.remaining(Truck))
	}
	if w.Mission == 2 && w.Captured {
		return "Destroy the Tiger"
	}
	return fmt.Sprintf("Take the flag   %d m", int(w.Flag.Sub(w.Player().Pos).Len()))
}
func (w *World) convoy() {
	// Vehicles shuttle along the east-west supply road until intercepted.
	for i, u := range w.Units {
		if u.Type != Truck || u.HP <= 0 {
			continue
		}
		t := float64(w.Tick)*DT*5 + float64(7-i)*16
		x := -132 + 211 - math.Abs(math.Mod(t, 422)-211)
		u.Yaw = math.Copysign(math.Pi/2, x-u.Pos.X)
		u.Pos.X = x
	}
}
