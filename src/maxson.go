package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// M45 mount in turret coordinates. The gunner's eye lies on the yaw axis,
// level with the trunnions. The lower guns sit farther back, which keeps
// their ammunition chests clear of the upper pair.
const (
	quadEye     = 2.89
	trunnionZ   = -.22
	trunnionR   = .38
	upperBreech = -.62
	lowerBreech = -.44
	quadSupport = .052  // outer radius of the barrel support
	quadBarrel  = 1.205 // from the front of the receiver to the muzzle
	chestX      = .75
	chestDrop   = .21 // from the bore down to the floor of the chest
)

func quadBreech(y float64) float64 {
	if y < 0 {
		return lowerBreech
	}
	return upperBreech
}

// Distance from the yaw axis to the muzzle of a gun above or below the sight.
func quadReach(y float64) float64 { return quadBarrel - quadBreech(y) }

func (v *vehicleMesh) maxson() {
	b, g := &v.hull, &v.turret
	b.frustum(0, 1.25, 1.45, .79, .64, .84, 16, m3Trim)
	b.frustum(0, 1.94, 1.45, .676, .674, .06, 24, m3Olive)
	b.box(0, 1.5, .738, .44, .33, .06, m3Trim)
	b.box(0, 1.53, .70, .38, .27, .024, iron)
	for i := range 5 {
		b.box(0, 1.55+.05*float64(i), .683, .312, .023, .033, m3Olive)
	}
	g.maxsonBase()
	g.maxsonFrame()
	g.maxsonCradle()
	for i := range 4 {
		x, y := sim.QuadBarrel(i)
		g.quadGun(x, quadEye+y, quadBreech(y), math.Copysign(1, x), 4, gunMetal)
	}
	v.muzzle = p(0, quadEye, -quadReach(1))
}

// Turntable, armor and controls. These follow the guns in azimuth only.
func (m *mesh) maxsonBase() {
	m.frustum(0, 2.09, 0, .67, .69, .22, 16, iron)
	m.frustum(0, 2.25, 0, .707, .707, .054, 24, m3Trim)
	for i := range 24 {
		sn, cs := math.Sincos(float64(i) * math.Pi / 12)
		m.rod(p(.659*sn, 2.166, .659*cs), p(.698*sn, 2.166, .698*cs), .022, .022, 6, 0x817e69)
	}
	// The armor plate wraps around the gunner's legs. It is open at the back.
	const top, n = 2.52, 14
	edge := func(i int, y float64) point {
		sn, cs := math.Sincos(math.Pi * (float64(i)/n - .5))
		if y == top {
			return p(.44*sn, y, -.42-.44*cs)
		}
		return p(.72*sn, y, -.1-.8*cs)
	}
	for i := range n {
		a, b := edge(i, 2.16), edge(i+1, 2.16)
		c, d := edge(i+1, top), edge(i, top)
		m.quad(a, d, c, b, m3Olive)
		m.quad(a, b, c, d, shade(m3Trim, .7))
		m.tri(p(0, top, -.42), c, d, m3Olive)
		m.tri(p(0, top, -.42), d, c, shade(m3Trim, .7))
	}
	// Hinged doors, folded forward to clear the line of sight.
	for _, s := range sides {
		m.box(s*.205, top+.003, -.665, .26, .014, .36, m3Trim)
		m.box(s*.205, top+.017, -.665, .235, .003, .335, m3Olive)
		for _, x := range []float64{.125, .285} {
			m.box(s*x, top, -.488, .055, .024, .036, iron)
		}
		m.rod(p(s*.24, top+.03, -.6), p(s*.24, top+.03, -.73), .008, .008, 6, iron)
		// Control handles on either side of the pilot light box.
		m.rod(p(s*.02, 2.615, -.41), p(s*.088, 2.665, -.385), .016, .019, 8, rubber)
	}
	m.rod(p(0, 2.3, -.42), p(0, 2.55, -.41), .027, .027, 8, m3Trim)
	m.box(0, 2.53, -.405, .098, .078, .078, m3Trim)
	m.box(0, 2.608, -.405, .05, .012, .05, iron)
	m.box(0, 2.609, -.38, .014, .016, .014, 0xad442b)
}

