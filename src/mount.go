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

// Holes drilled around the sleeve of a barrel. Rows of count and count-1
// alternate, offset by half a pitch. All lengths are in sleeve radii.
type drilling struct {
	rows, count int
	hole, pitch float64
	last        float64 // from the breech end to the final hole of a full row
	total       float64
	core, rim   float64 // dark lining around the barrel and solid front ring
}

var (
	supportM2   = drilling{rows: 6, count: 4, hole: .44, pitch: 1.28, last: 6.4, total: 7.8, core: .76, rim: .36}
	jacketM1919 = drilling{rows: 8, count: 12, hole: .33, pitch: 1.6, last: 19.1, total: 20.5, core: .66, rim: .5}
)

// The rear end of the sleeve is at z. Each hole has a visible wall down to
// the lining, which keeps some depth when seen from the side. The number of
// facets around a hole sets the level of detail. Returns the length.
func (m *mesh) drilledSleeve(d drilling, x, y, z, size float64, facets, steel int) float64 {
	at := func(angle, radius, depth float64) point {
		sn, cs := math.Sincos(angle)
		return p(x+radius*size*cs, y+radius*size*sn, z-depth*size)
	}
	length := d.total - d.rim
	step, limit := 2*math.Pi/float64(d.rows), math.Asin(d.hole)
	for row := range d.rows {
		center := float64(row) * step
		count, last := d.count, d.last
		if row%2 != 0 {
			count, last = count-1, last-d.pitch/2
		}
		// Equal steps around the circumference of the holes. The final
		// strip is the solid web up to the next row.
		edge := func(i int) (angle, half float64) {
			if i > facets {
				return center + step - limit, 0
			}
			sn, cs := math.Sincos(math.Pi * (float64(i)/float64(facets) - .5))
			return center + math.Asin(d.hole*sn), d.hole * cs
		}
		for i := range facets + 1 {
			a, l := edge(i)
			b, r := edge(i + 1)
			c := shade(steel, .74+.36*math.Sin((a+b)/2))
			left, right := 0., 0.
			for j := count - 1; j >= 0 && i < facets; j-- {
				s := last - d.pitch*float64(j)
				m.quad(at(a, 1, left), at(a, 1, s-l), at(b, 1, s-r), at(b, 1, right), c)
				m.quad(at(a, 1, s-l), at(a, d.core, s-l), at(b, d.core, s-r), at(b, 1, s-r), shade(c, .8))
				m.quad(at(a, 1, s+l), at(b, 1, s+r), at(b, d.core, s+r), at(a, d.core, s+l), shade(c, .45))
				left, right = s+l, s+r
			}
			m.quad(at(a, 1, left), at(a, 1, length), at(b, 1, length), at(b, 1, right), c)
		}
	}
	m.tube(x, y, z, length*size, d.core*size, d.core*size, 0x1b1f1c)
	m.tube(x, y, z-length*size, d.rim*size, size, size, steel)
	return d.total * size
}

// Height of the sights on both hand-aimed weapons. Aiming raises the gun by
// the same amount to bring them level with the eye.
const mountSight = -.111

type gunStation struct {
	body, round, brass [2]rl.Model // the .50 and the .30
	quad               quadStation
}

func newGunStation(winter bool) gunStation {
	g := gunStation{quad: newQuadStation(winter)}
	gun := browning()
	g.body[0] = gun.upload()
	g.body[1], g.round[1], g.brass[1] = newLightGun()
	var shell mesh
	shell.tube(0, 0, .048, .008, .015, .015, 0xcca15a)
	shell.tube(0, 0, .04, .078, .014, .012, 0xc69749)
	shell.tube(0, 0, -.038, .014, .012, .008, 0xb8893b)
	g.brass[0] = shell.upload()
	shell.tube(0, 0, -.052, .032, .008, .001, 0xb16339)
	shell.tube(0, 0, .006, .022, .016, .016, 0x393e3a)
	g.round[0] = shell.upload()
	return g
}
func (g *gunStation) close() {
	for i := range g.body {
		rl.UnloadModel(g.body[i])
		rl.UnloadModel(g.round[i])
		rl.UnloadModel(g.brass[i])
	}
	g.quad.close()
}

