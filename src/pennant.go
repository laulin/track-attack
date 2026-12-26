package main

import (
	"math"
	"slices"
	"trackattack/src/lan"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Roster slots stay the same across seat changes on every peer.
var playerColors = [sim.MaxPlayers]int{0xffcd38, 0x49dfff, 0xff80d2, 0x92f054}

type playerMark struct {
	unit  *sim.Unit
	name  string
	color int
}

type playerMarks [sim.MaxPlayers]playerMark

func markPlayers(w *sim.World, roster lan.Roster) (marks playerMarks) {
	for slot, player := range roster {
		i := player.Vehicle
		if player.Name == "" || i < 0 || i >= w.Pilots() || i >= len(w.Units) {
			continue
		}
		u := w.Units[i]
		if !u.Enemy && u.HP > 0 && !u.Escaped && u.Arrival <= w.Tick {
			marks[slot] = playerMark{u, player.Name, playerColors[slot]}
		}
	}
	return marks
}

func (marks *playerMarks) lookup(u *sim.Unit) playerMark {
	for i := range marks {
		if marks[i].unit == u {
			return marks[i]
		}
	}
	return playerMark{}
}

type aerialMount struct {
	tip    point
	turret bool
}

func (v *vehicleMesh) aerial(part *mesh, x, y, z, h float64) {
	v.antenna = aerialMount{part.aerial(x, y, z, h), part == &v.turret}
}

func (m aerialMount) position(v pose, at point) point {
	yaw := v.yaw
	if m.turret {
		yaw = v.aim
		offset := v.unit.GunOffset(v.yaw)
		at = at.add(p(offset.X, 0, offset.Z))
	}
	f := sim.Forward(yaw)
	right := sim.V(-f.Z, f.X)
	d := right.Mul(m.tip.x).Sub(f.Mul(m.tip.z))
	return at.add(p(d.X, m.tip.y, d.Z))
}

func (s *scene) drawPennant(w *sim.World, v pose, tip point, color int) {
	// The fixed edge stays on the aerial as the free end trails in the apparent wind.
	air := w.Weather().Wind.Sub(sim.Forward(v.yaw).Mul(v.unit.Speed))
	speed := air.Len()
	dir := sim.V(1, 0)
	if speed >= .1 {
		dir = air.Mul(1 / speed)
	}
	side := sim.V(-dir.Z, dir.X)
	time := (float64(w.Tick) + s.fraction) * sim.DT
	tip = tip.relative(s.origin)
	const folds = 6
	var cloth [2*folds + 1]rl.Vector3
	for i := 0; i <= folds; i++ {
		t := float64(i) / folds
		phase := 9*t - 8*time
		d := dir.Mul(1.24 * t).Add(side.Mul(.14 * t * math.Sin(phase)))
		center := tip.add(p(d.X, -.34+t*(.07*math.Cos(phase)-.26/(1+speed)), d.Z))
		h := .30 * (1 - t)
		cloth[2*i] = center.add(p(0, h, 0)).vec()
		if i < folds {
			cloth[2*i+1] = center.add(p(0, -h, 0)).vec()
		}
	}
	s.beginWorldBatch()
	rl.DrawTriangleStrip3D(cloth[:], rgb(color))
	if !s.shadows.casting {
		// Reversing this odd-length strip exposes the other side of the cloth.
		slices.Reverse(cloth[:])
		rl.DrawTriangleStrip3D(cloth[:], rgb(color))
	}
	rl.EndShaderMode()
}
