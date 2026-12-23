package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The origin is at the driver's eyes, in the left seat. The open sides
// leave a clear view past the windscreen when looking over either shoulder.
type jeepCab struct {
	body, wheel, needle rl.Model
	steering            float64
}

func (c *jeepCab) steer(turn, dt float64) {
	c.steering += (-turn*1.35 - c.steering) * (1 - math.Exp(-10*dt))
}

func (c *jeepCab) close() {
	if c.body.Meshes != nil {
		rl.UnloadModel(c.body)
		rl.UnloadModel(c.wheel)
		rl.UnloadModel(c.needle)
	}
}

func jeepInterior() mesh {
	var m mesh
	const green, rim = 0x62683e, 0x878862
	m.box(.38, -.93, 0, 1.73, .1, 1.6, iron)
	m.box(.38, -.83, -.65, 1.68, .51, .09, green)
	m.box(.38, -.34, -.65, 1.72, .033, .12, rim)
	m.box(.38, -.58, -1.32, 1.65, .24, 1.3, green)
	// White star on the bonnet.
	tip := func(i int) point {
		a := float64(i) * math.Pi / 5
		r := .29
		if i%2 == 1 {
			r *= .44
		}
		return p(.38+r*math.Sin(a), -.338, -1.35-r*math.Cos(a))
	}
	for i := range 10 {
		m.tri(p(.38, -.338, -1.35), tip(i+1), tip(i), paint)
	}
	for _, x := range []float64{-.46, .38, 1.22} {
		m.box(x, -.31, -.7, .036, .74, .044, green)
		m.box(x, -.31, -.675, .017, .74, .009, iron)
		for _, y := range []float64{-.26, .37} {
			m.tube(x, y, -.667, .008, .006, .006, rim)
		}
	}
	m.box(.38, .4, -.7, 1.72, .037, .047, green)
	m.box(.38, -.31, -.7, 1.72, .037, .047, green)
	for _, s := range sides {
		x := .38 + s*.84
		m.box(x, -.87, .04, .058, .23, 1.45, green)
		m.box(x, -.65, .04, .075, .018, 1.45, rim)
		m.box(x, -.65, -.55, .058, .32, .24, green)
		m.box(x, -.65, .54, .058, .32, .46, green)
		m.box(.38+s*.41, -.83, .06, .65, .19, .56, 0x484a33)
		m.box(.38+s*.41, -.65, .35, .65, .51, .11, 0x53563a)
		m.box(.38+s*.59, -.34, -.91, .095, .023, .06, iron)
	}
	// Speedometer and condition gauge.
	for _, x := range []float64{.23, .39} {
		m.tube(x, -.414, -.59, .018, .074, .074, 0xb5ab82)
		m.tube(x, -.414, -.586, .01, .066, .066, slot)
		for i := range 21 {
			a := float64(i)*.23 - 3.87
			m.box(x+.055*math.Cos(a), -.417-.055*math.Sin(a), -.584, .005, .006, .004, paint)
		}
		m.tube(x, -.414, -.574, .014, .009, .009, rim)
	}
	m.tube(0, -.41, -.411, .2, .034, .034, iron)
	return m
}

func steeringWheel() mesh {
	var m mesh
	at := func(i int, r, z float64) point {
		a := float64(i) * math.Pi / 24
		return p(r*math.Cos(a), r*math.Sin(a), z)
	}
	for i := range 48 {
		m.quad(at(i, .187, .013), at(i, .213, .013), at(i+1, .213, .013), at(i+1, .187, .013), rubber)
		m.quad(at(i, .213, .013), at(i, .213, -.013), at(i+1, .213, -.013), at(i+1, .213, .013), iron)
		m.quad(at(i, .187, -.013), at(i, .187, .013), at(i+1, .187, .013), at(i+1, .187, -.013), slot)
	}
	for _, i := range []int{4, 20, 36} {
		m.quad(at(i-2, .03, 0), at(i-1, .2, 0), at(i+1, .2, 0), at(i+2, .03, 0), iron)
	}
	m.tube(0, 0, .033, .06, .046, .046, rubber)
	m.tube(0, 0, .04, .009, .031, .031, 0x62683e)
	return m
}

func (s *scene) drawJeepCab(w *sim.World, o optics) {
	u := w.Player()
	leavingSeat := s.transition.active() && !s.transition.flight && s.transition.view == sim.Main
	if u.Type != sim.Jeep || o.view != sim.Main && !leavingSeat {
		return
	}
	c := &s.cab
	if c.body.Meshes == nil {
		c.body = jeepInterior().upload()
		c.wheel = steeringWheel().upload()
		var needle mesh
		needle.box(.025, -.002, 0, .05, .004, .002, 0xff653b)
		c.needle = needle.upload()
	}
	v := s.pose(w.Active, u)
	origin := v.pos.Sub(s.origin)
	// Match the live heading used by optics.direction during a turn.
	frame := rl.MatrixRotateY(-float32(u.Yaw))
	frame.M12, frame.M13, frame.M14 = float32(origin.X), float32(u.EyeHeight(sim.Main)), float32(origin.Z)
	s.transformed(c.body, frame)
	wheel := rl.MatrixMultiply(rl.MatrixRotateZ(float32(c.steering)), rl.MatrixRotateX(-.48))
	wheel.M13, wheel.M14 = -.41, -.43
	s.transformed(c.wheel, rl.MatrixMultiply(wheel, frame))
	for i, value := range []float64{math.Abs(u.Speed) / 20, float64(u.HP) / float64(u.Spec().MaxHP)} {
		needle := rl.MatrixRotateZ(float32(3.87 - 4.6*value))
		needle.M12, needle.M13, needle.M14 = .23+.16*float32(i), -.414, -.58
		s.transformed(c.needle, rl.MatrixMultiply(needle, frame))
	}
}