// Browning M2 on its flexible mount, with spade grips.
func browning() mesh {
	var m mesh
	const steel = 0x434844
	const edge = 0x85887e
	const dark = 0x222723
	m.box(0, -.325, -.57, .196, .17, .55, steel)
	m.box(0, -.156, -.59, .18, .018, .48, edge)
	m.box(0, -.14, -.59, .16, .012, .46, steel)
	// Rear notch and front post share the sight line.
	m.box(0, -.14, -.415, .095, .019, .067, dark)
	for _, s := range []float64{-1, 1} {
		m.box(s*.028, -.121, -.415, .038, .010, .021, dark)
		m.box(s*.028, -.112, -.415, .038, .001, .021, edge)
	}
	m.box(0, -.242, -.338, .208, .081, .09, dark)
	for _, s := range []float64{-1, 1} {
		m.box(s*.085, -.136, -.565, .009, .012, .415, 0x656960)
		m.tube(s*.062, -.193, -.29, .018, .012, .012, edge)
		m.box(s*.137, -.287, -.38, .08, .048, .044, steel)
		m.frustum(s*.167, -.345, -.37, .024, .024, .16, 12, 0x604529)
		m.frustum(s*.167, -.187, -.37, .027, .027, .014, 12, dark)
		for j := range 5 {
			m.frustum(s*.061, -.129, -.485-.068*float64(j), .006, .006, .005, 7, edge)
		}
	}
	m.box(-.39, -.47, -.51, .21, .23, .22, 0x5c6643)
	m.box(-.39, -.25, -.51, .23, .018, .23, 0x77815a)
	m.box(-.39, -.238, -.51, .12, .02, .025, 0x444b30)
	m.box(.112, -.267, -.47, .038, .06, .12, dark)
	m.drilledSleeve(supportM2, 0, -.211, -.84, .052, 10, 0x525654)
	const end, r = -1.98, .033
	m.tube(0, -.211, -.8, -end-.8, r, r*.79, 0x626664)
	m.tube(0, -.211, end+.06, .06, r*1.1, r*1.1, dark)
	m.box(0, -.185, end+.12, .008, .074, .032, dark)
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
	model, width := 0, float32(.76)
	bore, muzzle := -.211, -1.98
	if u.PrimaryMG() {
		a := p(v.pos.X, s.chassisBase(u), v.pos.Z)
		if !s.transition.active() {
			s.drawHull(s.vehicle(modelID(u)), v, a)
			s.drawPassengers(w, w.Active, v, a.y)
		}
	} else if u.Type != sim.Jeep {
		// The camera is already over the hatch. Keep the tank on its chassis pivot.
		a := p(v.pos.X, s.chassisBase(u)-2.7*lower, v.pos.Z)
		id := modelID(u)
		m := s.vehicle(id)
		if m.onboard.Meshes == nil {
			m.onboard = id.finish(true, s.winter).turret.upload()
		}
		s.drawHull(m, v, a)
		offset := u.GunOffset(v.yaw)
		s.draw(m.onboard, a.add(p(offset.X, 0, offset.Z)), v.aim)
	} else {
		model, width = 1, 1
		bore, muzzle = lightBore, lightBreech-lightReach
	}
	if u.Role == "M16" {
		s.quadMount(w, cam, lower)
		return
	}
	b := u.Belts[u.BeltStation(sim.Mounted)]
	age := (float64(w.Tick-b.Shots[0]) + s.fraction) * sim.DT
	if b.Shots[0] == 0 {
		age = 100
	}
	kick := float32(mountRecoil(age))
	aim := u.Bore(sim.Mounted)
	frame := rl.MatrixMultiply(rl.MatrixRotateX(float32(aim.Pitch)), rl.MatrixRotateY(-float32(aim.Yaw)))
	// Keep the near weapon inside its own depth range when looking down over the hatch.
	// The same Browning clears the camera near plane on both tank sizes.
	scale := float32(.39)
	frame = rl.MatrixMultiply(rl.MatrixScale(scale, scale, scale), frame)
	frame.M12, frame.M13, frame.M14 = eye.X, eye.Y-float32(.65*lower), eye.Z
	draw := func(obj rl.Model, local rl.Matrix) {
		local = rl.MatrixMultiply(local, rl.MatrixScale(width, 1, 1))
		local.M13 += float32(-.108 + .219*iron)
		s.transformed(obj, rl.MatrixMultiply(local, frame))
	}
	draw(g.body[model], rl.MatrixTranslate(0, 0, kick))
	feed := math.Min(1, age/.085)
	for i := 0; i < min(10, sim.BeltSize-b.Used); i++ {
		d := float64(i) - feed
		if model == 1 {
			x, y, roll := lightBelt(d)
			t := rl.MatrixRotateZ(float32(roll))
			t.M12, t.M13, t.M14 = float32(x), float32(lightBore+y), lightBreech+.11+kick
			draw(g.round[1], t)
			continue
		}
		x := -.106 - d*.032
		y := -.17 - .0011*d*d
		draw(g.round[0], rl.MatrixTranslate(float32(x), float32(y), -.51+kick))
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
		draw(g.brass[model], t)
	}
	if age < .065 {
		tip := rl.Vector3Transform(rl.NewVector3(0, float32(bore-.108+.219*iron), float32(muzzle)+kick), frame)
		axis := rl.Vector3Normalize(rl.NewVector3(-frame.M8, -frame.M9, -frame.M10))
		s.fx.flame(cam, tip, axis, .174*float64(scale), float64(b.Shots[0])*2.4, math.Pow(1-age/.065, 1.6))
	}
}
