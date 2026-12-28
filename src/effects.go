package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"math/rand"
	"trackattack/src/sim"
)

type particle struct {
	at, velocity             point
	age, life, size, gravity float64
	color                    int
	spark                    bool
}
type effects struct {
	muzzles                 map[vehicleID]point
	atlas                   rl.Texture2D
	blasts, scars, splashes []eruption
	phosphorus              []eruption
	haze                    []puff
	embers                  []ember
	origin, wind            sim.Vec
	light                   float64
	particles               []particle
	flashes                 []flash
	rng                     *rand.Rand
}

// A rising plume follows the prevailing wind. Individual gusts only
// affect the smaller raindrops and do not jerk a whole column of smoke.
func (f *effects) windDrift(age float64) point {
	d := f.wind.Mul(age * .35 * (1 - math.Exp(-age*.68)))
	return p(d.X, 0, d.Z)
}

func (f *effects) update(w *sim.World, dt float64) {
	if f.rng == nil {
		f.rng = rand.New(rand.NewSource(1))
	}

	f.light *= math.Exp(-dt * 16)
	activeBlasts := f.blasts[:0]
	for _, b := range f.blasts {
		b.age += dt
		if b.age < 6.8 {
			activeBlasts = append(activeBlasts, b)
		}
	}
	f.blasts = activeBlasts
	bursts := f.phosphorus[:0]
	for _, v := range f.phosphorus {
		v.age += dt
		if v.age < phosphorusLife {
			bursts = append(bursts, v)
		}
	}
	f.phosphorus = bursts
	water := f.splashes[:0]
	for _, v := range f.splashes {
		// A taller column takes longer to fall under the same gravity.
		v.age += dt / math.Sqrt(v.power)
		if v.age < splashLife {
			water = append(water, v)
		}
	}
	f.splashes = water

	live := f.particles[:0]
	for _, v := range f.particles {
		v.age += dt
		if v.age >= v.life {
			continue
		}
		if v.age < 0 {
			live = append(live, v)
			continue
		}
		v.velocity.y -= v.gravity * dt
		v.at = v.at.add(p(v.velocity.x*dt, v.velocity.y*dt, v.velocity.z*dt))
		if v.at.y > 0 {
			live = append(live, v)
		}
	}
	f.particles = live
	active := f.flashes[:0]
	for _, t := range f.flashes {
		t.age += dt
		if t.intensity() > .01 {
			active = append(active, t)
		}
	}
	f.flashes = active
	r := f.rng.Float64
	for _, e := range w.Events {
		if e.Weapon == sim.Grenade && !e.Impact {
			continue
		}
		if e.Phosphorus {
			f.phosphorus = append(f.phosphorus, eruption{at: p(e.To.X, e.EndY+.16, e.To.Z), angle: r() * 2 * math.Pi})
			if !e.Water {
				continue
			}
		}
		if e.Water {
			f.splashes = append(f.splashes, eruption{at: p(e.To.X, 0, e.To.Z), power: impactPower(e), angle: r() * 2 * math.Pi})
			continue
		}
		if e.Blast && e.Debris == nil {
			f.explode(e, w.Player().Pos)
			continue
		}
		if e.Soft {
			continue
		}
		if !e.Blast {
			var muzzle point
			if e.Shooter != nil && !e.Mounted {
				muzzle = f.muzzles[modelID(e.Shooter)]
			}
			t := newFlash(e, r()*2*math.Pi, muzzle)
			if !e.Impact || e.Metal || e.Heavy {
				f.flashes = append(f.flashes, t)
			}
			if !e.Impact {
				if e.Heavy {
					dir := e.To.Sub(e.From).Unit()
					side := sim.V(-dir.Z, dir.X)
					for j := range 4 {
						v := dir.Mul(5 + r()*5).Add(side.Mul(float64(2*(j%2)-1) * (4 + r()*5)))
						f.particles = append(f.particles, particle{at: t.at, velocity: p(v.X, 1+r()*2, v.Z),
							life: .49 + r()*.36, size: 1 + r()*.86, gravity: 1, color: 0xb8ab94, age: -.025 * float64(j)})
					}
				}
				continue
			}
		}
		if e.Debris != nil {
			material := 0x766149
			if e.Debris.Kind == sim.Tree || e.Debris.Kind == sim.Hedge {
				material = 0x5b632f
			}
			for j := 0; j < 52 && len(f.particles) < 480; j++ {
				a := r() * math.Pi * 2
				v := 1 + r()*5
				pos := p(e.To.X+(r()-.5)*e.Debris.W, .4+r()*2, e.To.Z+(r()-.5)*e.Debris.D)
				el := particle{at: pos, velocity: p(v*math.Cos(a), 2+r()*6, v*math.Sin(a)), gravity: 10, life: 2, size: .08 + r()*.26, color: material}
				if j%3 == 0 {
					el.age = -.12 - r()*.75
					el.gravity = 1
					el.color = 0xa49780
					el.velocity = p(v*.3, 1+r()*2, math.Sin(a))
					el.size = .5 + r()*.94
					el.life = 1.6 + r()*1.25
				}
				f.particles = append(f.particles, el)
			}
			continue
		}
		f.impact(e)
	}
}

