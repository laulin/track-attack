package sim

import "math"

const mortarMinRange = 65

// A mortar can use its own eyes or a nearby friendly observer. The observer
// still needs an unobstructed view, with the usual smoke and weather limits.
func (w *World) mortarTarget(team *Unit) *Unit {
	var target *Unit
	best := 620.
	if team.indirectBattery() {
		best = 1450
	}
	for _, tank := range w.Units[:w.Pilots()] {
		if tank.HP <= 0 || tank.Landing || tank.Escaped || tank.Arrival > w.Tick {
			continue
		}
		d := tank.Pos.Sub(team.Pos).Len()
		if d < mortarMinRange || d > best {
			continue
		}
		for _, observer := range w.Units {
			if !observer.Enemy || observer.Escaped || observer.Suppressed(w.Tick) || observer.Pos.Sub(team.Pos).Len() > 500 {
				continue
			}
			if w.Visible(observer, tank) {
				target, best = tank, d
				break
			}
		}
	}
	return target
}

func (w *World) fireMortar(team *Unit) {
	if team.Suppressed(w.Tick) || team.Reload > 0 || team.Moving || team.Escaped || team.Arrival > w.Tick || !team.Enemy {
		return
	}
	if w.Battle != nil && w.Battle.secured(silenceMortar) {
		return
	}
	target := w.mortarTarget(team)
	// Beach mortars have pre-registered the approach. Walk their rounds
	// up the surf until observers can direct fire on a tank ashore.
	var aim Vec
	crossing := target == nil
	if crossing {
		if w.Battle == nil || len(w.Battle.TroopCraft) == 0 {
			return
		}
		best := 620.
		found := false
		for _, u := range w.drivers() {
			if c := u.Craft; c != nil && !c.Beached && c.Pos.Sub(team.Pos).Len() <= best {
				best, found = c.Pos.Sub(team.Pos).Len(), true
				aim = c.Pos.Add(c.Dir.Mul(45))
			}
		}
		if !found {
			return
		}
	} else {
		aim = target.Pos
	}
	spread := []float64{14, 11, 8}[w.Difficulty]
	rounds, damage := 1, []int{7, 11, 15}[w.Difficulty]
	if team.indirectBattery() {
		damage = team.Gun().Damage
		spread *= 1.6
	}
	if team.Role == "NEB" {
		rounds = 6
		spread *= 2.6
	}
	team.Reload = 12 + w.random()*4
	if team.indirectBattery() {
		team.Reload = team.Gun().Delay
		if team.Role == "NEB" {
			team.Reload = 20
		}
	}
	if crossing {
		team.Reload *= .32
	}
	for j := range rounds {
		point := aim.Add(Forward(w.random() * 2 * math.Pi).Mul(spread * math.Sqrt(w.random())))
		dir := point.Sub(team.Pos).Unit()
		team.Aim = dir.Heading()

		from := team.Pos.Add(dir.Mul(.65))
		d := point.Sub(from).Len()
		flight := 3 + d/180 + float64(j)*.25
		height := 1.6
		if team.indirectBattery() {
			height = 3.3
		}
		p := Projectile{From: from, Dir: dir, Height: height, Limit: d, Speed: d / flight,
			Slope: (halfGravity*flight*flight - height) / d, Gun: mortar, Enemy: true, Indirect: true, Damage: damage}
		w.gunfire(Event{Shooter: team, Weapon: mortar, From: from, To: point, StartY: height, Heavy: true})
		if w.fly(&p, team) {
			w.Shots = append(w.Shots, p)
		}
	}
}

func (w *World) fragmentBlast(p Projectile, hit Hit, radius float64) {
	for _, u := range w.Units {
		if u.HP <= 0 || u.Arrival > w.Tick || u.Landing || u.Escaped {
			continue
		}
		distance := math.Hypot(hit.Pos.Sub(u.Pos).Len(), max(0, hit.Height-u.hitHeight(w.Tick)))
		if damage := int(math.Round(float64(p.Damage) * (1 - distance/radius))); damage > 0 {
			if p.Gun == Grenade && u != hit.Unit {
				offset := u.Pos.Sub(hit.Pos)
				if _, wall := w.obstacle(hit.Pos, offset.Unit(), offset.Len()); wall != nil {
					continue
				}
			}
			// Only a direct strike can disable a tank component.
			w.applyDamage(u, damage, hit.Unit == u)
		}
	}
}
