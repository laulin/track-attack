package sim

import "math"

type manoeuvre int

const (
	hold manoeuvre = iota
	evade
	retreat
	support
)

// Direct fire and radio reports store positions at the time of the shot,
// never a link to the shooter's current position.
type tactics struct {
	Detour                                     []Vec
	RouteAt                                    int
	Threat, Report, Danger                     Vec
	ReactAt, AlertUntil, ReportAt, ReportUntil int
	EvadeAt, DangerUntil                       int
	Radius                                     float64
	Action                                     manoeuvre
	Destination                                Vec
	Until, ReplanAt, PeekAt                    int
}

func (a tactics) covering(tick int) bool {
	return a.Action == support && tick < a.Until
}

// Only the part of the trajectory actually travelled can alert a crew.
// Ignore high rounds, friendly fire and repeated rounds of the same burst.
func (w *World) incoming(p *Projectile, from Vec, y float64, hit Hit) {
	if p.Enemy || p.Indirect || p.Round == smoke || min(y, hit.Height) > 4 {
		return
	}
	segment := Strip{A: from, B: hit.Pos}
	radius := 6.
	if p.MG {
		radius = 2.5
	}
	for _, u := range w.Units {
		if !u.Enemy || !u.IsTank() || u.HP <= 0 || u.Arrival > w.Tick || u.Escaped || u.Landing || w.Tick < u.Tactics.AlertUntil {
			continue
		}
		near := segment.Closest(u.Pos)
		if u != hit.Unit {
			if near.Sub(u.Pos).Len() > radius || u.Pos.Sub(hit.Pos).dot(p.Dir) > 0 {
				continue
			}
			height := y + (hit.Height-y)*near.Sub(from).Len()/max(.001, hit.Pos.Sub(from).Len())
			if height > 4 {
				continue
			}
		}
		a := &u.Tactics
		a.Threat, a.ReactAt, a.AlertUntil = p.From, w.Tick+u.reaction(), w.Tick+4*60
	}
}

func (w *World) reportAttack(u *Unit) int {
	count := 0
	radius := 180.
	if w.Battle == nil {
		radius = 80
	}
	for _, v := range w.Units {
		if v == u || !v.Enemy || !v.IsTank() || v.HP <= 0 || v.Escaped || v.Landing || v.Arrival > w.Tick || v.Pos.Sub(u.Pos).Len() > radius {
			continue
		}
		count++
		a := &v.Tactics
		if !u.Radio && !v.Radio && a.AlertUntil <= w.Tick && a.ReportAt <= w.Tick {
			a.Report = u.Tactics.Threat
			a.ReportAt = w.Tick + 30 + v.reaction()
			a.ReportUntil = a.ReportAt + 12*60
		}
	}
	return count
}

func (w *World) warnBarrage(center Vec, radius float64, end int) {
	for _, u := range w.Units {
		if !u.IsTank() || u == w.Player() || u.HP <= 0 || u.Landing || u.Escaped || u.Arrival > w.Tick || u.Pos.Sub(center).Len() > radius {
			continue
		}
		a := &u.Tactics
		if a.DangerUntil > w.Tick && a.Danger == center {
			continue
		}
		a.Danger, a.Radius = center, radius
		a.EvadeAt, a.DangerUntil = w.Tick+u.reaction(), end+4*60
		a.ReplanAt = a.EvadeAt
	}
}

// Sample short, drivable bounds. A building or hedge must actually break
// the line from the firing position to qualify as cover.
func (w *World) manoeuvrePoint(u *Unit, action manoeuvre, source Vec) (Vec, bool) {
	clear := w.trafficLine(u)
	away := u.Pos.Sub(source)
	best, score := u.Pos, math.Inf(-1)
	for i := range 12 {
		dir := Forward(u.Yaw + float64(i)*math.Pi/6)
		turn := math.Abs(Delta(dir.Heading(), u.Yaw))
		turn = min(turn, math.Pi-turn)
		for _, dist := range [...]float64{8, 18, 30} {
			p := u.Pos.Add(dir.Mul(dist))
			if !clear(u.Pos, p) {
				break
			}
			d := p.Sub(source)
			gain := d.Len() - away.Len()
			value := -turn * 6
			switch action {
			case evade:
				value += min(gain, u.Tactics.Radius+4-away.Len()) - dist*.15
			case retreat:
				value += gain * .55
			case support:
				if d.Len() < 12 || gain > 2 {
					continue
				}
				value -= gain * .65
			}
			if action != evade {
				if _, o := w.obstacle(source, d.Unit(), d.Len()); o != nil {
					if action == support {
						// Keep an open firing lane when moving up in support.
						value -= 24
					} else {
						value += 8 + 14*float64(u.Experience-recruit) - dist*.4
					}
				}
			}
			if value > score {
				best, score = p, value
			}
		}
	}
	return best, best != u.Pos
}