// Fixed uprights and the round trunnion housings beside the seat. The
// gunner's own view leaves them out, as they hide most of the flanks.
func (m *mesh) maxsonFrame() {
	const canvas = 0x635739
	for _, s := range sides {
		for _, dz := range []float64{-.36, .36} {
			m.taper(s*.32, 2.3, trunnionZ+dz, .12, .55, .12, .11, .08, 0, m3Olive)
			m.box(s*.32, 2.84, trunnionZ+dz, .15, .05, .11, m3Trim)
			m.box(s*.32, 2.89, trunnionZ+dz, .022, .085, .075, m3Olive)
		}
		m.box(s*.32, 2.3, trunnionZ, .1, .1, .76, m3Trim)
		m.rod(p(s*.275, quadEye, trunnionZ), p(s*.375, quadEye, trunnionZ), trunnionR, trunnionR, 28, m3Trim)
		m.rod(p(s*.262, quadEye, trunnionZ), p(s*.276, quadEye, trunnionZ), .345, .345, 28, m3Olive)
		m.rod(p(s*.366, quadEye, trunnionZ), p(s*.39, quadEye, trunnionZ), .392, .392, 28, m3Olive)
		for i := range 16 {
			sn, cs := math.Sincos(float64(i) * math.Pi / 8)
			y, z := quadEye+.362*cs, trunnionZ+.362*sn
			m.rod(p(s*.268, y, z), p(s*.396, y, z), .011, .011, 6, iron)
		}
		// Arms carry the cross tube above the gunner's head.
		m.rod(p(s*.375, quadEye+.29, -.34), p(s*.375, quadEye+.47, -.5), .042, .05, 8, m3Olive)
		m.rod(p(s*.34, quadEye+.47, -.5), p(s*.398, quadEye+.47, -.5), .055, .055, 12, m3Trim)
		m.rod(p(s*.17, 2.42, -.16), p(s*.17, 2.98, .24), .016, .016, 7, iron)
	}
	m.box(0, 2.37, -.03, .34, .05, .34, canvas)
	m.taper(0, 2.42, .14, .33, .52, .05, .33, .05, .13, canvas)
	m.box(0, 2.78, .19, .62, .05, .055, m3Olive)
	// Batteries and the gasoline power charger over the rear of the ring.
	m.box(-.2, 2.304, .47, .3, .2, .27, iron)
	m.box(-.2, 2.504, .47, .31, .02, .28, m3Trim)
	m.box(.19, 2.304, .46, .22, .2, .2, iron)
	m.rod(p(.3, 2.4, .46), p(.36, 2.4, .46), .095, .095, 12, m3Trim)
	m.rod(p(.06, 2.6, .47), p(.34, 2.6, .47), .076, .076, 14, m3Olive)
	m.frustum(.2, 2.67, .47, .022, .022, .02, 8, iron)
}

// Everything that elevates with the guns.
func (m *mesh) maxsonCradle() {
	for _, s := range sides {
		for _, h := range sides {
			y, z := quadEye+sim.QuadOffsetY*h, quadBreech(h)
			// The arm joins the rear of the receiver, outside the gunner's
			// field of view. A light tray carries the chest at the front.
			m.box(s*.43, y-.2, z+.46, .14, .07, .09, m3Olive)
			m.box(s*sim.QuadOffsetX, y-.165, z+.27, .07, .04, .46, m3Olive)
			m.box(s*.7, y-chestDrop-.016, z+.1, .45, .016, .19, m3Trim)
			m.ammoChest(s*chestX, y-chestDrop, z+.1, -s)
			// The belt runs from the chest straight into the receiver.
			m.box(s*.547, y-.037, z+.1, .075, .012, .13, iron)
			for i := range 3 {
				x := s * (.522 + .026*float64(i))
				m.rod(p(x, y-.012, z+.162), p(x, y-.012, z+.075), .011, .01, 7, 0xc69749)
				m.rod(p(x, y-.012, z+.075), p(x, y-.012, z+.036), .009, .002, 7, 0xb16339)
			}
		}
	}
	m.rod(p(-.36, quadEye+.47, -.5), p(.36, quadEye+.47, -.5), .027, .027, 10, m3Olive)
	m.reflectorSight()
}

