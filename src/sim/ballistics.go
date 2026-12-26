package sim

import "math"

const (
	armourPiercing = iota
	highExplosive
	smoke
)

func (gun Weapon) round(selected int) int {
	if (gun == Petard || gun == scottHowitzer || gun == carrierMortar) && selected == armourPiercing {
		return highExplosive
	}
	return selected
}

func (w *World) SelectedRound() int {
	return w.Player().Gun().round(w.Battle.Round)
}

// Flight parameters are tuned for arcade play. Distance is horizontal,
// so the simulation and the visible tracer can sample the same parabola.
const halfGravity = 9.0

type Projectile struct {
	Thrower                               int  `json:",omitempty"` // one-based after the playable crews
	Tracer                                bool `json:",omitempty"`
	Indirect                              bool `json:",omitempty"`
	PlayerCrew                            int  `json:",omitempty"` // one-based at launch, zero for other crews
	From, Dir                             Vec
	Height, Slope, Speed, Distance, Limit float64
	Gun                                   Weapon
	Damage, Round                         int
	Enemy, MG, CheckArmour                bool
}

func (p Projectile) At(d float64) (Vec, float64) {
	t := d / p.Speed
	return p.From.Add(p.Dir.Mul(d)), p.Height + p.Slope*d - halfGravity*t*t
}

func (p *Projectile) aim(s Sight, sight Hit) {
	p.Speed = 540
	switch {
	case p.MG:
		p.Speed = 870
	case p.Gun == scottHowitzer:
		p.Speed = 310
	case p.Gun == Petard:
		p.Speed = 175
	case p.Gun == mortar, p.Gun == rocket:
		p.Speed = 340
	case p.Gun == seventeenPounder:
		p.Speed = 680
	}
	p.Dir = Forward(s.Yaw)
	p.Slope = math.Tan(s.Pitch)
	// Zero on the visible surface once at launch. Never home on a unit
	// or compensate for empty sky at the visibility limit.
	if sight.Unit != nil || sight.Object != nil || sight.Height <= .001 {
		p.Slope += halfGravity * sight.Pos.Sub(p.From).Len() / (p.Speed * p.Speed)
	}
}

func (w *World) advanceShots() {
	live := w.Shots[:0]
	for _, p := range w.Shots {
		if w.fly(&p, nil) {
			live = append(live, p)
		}
	}
	w.Shots = live
}

// Sweep the entire step, including thin walls and descending roof hits.
// Slow throws retain their crew index until the grenade lands.
func (w *World) fly(p *Projectile, shooter *Unit) bool {
	if p.Indirect && p.Enemy {
		remaining := (p.Limit - p.Distance) / p.Speed
		if remaining > 1.3 && remaining <= 1.3+DT {
			point, _ := p.At(p.Limit)
			w.warnBarrage(point, 12, w.Tick+78)
			if w.team != nil {
				for i := 1; i < MaxPlayers; i++ {
					if v := w.Vehicle(i); v >= 0 && point.Sub(w.Units[v].Pos).Len() < 90 {
						w.team[i].cues.Incoming, w.team[i].cues.IncomingAt = true, point
					}
				}
			}
			if point.Sub(w.Player().Pos).Len() < 90 {
				w.Cues.Incoming, w.Cues.IncomingAt = true, point
				if w.Tick >= w.Until {
					if w.Player().Landing {
						w.Notify("Mortar fire across the surf")
					} else if w.Winter() {
						w.Notify("Incoming artillery · Move now")
					} else {
						w.Notify("Incoming mortar fire · Move now")
					}
				}
			}
		}
	}
	if p.Thrower > 0 && p.Thrower <= len(w.Units)-w.Pilots() {
		shooter = w.Units[w.Pilots()+p.Thrower-1]
	}
	from, y := p.At(p.Distance)
	d := min(p.Limit, p.Distance+p.Speed*DT)
	_, endY := p.At(d)
	hit := w.sweepSegment(shooter, from, p.Dir, y, (endY-y)/(d-p.Distance), d-p.Distance)
	w.incoming(p, from, y, hit)
	if p.MG && !p.Enemy && p.Gun != rifle {
		w.suppressCrews(from, y, hit)
	}
	p.Distance = d
	if hit.Unit == nil && hit.Object == nil && hit.Height > .000001 {
		if d < p.Limit {
			return true
		}
	} else {
		w.impact(*p, hit)
	}
	if p.Tracer {
		p.Distance = hit.Pos.Sub(p.From).Len()
		w.TracerEnds = append(w.TracerEnds, *p)
	}
	return false
}

const (
	suppressionTicks  = 150
	suppressionRadius = 3.5
)

// Infantry and exposed gun crews take cover. Concrete casemates and
// armored vehicles use the same weapon types but protect their crews.
func (u *Unit) exposedCrew() bool {
	return u.Infantry() || u.Type == Pillbox && u.Role != "" && !u.Fortification()
}

func (w *World) suppress(u *Unit) {
	if !u.Suppressed(w.Tick) {
		u.SuppressedSince = w.Tick
	}
	u.SuppressedUntil = w.Tick + suppressionTicks
	u.March, u.Speed = Vec{}, 0
}

// Cover follows the crew's drop and recovery without restarting the
// animation for every bullet in a sustained burst.
func (u *Unit) Cover(tick int) float64 {
	if !u.Suppressed(tick) {
		return 0
	}
	return min(ease(0, 8, float64(tick-u.SuppressedSince)), ease(0, 18, float64(u.SuppressedUntil-tick)))
}

