package sim

import (
	"fmt"
	"math"
)

type FireMode int

const (
	Concentrated FireMode = iota
	Barrage
	LightArtillery
	Naval
	Mortars
	Strafe
	Rockets
	Bomb
	fireModeCount
)

// Unlimited batteries are constrained by their reload clocks.
const Unlimited = -1

type FireProfile struct {
	Name            string
	Count, Interval int // time between impacts in simulation ticks
	Spread, Blast   float64
	Damage          int
	ReloadSeconds   int
}

func (m FireMode) Profile() FireProfile {
	switch m {
	case Strafe:
		return FireProfile{Name: "12.7 mm", Count: 37, Interval: 2, Spread: 55, Blast: 4, Damage: 54, ReloadSeconds: AirTurnSeconds}
	case Rockets:
		return FireProfile{Name: "Rockets", Count: 6, Interval: 5, Spread: 18, Blast: 12, Damage: 175, ReloadSeconds: AirTurnSeconds}
	case Bomb:
		return FireProfile{Name: "500 kg", Count: 1, Interval: 1, Blast: 44, Damage: 560, ReloadSeconds: AirTurnSeconds}
	case Mortars:
		return FireProfile{Name: "Mortars", Count: 6, Interval: 15, Spread: 12, Blast: 9, Damage: 36, ReloadSeconds: 16}
	case LightArtillery:
		return FireProfile{Name: "75 mm", Count: 4, Interval: 18, Spread: 4, Blast: 10, Damage: 44, ReloadSeconds: 12}
	case Naval:
		return FireProfile{Name: "Naval 380 mm", Count: 7, Interval: 30, Spread: 28, Blast: 45, Damage: 580, ReloadSeconds: 120}
	case Barrage:
		return FireProfile{Name: "M7 Priest · 105 mm", Count: 22, Interval: 20, Spread: 30, Blast: 16, Damage: 96, ReloadSeconds: 30}
	}
	return FireProfile{Name: "M1 Long Tom · 155 mm", Count: 3, Interval: 14, Spread: 5, Blast: 13, Damage: 285, ReloadSeconds: 45}
}
func (p FireProfile) Radius() float64   { return p.Spread + p.Blast }
func (p FireProfile) Duration() float64 { return float64((p.Count-1)*p.Interval) * DT }

type FireOrder struct {
	Mode   FireMode
	Target Vec
	Start  int
	Points []Vec
	Fired  int
}

func (a FireOrder) Active() bool { return a.Fired < len(a.Points) }
func (a FireOrder) Next() int    { return a.Start + a.Fired*a.Mode.Profile().Interval }
func (a FireOrder) End() int     { return a.Start + (len(a.Points)-1)*a.Mode.Profile().Interval }
func (a FireOrder) Danger(v Vec) bool {
	return a.Active() && v.Sub(a.Target).Len() <= a.Mode.Profile().Radius()
}

func (w *World) Batteries() []FireMode {
	if w.Battle == nil {
		return []FireMode{LightArtillery, Barrage, Concentrated}
	}
	if w.trainingRange() {
		return nil
	}
	return w.Battle.batteries()
}

func (b *Battle) batteries() []FireMode {
	modes := make([]FireMode, 0, fireModeCount)
	for _, m := range []FireMode{LightArtillery, Barrage, Concentrated, Naval, Mortars, Strafe, Rockets, Bomb} {
		if b.FireNames[m] != "" {
			modes = append(modes, m)
		}
	}
	return modes
}

func (w *World) Salvos(m FireMode) int {
	if w.trainingRange() {
		return 0
	}
	if m == LightArtillery {
		return Unlimited
	}
	if w.Battle != nil {
		return w.Battle.Calls[m]
	}
	if m == Barrage || m == Concentrated {
		return Unlimited
	}
	return 0
}

func (w *World) FireName(m FireMode) string {
	if w.Battle != nil {
		return w.Battle.FireNames[m]
	}
	return m.Profile().Name
}