// Spray material back towards the incoming round. Armour produces long
// bright ricochets. Soil throws up a fan of clods and lingering dust.
func (f *effects) impact(e sim.Event) {
	r := f.rng.Float64
	n, scale := 6, .47
	if e.Heavy {
		n, scale = 18, .8
		if e.Metal {
			n, scale = 34, 1
		}
	}
	back := e.From.Sub(e.To).Unit()
	for j := 0; j < n && len(f.particles) < 480; j++ {
		a := r() * math.Pi * 2
		v := (3 + r()*9) * scale
		dir := sim.Forward(a).Add(back.Mul(.67)).Mul(v)
		el := particle{at: p(e.To.X, e.EndY+.08, e.To.Z), velocity: p(dir.X, (3+r()*11)*scale, dir.Z), life: .42 + r()*.72, gravity: 22, size: (.09 + r()*.19) * scale, color: 0x73543b}
		switch {
		case j%5 == 0:
			el.gravity = 1
			el.color = 0xb09976
			if e.Metal {
				el.color = 0x665d54
			}
			el.size = (.94 + r()*1.15) * scale
			el.life = (1.1 + r()*.92) * scale
			el.velocity = p(dir.X*.28, (1+r()*3)*scale, dir.Z*.28)
		case e.Metal || e.EndY > .1 && j%2 == 0:
			el.spark = true
			el.color = 0xffbc47
			el.velocity = p(dir.X*2.7, el.velocity.y*1.7, dir.Z*2.7)
			el.life = .16 + r()*.35
			if e.Heavy && e.Metal {
				// A tight fan of hot metal travels back along the shot.
				v := back.Mul(20 + r()*28).Add(sim.Forward(a).Mul(4 + r()*17))
				el.velocity = p(v.X, 2+r()*22, v.Z)
				el.color = 0xffecad
				el.life = .12 + r()*.23
			}
		}
		f.particles = append(f.particles, el)
	}
}

func (f *effects) draw(cam rl.Camera3D, w *sim.World, fraction float64) {
	f.drawRounds(cam, w, fraction)
	for _, b := range f.blasts {
		f.detonation(b)
	}
	for _, v := range f.splashes {
		f.splash(w, v)
	}
	for _, v := range f.particles {
		if v.age < 0 {
			continue
		}
		r := float32(v.size * (1 - v.age/v.life))
		if v.gravity == 1 {
			r = float32(v.size * (.24 + v.age))
			f.cloud(v.at, float64(r)*2.9, float64(r)*2.68, dust, v.color, .82*(1-v.age/v.life))
		} else if v.spark {
			d := min(.05, v.age)
			from := v.at.add(p(-v.velocity.x*d, -v.velocity.y*d, -v.velocity.z*d))
			rl.DrawCylinderEx(from.relative(f.origin).vec(), v.at.relative(f.origin).vec(), .006, r*.35, 4, rgb(v.color))
			f.cloud(v.at, float64(r)*6, float64(r)*6, glow, 0xffdc77, .86)
		} else {
			rl.DrawCube(v.at.relative(f.origin).vec(), r, r, r, rgb(v.color))
		}
	}
}