func (w *World) suppressCrews(from Vec, startY float64, hit Hit) {
	segment := Strip{A: from, B: hit.Pos}
	delta := hit.Pos.Sub(from)
	length := delta.Len()
	for _, u := range w.Units {
		if !u.Enemy || !u.exposedCrew() || !w.present(u) || u.Landing {
			continue
		}
		// The outer edge of a gun emplacement can be more than 3.5 m
		// from its centre. A direct hit always reaches the crew.
		if u != hit.Unit {
			if u.Pos.Sub(hit.Pos).dot(delta) > 0 && hit.Height > .000001 {
				continue
			}
			near := segment.Closest(u.Pos)
			offset := u.Pos.Sub(near)
			distance := offset.Len()
			if distance > suppressionRadius {
				continue
			}
			y := startY + (hit.Height-startY)*near.Sub(from).Len()/max(.001, length)
			if y > 2.6 {
				continue
			}
			if _, wall := w.obstacle(near, offset.Unit(), distance); wall != nil {
				continue
			}
		}
		w.suppress(u)
	}
}

func (w *World) impact(p Projectile, hit Hit) {
	if p.Gun == carrierMortar && p.Indirect && !p.Enemy && w.inLesson(mortarLesson) {
		if p.Round == smoke {
			w.trainingHit(1, hit.Pos)
		} else if p.Round == highExplosive {
			w.trainingHit(0, hit.Pos)
		}
	}
	victim, obj := hit.Unit, hit.Object
	e := Event{Impact: true, Weapon: p.Gun, From: p.From, To: hit.Pos, StartY: p.Height, EndY: max(0, hit.Height),
		Heavy: !p.MG, Soft: p.MG && victim != nil && victim.Infantry(),
		Blast: p.Round == highExplosive || p.Gun == mortar || p.Gun == rocket || p.Gun == Panzerfaust || p.Gun == Grenade,
		Metal: victim != nil && victim.armoured(),
		Water: victim == nil && obj == nil && w.OpenWater(hit.Pos)}
	if p.Round != smoke || e.Water {
		w.Events = append(w.Events, e)
	}
	if p.Round == smoke {
		w.Battle.Smoke = hit.Pos
		w.Battle.SmokeUntil = w.Tick + 45*60
		w.Notify("Smoke · 45 s")
		return
	}
	if p.Gun == Grenade {
		w.fragmentBlast(p, hit, 5)
		return
	}
	// Confirm direct contact before applying damage. A ricochet still hit
	// the target, but a near miss, a wreck or a blast alone did not.
	if p.PlayerCrew > 0 && p.PlayerCrew <= w.Pilots() && !p.Enemy {
		liveEnemy := victim != nil && victim.Enemy && victim.HP > 0
		liveBunker := obj != nil && obj.Kind == Bunker && obj.HP > 0
		if liveEnemy || liveBunker {
			if c := w.cuesFor(w.Units[p.PlayerCrew-1]); c != nil {
				c.Hit = true
			}
		}
	}
	if p.Indirect {
		if !p.Enemy && obj != nil {
			w.damageObject(obj, p.Damage)
		}
		w.fragmentBlast(p, hit, 12)
		return
	}
	if p.Round == highExplosive {
		// The Petard retains its full demolition damage on direct hits.
		// Its larger blast also catches troops around a strongpoint.
		radius, damage := 15., 45
		if p.Gun == Petard {
			radius, damage = 20, 60
		}
		for _, u := range w.Units {
			if u.Arrival <= w.Tick && !u.Landing && !u.Escaped && u.Pos.Sub(hit.Pos).Len() < radius {
				w.damage(u, damage)
			}
		}
	}
	if victim != nil {
		if victim.Enemy == p.Enemy {
			return
		}
		if p.MG && (victim.Role == "MG" || victim.lightVehicle()) {
			// A .50 burst tears through the open crew compartment.
			// Saved rounds can still carry the previous firing delay.
			if p.Gun == Heavy || p.Gun.Name == QuadHeavy.Name {
				p.Damage *= 3
			} else if victim.Role == "MG" {
				p.Damage *= 2
			}
		} else if p.MG && victim.armoured() {
			if !victim.Enemy && !victim.Scope && w.random() < periscopeHitChance {
				w.disablePart(victim, victim.periscope())
			}
			return
		} else if p.MG && victim.Type == Pillbox {
			p.Damage = max(1, p.Damage/3)
		}
		if p.CheckArmour && victim.IsTank() {
			// Approximate the rounded edges of the square hit box. A shell
			// clipping a corner at a grazing angle can skip off the armour.
			inward := victim.Pos.Sub(hit.Pos)
			if w.Difficulty > 0 && hit.Height < victim.hitHeight(w.Tick) && inward.dot(p.Dir) < .35*inward.Len() {
				return
			}
			facing := p.Dir.dot(Forward(victim.Yaw))
			if w.Winter() && facing < -.72 && (victim.Role == "PANTHER" || victim.Role == "TIGER2") && (p.Gun == Guns[Sherman] || p.Gun.Name == "75 mm M6") {
				return
			}
			if victim.Type == Tiger && facing < -.72 {
				p.Damage /= 2
			}
			if p.Enemy && w.Difficulty == 2 && facing > -.5 && (p.Gun == Guns[Tiger] || p.Gun == pantherGun) {
				p.Damage *= 2
			}
		}
		w.damage(victim, p.Damage)
	} else if obj != nil && (!p.MG || obj.Kind == Hedge) {
		w.damageObject(obj, p.Damage)
	}
}
