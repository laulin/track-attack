package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

// Horizontal turned parts run from the breech towards local -Z.
func (m *mesh) tube(x, y, z, length, r, tip float64, c int) {
	const n = 20
	at := func(i int, radius, d float64) point {
		a := float64(i) * 2 * math.Pi / n
		return p(x+math.Cos(a)*radius, y+math.Sin(a)*radius, z-d)
	}
	for i := range n {
		light := .74 + .36*math.Sin((float64(i)+.5)*2*math.Pi/n)
		m.quad(at(i, r, 0), at(i, tip, length), at(i+1, tip, length), at(i+1, r, 0), shade(c, light))
		m.tri(p(x, y, z), at(i, r, 0), at(i+1, r, 0), shade(c, .77))
		m.tri(p(x, y, z-length), at(i+1, tip, length), at(i, tip, length), shade(c, .48))
	}
}

// The collars cover both ends. Split the sleeve lengthwise so the vents
// follow its curvature without any raised rims or cylinder caps.
func (m *mesh) coolingSleeve(length float64, count int) {
	const rear, collar = .84, .023
	start, end := rear+collar, .81+length
	for _, z := range []float64{rear, end} {
		m.tube(0, -.211, -z, collar, .058, .058, 0x323532)
	}
	pitch := (end - start) / float64(count)
	at := func(angle, z float64) point {
		r := .053 - .002*(z-.8)/length
		return p(r*math.Cos(angle), -.211+r*math.Sin(angle), -z)
	}

	// Vent half-lengths around the sleeve, sampled every six degrees.
	// The three rows are centred at 54, 90 and 126 degrees.
	var half [60]float64
	for _, center := range []int{9, 15, 21} {
		copy(half[center-2:], []float64{.007, .015, .017, .015, .007})
	}
	const step = 2 * math.Pi / float64(len(half))
	for i, l := range half {
		a, b := float64(i)*step, float64(i+1)*step
		steel := shade(0x525654, .74+.36*math.Sin((a+b)/2))
		left, right := start, start
		r := half[(i+1)%len(half)]
		if l > 0 && r > 0 {
			for j := range count {
				z := start + (float64(j)+.5)*pitch
				m.quad(at(a, left), at(a, z-l), at(b, z-r), at(b, right), steel)
				m.quad(at(a, z-l), at(a, z+l), at(b, z+r), at(b, z-r), 0x171b18)
				left, right = z+l, z+r
			}
		}
		m.quad(at(a, left), at(a, end), at(b, end), at(b, right), steel)
	}
}

type gunStation struct {
	body         [3]rl.Model
	round, brass rl.Model
}

func newGunStation() gunStation {
	var g gunStation
	for i := range g.body {
		m := browning(i == 1, i == 2)
		g.body[i] = m.upload()
	}
	var shell mesh
	shell.tube(0, 0, .048, .008, .015, .015, 0xcca15a)
	shell.tube(0, 0, .04, .078, .014, .012, 0xc69749)
	shell.tube(0, 0, -.038, .014, .012, .008, 0xb8893b)
	g.brass = shell.upload()
	shell.tube(0, 0, -.052, .032, .008, .001, 0xb16339)
	shell.tube(0, 0, .006, .022, .016, .016, 0x393e3a)
	g.round = shell.upload()
	return g
}
func (g *gunStation) close() {
	for i := range g.body {
		rl.UnloadModel(g.body[i])
	}
	rl.UnloadModel(g.round)
	rl.UnloadModel(g.brass)
}
func browning(light, quad bool) mesh {
	var m mesh
	const steel = 0x434844
	const edge = 0x85887e
	const dark = 0x222723
	m.box(0, -.325, -.57, .196, .17, .55, steel)
	m.box(0, -.156, -.59, .18, .018, .48, edge)
	m.box(0, -.14, -.59, .16, .012, .46, steel)
	if !quad {
		// Rear notch and front post share a sight line at y = -0.111.
		m.box(0, -.14, -.415, .095, .019, .067, dark)
		for _, s := range []float64{-1, 1} {
			m.box(s*.028, -.121, -.415, .038, .010, .021, dark)
			m.box(s*.028, -.112, -.415, .038, .001, .021, edge)
		}
	}
	m.box(0, -.242, -.338, .208, .081, .09, dark)
	for _, s := range []float64{-1, 1} {
		m.box(s*.085, -.136, -.565, .009, .012, .415, 0x656960)
		m.tube(s*.062, -.193, -.29, .018, .012, .012, edge)
		if !quad {
			m.box(s*.137, -.287, -.38, .08, .048, .044, steel)
			m.frustum(s*.167, -.345, -.37, .024, .024, .16, 12, 0x604529)
			m.frustum(s*.167, -.187, -.37, .027, .027, .014, 12, dark)
		}
		for j := range 5 {
			m.frustum(s*.061, -.129, -.485-.068*float64(j), .006, .006, .005, 7, edge)
		}
	}
	if !quad {
		m.box(-.39, -.47, -.51, .21, .23, .22, 0x5c6643)
		m.box(-.39, -.25, -.51, .23, .018, .23, 0x77815a)
		m.box(-.39, -.238, -.51, .12, .02, .025, 0x444b30)
	}
	m.box(.112, -.267, -.47, .038, .06, .12, dark)
	// The .30 has a long perforated jacket. The .50 has a short support
	// sleeve followed by a heavier exposed barrel.
	end, r, sleeve, vents := -1.98, .033, .43, 7
	if light {
		end, r, sleeve, vents = -1.65, .023, .70, 12
	}
	m.tube(0, -.211, -.8, -end-.8, r, r*.79, 0x626664)
	m.coolingSleeve(sleeve, vents)
	m.tube(0, -.211, end+.06, .06, r*1.1, r*1.1, dark)
	if !quad {
		m.box(0, -.185, end+.12, .008, .074, .032, dark)
	}
	return m
}
func (s *scene) transformed(obj rl.Model, t rl.Matrix) {
	mat := *obj.Materials
	mat.Shader = s.worldShader()
	rl.DrawMesh(*obj.Meshes, mat, t)
}

