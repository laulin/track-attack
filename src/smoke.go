package main

import (
	"cmp"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"slices"
	"sync"
	"trackattack/src/sim"
)

const tile = 128
const (
	soot = iota
	dust
	fireball
	glow
)

// One transparent atlas shared by fire, earth, smoke and distant clouds.
// The four channels of each texel use straight alpha for raylib blending.
var smokeAtlas = sync.OnceValue(func() []byte {
	pixels := make([]byte, 4*tile*tile*4)
	for kind := range 4 {
		for j := range tile {
			for i := range tile {
				x, y := (float64(i)+.5)/tile*2-1, (float64(j)+.5)/tile*2-1
				r := math.Hypot(x, y)
				n, amp := 0., .61
				for f := 2.8; f < 80; f *= 2.09 {
					n += amp * (noise(x*f+float64(kind)*8, y*f) - .5)
					amp *= .57
				}
				h := 1 - r + n*.83
				opacity := min(1, max(0, (1-r)*6)) * min(1, max(0, h*2.6-.32))
				grey := .73 + n*.63 - .24*y
				switch kind {
				case dust:
					opacity *= .72
					grey = .91 + n*.42
				case fireball:
					grey = .93 + n*.38
					opacity = min(1, max(0, (h-.16)*4)) * min(1, max(0, (1-r)*7))
				case glow:
					grey = 1
					opacity = math.Pow(max(0, 1-r), 2.6)
				}
				value := uint8(min(1, max(0, grey)) * 255)
				idx := 4 * ((kind/2*tile+j)*2*tile + (kind%2*tile + i))
				pixels[idx], pixels[idx+1], pixels[idx+2], pixels[idx+3] = value, value, value, uint8(255*opacity)
			}
		}
	}
	return pixels
})

func noise(x, y float64) float64 {
	grid := func(i, j int) float64 {
		h := uint32(i)*374761393 + uint32(j)*668265263
		h = (h ^ (h >> 13)) * 1274126177
		return float64(h^(h>>16)) / 4294967296
	}
	i, j := int(math.Floor(x)), int(math.Floor(y))
	u, v := x-float64(i), y-float64(j)
	u *= u * (3 - 2*u)
	v *= v * (3 - 2*v)
	return (grid(i, j)*(1-u)+grid(i+1, j)*u)*(1-v) + (grid(i, j+1)*(1-u)+grid(i+1, j+1)*u)*v
}

func atlasRect(kind int) rl.Rectangle {
	return rl.NewRectangle(float32(kind%2*tile), float32(kind/2*tile), tile, tile)
}

type puff struct {
	pos         point
	w, h, depth float64
	kind, tint  int
	alpha       uint8
}

func (f *effects) cloud(at point, w, h float64, kind, c int, a float64) {
	if a < .008 || w <= 0 || h <= 0 {
		return
	}
	f.haze = append(f.haze, puff{at, w, h, 0, kind, c, uint8(255 * min(1, a))})
}
func (f *effects) drawSmoke(cam rl.Camera3D) {
	if len(f.haze) == 0 && len(f.embers) == 0 {
		return
	}
	d := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	for i := range f.haze {
		v := &f.haze[i]
		v.depth = float64(rl.Vector3DotProduct(rl.Vector3Subtract(v.pos.relative(f.origin).vec(), cam.Position), d))
	}
	slices.SortFunc(f.haze, func(a, b puff) int { return cmp.Compare(b.depth, a.depth) })
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	for _, v := range f.haze {
		if v.depth < .12 {
			continue
		}
		c := rgb(v.tint)
		c.A = v.alpha
		rl.DrawBillboardRec(cam, f.atlas, atlasRect(v.kind), v.pos.relative(f.origin).vec(), rl.NewVector2(float32(v.w), float32(v.h)), c)
	}
	// Backlight the nearby dust while the core is still incandescent.
	rl.BeginBlendMode(rl.BlendAdditive)
	for _, v := range f.blasts {
		if v.age > .52 {
			continue
		}
		intensity := math.Pow(1-v.age/.52, 2)
		pos := v.at.add(p(0, 2.1*v.power, 0))
		size := float32(v.power * (19 + v.age*21))
		rl.DrawBillboardRec(cam, f.atlas, atlasRect(glow), pos.relative(f.origin).vec(), rl.NewVector2(size*1.35, size), rl.Fade(rgb(0xff912e), float32(intensity)))
		rl.DrawBillboardRec(cam, f.atlas, atlasRect(glow), pos.relative(f.origin).vec(), rl.NewVector2(size*.66, size*.48), rl.Fade(rgb(0xfff2ae), float32(intensity)))
	}
	// The incandescent core is a continuous tapered streak, surrounded
	// by a softer halo. Both still respect walls and vehicle silhouettes.
	for _, v := range f.embers {
		if v.head != v.tail {
			r := float32(.058 * v.size)
			rl.DrawCylinderEx(v.tail.relative(f.origin).vec(), v.head.relative(f.origin).vec(), .003, r, 4,
				rl.Fade(rgb(0xffe6bc), float32(v.brightness)))
		}
	}
	for _, v := range f.embers {
		size := float32(v.size)
		rl.DrawBillboardRec(cam, f.atlas, atlasRect(glow), v.head.relative(f.origin).vec(),
			rl.NewVector2(size, size), rl.Fade(rgb(0xffcd86), float32(v.brightness)))
	}
	f.embers = f.embers[:0]
	rl.EndBlendMode()
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	f.haze = f.haze[:0]
}

