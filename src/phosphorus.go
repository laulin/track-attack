package main

import (
	"math"
	"trackattack/src/sim"
)

const phosphorusLife = 4.5

type ember struct {
	head, tail       point
	size, brightness float64
}

// Sample the same arc for the burning tip and the smoke it shed earlier.
// Horizontal drag shortens the reach while gravity pulls the tip down.
func fragmentAt(start, velocity point, t float64) point {
	d := (1 - math.Exp(-1.65*t)) / 1.65
	return start.add(p(velocity.x*d, velocity.y*d-5*t*t, velocity.z*d))
}

func (f *effects) phosphorusBurst(v eruption) {
	t := v.age
	if t < .34 {
		flash := (1 - t/.34) * (1 - t/.34)
		f.embers = append(f.embers, ember{v.at, v.at, 22 + 24*t, flash})
		f.cloud(v.at, 7+12*t, 5+14*t, glow, 0xfffce5, flash)
	}
	// Unequal jets leave long white ribbons among a finer, faster spray.
	// Keep the points on each ribbon fixed in time as the tip moves on.
	for j := range 72 {
		a := v.angle + float64(j)*2.39996
		s, c := math.Sincos(a)
		speed := 12 + 19*(.5+.5*math.Sin(7*a))
		lift := 6 + 21*(.5+.5*math.Cos(13*a))
		thick := j < 20
		if !thick {
			speed *= 1.3
			lift *= .83
		}
		velocity := p(speed*c, lift, speed*s)
		life := .55 + .26*math.Sin(3*a)
		if thick {
			life += 1.04
		}
		if t > 0 && t < life {
			head := fragmentAt(v.at, velocity, t)
			if head.y > 0 {
				brightness := smooth((life-t)*4) * (.9 + .1*math.Sin(67*t+13*a))
				size := .5 + .21*math.Sin(9*a)
				if thick {
					size *= 1.65
				}
				tail := fragmentAt(v.at, velocity, max(0, t-.085))
				f.embers = append(f.embers, ember{head, tail, size, brightness})
			}
		}
		if !thick {
			continue
		}
		// More samples near the initial flash, where the tip is fastest.
		// Use a stable variation per puff so it drifts without flickering.
		for k := 1; k <= 42; k++ {
			u := float64(k) / 42
			born := life * (.34*u + .66*u*u)
			age := t - born
			if age < 0 {
				break
			}
			pos := fragmentAt(v.at, velocity, born)
			if pos.y <= 0 {
				// The last puff spreads at the landing point.
				pos.y = .14 + age*.7
				width := 1.4 + age*3
				f.cloud(pos.add(f.windDrift(age)), width*1.6, width, dust, 0xfffcf4, smooth(1-age/2))
				break
			}
			if age >= 2.55 {
				continue
			}
			eddy := math.Sin(5*a + 19*born + age*2)
			jitter := math.Cos(11*a + float64(k)*17.3)
			wobble := (.11+age*.44)*eddy + (.08+.24*age)*jitter
			pos = pos.add(p(-s*wobble, age*(.8+.3*c+.23*jitter), c*wobble)).add(f.windDrift(age))
			width := (1.04 + .28*math.Cos(5*a+u*28) + 1.65*age) * (1.1 - .4*u)
			opacity := (.8 + .14*jitter) * smooth((2.55-age)/1.8)
			f.cloud(pos, width*(1+.22*jitter), width*(1.1+.2*eddy), dust, 0xfffef9, opacity)
		}
	}
}

// A low bank expands under the falling fragments. The screen stays centered
// on the obscured area while individual billows rise and drift downwind.
func (f *effects) smokeScreen(center sim.Vec, ticksLeft float64) {
	// Scripted screens and saved games can have no live burst.
	age := phosphorusLife
	for _, v := range f.phosphorus {
		if v.at.x == center.X && v.at.z == center.Z {
			age = min(age, v.age)
		}
	}
	spread := smooth(age / 3.2)
	remaining := ticksLeft * sim.DT
	opacity := smooth(age/.75) * smooth(remaining/3)
	for j := range 32 {
		a := float64(j) * 2.39996
		s, c := math.Sincos(a)
		phase := a - remaining*.19
		d := (5 + 21*float64(j%7)/6 + 1.8*math.Sin(phase)) * spread
		h := 1 + (4+3*math.Cos(phase))*spread
		size := 4 + (21+5*math.Sin(phase*2))*spread
		pos := p(center.X+d*c, h, center.Z+d*s).add(f.windDrift(h * .33))
		f.cloud(pos, size*1.32, size, dust, 0xe7eaec, .92*opacity)
	}
}
