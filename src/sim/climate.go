package sim

import (
	"math"
	"math/rand/v2"
)

// Temperature in °C, relative humidity in percent, pressure in hPa.
// Wind is in m/s and drift is its integral in world metres. The other
// fields are fractions, with wetness describing water stored on the ground.
type Weather struct {
	Temperature, Humidity, Pressure        float64
	Cloud, Rain, Snow, Fog, Storm, Wetness float64
	Blizzard, Clearing                     float64
	Wind, Drift, Prevailing                Vec
}

type climate struct {
	mission, hour, winter int
	preset                string
	winterField           bool
	seed                  uint64
}

func (w *World) climate() climate {
	if w.Battle == nil {
		return climate{mission: -1, seed: uint64(w.Mission + 51)}
	}
	if w.Battle.WinterMission > 0 {
		return climate{winter: w.Battle.WinterMission, seed: uint64(w.Battle.WinterMission)}
	}
	if s := w.Battle.Skirmish; s != nil {
		return climate{winterField: s.Winter, hour: s.Hour, preset: s.Weather, seed: s.Seed}
	}
	return climate{mission: w.Battle.Number, seed: uint64(w.Battle.Number)}
}

// A front takes half an hour of play at normal speed. Adjacent pressure
// targets can both be fair, so a clear start need not lead to a storm.
// Index each target independently for quick starts, saves and lightning.
const (
	openingMinutes = 10.0
	frontMinutes   = 30
)

func (c climate) lowPressure(m float64) float64 {
	start, low := openingMinutes, .04
	switch c.preset {
	case Rain:
		low = .82
	case Storm, Blizzard:
		low = 1
	case Snow:
		low = .48
	}
	if c.winter != 0 {
		switch {
		case c.winter == 34:
			low = 1
		case winterPlans[c.winter].visibility < 1400:
			low = .48
		}
		if winterAirSupport(c.winter) {
			// Give the aircraft a sustained daylight window after morning snow.
			low *= 1 - ease(4, 12, m)
			start = 30
		}
	}
	// Scripted fronts follow the campaign clock, including later entries.
	switch c.mission {
	case 9, 35:
		start = 20
	case 19:
		low = .88 - .84*ease(5, 10, m)
		start = 20
	case 20:
		return .85 + .04*math.Sin(m*.15)
	case 26:
		// Cloud builds ahead of the storm at Goodwood (H+25).
		return .04 + .96*ease(10, 28, m) - .12*ease(28, 40, m)
	case 42:
		// Rain has reached the Touques by the pursuit checkpoint.
		low += .78 * ease(4, 18, m)
		start = 18
	}
	if m <= start {
		return low
	}
	target := func(i int) float64 {
		return rand.New(rand.NewPCG(c.seed, uint64(i))).Float64()
	}
	progress := (m - start) / frontMinutes
	i := int(progress)
	if i > 0 {
		low = target(i)
	}
	return low + (target(i+1)-low)*ease(0, 1, progress-float64(i))
}

func (c climate) sample(m, hour float64) Weather {
	phase := float64(c.seed%997) * 2.399963
	angle := math.Pi*m/frontMinutes + .44*math.Cos(phase)
	low := c.lowPressure(m)
	initial := 1 - ease(openingMinutes, openingMinutes+frontMinutes/2, m)
	var a Weather
	a.Pressure = 1022 - 23*low
	depression := ease(1016, 999, a.Pressure)
	heat := .5 + .5*math.Cos((hour-14.5)*math.Pi/12)
	a.Temperature = 10 + 11*heat - 4*depression*heat + math.Sin(phase)
	dew := 9.6 + 1.5*math.Sin(phase) + 1.4*heat + 7*depression
	a.Humidity = min(100, 100*math.Exp(.064*(dew-a.Temperature)))
	moist := ease(72, 97, a.Humidity)
	// High clouds arrive before the rain. Surface humidity modulates
	// rainfall without switching it off each time the sun comes up.
	a.Cloud = min(1, .08+.87*ease(.16, .68, low)+.2*moist+.075*math.Sin(2*angle))
	a.Rain = ease(1010, 1000, a.Pressure) * (.75 + .25*ease(76, 98, a.Humidity))
	// Within the selected initial air mass, ease into the moving front.
	if c.preset == Rain {
		a.Rain += initial * (.85 - a.Rain)
		a.Cloud = max(a.Cloud, initial)
	}
	a.Storm = a.Rain * ease(1003, 999, a.Pressure)
	seconds := m * 60
	// The front carries smoke steadily. Faster eddies veer across it,
	// with longer lulls and stronger gusts as the storm builds.
	speed := 1.65 + 5*depression + 10*a.Storm
	bearing := 1.24 + .56*math.Sin(phase) + .34*math.Sin(angle)
	a.Prevailing = Forward(bearing).Mul(speed)
	gust := .51*math.Sin(.79*seconds+phase) + .32*math.Sin(1.43*seconds-.7*phase) + .17*math.Sin(2.37*seconds)
	veer := .62*math.Sin(.56*seconds-phase) + .38*math.Sin(1.18*seconds+.39*phase)
	a.Wind = Forward(bearing + (.07+.51*a.Storm)*veer).Mul(speed * (1 + (.16+.23*a.Storm)*gust))
	// Radiation fog needs humid, still air near the cold end of the night.
	dawn := ease(2.8, 5.1, hour) * (1 - ease(6.6, 9.3, hour))
	a.Fog = dawn * ease(82, 98, a.Humidity) * (1 - ease(2, 5, speed)) * (1 - a.Rain)
	if c.preset == Fog {
		a.Fog += initial * (1 - a.Fog)
		a.Humidity += initial * (100 - a.Humidity)
	} else if c.preset == Clear {
		a.Fog *= 1 - initial
	}
	if c.winterField {
		a.Temperature -= 25
		a.Rain, a.Storm = 0, 0
		a.Fog *= .5
		switch c.preset {
		case Clear:
			a.Cloud *= .25
		case Fog:
			a.Fog = .95
		case Snow:
			a.Snow = .45 + .25*low
		case Blizzard:
			a.Snow, a.Fog, a.Blizzard = 1, .9, 1
		}
		a.Cloud = max(a.Cloud, a.Fog, a.Snow)
		return a
	}
	if c.winter != 0 {
		return winterWeather(c.winter, m, hour, low, a)
	}
	a.Cloud = max(a.Cloud, a.Fog)
	return a
}

