package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

// Cockpit coordinates are relative to the eyepiece. One unit on the
// instrument plane subtends one pixel at the reference resolution.
const eyeDistance = 720.

// Height of the periscope centre above the driver's line of sight.
const portCenter = 34.

type tankLayout struct {
	width, height, bevel, arc float64
	paint, trim               int
	twin, british, wheel      bool
}

// Variants on the same chassis share the driver's controls. Arc is the
// usable sweep to either side of the hull, in degrees.
func interiorFor(id vehicleID) tankLayout {
	switch id.role {
	case "CHURCHILL", "CROC", "AVRE":
		return tankLayout{465, 156, 12, 55, 0x535846, 0xb19a63, false, true, false}
	case "CROMWELL":
		return tankLayout{504, 172, 26, 65, 0x555f50, 0x95a093, false, true, false}
	case "M10", "M36", "ACHILLES":
		return tankLayout{492, 180, 51, 70, 0x59604d, 0x9a9c7d, false, false, false}
	case "M18":
		return tankLayout{488, 195, 66, 80, 0x535e43, 0xa0a983, false, false, false}
	case "AC":
		return tankLayout{495, 180, 22, 80, 0x626044, 0xb7ad8e, false, false, true}
	case "M24":
		return tankLayout{471, 178, 42, 75, 0x46584b, 0xadb39c, true, false, false}
	}
	if id.kind == sim.Stuart {
		return tankLayout{428, 168, 58, 65, 0x475753, 0x9eada7, true, false, false}
	}
	return tankLayout{496, 188, 37, 75, 0x606044, 0xb6ac84, false, false, false}
}

// Connect matching loops around an opening, leaving the world visible
// through the center. The side walls catch light from above the prism.
func (m *mesh) lip(inner, outer []point, col int) {
	for i, a := range inner {
		j := (i + 1) % len(inner)
		b := inner[j]
		light := .86 - .22*(b.x-a.x)/math.Hypot(b.x-a.x, b.y-a.y)
		m.quad(a, outer[i], outer[j], b, shade(col, light))
	}
}

func (l tankLayout) port(m *mesh) {
	loop := func(d, z float64) []point {
		x, y, b := l.width+d, l.height+d, l.bevel+.24*d
		return []point{
			{-x + b, -y + portCenter, z}, {x - b, -y + portCenter, z}, {x, -y + b + portCenter, z}, {x, y - b + portCenter, z},
			{x - b, y + portCenter, z}, {-x + b, y + portCenter, z}, {-x, y - b + portCenter, z}, {-x, -y + b + portCenter, z},
		}
	}
	last := loop(0, 0)
	for _, band := range []struct {
		d, z float64
		c    int
	}{
		{4, 1, 0x9aaf93}, {9, 2, 0x1b2620}, {13, 13, 0x344339}, {20, 16, 0x131815},
		{27, 16, 0x292d26}, {31, 12, 0x101513}, {36, 10, l.trim}, {58, 9, l.paint},
		{62, 4, l.trim}, {67, -9, 0x22251e}, {76, -10, 0x36372b}, {3000, -85, l.paint},
	} {
		next := loop(band.d, band.z)
		m.lip(last, next, band.c)
		last = next
	}
}

func (m *mesh) stud(x, y, z, r float64) {
	m.tube(x, y, z, 4, r*1.35, r*1.4, 0x36372e)
	m.rod(p(x, y, z), p(x, y, z+6), r, r*.94, 6, 0x96917a)
	m.box(x, y-.8, z+6, r*1.36, 1.6, 1, 0x30332e)
}

