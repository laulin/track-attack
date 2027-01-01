package sim

import "math"

// A completed phase can bring dawn or the next campaign day forward.
// Combat, movement, reloads and the elapsed time keep their real ticks.
func (w *World) advancePhase(minutes int) {
	b := w.Battle
	b.TimeShift = max(b.TimeShift, minutes*minute-w.Tick)
}

func (w *World) scenarioMinutes() float64 {
	t := w.Tick
	if w.Battle != nil {
		t += w.Battle.TimeShift
	}
	return float64(t) / minute
}

// Local civil time is compressed independently of combat timers. The
// mission clock is also used for quick starts and resumed games.
func (w *World) Hour() float64 {
	return w.hourAt(w.scenarioMinutes())
}

func (w *World) hourAt(m float64) float64 {
	if w.Battle == nil {
		return math.Mod(10+m/4, 24)
	}
	if w.Battle.WinterMission > 0 {
		n := w.Battle.WinterMission
		if n == 12 && w.Battle.Winter != nil {
			return math.Mod(4+m*.25, 24)
		}
		rate := .25
		if n == 28 {
			rate = .4
		}
		if n == 24 {
			rate = .65
		}
		return math.Mod(float64(winterPlans[n].hour)+m*rate, 24)
	}
	if c := w.Battle.Skirmish; c != nil {
		// Each second of play advances the watch by one minute.
		return math.Mod(float64(c.Hour)+m, 24)
	}
	h := 8 + m/4
	switch w.Battle.Number {
	case 1:
		h = 6.5 + m/3
	case 2:
		h = 6.5 + m*.36
	case 3, 5:
		h = 7 + 25./60 + m/3
	case 4:
		h = 7.75 + m/3
	case 9, 35:
		// The first ten minutes cover midnight through sunrise.
		h = .6*min(10, m) + max(0, m-10)/3
	case 19:
		h = 7 + 24*m/10
	case 29:
		// The column reaches Saint-Denis at dusk and holds until dawn.
		h = 16 + .6*min(10, m) + 8*min(14, max(0, m-10))/14 + max(0, m-24)/3
	case 32:
		h = 22 + 8*min(m, 18)/18 + max(0, m-18)/3
	case 34:
		h = 4 + m/5
	case 36:
		h = 3 + m*.75
	case 40:
		h = 8 + 24*m/12
	case 41, 43:
		h = 18 + m*.4
	}
	return math.Mod(h, 24)
}

// Smooth transitions without jumps at midnight or phase boundaries.
func ease(a, b, x float64) float64 {
	t := max(0, min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

func (w *World) Night() bool {
	h := w.Hour()
	if w.Winter() {
		return h < 7.5 || h >= 17
	}
	return h < 6 || h >= 22
}

func (w *World) Daylight() float64 {
	h := w.Hour()
	if w.Winter() {
		return ease(6, 8.5, h) * (1 - ease(15.7, 18, h))
	}
	return ease(4.5, 7, h) * (1 - ease(21, 23.5, h))
}

func (w *World) Rain() float64 { return w.weather().Rain }

// Signal flares drift down for six seconds every thirty seconds. Both
// the light over the battlefield and the sight bonus use the same pulse.
func (w *World) Flare() float64 {
	if w.Battle == nil {
		return 0
	}
	switch w.Battle.Number {
	case 9, 29, 35:
		t := float64(w.Tick%1800) * DT
		h := w.Hour()
		return ease(0, .35, t) * (1 - ease(4, 6, t)) * (1 - ease(5, 6, h) + ease(22, 23, h))
	}
	return 0
}
