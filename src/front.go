package main

import (
	"math"
	"math/rand/v2"
	"trackattack/src/sim"
)

// These reports exist only in the presentation layer. Their bearings are
// fixed on the horizon, independent of the current turret or binoculars.
type distantReport struct {
	clip                          string
	age, bearing, distance, pitch float64
	slope                         float64 // sideways drift per metre of climb for a burst
}

type distantFront struct {
	random               *rand.Rand
	axis                 float64
	nextBurst, nextBlast float64
	reports              []distantReport
}

func newDistantFront(w *sim.World) distantFront {
	seed := uint64(w.Mission + 1)
	if b := w.Battle; b != nil {
		seed = uint64(b.Number + 10)
		if b.Skirmish != nil {
			seed = b.Skirmish.Seed
		}
	}
	f := distantFront{
		random: rand.New(rand.NewPCG(seed, uint64(w.Tick))),
		axis:   w.Player().Bore(sim.Main).Yaw,
	}
	// The first low rumble is already travelling towards the listener.
	r := f.random
	f.reports = append(f.reports, distantReport{
		clip: "far_blast", age: 3 + r.Float64(), bearing: f.bearing(), distance: 1770, pitch: .8 + .24*r.Float64(),
	})
	side := float64(2*r.IntN(2) - 1)
	f.burst(.45+.64*r.Float64(), f.axis-side*(.13+.2*r.Float64()))
	f.blast(1.27+.74*r.Float64(), f.axis+side*(.14+.24*r.Float64()))
	f.nextBurst = 4 + r.Float64()*2
	f.nextBlast = 5 + r.Float64()*3
	return f
}

func (f *distantFront) bearing() float64 {
	// Most fighting is ahead of the initial column. Other batteries can
	// be heard on the flanks and behind it.
	arc := .78
	if f.random.Float64() < .48 {
		arc = math.Pi
	}
	return f.axis + (2*f.random.Float64()-1)*arc
}

func (f *distantFront) burst(delay, bearing float64) {
	r := f.random
	clip := "far_burst"
	if r.IntN(2) == 0 {
		clip = "far_volley"
	}
	f.reports = append(f.reports, distantReport{
		clip: clip, age: -delay, bearing: bearing, distance: 1050 + 850*r.Float64(),
		pitch: .86 + .24*r.Float64(), slope: (.32 + .65*r.Float64()) * float64(2*r.IntN(2)-1),
	})
}

func (f *distantFront) blast(delay, bearing float64) {
	r := f.random
	f.reports = append(f.reports, distantReport{
		clip: "far_blast", age: -delay, bearing: bearing, distance: 1280 + 1080*r.Float64(), pitch: .76 + .34*r.Float64(),
	})
}

// Advance only during play, at normal speed even on accelerated marches.
// Remove a source when its sound arrives, well after its light has faded.
func (f *distantFront) advance(dt float64, hear func(distantReport)) {
	if f.nextBurst <= dt {
		yaw := f.bearing()
		f.burst(f.nextBurst, yaw)
		if f.random.IntN(3) == 0 {
			f.burst(f.nextBurst+1.65+f.random.Float64(), yaw+.09)
		}
		f.nextBurst += 4.3 + 4.7*f.random.Float64()
	}
	if f.nextBlast <= dt {
		yaw := f.bearing()
		f.blast(f.nextBlast, yaw)
		if f.random.IntN(3) == 0 {
			f.blast(f.nextBlast+.9+f.random.Float64(), yaw-.13)
		}
		f.nextBlast += 4.8 + 5.6*f.random.Float64()
	}
	f.nextBurst -= dt
	f.nextBlast -= dt
	active := f.reports[:0]
	for _, v := range f.reports {
		v.age += dt
		if v.age >= v.distance/343 {
			hear(v)
		} else {
			active = append(active, v)
		}
	}
	f.reports = active
}

const maxSkyTracers = 8

type frontLights struct {
	flash   [4]float32
	tracers [maxSkyTracers * 8]float32 // pairs of unit directions, head then tail
	count   int
}

func (f *distantFront) lights(a atmosphere) (out frontLights) {
	night := smooth(1-float64(a.day)) * (1 - .59*float64(a.cover))
	if night == 0 {
		return
	}
	for _, v := range f.reports {
		if v.age < 0 || v.age > 2.6 {
			continue
		}
		if v.clip == "far_blast" {
			t := v.age
			if t >= .9 {
				continue
			}
			dir := sim.Forward(v.bearing)
			power := night * (1600 / v.distance) * smooth(t/.045)
			out.flash = [4]float32{
				float32(dir.X), float32(dir.Z),
				float32(power * math.Exp(-t*9)),
				float32(power * math.Exp(-t*3.9) * (1 - smooth((t-.55)/.35))),
			}
			continue
		}
		// One luminous round every three shots. Match the spacing and
		// duration of the recorded burst, including its playback pitch.
		rounds, interval := 3, .099
		if v.clip == "far_volley" {
			rounds, interval = 5, .086
		}
		for i := range rounds {
			t := v.age - float64(3*i)*interval/v.pitch
			if t < 0 || t >= 1.35 || out.count == maxSkyTracers {
				continue
			}
			brightness := night * smooth(t/.08) * (1 - smooth((t-.72)/.63))
			head, tail := v.tracer(i, t), v.tracer(i, max(0, t-.062))
			line := out.tracers[out.count*8:]
			copy(line, head[:])
			line[3] = float32(brightness)
			copy(line[4:], tail[:])
			out.count++
		}
	}
	return
}

func (v distantReport) tracer(i int, t float64) tone {
	// Resolve the flight in the plane across the line of sight. Drag
	// shortens the streak as it climbs and gravity bends the trajectory.
	slope := v.slope + .026*float64(i)
	rise := (485 / math.Hypot(1, slope)) * (1 - math.Exp(-.78*t)) / .78
	side := rise * slope
	return skyDirection(v.bearing+math.Atan2(side, v.distance), math.Atan2(rise-4.905*t*t, math.Hypot(v.distance, side)))
}
