package main

import (
	"math"
	"testing"
	"trackattack/src/sim"
)

// Check every contact independently. A low point on a rear track must
// not mask a floating front tire, trailer wheel or opposite track.
func TestVehicleGroundContact(t *testing.T) {
	for _, cards := range catalogue {
		for _, card := range cards {
			if card.kind < 0 || card.kind == sim.Pillbox {
				continue
			}
			t.Run(card.name, func(t *testing.T) {
				var m mesh
				if card.role == "RECOVERY" {
					m = recoveryHalfTrack()
				} else {
					m = vehicleID{card.kind, card.role}.build(false).hull
				}
				if len(m.contacts) < 4 {
					t.Fatalf("missing ground contacts: %v", m.contacts)
				}
				for _, at := range m.contacts {
					if !touchesGround(m, at) {
						t.Errorf("no continuous ground contact at %v", at)
					}
				}
			})
		}
	}
}

func touchesGround(m mesh, at sim.Vec) bool {
	for _, part := range m.parts {
		if part.pivot.x != at.X {
			continue
		}
		if part.radius < 0 {
			for i := part.first; i < part.last; i++ {
				if math.Abs(float64(m.xyz[3*i+2])-at.Z) < 1e-5 && m.xyz[3*i+1] == 0 {
					return true
				}
			}
			continue
		}
		if part.pivot.z != at.Z {
			continue
		}
		// Rotate the same vertices as the shader, including tire blocks.
		for degree := range 360 {
			sn, cs := math.Sincos(float64(degree) * math.Pi / 180)
			low := math.Inf(1)
			for i := part.first; i < part.last; i++ {
				y := float64(m.xyz[3*i+1]) - part.pivot.y
				z := float64(m.xyz[3*i+2]) - part.pivot.z
				low = min(low, part.pivot.y+y*cs+z*sn)
			}
			if low > 1e-6 || low < -.03 {
				return false
			}
		}
		return true
	}
	return false
}

func TestVehicleSurfaceHeight(t *testing.T) {
	w := sim.Mission(0, 1)
	road := w.Player().Pos
	if got := surfaceHeight(w, road); math.Abs(got-roadHeight) > 1e-6 {
		t.Fatalf("road at %v: got %f", road, got)
	}
	field := road.Add(sim.V(20, 0))
	if got := surfaceHeight(w, field); got != fieldHeight {
		t.Fatalf("field at %v: got %f", field, got)
	}
	bridge := sim.Normandy.Places["TOURMAUVILLE"]
	if got := surfaceHeight(sim.Deploy(19, 1, sim.Single, 0, nil), bridge); got != bridgeHeight {
		t.Fatalf("bridge at %v: got %f", bridge, got)
	}
}

func TestVehicleShoulderAndRecovery(t *testing.T) {
	w := sim.Mission(0, 1)
	road := w.Player().Pos
	var shoulder sim.Vec
	for i := 1; i <= 200; i++ {
		q := road.Add(sim.V(.1*float64(i), 0))
		if math.Abs(surfaceHeight(w, q)-shoulderHeight) < 1e-6 {
			shoulder = q
			break
		}
	}
	if shoulder == (sim.Vec{}) {
		t.Fatal("missing shoulder beside training road")
	}
	jeep := vehicleID{sim.Jeep, ""}.build(false).hull
	if got := jeep.contacts.height(w, shoulder.Add(sim.V(.2, 0)), 0); got != fieldHeight {
		t.Fatalf("outside wheels lifted over the field at the roadside: %v", got)
	}
	s := scene{recoveryContacts: recoveryHalfTrack().contacts, travel: make(map[*sim.Unit]wheelTravel)}
	w.Recovery = sim.Recovery{Phase: sim.OnSite, Pos: road.Add(sim.V(20, 0)), Approach: road}
	s.advanceWheels(w)
	if s.recoveryTravel.height != fieldHeight {
		t.Fatal("recovery half-track is off the ground")
	}
}

func TestLandingVehicleHeight(t *testing.T) {
	w := sim.Deploy(1, 1, sim.Single, 0, nil)
	u := w.Player()
	s := scene{}
	if got := s.chassisHeight(w, currentPose(u), u.Yaw); got != deckHeight {
		t.Fatalf("expected craft deck, got %v", got)
	}
	u.Craft.Beached = true
	u.Pos = u.Craft.Exit()
	if got := s.chassisHeight(w, currentPose(u), u.Yaw); got != fieldHeight {
		t.Fatalf("expected beach, got %v", got)
	}
}
