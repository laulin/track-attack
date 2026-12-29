package sim

import (
	"math"
	"testing"
)

// Exercise the real Juno road graph without combat or other vehicles.
func TestBernieresToBretteville(t *testing.T) {
	w := Deploy(4, 1, Single, 0, nil)
	u := w.Player()
	w.Units = []*Unit{u}
	w.Battle.Count = 1
	u.Landing, u.Craft = false, nil
	u.Pos = Normandy.Places["BERNIERES"]
	dest := Normandy.Places["BRETTEVILLE"]
	u.Speed, u.Yaw = 0, dest.Sub(u.Pos).Heading()
	if !w.Order(0, dest) || len(u.Path) < 3 {
		t.Fatal("expected a multi-leg route from Bernières to Bretteville")
	}
	// The mapped route is about 5.4 km and includes sharp junctions.
	ticks := 0
	var distance, cruising float64
	for ; len(u.Path) > 0 && ticks < 10*60*60; ticks++ {
		v, pos, yaw := u.Speed, u.Pos, u.Yaw
		w.Tick++
		w.follow(u)
		if !w.Road(u.Pos) {
			t.Fatalf("left the road at %v", u.Pos)
		}
		if v-u.Speed > routeBraking*DT+1e-8 || u.Speed-v > routeAcceleration*DT+1e-8 || math.Abs(Delta(u.Yaw, yaw)) > hullTurnRate*DT+1e-8 {
			t.Fatalf("discontinuous movement at %v, %.2f to %.2f m/s", pos, v, u.Speed)
		}
		if u.Speed > 0 && u.Pos == pos {
			t.Fatalf("skipped movement at %v", pos)
		}
		if ticks > 5*60 && u.Pos.Sub(dest).Len() > arrivalRadius && u.Speed == 0 {
			t.Fatalf("stopped at an intermediate waypoint at %v", u.Pos)
		}
		step := u.Pos.Sub(pos).Len()
		distance += step
		if u.Speed >= w.speedLimit(u)*.95 {
			cruising += step
		}
	}
	// Measure distance at cruise. Faster dry straights take fewer ticks
	// while the same junctions still require braking.
	if cruising < .8*distance || ticks > 8*minute {
		t.Fatalf("cruised for %.0f/%.0f m, trip took %.1f s", cruising, distance, float64(ticks)*DT)
	}
	if len(u.Path) > 0 || u.Speed != 0 || u.Pos.Sub(dest).Len() > arrivalRadius {
		t.Fatalf("did not stop at Bretteville: %v, %.2f m/s", u.Pos, u.Speed)
	}
}

func TestGentleBendsKeepSpeed(t *testing.T) {
	w := &World{Roads: []Rect{{Vec{}, 400, 400}}}
	u := w.spawn(Sherman, 0, 0, false)
	u.Goal = V(0, -150)
	u.Path = []Vec{V(0, -30), V(2, -60), V(2, -90), V(0, -120), u.Goal}
	u.Speed = w.speedLimit(u) * .74
	cruise := u.Speed
	for tick := 0; tick < 30*60 && u.Pos.Sub(u.Goal).Len() > 20; tick++ {
		w.Tick++
		w.follow(u)
		if u.Speed < .95*cruise {
			t.Fatalf("slowed to %.2f m/s on a gentle bend at %v", u.Speed, u.Pos)
		}
	}
	if u.Pos.Sub(u.Goal).Len() > 20 {
		t.Fatal("did not traverse the bends")
	}
}

func TestRouteCornerAndTraffic(t *testing.T) {
	for _, name := range []string{"open", "wall", "parked tank", "damaged transmission", "Jeep"} {
		t.Run(name, func(t *testing.T) {
			w := &World{Roads: []Rect{{Vec{}, 200, 200}}}
			u := w.spawn(Sherman, 0, 0, false)
			corner := V(0, -50)
			u.Goal = V(60, -50)
			u.Path = []Vec{V(0, -20), V(0, -20), corner, u.Goal}
			switch name {
			case "wall":
				w.add(House, 7, -42, 10, 12)
			case "parked tank":
				w.spawn(Sherman, 0, -34, false)
			case "damaged transmission":
				u.Transmission, u.Left = true, true
			case "Jeep":
				u.Type = Jeep
			}
			u.Speed = w.speedLimit(u) * .74
			closest := math.Inf(1)
			for ticks := 0; len(u.Path) > 0 && ticks < 45*60; ticks++ {
				w.Tick++
				v := u.Speed
				w.follow(u)
				closest = min(closest, u.Pos.Sub(corner).Len())
				if v-u.Speed > routeBraking*DT+1e-8 {
					t.Fatalf("abrupt stop at %v from %.2f m/s", u.Pos, v)
				}
				if name != "parked tank" && len(u.Path) > 0 && u.Speed == 0 {
					t.Fatalf("unnecessary stop at %v", u.Pos)
				}
				if !w.Passable(u.Pos, u) || w.occupiedByTank(u) {
					t.Fatal("crossed an obstacle")
				}
			}
			if closest > 2 || len(u.Path) > 0 || u.Speed != 0 || u.Pos.Sub(u.Goal).Len() > arrivalRadius {
				t.Fatalf("missed turn or destination at %v", u.Pos)
			}
		})
	}
}

// This approach through Saint-Lô used to clip the corner of a building
// on the last few grid steps and repeatedly replan from the same spot.
func TestRouteBetweenBuildings(t *testing.T) {
	w := Deploy(6, 1, Single, 0, nil)
	u := w.Player()
	w.Units = []*Unit{u}
	w.Battle.Count = 1
	center := Normandy.Places["STLO"]
	u.Pos, u.Yaw = center.Add(V(64.47, 68.41)), -1.08
	dest := center.Add(V(-93.85, -5.24))
	if !w.Order(0, dest) {
		t.Fatal("no route across Saint-Lô")
	}
	for ticks := 0; len(u.Path) > 0 && ticks < 60*60; ticks++ {
		v := u.Speed
		w.Tick++
		w.follow(u)
		if u.Wait > 0 || v-u.Speed > routeBraking*DT+1e-8 {
			t.Fatalf("blocked near %v", u.Pos)
		}
	}
	if len(u.Path) > 0 || u.Pos.Sub(dest).Len() > arrivalRadius {
		t.Fatalf("failed to reach destination from %v", u.Pos)
	}
}