func (w *World) FireDelay(m FireMode) int {
	if m == LightArtillery && w.Battle != nil && w.Battle.secured(fasterFire) {
		return 2
	}
	if w.Battle == nil || m == LightArtillery {
		return 4
	}
	switch m {
	case Mortars:
		return 3
	case Naval:
		return 12
	case Barrage:
		return 6
	case Strafe:
		return 7
	case Rockets:
		return 9
	case Bomb:
		return 10
	default:
		return 8
	}
}

// Batteries are shared by all observers. Their reload clocks only run in
// simulation time and start at the last impact of each fire mission.
func (w *World) ReloadLeft(mode FireMode) int {
	return max(0, w.readyAt[mode]-w.Tick)
}

// Shared by the map preview and the actual order. Only the centre must
// be within the selected observer's sight radius when the call is made.
func (w *World) FireError(index int, v Vec, mode FireMode) string {
	if mode < 0 || mode >= fireModeCount {
		return "Unknown battery"
	}
	if index < 0 || index >= w.Pilots() {
		return "Observer unavailable"
	}
	u := w.Units[index]
	switch {
	case w.trainingRange():
		return "Use the exercise vehicle"
	case u.HP <= 0 || u.Enemy || u.Radio:
		return "Radio unavailable"
	case w.Fire.Active():
		return "Fire mission in progress"
	case mode.Aircraft() && w.RefuelUntil != 0:
		return "Aircraft resupplying"
	case mode.Aircraft() && w.HasAircraft() && w.Salvos(mode) == 0:
		return "Out of ammo · Recall aircraft"
	case w.Salvos(mode) == 0:
		return "No salvos available"
	case mode.Aircraft() && w.ReloadLeft(mode) > 0:
		return "Aircraft turning"
	case w.ReloadLeft(mode) > 0:
		return "Battery reloading"
	case w.Battle != nil:
		return w.supportError(u, v, mode)
	case !(math.Max(math.Abs(v.X), math.Abs(v.Z)) <= Limit):
		return "Outside sector"
	case v.Sub(u.Pos).Len() > u.Spec().Sight:
		return "Out of range"
	}
	return ""
}

