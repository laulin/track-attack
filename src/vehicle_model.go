package main

import (
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Early campaign saves recorded only the map label, normally the role.
// A marker without either field retains the original Sherman fallback.
func wreckID(w sim.Wreck) vehicleID {
	if w.Type == sim.Sherman && w.Role == "" && w.Label != "" {
		for _, cards := range catalogue {
			for _, card := range cards {
				if card.role == w.Label && card.kind != barge {
					return vehicleID{card.kind, card.role}
				}
			}
		}
	}
	return vehicleID{w.Type, w.Role}
}

type vehicleModel struct {
	hull, turret rl.Model
}

func (v *vehicleMesh) upload(upload func(mesh) rl.Model) vehicleModel {
	m := vehicleModel{hull: upload(v.hull)}
	if len(v.turret.xyz) > 0 {
		m.turret = upload(v.turret)
	}
	return m
}

func (m vehicleModel) close() {
	rl.UnloadModel(m.hull)
	if m.turret.Meshes != nil {
		rl.UnloadModel(m.turret)
	}
}

type fieldModel struct {
	live, wreck vehicleModel
	contacts    footprint
	onboard     rl.Model // open turret for tanks or full cab and rear bed for half-tracks
	antenna     aerialMount
	fixed       bool
}

func (m *fieldModel) heading(yaw, aim float64) float64 {
	if m.fixed {
		return aim
	}
	return yaw
}

func (s *scene) drawHull(m *fieldModel, v pose, at point) {
	s.drawChassis(m.live.hull, at, m.heading(v.yaw, v.aim), s.travel[v.unit])
	if v.unit.Role == "DD" && v.unit.Landing {
		s.draw(s.gear["DD"], at, v.yaw)
	}
}

// The mesh stays in its neutral pose for the showroom. In the field the
// trunnions move with the hull while the barrel follows the actual bore.
func stugGunTransform(at point, yaw, aim, pitch float64) rl.Matrix {
	pivot := sim.Forward(yaw).Mul(sim.StuGPivot)
	t := rl.MatrixTranslate(0, -sim.StuGHeight, sim.StuGPivot)
	t = rl.MatrixMultiply(t, rl.MatrixRotateX(float32(pitch)))
	t = rl.MatrixMultiply(t, rl.MatrixRotateY(-float32(aim)))
	t.M12 += float32(at.x + pivot.X)
	t.M13 += float32(at.y + sim.StuGHeight)
	t.M14 += float32(at.z + pivot.Z)
	return t
}

// Created once per variant, including reinforcements absent at scene load.
// Build the interior only for vehicles actually visited by the player.
func (s *scene) vehicle(id vehicleID) *fieldModel {
	if m := s.vehicles[id]; m != nil {
		return m
	}
	v := id.finish(false, s.winter)
	s.fx.muzzles[id] = v.muzzle
	m := &fieldModel{contacts: v.hull.contacts, antenna: v.antenna, fixed: v.fixedGun(), live: v.upload(mesh.upload)}
	if (&sim.Unit{Role: id.role}).CasemateGun() {
		// A burnt-out casemate cannot throw a turret, even on cook-off.
		v.hull.xyz = append(v.hull.xyz, v.turret.xyz...)
		v.hull.rgba = append(v.hull.rgba, v.turret.rgba...)
		v.turret = mesh{}
	}
	// burnt recolours the CPU slices after the intact model is uploaded.
	m.wreck = v.upload(burnt)
	s.vehicles[id] = m
	return m
}
