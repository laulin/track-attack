package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

// Static sectors retain the surviving wall and rubble. Loose sections are
// uploaded only on destruction and move independently until they settle.
type collapse struct {
	parts []rl.Model
}

func (c *collapse) close() {
	for _, m := range c.parts {
		rl.UnloadModel(m)
	}
}
func collapseModel(o sim.Object, index int) *collapse {
	var m mesh
	switch o.Kind {
	case sim.Tree:
		m.canopy(index)
		return &collapse{[]rl.Model{m.upload()}}
	case sim.House, sim.Church, sim.Hangar, sim.Bridge, sim.Hedge:
		o.HP = 1
		o.Vec = sim.Vec{}
		m.object(o, index)
	default:
		return nil
	}
	var chunks [4]mesh
	for j := 0; j < len(m.xyz); j += 9 {
		x := (m.xyz[j] + m.xyz[j+3] + m.xyz[j+6]) / 3
		z := (m.xyz[j+2] + m.xyz[j+5] + m.xyz[j+8]) / 3
		k := 0
		if x > 0 {
			k++
		}
		if z > 0 {
			k += 2
		}
		part := &chunks[k]
		part.xyz = append(part.xyz, m.xyz[j:j+9]...)
		part.rgba = append(part.rgba, m.rgba[j/3*4:j/3*4+12]...)
	}
	c := &collapse{}
	for _, chunk := range chunks {
		if len(chunk.xyz) > 0 {
			c.parts = append(c.parts, chunk.upload())
		}
	}
	return c
}
func fallAngle(t float64) float64 {
	v := min(1, max(0, t/1.26))
	bounce := max(0, t-1.26)
	return 1.53*v*v - .19*math.Abs(math.Sin(bounce*11))*math.Exp(-bounce*6)
}
func (s *scene) drawFalls(w *sim.World) {
	for index, c := range s.falls {
		o := w.Objects[index]
		t := float64(w.Tick-o.Destroyed) * sim.DT
		if o.Kind == sim.Tree {
			// Pivot at the broken trunk, then leave the crown on the ground.
			a := float64(index) * 2.399
			tr := rl.MatrixRotate(rl.NewVector3(float32(math.Cos(a)), 0, float32(math.Sin(a))), float32(fallAngle(t)))
			tr.M12, tr.M13, tr.M14 = float32(o.X), float32(.32*min(1, t)), float32(o.Z)
			s.transformed(c.parts[0], tr)
			continue
		}
		if t >= 2 {
			c.close()
			delete(s.falls, index)
			continue
		}
		for i, part := range c.parts {
			d := max(0, t-.11*float64(i))
			if o.Kind == sim.Hedge {
				d *= 2
			}
			side := float64(i%2)*2 - 1
			tr := rl.MatrixRotateXYZ(rl.NewVector3(float32(.19*d*d), 0, float32(side*.31*d*d)))
			tr.M12 = float32(o.X + .46*side*d)
			tr.M13 = float32(-6 * d * d)
			if o.Kind == sim.Church {
				tr.M13 *= 2.6
			}
			tr.M14 = float32(o.Z)
			s.transformed(part, tr)
		}
	}
}

func burnt(m mesh) rl.Model {
	m.parkWheels()
	for i := 0; i < len(m.rgba); i += 4 {
		v := m.rgba[i]/4 + 14
		m.rgba[i], m.rgba[i+1], m.rgba[i+2] = v+6, v, v-4
	}
	return m.upload()
}

func (s *scene) wreck(w *sim.World, u *sim.Unit) {
	t := float64(w.Tick-u.Destroyed) * sim.DT
	m := s.vehicle(modelID(u))
	yaw := m.heading(u.Yaw, u.Aim)
	centre := p(u.Pos.X, m.contacts.height(w, u.Pos, yaw), u.Pos.Z)
	s.draw(m.wreck.hull, centre, yaw)
	if m.wreck.turret.Meshes != nil {
		tilt, drop, offset := .1, -.17, 0.
		if u.Wreck == sim.TurretLoss {
			flight := min(t, 1.86)
			tilt = .87 * flight
			offset = 2.64 * flight
			drop = 8.24*flight - 4.9*flight*flight
		} else if u.Wreck == sim.CookOff {
			v := max(0, t-.7)
			tilt += .22 * min(1, v*2)
			drop += max(0, 3.8*v-4.9*v*v)
		}
		tr := rl.MatrixMultiply(rl.MatrixRotateZ(float32(tilt)), rl.MatrixRotateY(-float32(u.Aim)))
		pivot := u.Pos.Add(u.GunOffset(u.Yaw))
		tr.M12, tr.M13, tr.M14 = float32(pivot.X+offset-s.origin.X), float32(centre.y+drop+2.35*(1-math.Cos(tilt))), float32(pivot.Z-s.origin.Z)
		s.transformed(m.wreck.turret, tr)
	}
	if s.shadows.casting || t > 32 {
		return
	}
	// Hot gases lift the first fireball, followed by a drifting plume.
	strength := 1.
	if u.Wreck == sim.Burn {
		strength = .76
	}
	if u.Wreck == sim.CookOff && t > .7 {
		strength = 1.32
	}
	seed := u.Pos.X*.32 + u.Pos.Z
	if t < 10 {
		for j := range 17 {
			a := seed + float64(j)*2.399
			h := (1.68 + .72*math.Sin(a*4+t*16) + .31*math.Cos(t*21+a)) * strength * min(1, (10-t)*.65)
			base := centre.add(p(math.Sin(a)*.87, 1.53, math.Cos(a)*1.23))
			end := base.add(p(.32*math.Cos(a+t*7), h+.54, .31*math.Sin(a+t*9)))
			c := rgb([]int{0xffbc47, 0xcd4618, 0xe37227, 0xfb9027}[j%4])
			rl.DrawCylinderEx(base.relative(s.origin).vec(), end.relative(s.origin).vec(), .42, .022, 6, c)
			if j%3 == 0 {
				ember := math.Mod(t*2+a+1000, 1)
				at := end.add(p(ember*math.Sin(a), ember*2.7, math.Cos(t*3+a)*ember))
				rl.DrawCube(at.relative(s.origin).vec(), .04, .105, .04, c)
			}
		}
	}
	for j := range 32 {
		age := math.Mod(t-float64(j)*.115, 3.68)
		if age < 0 {
			continue
		}
		a := float64(j)*2.4 + seed
		width := .77 + age*.25
		at := centre.add(p(math.Sin(a+age*.6)*width, 2.38+age*3.4, math.Cos(a)*width)).add(s.fx.windDrift(age))
		color := []int{0x302d28, 0x514b42, 0x413d37}[j%3]
		opacity := .76 * min(1, (32-t)*.24) * (1 - age/3.68) * min(1, age*4)
		radius := (.38 + age*.57) * strength * (1 + .25*math.Sin(a))
		s.fx.cloud(at, radius*3, radius*3.35, soot, color, opacity)
	}
}