func (w *World) CallFire(index int, v Vec, mode FireMode) bool {
	if reason := w.FireError(index, v, mode); reason != "" {
		w.Notify(reason)
		return false
	}
	p := mode.Profile()
	a := FireOrder{Mode: mode, Target: v, Start: w.Tick + w.FireDelay(mode)*60, Points: make([]Vec, p.Count)}
	if mode.Aircraft() {
		w.beginPass(w.Units[index].Pos, a)
	} else {
		// Freeze all impact positions at confirmation. Neither moving the
		// observer nor subsequent combat randomness can redirect a salvo.
		a.Points[0] = v
		phase := w.random() * math.Pi * 2
		for i := 1; i < p.Count; i++ {
			// Interleave inner and outer rings so the entire area stays risky.
			band := (i - 1) % 3
			r := p.Spread * math.Sqrt((float64(band)+w.random())/3)
			angle := phase + float64(i)*2.39996323 + (w.random()-.5)*.49
			a.Points[i] = v.Add(Forward(angle).Mul(r))
		}
	}
	w.Fire = a
	w.Notify(fmt.Sprintf("%s · First impact in %d s", w.FireName(mode), w.FireDelay(mode)))
	return true
}
func (w *World) bombard() {
	if w.RefuelUntil != 0 && w.Tick >= w.RefuelUntil {
		w.Battle.loadAircraft()
		w.RefuelUntil = 0
		w.Notify("Air support · Back on station")
	}
	if w.Flight != nil && w.Flight.Time(w.Tick, 0) > 12 {
		w.Flight = nil
	}
	a := &w.Fire
	if !a.Active() {
		return
	}
	// Fire the wing guns before the strike reaches the ground. The mesh
	// draws the tracers, so the sound event needs no tank muzzle flash.
	if r := w.Flight; a.Mode == Strafe && r != nil {
		if elapsed := w.Tick - a.Start + 13; elapsed >= 0 && elapsed%4 == 0 && elapsed <= a.End()-a.Start {
			pos := r.Pose(r.Time(w.Tick, 0))
			w.gunfire(Event{From: pos.Pos, To: a.Target, Weapon: Heavy, Mode: Strafe, Soft: true})
		}
	}
	// The sound of an approaching group leads its first impact.
	lead := a.Start - w.Tick - 54
	if !a.Mode.Aircraft() && lead == 0 || a.Mode == Barrage && lead < 0 && (-lead)%(4*a.Mode.Profile().Interval) == 0 && w.Tick+54 <= a.End() {
		w.Cues.Incoming, w.Cues.IncomingAt = true, a.Target
		if w.team != nil {
			for i := 1; i < MaxPlayers; i++ {
				w.team[i].cues.Incoming, w.team[i].cues.IncomingAt = true, a.Target
			}
		}
		w.warnBarrage(a.Target, a.Mode.Profile().Radius(), a.End())
	}
	if w.Tick != a.Next() {
		return
	}
	p := a.Mode.Profile()
	// A vehicle can enter the beaten zone after the initial warning.
	w.warnBarrage(a.Target, p.Radius(), a.End())
	pos := a.Points[a.Fired]
	a.Fired++
	if !a.Active() {
		if w.Battle != nil && w.Battle.Mode == Training {
			w.trainingSalvo(*a)
		}
		if a.Mode.Aircraft() {
			w.finishPass()
		} else {
			w.readyAt[a.Mode] = w.Tick + p.ReloadSeconds*60
		}
	}
	if a.Mode == Strafe {
		w.Events = append(w.Events, Event{From: pos, To: pos, Impact: true, Water: w.OpenWater(pos), Weapon: Heavy, Mode: Strafe})
	} else {
		w.gunfire(Event{From: pos, To: pos, Heavy: true, Blast: true, Artillery: true, Mode: a.Mode})
	}
	damage := func(d float64) int {
		if d >= p.Blast {
			return 0
		}
		return int(math.Round(float64(p.Damage) * (1 - d/p.Blast)))
	}
	for _, u := range w.Units {
		if !w.present(u) {
			continue
		}
		distance := u.Pos.Sub(pos).Len()
		n := damage(distance)
		if a.Mode != Strafe && u.Armour() != (Armour{}) && (Rect{u.Pos, u.width(), u.width()}).Contains(pos, 0) {
			w.roofBlast(u, p.Damage, math.Pi/2, true)
			continue
		}
		if u.tankArmour() {
			switch a.Mode {
			case Barrage, LightArtillery, Mortars:
				if n > 0 {
					w.tankBlast(u, n, 1-distance/p.Blast)
				}
				continue
			case Strafe:
				n = 0
			}
		} else if u.Fortification() && a.Mode == Strafe {
			n = 0
		}
		if a.Mode == Strafe && u.Enemy && u.exposedCrew() && distance <= suppressionRadius {
			w.suppress(u)
		}
		if n > 0 {
			w.damage(u, n)
		}
	}
	for o := range w.Near(pos, pos, p.Blast) {
		// A shell landing on a large structure must hit its footprint.
		delta := pos.Sub(o.Vec)
		if o.Axis != (Vec{}) {
			delta = o.local(delta)
		}
		dx := max(0, math.Abs(delta.X)-o.W/2)
		dz := max(0, math.Abs(delta.Z)-o.D/2)
		if n := damage(math.Hypot(dx, dz)); n > 0 {
			switch a.Mode {
			case Barrage:
				n = n * 3 / 2
			case Strafe:
				if o.Kind != Tree && o.Kind != Hedge {
					continue
				}
			}
			w.damageObject(o, n)
		}
	}
}

func (w *World) supportError(u *Unit, v Vec, m FireMode) string {
	b := w.Battle
	if !w.Atlas().Inside(v) {
		return "Outside map"
	}
	if m != LightArtillery && b.Number == 40 && w.scenarioMinutes() < 24 {
		return "Available on day 3"
	}
	if m.Aircraft() {
		if reason := w.airRestriction(); reason != "" {
			return reason
		}
	}
	if v.Sub(u.Pos).Len() > w.Sight(u) {
		return "Out of range"
	}
	return ""
}
