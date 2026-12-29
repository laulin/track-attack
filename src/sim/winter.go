package sim

import "math"

func (w *World) Winter() bool { return w.atlas != nil && w.atlas.Winter }

func (w *World) winterSpeed(p Vec, spec Spec) float64 {
	phase := w.Battle.Op().Phase
	if f := w.atlas.index[TileAt(p)]; f != nil {
		width := 0.
		for _, s := range f.roads {
			if s.Distance(p) <= s.Width/2 {
				width = max(width, s.Width)
			}
		}
		if width > 0 {
			speed := spec.Road
			if width < 8 {
				speed *= .75
			}
			if phase >= 4 {
				speed *= .7
			}
			return speed
		}
	}
	if w.Battle.WinterMission == 27 {
		return spec.Field * .65
	}
	if phase == 5 || phase <= 2 && w.Battle.WinterMission != 11 && w.Battle.WinterMission != 18 {
		return spec.Field * .55
	}
	return spec.Field * .85
}

func (w *World) winterVisibility() float64 {
	n := w.Battle.WinterMission
	a := w.weather()
	if w.Battle.Skirmish != nil {
		return min(240+1760*w.Daylight(), 2000-1780*a.Fog, 2000-1750*a.Snow)
	}
	v := float64(winterPlans[n].visibility)
	switch n {
	case 22:
		v = 200 + 1000*ease(-.6, .6, math.Sin(w.scenarioMinutes()*2-1))
	case 34:
		v = 450 + 150*math.Sin(w.scenarioMinutes()*2)
	}
	v += (min(v, 250) - v) * a.Blizzard
	if a.Clearing == 0 {
		return v
	}
	return v + (2000-v)*a.Clearing*w.Daylight()
}

func winterWeather(n int, m, hour, low float64, a Weather) Weather {
	plan := winterPlans[n]
	a.Temperature = -7 + 3*math.Cos((hour-13)*math.Pi/12) - float64(plan.phase)
	a.Rain, a.Storm, a.Wetness = 0, 0, 0
	// Between fronts, keep the mission's ordinary snowfall. On either
	// side, blend the flakes, sky and sight range together.
	a.Clearing = 1 - ease(.20, .42, low)
	a.Blizzard = ease(.55, .75, low)
	snow := .34 + .08*math.Sin(m*1.3+float64(n))
	if plan.phase >= 4 || n == 2 || n == 23 || n == 25 || n == 26 {
		snow += .12
	}
	a.Snow = snow*(1-a.Clearing) + (1-snow)*a.Blizzard
	fog := max(0, 1-float64(plan.visibility)/1550)
	a.Fog = fog*(1-a.Clearing) + (.95-fog)*a.Blizzard
	a.Cloud = min(1, .12+.65*(1-a.Clearing)+.2*a.Fog+.23*a.Blizzard)
	a.Humidity = 80 + 16*a.Fog
	a.Wind = a.Wind.Mul(.45)
	a.Prevailing = a.Prevailing.Mul(.45)
	return a
}

// Store short world-space segments independently of tiles and camera switches.
// These are cosmetic. Resuming a save starts a fresh two-minute trail.
const SnowTrackLife = 120 * 60

type SnowTrack struct {
	A, B      Vec
	HalfGauge float64
	Road      bool
	Tick      int
}
type snowTrails struct {
	last  map[*Unit]Vec
	marks []SnowTrack
}

func (w *World) SnowTracks() []SnowTrack { return w.trails.marks }

func (w *World) recordTracks() {
	t := &w.trails
	if t.last == nil {
		t.last = map[*Unit]Vec{}
	}
	for len(t.marks) > 0 && w.Tick-t.marks[0].Tick >= SnowTrackLife {
		t.marks = t.marks[1:]
	}
	for _, u := range w.Units {
		if !u.IsTank() && u.Type != HalfTrack || !w.present(u) {
			continue
		}
		last, ok := t.last[u]
		length := last.Sub(u.Pos).Len()
		if ok && length < .85 {
			continue
		}
		t.last[u] = u.Pos
		if !ok || length > 3 || w.atlas.river(u.Pos, 0) {
			continue
		}
		t.marks = append(t.marks, SnowTrack{last, u.Pos, 1.08 * u.Type.ModelScale(), w.atlas.road(u.Pos, 2), w.Tick})
	}
}

func (u *Unit) indirectBattery() bool {
	switch u.Role {
	case "NEB", "HUMMEL", "WESPE", "GRILLE":
		return true
	}
	return false
}
func (u *Unit) CasemateGun() bool {
	return u.Role == "STUG" || u.Role == "HETZER" || u.Role == "BRUMMBAR"
}

// A road cuts a sight line through the trees. Sample every five metres
// along the same ray for observers, sights and direct fire.
func (a *Atlas) forestLimit(from, dir Vec, far float64) float64 {
	consecutive := 0
	for d := 5.; d < far; d += 5 {
		p := from.Add(dir.Mul(d))
		if a.wooded(p) && !a.road(p, 4) {
			consecutive++
			if consecutive == 6 {
				return d
			}
		} else {
			consecutive = 0
		}
	}
	return far
}

func (w *World) brakeGrip(u *Unit) float64 {
	if w.Winter() && w.Battle.Op().Phase >= 4 && w.Road(u.Pos) {
		return .38
	}
	return 1
}