func (l tankLayout) dashboardModel() mesh {
	var m mesh
	l.port(&m)
	// Raise the ledge above the sloping plate so their top faces never
	// compete for the same depth when the driver looks up and down.
	const plateBase, plateTop = -950, -185
	const ledgeBase, ledgeTop = -194, plateTop + 1
	m.taper(0, plateBase, 46, 3600, plateTop-plateBase, 70, 3600, 66, -68, shade(l.paint, .7))
	m.box(0, ledgeBase, 1, 1340, ledgeTop-ledgeBase, 47, shade(l.paint, .42))
	m.box(0, -191, 8, 1338, 4, 43, l.trim)
	for _, sign := range sides {
		for i := -3; i <= 3; i++ {
			m.stud(float64(i)*(l.width-54)/3, 34+sign*(l.height+46), 14, 5)
		}
	}
	for _, s := range sides {
		x := s * (l.width + 46)
		// The hull side and bulkhead remain visible when pulling away.
		m.box(764*s, -495, 47, 150, 950, 153, shade(l.paint, .6))
		m.box(701*s, -476, 122, 42, 899, 49, shade(l.paint, .83))
		for i := range 10 {
			m.stud(700*s, float64(i)*90-414, 150, 9)
		}
		m.box(s*208, -450, 68, 31, 86, 75, 0x292b23)
		m.rod(p(149*s, -388, 91), p(218*s, -388, 91), 18, 18, 10, 0x424435)
		m.tube(168*s, -387, 121, 67, 13, 16, l.trim)
		for i := -1; i <= 1; i++ {
			m.stud(x, 34+float64(i)*(l.height-l.bevel), 13, 6)
		}
		// Pivoting latch, captive pin and pull handle.
		m.box(x, -11, 22, 34, 90, 20, 0x34362e)
		m.box(x, 7, 37, 28, 68, 13, l.trim)
		m.tube(x, 61, 51, 10, 9, 10, 0x3c4137)
		m.rod(p(x, 16, 45), p(x+s*24, -22, 69), 8, 10, 8, 0x393e31)
		m.rod(p(x+s*24, -22, 69), p(x+s*24, -49, 69), 10, 10, 10, 0x21261f)
		// Seat the conduits inside the ledge, above its underside.
		cable := (l.width + 105) * s
		for i := range 2 {
			dx := s * float64(i) * 17
			m.rod(p(cable+dx, (ledgeBase+ledgeTop)/2, 8), p(cable+dx, 358, 8), 7, 7, 10, 0x24271e)
			for _, y := range []float64{-130, 157} {
				m.box(cable+dx, y, 10, 24, 16, 19, l.trim)
				m.stud(cable+dx, y+8, 22, 4)
			}
		}
		if l.twin {
			for i := range 8 {
				m.taper(570*s, 85+float64(i)*14, 27, 64, 9, 15, 64, 8, -7, 0x282e2a)
			}
			for i := range 3 {
				m.tube(555*s, -72-float64(i)*32, 37, 36, 13, 17, 0x202820)
				m.tube(555*s, -72-float64(i)*32, 39, 3, 7, 7, l.trim)
			}
		}
		if l.british {
			m.box(539*s, -170, 21, 29, 443, 25, shade(l.paint, .8))
			for i := range 8 {
				m.stud(539*s, float64(i)*58-154, 37, 8)
			}
			m.box(307*s, 229, 37, 170, 41, 21, 0x292c23)
			m.rod(p(232*s, 244, 56), p(382*s, 244, 56), 13, 13, 12, l.trim)
			for i := range 4 {
				m.box((239+float64(i)*44)*s, 227, 54, 22, 35, 31, l.paint)
			}
		} else {
			// Padded brow rests.
			m.taper(292*s, 240, 40, 292, 52, 30, 266, 45, -4, 0x292720)
			m.box(292*s, 247, 57, 262, 3, 3, 0x6a5842)
		}
	}
	// Raised backplates and switches below the driver's sight.
	left, right := 0., 435.
	if l.wheel {
		left, right = -399, 399
		m.rod(p(0, -235, -10), p(0, -263, 125), 25, 16, 12, 0x252822)
	}
	for _, x := range []float64{left, right} {
		m.box(x, -355, 10, 330, 163, 43, 0x28271e)
		m.box(x, -349, 30, 318, 151, 15, l.paint)
		for i := range 6 {
			dx := x + float64(i)*51 - 127
			m.tube(dx, -387, 59, 30, 15, 20, 0x212018)
			m.tube(dx, -387, 66, 8, 11, 11, l.trim)
			m.box(dx, -360, 34, 32, 8, 10, 0x24261e)
		}
	}
	// Gauge cluster with individual bezels and engraved graduations.
	if l.wheel {
		return m
	}
	m.box(-417, -355, 10, 375, 165, 33, shade(l.paint, .48))
	m.box(-417, -345, 27, 362, 151, 9, l.paint)
	for _, d := range l.dials() {
		x, y, r := d.x, d.y, d.z
		m.tube(x, y, 42, 16, r+5, r+9, 0x24261e)
		m.tube(x, y, 45, 5, r+3, r+5, l.trim)
		m.tube(x, y, 46, 4, r, r, 0x1d241f)
		for i := range 41 {
			a := 3.87 - float64(i)*.115
			length, thick := 4., .8
			if i%5 == 0 {
				length, thick = 10, 1.5
			}
			at := func(v float64) point { return p(x+v*math.Cos(a), y+v*math.Sin(a), 47) }
			m.rod(at(r-4-length), at(r-4), thick, thick, 4, 0xeee7c6)
		}
		m.tube(x, y, 54, 7, 5, 6, l.trim)
	}
	return m
}