// M2 chest for 200 rounds. The lid is rounded to fit the belt reel, whose
// axle protrudes on both faces. The belt leaves on the given side.
func (m *mesh) ammoChest(x, y, z, side float64) {
	const (
		r, depth = .165, .17
		arch, n  = .355, 14
	)
	outline := []point{p(x+r, y, z)}
	for i := range n + 1 {
		sn, cs := math.Sincos(float64(i) * math.Pi / n)
		outline = append(outline, p(x+r*cs, y+arch+r*sn, z))
	}
	outline = append(outline, p(x-r, y, z))
	near, far := p(0, 0, depth/2), p(0, 0, -depth/2)
	hub := p(x, y+arch, z)
	for i, a := range outline {
		b := outline[(i+1)%len(outline)]
		c := m3Trim
		if i > 0 && i <= n {
			c = shade(m3Trim, .92+.24*math.Sin((float64(i)-.5)*math.Pi/n))
		}
		m.quad(a.add(near), a.add(far), b.add(far), b.add(near), c)
		m.tri(hub.add(near), a.add(near), b.add(near), m3Olive)
		m.tri(hub.add(far), b.add(far), a.add(far), m3Olive)
	}
	m.box(x, y+.3, z, 2*r+.012, .02, depth+.012, m3Trim)
	for _, s := range sides {
		face := z + s*(depth/2+.012)
		axle := func(d float64) point { return p(x, y+arch+.01, z+s*(depth/2+d)) }
		m.rod(axle(0), axle(.007), .07, .068, 20, m3Trim)
		m.rod(axle(.007), axle(.022), .024, .021, 12, iron)
		left, right := p(x-.052, y+.278, face), p(x+.052, y+.278, face)
		drop := p(0, -.055, s*.008)
		m.rod(left, left.add(drop), .008, .008, 6, iron)
		m.rod(right, right.add(drop), .008, .008, 6, iron)
		m.rod(left.add(drop), right.add(drop), .009, .009, 6, iron)
		m.box(x+side*.115, y+.265, z+s*(depth/2+.006), .024, .075, .012, iron)
	}
	m.box(x+side*(r+.003), y+.17, z, .008, .055, .13, slot)
}

// A Browning M2 with its bore at (x, y) and the front of the receiver at z.
// The retracting handle is on the outboard side. The number of facets around
// each vent sets the level of detail.
func (m *mesh) quadGun(x, y, z, side float64, facets, steel int) {
	dark := shade(steel, .7)
	m.box(x, y-.125, z+.29, .104, .18, .58, steel)
	m.taper(x, y+.055, z+.25, .096, .026, .42, .08, .4, 0, dark)
	m.box(x, y+.081, z+.34, .05, .012, .05, steel)
	m.box(x, y-.105, z+.02, .114, .163, .045, dark)
	m.box(x+side*.055, y-.06, z+.36, .01, .045, .3, dark)
	m.rod(p(x+side*.05, y-.035, z+.33), p(x+side*.118, y-.035, z+.33), .011, .013, 7, dark)
	m.box(x, y-.115, z+.595, .11, .172, .03, dark)
	m.tube(x, y-.045, z+.7, .1, .025, .025, steel)
	m.box(x, y-.16, z+.605, .05, .05, .05, dark)
	// Adapter between the receiver and the cradle.
	m.frustum(x, y-.2, z+.07, .045, .045, .06, 10, m3Trim)
	m.frustum(x, y-.143, z+.07, .076, .076, .014, 14, iron)

	support := m.drilledSleeve(supportM2, x, y, z, quadSupport, facets, shade(steel, 1.08))
	z -= support
	m.tube(x, y, z, .028, .043, .043, dark)
	for i := range 8 {
		sn, cs := math.Sincos(float64(i) * math.Pi / 4)
		m.rod(p(x+.041*cs, y+.041*sn, z-.008), p(x+.041*cs, y+.041*sn, z-.034), .006, .006, 5, steel)
	}
	barrel := quadBarrel - support
	m.tube(x, y, z-.028, .11, .036, .035, steel)
	m.tube(x, y, z-.138, barrel-.238, .032, .029, steel)
	m.tube(x, y, z-barrel+.1, .1, .031, .031, dark)
	m.tube(x, y, z-barrel-.0005, .001, .014, .014, 0x0c0e0c)
}

