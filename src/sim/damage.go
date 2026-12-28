package sim

import "math"

// Open self-propelled guns still use tank movement and count towards
// mission objectives. Their fighting compartments are vulnerable to blast.
func (u *Unit) tankArmour() bool {
	return u.IsTank() && !u.indirectBattery() && u.Role != "BECKER" && u.Role != "M8" && u.Role != "DECOY"
}

func (o *Object) building() bool {
	return o.Kind == House || o.Kind == Church || o.Kind == Hangar || o.Kind == Bunker
}

func (w *World) machineGunHit(p Projectile, victim *Unit) {
	switch {
	case victim.Role == "MG" || victim.lightVehicle() || victim.Role == "DECOY":
		// Saved quad rounds can still carry the previous firing delay.
		if p.Gun == Heavy || p.Gun.Name == QuadHeavy.Name {
			p.Damage *= 3
		} else if victim.Role == "MG" {
			p.Damage *= 2
		}
	case victim.armoured():
		if !victim.Scope && w.random() < periscopeHitChance {
			w.disablePart(victim, victim.periscope())
		}
		return
	case victim.Type == Pillbox:
		p.Damage = max(1, p.Damage/3)
	}
	w.damage(victim, p.Damage)
}

func (w *World) apDamage(p Projectile, hit Hit) int {
	victim := hit.Unit
	if !victim.tankArmour() {
		return piercingDamage(p.Damage)
	}
	if !p.CheckArmour {
		return p.Damage
	}
	// Approximate the rounded edges of the square hit box. A shell
	// clipping a corner at a grazing angle can skip off the armour.
	inward := victim.Pos.Sub(hit.Pos)
	if w.Difficulty > 0 && hit.Height < victim.hitHeight(w.Tick) && inward.dot(p.Dir) < .35*inward.Len() {
		return 0
	}
	return victim.directionalAP(p, -p.Dir.dot(Forward(victim.Yaw)), w.Winter(), w.Difficulty == 2)
}

// frontCos is the cosine of the bearing to the shooter relative to the
// hull nose. The turret angle and the slope of individual plates do not
// enter the simulation's directional damage calculation.
func (u *Unit) directionalAP(p Projectile, frontCos float64, winter, veteran bool) int {
	if frontCos > .72 {
		if winter && (u.Role == "PANTHER" || u.Role == "TIGER2") && (p.Gun == Guns[Sherman] || p.Gun.Name == "75 mm M6") {
			return 0
		}
		if u.Type == Tiger {
			return p.Damage / 2
		}
	}
	if p.Enemy && veteran && frontCos < .5 && (p.Gun == Guns[Tiger] || p.Gun == pantherGun) {
		return p.Damage * 2
	}
	return p.Damage
}

// AP can pass straight through a light target. HE tears up the structure
// or crew compartment, with one damage roll for the entire detonation.
func piercingDamage(n int) int   { return max(1, n/3) }
func demolitionDamage(n int) int { return n * 3 / 2 }

func (gun Weapon) blastRadius(indirect bool) float64 {
	if indirect {
		return 12
	}
	if gun == Petard {
		return 20
	}
	return 15
}

// A tank takes only the attenuated shock. Even a near miss can damage
// exposed equipment, with the risk falling off towards the blast edge.
func (w *World) tankBlast(u *Unit, damage int, strength float64) {
	w.applyDamage(u, max(1, damage/6), false)
	if u.HP > 0 && w.random() < strength {
		w.breakPart(u, true)
	}
}

func (w *World) fragmentBlast(p Projectile, hit Hit, radius float64) {
	for _, u := range w.Units {
		if !w.present(u) || u.Landing {
			continue
		}
		offset := u.Pos.Sub(hit.Pos)
		distance := math.Hypot(offset.Len(), max(0, hit.Height-u.hitHeight(w.Tick)))
		if u == hit.Unit {
			distance = 0
		}
		strength := 1 - distance/radius
		damage := int(math.Round(float64(p.Damage) * strength))
		if damage <= 0 {
			continue
		}
		switch {
		case p.Gun == Grenade:
			if u != hit.Unit {
				if _, wall := w.obstacle(hit.Pos, offset.Unit(), offset.Len()); wall != nil {
					continue
				}
			}
			w.applyDamage(u, damage, u == hit.Unit)
		case u.tankArmour():
			w.tankBlast(u, damage, strength)
		case u == hit.Unit:
			w.damage(u, demolitionDamage(damage))
		default:
			w.applyDamage(u, damage, false)
		}
	}
}