type eruption struct {
	at                point
	age, power, angle float64
}

func impactPower(e sim.Event) float64 {
	if e.Impact && !e.Heavy {
		if e.Weapon == sim.Heavy || e.Weapon == sim.QuadHeavy {
			return .22
		}
		return .14
	}
	power := .72
	if e.Impact {
		power = .86
		if !e.Blast {
			power = .52 // A solid shot makes a narrower water column.
		} else if e.Weapon == sim.Petard {
			power = 1.36
		}
	}
	if e.Artillery {
		power = 1.05
		switch e.Mode {
		case sim.LightArtillery, sim.Mortars:
			power = .82
		case sim.Concentrated:
			power = 1.55
		case sim.Naval, sim.Bomb:
			power = 2.45
		}
	}
	return power
}

func (f *effects) explode(e sim.Event, viewer sim.Vec) {
	power := impactPower(e)
	v := eruption{p(e.To.X, e.EndY, e.To.Z), 0, power, f.rng.Float64() * math.Pi * 2}
	f.blasts = append(f.blasts, v)
	if e.Artillery || e.Impact && e.EndY < .1 {
		if len(f.scars) == 96 {
			f.scars = f.scars[1:]
		}
		f.scars = append(f.scars, v)
	}
	near := power * math.Pow(max(0, 1-e.To.Sub(viewer).Len()/105), 2)

	f.light = max(f.light, min(.24, near*.26))
}

