package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Accumulate the displayed motion, including interpolation and reverse.
// A point x metres to the right travels distance - x*turn metres.
type wheelTravel struct {
	pos                 sim.Vec
	yaw, distance, turn float64
	height              float64
	ready               bool
}

func (t *wheelTravel) advance(pos sim.Vec, yaw float64, landing bool) {
	if t.ready && !landing {
		d := pos.Sub(t.pos)
		angle := sim.Delta(yaw, t.yaw)
		forward := sim.Forward(t.yaw + angle/2)
		t.distance += d.X*forward.X + d.Z*forward.Z
		t.turn += angle
	}
	t.pos, t.yaw, t.ready = pos, yaw, true
}

// Update once before the shadow and camera passes. Models are shared by
// variant, but each unit retains its own wheel angles when it stops.
func (s *scene) advanceWheels(w *sim.World) {
	for i, u := range w.Units {
		if u.HP <= 0 || u.Escaped || u.Arrival > w.Tick || u.Infantry() || u.Type == sim.Pillbox {
			continue
		}
		v := s.pose(i, u)
		yaw := v.yaw
		if m := s.vehicles[modelID(u)]; m != nil {
			yaw = m.heading(v.yaw, v.aim)
		}
		t := s.travel[u]
		t.advance(v.pos, yaw, u.Landing && (u.Craft == nil || !u.Craft.Beached))
		t.height = s.chassisHeight(w, v, yaw)
		s.travel[u] = t
	}
	if pos, yaw, visible := w.Recovery.Pose(s.fraction); visible {
		s.recoveryTravel.advance(pos, yaw, false)
		s.recoveryTravel.height = s.recoveryContacts.height(w, pos, yaw)
	} else {
		s.recoveryTravel = wheelTravel{}
	}
}

func (s *scene) drawChassis(model rl.Model, at point, yaw float64, t wheelTravel) {
	if !t.ready {
		s.draw(model, at, yaw)
		return
	}
	loc := s.travelLocation
	if s.shadows.casting {
		loc = s.shadows.travel
	}
	sh := s.worldShader()
	rl.SetShaderValue(sh, loc, []float32{float32(t.distance), float32(t.turn), 1}, rl.ShaderUniformVec3)
	s.draw(model, at, yaw)
	rl.SetShaderValue(sh, loc, []float32{0, 0, 0}, rl.ShaderUniformVec3)
}

// Wheel vertices share a pivot and radius. Each track segment instead carries
// its start and end distances along the belt and a negative link pitch.
type runningPart struct {
	first, last        int
	pivot              point
	radius, start, end float64
}

func (m *mesh) rolling(first int, x, y, z, r float64) {
	m.parts = append(m.parts, runningPart{first: first / 3, last: len(m.xyz) / 3, pivot: m.origin.add(p(x, y, z)), radius: r})
}

// World lighting derives normals from screen derivatives, leaving the
// normal attribute free for axle positions. Static vertices use zero UVs.
func (m mesh) runningGear(uv []float32) []float32 {
	if len(m.parts) == 0 {
		return nil
	}
	pivots := make([]float32, len(m.xyz))
	for _, part := range m.parts {
		for i := part.first; i < part.last; i++ {
			pivots[i*3], pivots[i*3+1], pivots[i*3+2] = float32(part.pivot.x), float32(part.pivot.y), float32(part.pivot.z)
			uv[i*2+1] = float32(part.radius)
			if part.radius < 0 {
				// quad emits ABC, ACD. A and D share the first station.
				d := part.start
				switch (i - part.first) % 6 {
				case 1, 2, 4:
					d = part.end
				}
				uv[i*2] = float32(d)
			}
		}
	}
	return pivots
}

type trackNode struct{ outer, inner point }

// Follow the ground run from nose to tail. Fit a whole number of links
// around the loop so the moving pattern joins across the closing edge.
func (m *mesh) trackBelt(x, width, spacing float64, path []trackNode) {
	at := func(q point, x float64) point { q.x = x; return q }
	length := func(a, b trackNode) float64 {
		return math.Hypot(b.outer.y-a.outer.y, b.outer.z-a.outer.z)
	}
	total := 0.
	for i, a := range path {
		total += length(a, path[(i+1)%len(path)])
	}
	pitch := total / math.Round(total/spacing)
	d := 0.
	for i, a := range path {
		b := path[(i+1)%len(path)]
		next := d + length(a, b)
		for _, s := range sides {
			center := s * x
			if a.outer.y == 0 {
				m.contact(center, a.outer.z)
			}
			left, right := center-width/2, center+width/2
			first := len(m.xyz) / 3
			m.quad(at(a.outer, right), at(b.outer, right), at(b.outer, left), at(a.outer, left), iron)
			m.quad(at(a.outer, left), at(b.outer, left), at(b.inner, left), at(a.inner, left), iron)
			m.quad(at(a.inner, right), at(b.inner, right), at(b.outer, right), at(a.outer, right), iron)
			m.parts = append(m.parts, runningPart{
				first: first, last: len(m.xyz) / 3, pivot: p(center, 0, 0),
				radius: -pitch, start: d, end: next,
			})
			m.quad(at(a.inner, left), at(b.inner, left), at(b.inner, right), at(a.inner, right), rubber)
		}
		d = next
	}
}

// Wrecks and showroom models don't use the motion shader. Keep the raised
// bars on their tracks and skip uploading axle data for these static meshes.
func (m *mesh) parkWheels() {
	for _, part := range m.parts {
		if part.radius >= 0 {
			continue
		}
		// The first face spans the width of the belt from right to left.
		v := m.xyz[3*part.first:]
		pitch := -part.radius
		for d := (math.Floor(part.start/pitch+.5) + .5) * pitch; d < part.end; d += pitch {
			t := (d - part.start) / (part.end - part.start)
			y := float64(v[1]) + t*float64(v[4]-v[1])
			z := float64(v[2]) + t*float64(v[5]-v[2])
			m.rod(p(float64(v[0])+.008, y, z), p(float64(v[6])-.008, y, z), pitch*.09, pitch*.09, 4, rubber)
		}
	}
	m.parts = nil
}
