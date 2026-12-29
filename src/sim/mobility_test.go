package sim

import (
	"math"
	"testing"
)

func TestRoadSpeeds(t *testing.T) {
	for _, tc := range []struct {
		role string
		top  float64
	}{
		{"JEEP", 100}, {"AC", 89}, {"M3", 72}, {"M4", 48},
	} {
		w := Mission(0, 1)
		u := newAlly(tc.role, w.Player().Pos)
		w.Units[0] = u
		for range 4 * 60 {
			w.Step(Input{Gas: 1})
		}
		if !w.Road(u.Pos) || math.Abs(u.Speed*3.6-tc.top) > .001 {
			t.Errorf("%s reached %.2f km/h", u.Label(), 3.6*u.Speed)
		}
		// An independent map order should reach the same speed.
		u.Speed = 0
		w.MapMove([]int{0}, u.Pos.Add(V(0, -300)), Vec{}, false, false)
		peak := 0.
		for range 15 * 60 {
			w.Step(Input{})
			peak = max(peak, u.Speed)
		}
		if math.Abs(peak*3.6-tc.top) > .001 {
			t.Errorf("%s reached %.2f km/h under orders", u.Label(), 3.6*peak)
		}
		road, field := u.Pos, u.Pos.Add(V(30, 0))
		dryRoad := w.speedLimit(u)
		u.Pos = field
		dryField := w.speedLimit(u)
		w.Battle.Skirmish = &SkirmishConfig{Weather: Rain, Hour: 10}
		wetField := w.speedLimit(u)
		u.Pos = road
		wetRoad := w.speedLimit(u)
		if wetRoad >= dryRoad || dryField >= dryRoad || wetField/dryField >= wetRoad/dryRoad {
			t.Errorf("%s road %.2f to %.2f, field %.2f to %.2f", u.Label(), dryRoad, wetRoad, dryField, wetField)
		}
	}
}

// Use the training road and the same group orders as the tactical map.
func TestMixedColumn(t *testing.T) {
	for _, tc := range []struct {
		role   string
		count  int
		bridge bool
	}{
		{"JEEP", 3, false}, {"AC", 2, false}, {"M3", 2, false}, {"JEEP", 2, true},
	} {
		w := Mission(0, 1)
		w.Battle.Count = tc.count
		w.Units = w.Units[:tc.count]
		lead := w.Player()
		fast := newAlly(tc.role, w.Units[tc.count-1].Pos)
		w.Units[tc.count-1] = fast
		if tc.count == 3 {
			w.MoveGroup([]int{0, 1, 2}, lead.Pos.Add(V(0, -360)))
		} else {
			distance := 360.
			if tc.bridge {
				distance = 450
			}
			w.MapMove([]int{0, 1}, lead.Pos.Add(V(0, -distance)), V(1, 0), false, false)
		}
		passed := false
		for range 60 * 60 {
			w.Step(Input{})
			for i, u := range w.Units {
				for _, b := range w.Units[:i] {
					if u.Pos.Sub(b.Pos).Len() < separation(u, b) {
						t.Fatalf("collision during %s pass", fast.Label())
					}
				}
			}
			if fast.Pos.Z+8 < lead.Pos.Z && lead.Speed > 1 {
				passed = true
			}
		}
		if passed == tc.bridge {
			t.Errorf("%s pass=%v, bridge=%v", fast.Label(), passed, tc.bridge)
		}
		for _, u := range w.Units {
			if u.busy() || u.Pos.Sub(u.Goal).Len() > .3 {
				t.Errorf("%s did not reach its slot after %s maneuver, bridge=%v", u.Label(), fast.Label(), tc.bridge)
			}
		}
	}
}

// Fire identical series of shots at a Jeep approaching the gun. Head-on motion
// isolates tracking error from the time needed to cross the line of fire.
func TestEnemyTrackingAtSpeed(t *testing.T) {
	hits := func(speed float64) int {
		w := &World{Difficulty: 1, seed: 1944}
		target := w.spawn(Jeep, 0, 80, false)
		shooter := w.spawn(Pillbox, 0, -80, true)
		count := 0
		for range 500 {
			target.Pos, target.Speed, target.HP = V(0, 80), speed, 40
			shooter.Belts = [2]Belt{}
			w.fireAtContact(shooter, shooter.Gun(), Sight{Yaw: math.Pi}, 1.5, 1, Contact{Unit: target})
			for len(w.Shots) > 0 {
				target.Pos = target.Pos.Add(Forward(target.Yaw).Mul(speed * DT))
				w.advanceShots()
			}
			if target.HP < 40 {
				count++
			}
		}
		return count
	}
	still, medium, fast := hits(0), hits(50/3.6), hits(100/3.6)
	t.Logf("hits per 500 shots at 0, 50 and 100 km/h: %d, %d, %d", still, medium, fast)
	if still <= medium || medium <= fast || fast == 0 {
		t.Fatal("speed should reduce hit probability without granting immunity")
	}
}
