package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The origin is at the driver's eyes, in the left seat. The open sides
// leave a clear view past the windscreen when looking over either shoulder.
type driverCab struct {
	body, carrier, wheel, needle rl.Model
	steering                     float64
}

func (c *driverCab) steer(turn, dt float64) {
	c.steering += (-turn*1.35 - c.steering) * (1 - math.Exp(-10*dt))
}

func (c *driverCab) close() {
	if c.body.Meshes != nil {
		rl.UnloadModel(c.body)
	}
	if c.carrier.Meshes != nil {
		rl.UnloadModel(c.carrier)
	}
	if c.wheel.Meshes != nil {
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
	m.dashboard()
	m.tube(0, -.41, -.411, .2, .034, .034, iron)
	return m
}

// Speedometer and condition gauge relative to the driver's eye.
func (m *mesh) dashboard() {
	for _, x := range []float64{.23, .39} {
		m.tube(x, -.414, -.59, .018, .074, .074, 0xb5ab82)
		m.tube(x, -.414, -.586, .01, .066, .066, slot)
		for i := range 21 {
			a := float64(i)*.23 - 3.87
			m.box(x+.055*math.Cos(a), -.417-.055*math.Sin(a), -.584, .005, .006, .004, paint)
		}
		m.tube(x, -.414, -.574, .014, .009, .009, 0x878862)
	}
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

func carrierDashboard() mesh {
	var m mesh
	m.box(.46, -.69, -.679, 1.9, .405, .149, m3Trim)
	m.box(.46, -.31, -.665, 1.88, .032, .167, m3Olive)
	for _, x := range []float64{-.35, -.26, .08, .55, .63, 1.31} {
		m.tube(x, -.355, -.59, .018, .008, .008, 0xb5ab82)
	}
	for _, x := range []float64{.76, 1.15} {
		m.rod(p(x, -.435, -.59), p(x, -.435, -.52), .018, .018, 8, iron)
	}
	m.rod(p(.76, -.435, -.52), p(1.15, -.435, -.52), .019, .019, 8, iron)
	m.dashboard()
	return m
}

func (s *scene) drawCab(w *sim.World, o optics) {
	u := w.Player()
	leavingSeat := s.transition.active() && !s.transition.flight && s.transition.view == sim.Main
	if !u.HasDriver() || o.view != sim.Main && !leavingSeat {
		return
	}
	c := &s.cab
	if c.wheel.Meshes == nil {
		c.wheel = steeringWheel().upload()
		var needle mesh
		needle.box(.025, -.002, 0, .05, .004, .002, 0xff653b)
		c.needle = needle.upload()
	}
	v := s.pose(w.Active, u)
	origin := v.pos.Sub(s.origin)
	body := &c.body
	if u.Type == sim.HalfTrack {
		body = &c.carrier
		if body.Meshes == nil {
			*body = carrierDashboard().upload()
		}
		// Use the full variant-specific hull, omitting the fixed wheel.
		// The gunner has a separate first-person model during the climb.
		id := modelID(u)
		m := s.vehicle(id)
		if m.onboard.Meshes == nil {
			m.onboard = id.finish(true, s.winter).hull.upload()
		}
		a := p(v.pos.X, s.chassisBase(u), v.pos.Z)
		s.drawChassis(m.onboard, a, v.yaw, s.travel[u])
		s.drawPassengers(w, w.Active, v, a.y)
		if !s.transition.active() {
			s.drawTurret(m, v, a)
		}
		origin = origin.Add(sim.DriverOffset(v.yaw))
	} else if body.Meshes == nil {
		*body = jeepInterior().upload()
	}
	// Keep the dashboard and wheel aligned with the rendered body.
	yaw := u.Yaw
	if u.Type == sim.HalfTrack {
		yaw = v.yaw
	}
	frame := rl.MatrixRotateY(-float32(yaw))
	frame.M12, frame.M13, frame.M14 = float32(origin.X), float32(u.EyeHeight(sim.Main)+s.chassisBase(u)-sim.ChassisLift), float32(origin.Z)
	s.transformed(*body, frame)
	wheel := rl.MatrixMultiply(rl.MatrixRotateZ(float32(c.steering)), rl.MatrixRotateX(-.48))
	wheel.M13, wheel.M14 = -.41, -.43
	if u.Type == sim.HalfTrack {
		wheel.M13, wheel.M14 = -.319, -.395
	}
	s.transformed(c.wheel, rl.MatrixMultiply(wheel, frame))
	for i, value := range []float64{min(1, math.Abs(u.Speed)/u.Spec().Road), float64(u.HP) / float64(u.Spec().MaxHP)} {
		needle := rl.MatrixRotateZ(float32(3.87 - 4.6*value))
		needle.M12, needle.M13, needle.M14 = .23+.16*float32(i), -.414, -.58
		s.transformed(c.needle, rl.MatrixMultiply(needle, frame))
	}
}
