package main

import (
	"math"
	"math/rand/v2"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type weatherAudio struct {
	rain, cabin, wind  soundLoop
	previous, nextDrop int
	nextThunder        [3]int
}

// The flash-to-sound delay tracks distance even as the storm weakens.
// Alternate takes independently for close, middle and distant strikes.
func (m *weatherAudio) thunder(tick int, bolt sim.Lightning) string {
	previous := m.previous
	m.previous = tick
	if previous <= 0 || previous >= bolt.ThunderTick || tick < bolt.ThunderTick {
		return ""
	}
	clips := [...][2]string{
		{"thunder_clap", "thunder_strike"},
		{"thunder_roll", "thunder_peals"},
		{"thunder_distant", "thunder_gentle"},
	}
	delay := float64(bolt.ThunderTick-bolt.Tick) * sim.DT
	band := 0
	if delay >= 4 {
		band = 2
	} else if delay >= 2.5 {
		band = 1
	}
	take := m.nextThunder[band]
	m.nextThunder[band] = 1 - take
	return clips[band][take]
}

// Crossfade to the low-pass recording behind the armour.
func weatherMix(a sim.Weather, inside bool) (rain, cabin, wind float64) {
	rain = .46 * math.Pow(a.Rain, .75)
	wind = .18 * smooth((a.Wind.Len()-1.6)/20)
	if inside {
		cabin, rain = .38*rain, 0
		wind *= .25
	}
	return
}

// The listener can hear both the breakers and the current at a river mouth.
func waterMix(w *sim.World, pos sim.Vec, inside bool) (surf, river float64) {
	coast, bank := w.WaterDistances(pos)
	surf = .57 * smooth(1-coast/400)
	river = .43 * smooth(1-bank/110)
	if inside {
		surf *= .55
		river *= .55
	}
	return
}

var helmetDrops = [...]string{"helmet", "helmet2", "helmet3"}

// Schedule isolated heavy drops in simulation time. Opening the hatch
// starts a fresh interval, so changing view never triggers a sound.
func (m *weatherAudio) helmetDrop(tick int, rain float64, inside bool) (string, float32, float32, float32) {
	if inside || rain < .05 {
		m.nextDrop = 0
		return "", 0, 0, 0
	}
	if tick < m.nextDrop {
		return "", 0, 0, 0
	}
	due := m.nextDrop != 0
	rng := rand.New(rand.NewPCG(uint64(tick), 73))
	m.nextDrop = tick + int((.85+3.1*rng.Float64())/(math.Sqrt(rain)*sim.DT))
	if !due {
		return "", 0, 0, 0
	}
	clip := helmetDrops[rng.IntN(len(helmetDrops))]
	volume := (.24 + .15*rng.Float64()) * math.Sqrt(rain)
	return clip, float32(volume), .7*rng.Float32() - .35, .91 + .16*rng.Float32()
}

func (s *sounds) playWeather(w *sim.World, o optics) {
	a := w.Weather()
	listener := w.Player()
	yaw := o.direction(listener).Yaw
	inside := o.mgStation(listener) == sim.Main && !listener.HasDriver()
	dt := float64(rl.GetFrameTime())
	surf, river := waterMix(w, listener.Pos, inside)
	s.surf.mix(surf, 1, 0, dt)
	s.river.mix(river, 1, 0, dt)
	rain, cabin, wind := weatherMix(a, inside)
	mix := &s.weather
	mix.rain.mix(rain, 1, 0, dt)
	mix.cabin.mix(cabin, 1, 0, dt)
	mix.wind.mix(wind, .8+.021*a.Wind.Len(), .32*stereoPan(a.Wind.Heading()+math.Pi, yaw), dt)
	if w.Tick < mix.previous {
		mix.previous, mix.nextDrop = 0, 0
	}
	if inside && mix.nextDrop != 0 {
		for _, name := range helmetDrops {
			rl.StopSound(s.fx[name].pool[0])
		}
	}
	if clip, volume, pan, pitch := mix.helmetDrop(w.Tick, a.Rain, inside); clip != "" {
		s.fx[clip].play(volume, pan, pitch)
	}
	bolt := w.Lightning()
	if clip := mix.thunder(w.Tick, bolt); clip != "" {
		volume := .70 * bolt.Strength
		if inside {
			volume *= .81
		}
		s.fx[clip].play(float32(volume), float32(.56*stereoPan(bolt.Bearing, yaw)), float32(.83+.24*bolt.Strength))
	}
}
