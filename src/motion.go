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
	samples, t := s.previous, s.fraction
	if s.remote != nil && u != s.local {
		samples, t = s.remote, s.blend
	}

	if i >= len(samples) || samples[i].unit != u {
		return v
	}
	old := samples[i]
	v.pos = old.pos.Add(v.pos.Sub(old.pos).Mul(t))
	v.yaw = old.yaw + sim.Delta(v.yaw, old.yaw)*t
	v.aim = old.aim + sim.Delta(v.aim, old.aim)*t
	v.pitch = old.pitch + (v.pitch-old.pitch)*t
	v.stride = old.stride + (v.stride-old.stride)*t
	if u == s.local {
		v.pos = v.pos.Add(s.correction.Mul(1 - s.blend))
	}
	return v
}

// Interpolate remote vehicles from their displayed pose, independently
// of the fixed-step interpolation used by the predicted local driver.
func (s *scene) remember(w *sim.World) {
	s.buffer = s.buffer[:0]
	for i, u := range w.Units {
		s.buffer = append(s.buffer, s.pose(i, u))
	}
}

func (s *scene) reconcile(w *sim.World, old pose) {
	s.remote, s.buffer = s.buffer, s.remote
	residual := s.correction.Mul(1 - s.blend)
	s.local = nil
	s.correction = sim.Vec{}
	if !s.observing {
		s.local = w.Player()
		if old.unit == s.local && w.Active < len(s.remote) {
			d := old.pos.Add(residual).Sub(s.local.Pos)
			if d.Len() < 3 {
				s.correction = d
			}
		}
	}
	s.blend = 0
}
