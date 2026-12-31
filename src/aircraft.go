package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A low-wing single-seat fighter. The propeller rotates on the local Z
// axis independently of the aircraft's pitch, bank and turn.
func (s *scene) loadFighter() {
	body, propeller := fighterMeshes()
	hostile, _ := buildFighter(true)
	s.gear["raider"] = hostile.upload()
	s.gear["fighter"] = body.upload()
	s.gear["propeller"] = propeller.upload()
}

func fighterMeshes() (mesh, mesh) { return buildFighter(false) }
func buildFighter(hostile bool) (mesh, mesh) {
	var m mesh
	olive, belly, dark, white, yellow := 0x535838, 0x939e96, 0x292c23, 0xe3debd, 0xecad30
	if hostile {
		olive, belly, white = 0x465056, 0x899aa3, 0x596567
	}
	m.tube(0, 0, 5.6, 4.7, .19, .81, olive)
	m.tube(0, 0, .9, 4.6, .81, .87, olive)
	m.tube(0, 0, -3.7, .54, .87, .79, yellow)
	m.tube(0, 0, -4.24, .05, .74, .74, dark)
	m.tube(0, 0, -4.29, .62, .34, .06, olive)
	m.taper(0, .61, -.3, 1.14, .72, 2.52, .68, 1.1, .05, 0x435f68)
	m.box(0, 1.32, -.25, .68, .045, 1.13, olive)
	m.box(0, .74, -.55, 1, .62, .09, olive)
	m.taper(0, .06, 4.56, .31, 1.89, 2.76, .14, .56, .63, olive)
	m.taper(0, 1.95, 5.19, .145, .16, .56, .12, .43, .06, yellow)
	m.box(0, -.81, -2.95, .83, .47, 1.03, dark)
	for _, side := range []float64{-1, 1} {
		// Spanwise sections include dihedral, invasion stripes and tips.
		foil := func(x0, x1, span, lead, depth, rise float64, col int) {
			at := func(x float64, back, top bool) point {
				t := x / span
				y := -.3 + .49*t
				z := lead + .83*t
				if back {
					z += depth * (1 - .63*t)
				}
				if top {
					y += .31 - .2*t
				}
				return p(side*x, y+rise, z)
			}
			a, b, c, d := at(x0, false, false), at(x1, false, false), at(x1, true, false), at(x0, true, false)
			e, f, g, h := at(x0, false, true), at(x1, false, true), at(x1, true, true), at(x0, true, true)
			if side < 0 {
				a, b, c, d, e, f, g, h = b, a, d, c, f, e, h, g
			}
			lower := col
			if col == olive {
				lower = belly
			}
			m.quad(a, b, c, d, lower)
			m.quad(e, h, g, f, col)
			m.quad(a, e, f, b, shade(col, .79))
			m.quad(c, g, h, d, shade(col, .67))
			m.quad(b, f, g, c, col)
			m.quad(d, h, e, a, col)
		}
		x := .2
		for i, end := range []float64{1.8, 2.18, 2.56, 2.94, 3.32, 3.7, 6.12, 6.54} {
			foil(x, end, 6.54, -2.4, 3.56, 0, []int{olive, white, dark, white, dark, white, olive, yellow}[i])
			x = end
		}
		foil(.05, 2.49, 2.49, 3.6, 1.63, .43, olive)
		for j := range 3 {
			m.tube(side*(2.55+.25*float64(j)), -.02, -1.7, .63, .057, .05, dark)
		}
		m.box(side*2.7, -.53, -.89, .16, .46, 1.22, olive)
		m.box(side*.77, .1, -2.64, .18, .18, 1.28, dark)
	}
	body := m
	m = mesh{}
	for i := range 4 {
		angle := float64(i) * math.Pi / 2
		at := func(r, w float64) point {
			return p(r*math.Cos(angle)-w*math.Sin(angle), r*math.Sin(angle)+w*math.Cos(angle), -4.42)
		}
		for j, col := range []int{dark, yellow} {
			a, b := []float64{.18, 1.78}[j], []float64{1.78, 1.96}[j]
			m.quad(at(a, -.12), at(b, -.07), at(b, .09), at(a, .12), col)
			m.quad(at(a, .12), at(b, .09), at(b, -.07), at(a, -.12), col)
		}
	}
	return body, m
}

func (s *scene) drawAircraft(w *sim.World) {
	if w.Battle != nil && w.Battle.Field != nil {
		f := w.Battle.Field
		if f.Raid != nil {
			s.drawPass(w, f.Raid)
		}
	}
	s.drawPass(w, w.Flight)
}
func (s *scene) drawPass(w *sim.World, run *sim.AirRun) {
	if run == nil {
		return
	}
	t := run.Time(w.Tick, s.fraction)
	v := run.Pose(t)
	at := v.Pos.Sub(s.origin)
	frame := rl.MatrixMultiply(rl.MatrixRotateZ(float32(v.Bank)), rl.MatrixRotateX(float32(v.Pitch)))
	frame = rl.MatrixMultiply(frame, rl.MatrixRotateY(-float32(v.Yaw)))
	frame.M12, frame.M13, frame.M14 = float32(at.X), float32(v.Height), float32(at.Z)
	model := "fighter"
	if run != w.Flight {
		model = "raider"
	}
	if run == w.Flight || w.Battle.Field.Hits < 3 {
		s.transformed(s.gear[model], frame)
		s.transformed(s.gear["propeller"], rl.MatrixMultiply(rl.MatrixRotateZ(float32(t*112)), frame))
	}
	if s.shadows.casting {
		return
	}
	for i := range run.Points {
		pos, height, ok := run.Round(i, t)
		if !ok {
			continue
		}
		head := p(pos.X, height, pos.Z).relative(s.origin)
		age := t - run.Release(i)
		if age <= 0 {
			continue
		}
		behind := func(dt float64) point {
			q, h, _ := run.Round(i, max(run.Release(i), t-dt))
			return p(q.X, h, q.Z).relative(s.origin)
		}
		switch run.Mode {
		case sim.Strafe:
			if age < .03 {
				rl.DrawSphere(behind(age).vec(), .39, rgb(0xffdc73))
			}
		case sim.Rockets:
			rl.DrawCylinderEx(behind(.01).vec(), head.vec(), .17, .09, 6, rgb(0xffdd85))
			for j := 1; j <= 14; j++ {
				d := float64(j) * .024
				q, h, live := run.Round(i, t-d)
				if !live {
					break
				}
				tail := p(q.X, h, q.Z).relative(s.origin)
				rl.DrawCylinderEx(tail.vec(), behind(d-.024).vec(), float32(.14+d), float32(.12+d), 5, rl.Fade(rgb(0xe4ddca), float32(.77-1.9*d)))
			}
		case sim.Bomb:
			tail := behind(.027)
			rl.DrawCylinderEx(tail.vec(), head.vec(), .26, .34, 9, rgb(0x47492c))
			rl.DrawSphere(head.vec(), .34, rgb(0x383c25))
			if age > .027 {
				rl.DrawCylinderEx(behind(.036).vec(), tail.vec(), .44, .2, 6, rgb(0x575637))
			}
		}
	}
}