// x, y and radius of the speedometer, condition and twin engine gauges.
func (l tankLayout) dials() []point {
	if l.wheel {
		// The armored car has speed and condition readouts on the side panel.
		return nil
	}
	if l.twin {
		return []point{{-368, -251, 45}, {-462, -248, 36}, {-548, -248, 36}}
	}
	if l.british {
		return []point{{-383, -249, 55}, {-512, -247, 49}}
	}
	return []point{{-502, -247, 59}, {-372, -248, 44}}
}

func (l tankLayout) tiller() mesh {
	var m mesh
	m.rod(p(0, -168, -39), p(0, 0, 0), 9, 7, 10, l.trim)
	m.rod(p(0, -7, 0), p(0, 53, 0), 14, 14, 12, 0x211e17)
	for i := range 8 {
		m.frustum(0, float64(i)*7-5, 0, 15, 14, 4, 12, 0x413b30)
	}
	m.frustum(0, 52, 0, 14, 11, 4, 12, l.trim)
	m.frustum(0, 56, 0, 6, 6, 8, 8, 0x29291f)
	if l.british {
		m.rod(p(-18, 49, 0), p(18, 49, 0), 12, 12, 10, 0x28231d)
	}
	return m
}

// The cockpit has its own depth buffer and fixed lens distance. Optical
// magnification changes the terrain projection without enlarging the cab.
type tankCab struct {
	frame                                                                     rl.RenderTexture2D
	layout                                                                    tankLayout
	panel, lever, needle, scope, handwheel, coax, breech, block, brass, round rl.Model
}

func (c *tankCab) unloadModels() {
	for _, obj := range []*rl.Model{&c.panel, &c.lever, &c.needle, &c.scope, &c.handwheel, &c.coax, &c.breech, &c.block, &c.brass, &c.round} {
		if obj.Meshes != nil {
			rl.UnloadModel(*obj)
			*obj = rl.Model{}
		}
	}
}

func (c *tankCab) close() {
	c.unloadModels()
	if c.frame.ID != 0 {
		rl.UnloadRenderTexture(c.frame)
	}
}

func (c *tankCab) prepare(l tankLayout) {
	if c.layout != l {
		c.unloadModels()
		c.layout = l
		c.panel = studioModel(l.dashboardModel())
		if l.wheel {
			wheel := steeringWheel()
			wheel.scaleBy(602)
			c.lever = wheel.upload()
		} else {
			c.lever = studioModel(l.tiller())
		}
		var needle mesh
		needle.taper(20, -1.7, 0, 42, 3.4, 2, 41, 2, 0, 0xff653b)
		c.needle = needle.upload()
		c.buildGunner()
	}
	width, height := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	if c.frame.Texture.Width != width || c.frame.Texture.Height != height {
		if c.frame.ID != 0 {
			rl.UnloadRenderTexture(c.frame)
		}
		c.frame = rl.LoadRenderTexture(width, height)
	}
}

func (c *tankCab) driver(u *sim.Unit) {
	rl.DrawModel(c.panel, rl.Vector3{}, 1, rl.White)
	for i, d := range c.layout.dials() {
		value := float64(u.HP) / float64(u.Spec().MaxHP)
		if i == 0 {
			value = math.Abs(u.Speed) * 3.6 / 80
		} else if c.layout.twin {
			value = math.Abs(u.Speed) / 18
			if u.Engine {
				value = 0
			}
		}
		a := (3.87 - 4.6*min(1, value)) * 180 / math.Pi
		rl.DrawModelEx(c.needle, p(d.x, d.y, 50).vec(), p(0, 0, 1).vec(), float32(a), p((d.z-8)/41, 1, 1).vec(), rl.White)
	}
}

// Rotate each tiller about its fixed floor pivot.
func tillerPose(side, steer float64) (point, float64) {
	angle := max(0, -side*steer) * .155
	sn, cs := math.Sincos(angle)
	return p(side*168, -388+168*cs-39*sn, 91+168*sn+39*cs), angle
}

func (c *tankCab) drawControls(steer float64) {
	if c.layout.wheel {
		rl.DrawModelEx(c.lever, p(0, -263, 125).vec(), p(0, 0, 1).vec(), float32(steer*180/math.Pi), p(1, 1, 1).vec(), rl.White)
	} else {
		for _, s := range sides {
			at, angle := tillerPose(s, steer)
			rl.DrawModelEx(c.lever, at.vec(), p(1, 0, 0).vec(), float32(angle*180/math.Pi), p(1, 1, 1).vec(), rl.White)
		}
	}
}