func (f *effects) detonation(v eruption) {
	t, power := v.age, v.power
	at := func(a, d, y float64) point { return v.at.add(p(math.Cos(a)*d*power, y*power, math.Sin(a)*d*power)) }
	// A short luminous core and rolling lobes, followed by incandescent
	// fragments, dark ejecta and a slower pressure front near the ground.
	if t < .69 {
		k := 1 - math.Pow(1-t/.69, 2)
		for j := range 12 {
			a := v.angle + float64(j)*2.39996
			d := .4 + float64(j%4)
			y := 1 + float64(j%3)*1.3
			size := (3.1 + 6*k) * power
			pos := at(a, d*k, y*k+1)
			c := []int{0xffae35, 0xf75b19, 0xffdb72, 0xe1420e}[j%4]
			f.cloud(pos, size, size*1.14, fireball, c, min(1, (.69-t)*2.7))
		}
		size := (12 + 23*k) * power
		f.cloud(at(0, 0, 2.4), size, size, glow, 0xffe6a3, 1-t/.69)
		f.cloud(at(0, 0, 1.9), size*2, size*.48, glow, 0xffb351, max(0, 1-3.1*t))
	}
	if t < 2.8 {
		for j := range 22 {
			a := v.angle + float64(j)*2*math.Pi/22
			d := (1 - math.Exp(-2.2*t)) * (11 + 2*math.Cos(7*a))
			w := (2 + 5*t) * power
			f.cloud(at(a, d, .42+t*.38), w, w*.49, dust, 0xc0a37c, .86*(1-t/2.8))
		}
	}
	if t < 1.6 {
		for j := range 13 {
			a := v.angle + float64(j)*2.39996
			vx := 4 + float64((j*7)%11)
			vy := 11 + float64((j*13)%22)
			for k := 1; k <= 5; k++ {
				r := float64(k) * .2
				flight := r * (1 - math.Exp(-t*1.85)) * .72
				y := vy*flight - 6*t*t
				if y < 0 {
					continue
				}
				w := (2.3 - 1.42*r + 1.5*t) * power
				f.cloud(at(a, vx*flight, y), w, w*1.32, soot, 0x513b28, .96*(1-t/1.6))
			}
		}
		for j := range 58 {
			a := v.angle + float64(j)*2.39996
			speed := 5 + float64((j*17)%19)
			vy := 5 + float64((j*13)%34)
			y := .26 + t*(vy-17*t)
			if y <= 0 {
				continue
			}
			head := at(a, speed*t, y)
			if j%3 == 0 && t < .68 {
				tail := max(0, t-.11)
				from := at(a, speed*tail, .26+tail*(vy-17*tail))
				rl.DrawCylinderEx(from.relative(f.origin).vec(), head.relative(f.origin).vec(), .012, .055, 4, rgb(0xffc15d))
			}
			r := float32(.06 + .063*float64(j%4))
			rl.DrawCube(head.relative(f.origin).vec(), r, r*1.35, r, rgb(0x483524))
		}
	}
	for j := range 16 {
		a := v.angle + float64(j)*2.4
		age := t - float64(j%6)*.071
		if age < 0 {
			continue
		}
		growth := 1 - math.Exp(-age*1.15)
		d := growth * (2 + float64(j%5))
		y := .62 + (4+float64((j*11)%16))*growth + age*.95
		centre := at(a, d, y).add(f.windDrift(age))
		size := (2 + 7*growth + age*1.9) * power
		color := []int{0x3a3430, 0x53463b, 0x756451, 0x938271}[j%4]
		alpha := min(1, age*4) * max(0, 1-age/6.4)
		f.cloud(centre, size, size*1.14, soot, color, alpha)
	}
}
func (f *effects) marks() {
	for _, v := range f.scars {
		if math.Abs(v.at.z-sim.River) < 11 {
			continue
		}
		centre := p(v.at.x, .04, v.at.z)
		edge := func(i int) point {
			a := float64(i) * math.Pi / 9
			d := (2.65 + .46*math.Sin(a*7+v.angle)) * v.power
			return centre.add(p(math.Cos(a)*d, 0, math.Sin(a)*d))
		}
		for j := range 18 {
			rl.DrawTriangle3D(centre.relative(f.origin).vec(), edge(j+1).relative(f.origin).vec(), edge(j).relative(f.origin).vec(), rgb(0x514330))
		}
	}
}

func (f *effects) lighting(viewer sim.Vec) [4]float32 {
	var result [4]float32
	// Select the most visible nearby source, even during a distant salvo.
	best := 0.
	consider := func(at point, power float64) {
		d := sim.V(at.x, at.z).Sub(viewer).Len()
		score := power / (1 + d*d*.001)
		if score > best {
			best = score
			local := at.relative(f.origin)
			result = [4]float32{float32(local.x), float32(local.y), float32(local.z), float32(power)}
		}
	}
	for _, t := range f.flashes {
		power := .47
		if t.Heavy {
			power = 1.6
		}
		if t.Impact {
			power *= .48
		}
		consider(t.at, power*t.intensity())
	}
	for _, v := range f.phosphorus {
		if v.age < .4 {
			consider(v.at, 1.8*math.Exp(-12*v.age))
		}
	}
	for _, v := range f.blasts {
		if v.age < .55 {
			consider(v.at.add(p(0, 2, 0)), 1.35*v.power*math.Exp(-8*v.age))
		}
	}
	return result
}
func (f *effects) incoming(w *sim.World) {
	a := w.Fire
	if !a.Active() || a.Mode.Aircraft() {
		return
	}
	t := float64(a.Next()-w.Tick) * sim.DT
	if t > .22 {
		return
	}
	target := a.Points[a.Fired]
	at := func(time float64) rl.Vector3 {
		return p(target.X-26*time, 161*time, target.Z+32*time).relative(f.origin).vec()
	}
	rl.DrawCylinderEx(at(t+.068), at(t), .015, .084, 5, rgb(0x756345))
	rl.DrawCylinderEx(at(t+.025), at(t), .036, .078, 5, rgb(0xffda83))
}