// Integrate wind and surface water on a fixed quarter-second grid. A
// fresh world or a resumed save can reconstruct the same surface and wind
// from the scenario clock alone, independent of frame rate or fast-forward.
type weatherCache struct {
	climate     climate
	valid       bool
	step, tick  int
	water, rate float64
	drift, wind Vec
	value       Weather
}

func (a Weather) waterRate() float64 {
	evaporation := (1 - a.Humidity/100) * (.004 + .00075*a.Temperature) * (1 - .75*a.Cloud) * (1 + .075*a.Wind.Len())
	return a.Rain/48 - .0018 - evaporation
}

func (w *World) weather() *Weather {
	tick := w.Tick
	if w.Battle != nil {
		tick += w.Battle.TimeShift
	}
	c := w.climate()
	cache := &w.weatherCache
	if !cache.valid || cache.climate != c || tick < cache.tick {
		*cache = weatherCache{valid: true, climate: c, tick: -1}
		initial := c.sample(0, w.hourAt(0))
		cache.rate, cache.wind = initial.waterRate(), initial.Wind
		if c.preset == Rain || c.preset == Storm || c.mission == 19 || c.mission == 20 {
			cache.water = .7
		}
	}
	if cache.tick == tick {
		return &cache.value
	}
	// Integrate between wind samples so drop motion follows the same
	// gust as the angle of the streaks, even at grid boundaries.
	const stepTicks = 15
	const stepSeconds = stepTicks * DT
	for cache.step < tick/stepTicks {
		cache.step++
		m := float64(cache.step*stepTicks) / minute
		a := c.sample(m, w.hourAt(m))
		cache.water = max(0, min(1, cache.water+stepSeconds*cache.rate))
		cache.drift = cache.drift.Add(cache.wind.Add(a.Wind).Mul(.5 * stepSeconds))
		cache.rate, cache.wind = a.waterRate(), a.Wind
	}
	m := float64(tick) / minute
	a := c.sample(m, w.hourAt(m))
	elapsed := float64(tick%stepTicks) * DT
	a.Wetness = max(0, min(1, cache.water+elapsed*cache.rate))
	a.Drift = cache.drift.Add(cache.wind.Add(a.Wind).Mul(.5 * elapsed))
	cache.tick, cache.value = tick, a
	return &cache.value
}

func (w *World) Weather() Weather { return *w.weather() }

// Each storm cell can discharge once in a 17-second interval. Distant
// thunder arrives after the light, from the same bearing.
type Lightning struct {
	Bearing, Strength, Flash float64
	Tick, ThunderTick        int
}

func (w *World) Lightning() Lightning {
	const interval = 17 * 60
	slot := w.Tick / interval
	c := w.climate()
	phase := float64(c.seed%997)*2.4 + float64(slot)*4.711
	strike := slot*interval + 120 + int(470*(.5+.5*math.Sin(phase*3.77)))
	age := float64(w.Tick-strike) * DT
	if age < 0 || age > 7 {
		return Lightning{}
	}
	m := float64(strike) / minute
	if w.Battle != nil {
		m += float64(w.Battle.TimeShift) / minute
	}
	storm := c.sample(m, w.hourAt(m)).Storm
	if storm < .18 {
		return Lightning{}
	}
	distance := 1150 + 760*math.Sin(phase*2.7)
	strength := storm * (1.12 - distance*.00024)
	pulse := math.Exp(-age*12) + .48*math.Exp(-math.Abs(age-.17)*29)
	return Lightning{Bearing: math.Remainder(phase, 2*math.Pi), Strength: strength, Flash: pulse * strength, Tick: strike, ThunderTick: strike + int(distance/(343*DT))}
}