// Navy Mk. 9 reflector sight, hanging from the cross tube on two curved
// brackets. The lamp housing projects the reticle down through the neck
// onto an inclined glass plate inside the U-shaped hood.
const (
	sightZ     = -.38
	sightGlass = .044
)

func (m *mesh) reflectorSight() {
	const (
		half, r = .045, .052
		body    = 0x4b5140
	)
	at := func(x, y, z float64) point { return p(x, quadEye+y, sightZ+z) }
	var hood [][2]float64
	for i := range 17 {
		sn, cs := math.Sincos(math.Pi * (1 + float64(i)/16))
		hood = append(hood, [2]float64{r * cs, r * sn})
	}
	hood = append(hood, [2]float64{r, .044}, [2]float64{.034, .062}, [2]float64{-.034, .062}, [2]float64{-r, .044})
	for i, a := range hood {
		b := hood[(i+1)%len(hood)]
		outer := func(q [2]float64, z float64) point { return at(q[0], q[1], z) }
		inner := func(q [2]float64, z float64) point { return at(.93*q[0], .93*q[1], z) }
		m.quad(outer(a, half), outer(a, -half), outer(b, -half), outer(b, half), body)
		m.quad(inner(b, half), inner(b, -half), inner(a, -half), inner(a, half), 0x262a22)
		m.quad(inner(a, half), outer(a, half), outer(b, half), inner(b, half), shade(body, 1.4))
		m.quad(inner(b, -half), outer(b, -half), outer(a, -half), inner(a, -half), body)
	}
	// Only the ground edge of the plate is solid. Its upper end leans forward.
	for i := range 32 {
		rim := func(j int, k float64) point {
			sn, cs := math.Sincos(float64(j) * math.Pi / 16)
			return at(sightGlass*k*cs, sightGlass*k*sn, -.042*k*sn)
		}
		m.quad(rim(i, .955), rim(i, 1), rim(i+1, 1), rim(i+1, .955), 0x8da69b)
	}
	m.frustum(0, quadEye+.062, sightZ, .031, .029, .03, 14, iron)
	m.frustum(0, quadEye+.07, sightZ, .034, .034, .007, 14, body)
	m.box(0, quadEye+.09, sightZ-.004, .092, .08, .078, body)
	m.box(0, quadEye+.128, sightZ-.004, .096, .006, .082, iron)
	m.frustum(0, quadEye+.17, sightZ, .012, .012, .014, 8, 0x8c8f76)
	m.rod(at(.046, .13, 0), at(.05, .13, 0), .031, .031, 14, iron)
	m.rod(at(.05, .13, 0), at(.069, .13, 0), .02, .018, 10, rubber)
	for _, s := range sides {
		const x = .068
		m.rod(at(s*x, .47, -.12), at(s*x, .4, -.03), .012, .012, 9, m3Olive)
		m.rod(at(s*x, .4, -.03), at(s*x, .024, 0), .012, .012, 9, m3Olive)
		m.box(s*x, quadEye+.44, -.5, .03, .06, .064, m3Trim)
		m.rod(at(s*.05, .044, 0), at(s*.086, .044, 0), .007, .007, 6, iron)
	}
	m.rod(at(-.084, .044, 0), at(-.092, .044, 0), .013, .013, 8, iron)
	m.rod(at(-.028, .17, .02), at(-.042, .3, -.03), .005, .005, 6, rubber)
	m.rod(at(-.042, .3, -.03), at(-.042, .47, -.12), .005, .005, 6, rubber)
}