// Move the entire gun down its bore axis. The sight posts stay aligned
// with each other and with the camera throughout the return stroke.
func mountRecoil(age float64) float64 {
	t := min(1, age/.122)
	return .094 * math.Sin(math.Pi*math.Sqrt(t)) * (1 - .66*t)
}

func (s *scene) mounted(w *sim.World, iron float64, cam rl.Camera3D, lower float64) {
	eye := cam.Position
	u := w.Player()
	v := s.pose(w.Active, u)
	g := &s.station
	model := 0
	if u.PrimaryMG() {
		a := p(v.pos.X, sim.ChassisLift, v.pos.Z)
		if !s.transition.active() {
			s.drawHull(s.vehicle(modelID(u)), v, a)
			s.drawPassengers(w, w.Active, v)
		}
	} else if u.Type != sim.Jeep {
		// The camera is already over the hatch. Keep the tank on its chassis pivot.
		a := p(v.pos.X, sim.ChassisLift-2.7*lower, v.pos.Z)
		id := modelID(u)
		m := s.vehicle(id)
		if m.onboard.Meshes == nil {
			m.onboard = id.finish(true, s.winter).turret.upload()
		}
		s.drawHull(m, v, a)
		offset := u.GunOffset(v.yaw)
		s.draw(m.onboard, a.add(p(offset.X, 0, offset.Z)), v.aim)
	} else {
		model = 1
	}
	b := u.Belts[u.BeltStation(sim.Mounted)]
	age := (float64(w.Tick-b.Shots[0]) + s.fraction) * sim.DT
	if b.Shots[0] == 0 {
		age = 100
	}
	kick := float32(mountRecoil(age))
	bore := u.Bore(sim.Mounted)
	frame := rl.MatrixMultiply(rl.MatrixRotateX(float32(bore.Pitch)), rl.MatrixRotateY(-float32(bore.Yaw)))
	// Keep the near weapon inside its own depth range when looking down over the hatch.
	// The same Browning clears the camera near plane on both tank sizes.
	scale := float32(.39)
	frame = rl.MatrixMultiply(rl.MatrixScale(scale, scale, scale), frame)
	frame.M12, frame.M13, frame.M14 = eye.X, eye.Y-float32(.65*lower), eye.Z
	draw := func(obj rl.Model, local rl.Matrix) {
		local = rl.MatrixMultiply(local, rl.MatrixScale(.76, 1, 1))
		local.M13 += float32(-.108 + .219*iron)
		s.transformed(obj, rl.MatrixMultiply(local, frame))
	}
	if u.Role == "M16" {
		// All receivers share a cradle. Only the firing barrel recoils.
		axis := rl.Vector3Normalize(rl.NewVector3(-frame.M8, -frame.M9, -frame.M10))
		for i, shot := range b.Shots {
			x, y := sim.QuadBarrel(i)
			age := 1.
			if shot != 0 {
				age = (float64(w.Tick-shot) + s.fraction) * sim.DT
			}
			local := rl.MatrixTranslate(float32(x), float32(y)+.211, float32(mountRecoil(age)))
			s.transformed(g.body[2], rl.MatrixMultiply(local, frame))
			if age < .065 {
				tip := rl.Vector3Transform(rl.NewVector3(local.M12, float32(y), -1.98+local.M14), frame)
				s.fx.flame(cam, tip, axis, .05, float64(shot)*2.4, math.Pow(1-age/.065, 1.6))
			}
		}
		return
	}
	draw(g.body[model], rl.MatrixTranslate(0, 0, kick))
	feed := math.Min(1, age/.085)
	for i := 0; i < min(10, sim.BeltSize-b.Used); i++ {
		d := float64(i) - feed
		x := -.106 - d*.032
		y := -.17 - .0011*d*d
		draw(g.round, rl.MatrixTranslate(float32(x), float32(y), -.51+kick))
	}
	for _, shot := range b.Shots {
		age := (float64(w.Tick-shot) + s.fraction) * sim.DT
		if shot == 0 || age >= .32 {
			continue
		}
		t := rl.MatrixMultiply(rl.MatrixRotateY(float32(age*38)), rl.MatrixRotateZ(float32(age*24)))
		t.M12 = float32(.128 + age*2.7)
		t.M13 = float32(-.21 + age*1.3 - 4.9*age*age)
		t.M14 = float32(-.47 - age*.58)
		draw(g.brass, t)
	}
	if age < .065 {
		z := []float32{-1.98, -1.65}[model] + kick
		tip := rl.Vector3Transform(rl.NewVector3(0, float32(-.211-.108+.219*iron), z), frame)
		axis := rl.Vector3Normalize(rl.NewVector3(-frame.M8, -frame.M9, -frame.M10))
		s.fx.flame(cam, tip, axis, .174*float64(scale), float64(b.Shots[0])*2.4, math.Pow(1-age/.065, 1.6))
	}
}