func (w *World) manoeuvre(u *Unit, action manoeuvre, source Vec) {
	a := &u.Tactics
	dest, ok := w.manoeuvrePoint(u, action, source)
	a.ReplanAt = w.Tick + 60
	if ok {
		if action == retreat {
			a.PeekAt = w.Tick + 7*60
		}
		a.Detour = nil
		a.Action, a.Destination, a.Until = action, dest, w.Tick+9*60
	}
}

func (w *World) tankDriver(u *Unit) {
	a := &u.Tactics
	if !u.Enemy && (u == w.Player() || len(u.Path) > 0 || u.Directive != (Directive{}) || u.Sweeping) {
		a.Action = hold
		return
	}
	if a.ReactAt > 0 && w.Tick >= a.ReactAt {
		a.ReactAt = 0
		friends := w.reportAttack(u)
		if a.Action != evade && a.DangerUntil <= w.Tick {
			action := retreat
			if friends > 0 && u.HP*2 > u.Spec().MaxHP && u.Experience < veteran && u.Pos.Sub(a.Threat).Len() > 35 {
				action = support
			}
			w.manoeuvre(u, action, a.Threat)
		}
	}
	if w.Tick < a.DangerUntil && w.Tick >= a.EvadeAt && a.Action != evade && w.Tick >= a.ReplanAt && u.Pos.Sub(a.Danger).Len() <= a.Radius {
		w.manoeuvre(u, evade, a.Danger)
	} else if a.Action == hold && w.Tick >= a.ReplanAt && w.Tick >= a.AlertUntil && w.Tick >= a.DangerUntil {
		if a.PeekAt > 0 && w.Tick >= a.PeekAt {
			// Once the barrage of direct fire dies down, cautiously look
			// for a firing lane again instead of hiding indefinitely.
			a.PeekAt = 0
			if u.Gunner.Track == 0 && u.HP*3 > u.Spec().MaxHP {
				w.manoeuvre(u, support, a.Threat)
			}
		} else if w.Tick >= a.ReportAt && w.Tick < a.ReportUntil {
			w.manoeuvre(u, support, a.Report)
		}
	}
	if a.Action == hold {
		return
	}
	delta := a.Destination.Sub(u.Pos)
	safe := a.Action == evade && u.Pos.Sub(a.Danger).Len() > a.Radius+1
	if w.Tick >= a.Until || delta.Len() < 1 || safe {
		a.Action, a.ReplanAt = hold, w.Tick+60
		u.Speed = 0
		return
	}
	// Back out without exposing the rear armour. Use the same acceleration,
	// terrain, track damage and collision checks as manual driving.
	angle := Delta(delta.Heading(), u.Yaw)
	gas := 1.
	if math.Abs(angle) > math.Pi/2 {
		angle, gas = Delta(delta.Heading()+math.Pi, u.Yaw), -1
	}
	if math.Abs(angle) > .22 || u.haltToFire(w.Tick) {
		gas = 0
	}
	w.Drive(u, gas, max(-1, min(1, angle*5)))
	if gas != 0 && u.Speed == 0 {
		a.Action, a.ReplanAt = hold, w.Tick+30
	}
}

func (u *Unit) haltToFire(tick int) bool {
	g := u.Gunner
	// The driver must finish laying the casemate before resuming the
	// assault. During a tactical manoeuvre the tracks belong to the driver.
	if u.Role == "STUG" {
		return u.Tactics.Action == hold && g.Track != 0 && tick >= g.ReactAt && u.Reload < .35 && g.Steady < 90
	}
	return u.Experience == veteran && u.Tactics.Action != evade && u.Tactics.Action != retreat &&
		g.Track != 0 && tick >= g.ReactAt && g.Steady < 90 && u.Reload < .35 && math.Abs(Delta(g.Aim.Yaw, u.Aim)) < .12
}
