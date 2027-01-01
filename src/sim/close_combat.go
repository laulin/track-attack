package sim

import "slices"

const (
	panzerfaustRange = 50.
	grenadeRange     = 25.
)

var (
	Panzerfaust = Weapon{"Panzerfaust", 32, 7, .019}
	Grenade     = Weapon{"Grenade", 19, 5, .045}
)

// Rifle squads retain their small arms and can throw while the next
// launcher is being prepared. Specialist Panzerschreck teams keep their gun.
func (w *World) squadAttack(u, target *Unit) bool {
	d := target.Pos.Sub(u.Pos).Len()
	if d <= 0 || d > panzerfaustRange {
		return false
	}
	gun := Panzerfaust
	if target.Infantry() || u.Reload > 0 || target.lightVehicle() && d <= grenadeRange {
		if d > grenadeRange || w.Tick < u.GrenadeAt || u.Reload > Panzerfaust.Delay-1 {
			return false
		}
		gun = Grenade
	}
	// Check the firing lane before committing the shot, then let the
	// projectile sweep handle movement and cover during flight.
	if h := w.castRay(u, u.Pos, Sight{Yaw: u.Aim}, 1.5, d); h.Unit != target {
		return false
	}
	spread := gun.Spread * [...]float64{1.55, 1, .65}[w.Difficulty]
	spread *= trackingError(target, u.Aim)
	dir := Forward(u.Aim + (2*w.random()-1)*spread)
	p := Projectile{Gun: gun, From: u.Pos, Dir: dir, Height: 1.5, Enemy: true,
		Damage: int(float64(gun.Damage) * [...]float64{.68, 1, 1.35}[w.Difficulty])}
	if gun == Grenade {
		u.GrenadeAt = w.Tick + int(Grenade.Delay/DT)
		p.Limit, p.Speed = d, 15
		p.Slope = halfGravity*d/(p.Speed*p.Speed) - p.Height/d
		// A slow throw needs several ticks to clear its own squad.
		p.Thrower = slices.Index(w.Units[w.Pilots():], u) + 1
	} else {
		u.Reload = gun.Delay
		p.Limit, p.Speed = panzerfaustRange, 105
		p.Slope = halfGravity * d / (p.Speed * p.Speed)
	}
	w.reportDirectFire(u, target)
	w.gunfire(Event{Shooter: u, Weapon: gun, From: p.From, To: p.From.Add(dir.Mul(d)), StartY: p.Height, EndY: p.Height, Heavy: gun == Panzerfaust})
	if w.fly(&p, u) {
		w.Shots = append(w.Shots, p)
	}
	return true
}
