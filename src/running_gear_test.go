package main

import (
	"math"
	"testing"
	"trackattack/src/sim"
)

func TestWheelTravel(t *testing.T) {
	var travel wheelTravel
	start := sim.V(80, 45)
	travel.advance(start, math.Pi/2, false)
	travel.advance(sim.V(83, 45), math.Pi/2, false)
	if travel.distance != 3 || travel.turn != 0 {
		t.Fatal("wheel travel should follow the hull heading", travel)
	}
	stopped := travel
	travel.advance(stopped.pos, stopped.yaw, false)
	if travel != stopped {
		t.Fatal("stationary vehicle changed wheel phase")
	}
	travel.advance(start, math.Pi/2, false)
	if travel.distance != 0 {
		t.Fatal("reversing should unwind the wheels")
	}
	travel.advance(sim.V(100, 50), math.Pi-.1, true)
	if travel.distance != 0 || travel.turn != 0 {
		t.Fatal("vehicle rolled while aboard landing craft")
	}
	travel.advance(travel.pos, -math.Pi+.1, false)
	if travel.distance != 0 || math.Abs(travel.turn-.2) > 1e-8 {
		t.Fatal("pivot should follow the shortest turn across the heading wrap", travel)
	}
}

func TestIndependentWheelTravel(t *testing.T) {
	a, b := &sim.Unit{HP: 1}, &sim.Unit{HP: 1}
	w := &sim.World{Units: []*sim.Unit{a, b}}
	s := scene{travel: make(map[*sim.Unit]wheelTravel), fraction: .25}
	s.sample(w)
	s.advanceWheels(w)
	a.Pos.Z = -2
	b.Aim = 1
	s.advanceWheels(w)
	if s.travel[a].distance != .5 || s.travel[b].distance != 0 || s.travel[b].turn != 0 {
		t.Fatal("travel must follow each displayed chassis independently of its turret")
	}
}

func TestRunningGear(t *testing.T) {
	for _, tc := range []struct {
		id      vehicleID
		wheels  int
		tracked bool
	}{
		{vehicleID{sim.Jeep, ""}, 4, false},
		{vehicleID{sim.Truck, "TRUCK"}, 4, false},
		{vehicleID{sim.Stuart, "AC"}, 6, false},
		{vehicleID{sim.Sherman, "M4"}, 22, true},
		{vehicleID{sim.Stuart, ""}, 16, true},
		{vehicleID{sim.HalfTrack, "M3"}, 16, true},
		{vehicleID{sim.PanzerII, "HT"}, 18, true},
	} {
		m := tc.id.build(false).hull
		uv := make([]float32, len(m.xyz)/3*2)
		pivots := m.runningGear(uv)
		wheels := 0
		var length, pitch [2]float64
		for _, part := range m.parts {
			if part.radius > 0 {
				wheels++
				// Every vertex of a wheel must use the same axle, including
				// the scaled, offset Stuart hull and the M3's tire blocks.
				for i := part.first; i < part.last; i++ {
					r := math.Hypot(float64(m.xyz[3*i+1]-pivots[3*i+1]), float64(m.xyz[3*i+2]-pivots[3*i+2]))
					if r > float64(uv[2*i+1])+.05 {
						t.Fatalf("%v: vertex outside wheel radius", tc.id)
					}
				}
				continue
			}
			side := 0
			if part.pivot.x > 0 {
				side = 1
			}
			if part.start != length[side] || part.end <= part.start || pitch[side] != 0 && pitch[side] != -part.radius {
				t.Fatalf("%v: discontinuous track", tc.id)
			}
			length[side], pitch[side] = part.end, -part.radius
		}
		if wheels != tc.wheels || (length[0] > 0) != tc.tracked || length[0] != length[1] {
			t.Fatalf("%v: got %d wheels and track lengths %v", tc.id, wheels, length)
		}
		if tc.tracked && math.Abs(math.Remainder(length[0], pitch[0])) > 1e-8 {
			t.Fatalf("%v: partial link at track seam", tc.id)
		}
	}
}