// The Mk. 9 projects rings of one and two rads, 35 and 70 mils in radius,
// around a central pipper. The angles hold at every magnification.
func (o optics) quadSight(u *sim.Unit) {
	const x, y = 640., 360.
	focal := 360 / math.Tan(o.fov(u)*math.Pi/360)
	z := math.Sqrt(o.magnification())
	// The plate leans towards the eye at the bottom, just below center.
	rl.DrawCircleV(xy(x, y+.013*focal), float32(.115*focal)*scale, rl.NewColor(113, 161, 149, 26))
	for i, col := range []int{0x552310, 0xffae51} {
		stroke := float64(3-2*i) * z
		ring(x, y, .035*focal, stroke, col)
		ring(x, y, .07*focal, stroke, col)
	}
	dot(x, y, 2.6*z, 0x6a200b)
	dot(x, y, 1.6*z, 0xffcf6e)
}

type quadStation struct {
	guns         [2]rl.Model
	cradle, base rl.Model
}

func newQuadStation(winter bool) quadStation {
	var q quadStation
	var cradle, base mesh
	cradle.maxsonCradle()
	base.maxsonBase()
	for _, m := range []*mesh{&cradle, &base} {
		if winter {
			m.whitewash()
		} else {
			m.summerCamo()
		}
	}
	q.cradle, q.base = cradle.upload(), base.upload()
	for i, side := range sides {
		var gun mesh
		gun.quadGun(0, 0, 0, side, 10, 0x4a4f4b)
		q.guns[i] = gun.upload()
	}
	return q
}

func (q *quadStation) close() {
	for _, m := range append(q.guns[:], q.cradle, q.base) {
		rl.UnloadModel(m)
	}
}

// Draw the mount around the eye. A reduced scale keeps it in front of the
// hull without changing any angle. The armor does not elevate with the guns.
func (s *scene) quadMount(w *sim.World, cam rl.Camera3D, lower float64) {
	const size = .6
	u := w.Player()
	bore := u.Bore(sim.Mounted)
	around := func(pitch float64) rl.Matrix {
		t := rl.MatrixMultiply(rl.MatrixRotateX(float32(pitch)), rl.MatrixRotateY(-float32(bore.Yaw)))
		t = rl.MatrixMultiply(rl.MatrixScale(size, size, size), t)
		t.M12, t.M13, t.M14 = cam.Position.X, cam.Position.Y-float32(.65*lower), cam.Position.Z
		return t
	}
	q := &s.station.quad
	frame := around(bore.Pitch)
	seat := rl.MatrixTranslate(0, -quadEye, 0)
	s.transformed(q.base, rl.MatrixMultiply(seat, around(0)))
	s.transformed(q.cradle, rl.MatrixMultiply(seat, frame))
	// Only the firing gun recoils.
	axis := rl.Vector3Normalize(rl.NewVector3(-frame.M8, -frame.M9, -frame.M10))
	for i, shot := range u.Belts[u.BeltStation(sim.Mounted)].Shots {
		x, y := sim.QuadBarrel(i)
		age := 1.
		if shot != 0 {
			age = (float64(w.Tick-shot) + s.fraction) * sim.DT
		}
		kick := mountRecoil(age)
		local := rl.MatrixTranslate(float32(x), float32(y), float32(quadBreech(y)+kick))
		s.transformed(q.guns[i%2], rl.MatrixMultiply(local, frame))
		if age < .065 {
			tip := rl.Vector3Transform(rl.NewVector3(float32(x), float32(y), float32(kick-quadReach(y))), frame)
			s.fx.flame(cam, tip, axis, .077, float64(shot)*2.4, math.Pow(1-age/.065, 1.6))
		}
	}
}
