package main

import "trackattack/src/sim"

// A frame interpolates only displayed movement. Aiming and firing always
// use the live simulation, including on frames without a fixed step.
type pose struct {
	unit                    *sim.Unit
	pos                     sim.Vec
	yaw, aim, pitch, stride float64
}

func currentPose(u *sim.Unit) pose {
	return pose{u, u.Pos, u.Yaw, u.Aim, u.Pitch, u.Stride}
}

func (s *scene) sample(w *sim.World) {
	s.previous = s.previous[:0]
	for _, u := range w.Units {
		s.previous = append(s.previous, currentPose(u))
	}
}

func (s *scene) pose(i int, u *sim.Unit) pose {
	v := currentPose(u)
	// Reinforcements can move existing units to different indices.
	if i >= len(s.previous) || s.previous[i].unit != u {
		return v
	}
	old := s.previous[i]
	t := s.fraction
	v.pos = old.pos.Add(v.pos.Sub(old.pos).Mul(t))
	v.yaw = old.yaw + sim.Delta(v.yaw, old.yaw)*t
	v.aim = old.aim + sim.Delta(v.aim, old.aim)*t
	v.pitch = old.pitch + (v.pitch-old.pitch)*t
	v.stride = old.stride + (v.stride-old.stride)*t
	return v
}
