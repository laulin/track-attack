package sim

import (
	"math"
	"slices"
)

// Barrel centers relative to the Maxson mount's sight.
const (
	QuadOffsetX = .46
	QuadOffsetY = .275
)

var (
	scottHowitzer = Weapon{"75 mm M2", 94, 3.25, .005}
	carrierMortar = Weapon{"81 mm", 64, 4, .008}
	// Space the barrels by one flash duration (four simulation ticks).
	QuadHeavy = Weapon{"Quad .50", 8, .065, .017}
)

// Alternate sides and heights around the central reflex sight.
func QuadBarrel(index int) (x, y float64) {
	x, y = -QuadOffsetX, QuadOffsetY
	if index%2 != 0 {
		x = -x
	}
	if index%4 == 1 || index%4 == 2 {
		y = -y
	}
	return
}

func (u *Unit) PrimaryMG() bool { return u.Role == "M3" || u.Role == "M16" }

func (u *Unit) HasCoax() bool {
	return u.Type != Jeep && u.Type != HalfTrack && u.Role != "M8"
}

// One team per numbered transport slot. Keep it in the unit list while
// embarked so reboarding never changes target or projectile indices.
func (w *World) RifleTeam(slot int) *Unit {
	for _, u := range w.Units[w.Pilots():] {
		if u.Role == "RIFLES" && u.Group == slot+1 {
			return u
		}
	}
	return nil
}

func (w *World) TogglePassengers() {
	u := w.Player()
	if u.Role != "M3" || w.Lost || u.HP <= 0 {
		return
	}
	if !w.stationary(u) {
		w.Notify("Stop to load or unload the rifle team")
		return
	}
	team := w.RifleTeam(w.Active)
	if team != nil {
		if team.HP == 0 {
			w.Notify("Rifle team lost")
			return
		}
		if !team.Escaped {
			if team.Pos.Sub(u.Pos).Len() > 15 {
				w.Notify("Move within 15 m of the rifle team")
				return
			}
			team.Escaped = true
			w.Notify("Rifle team aboard")
			return
		}
	} else {
		team = &Unit{Role: "RIFLES", Type: Jeep, HP: 32, Group: w.Active + 1, Experience: u.Experience}
	}
	// Prefer the rear door. Never unload through a wall or onto a vehicle.
	for _, turn := range []float64{math.Pi, 2.3, -2.3, 1.57, -1.57} {
		p := u.Pos.Add(Forward(u.Yaw + turn).Mul(6))
		if !w.Passable(p, team) || !w.clearLine(team, u.Pos, p) || w.blocker(team, u.Pos, p) != nil {
			continue
		}
		if !team.Escaped {
			w.Units = append(w.Units, team)
		}
		team.Pos, team.Yaw, team.Aim, team.Escaped = p, u.Yaw, u.Aim, false
		w.Notify("Rifle team deployed · Holding position")
		return
	}
	w.Notify("Clear space beside the half-track")
}

const carrierRange = 1200

func (w *World) fireCarrierMortar(u *Unit, point Vec) {
	w.fireIndirect(u, point, nil)
}

// Explicit area orders share the mortar trajectory with sighted shots.
// Their ammunition and ground coordinates are fixed when the order is given.
func (w *World) fireIndirect(u *Unit, point Vec, order *MapOrder) {
	if u.Reload > 0 || u.HP <= 0 || u.Cannon || u.Landing {
		return
	}
	round := highExplosive
	if order != nil && order.Smoke && w.Battle != nil {
		round = smoke
	}
	if u.ShellStock()[round] == 0 {
		return
	}
	from := u.SightPosition(u.gunView())
	delta := point.Sub(from)
	d := delta.Len()
	if !w.stationary(u) || d < mortarMinRange || d > carrierRange {
		if u == w.Player() {
			w.Notify("81 mm · Stop and aim at 65–1200 m")
		}
		return
	}
	gun := u.Gun()
	if order == nil && u != w.Player() {
		// Leave room for friendly crews and the full dispersion at this range.
		if !w.clearBlast(u, point, gun.blastRadius(true)+1.5*gun.Spread*d) {
			return
		}
	}
	// Range is fixed at launch, even if the designated unit moves.
	dir := Forward(delta.Heading() + gun.Spread*(2*w.random()-1))
	d *= 1 + gun.Spread*(2*w.random()-1)
	flight := 3 + d/180
	// Slow shells take several ticks to clear the hull. Start the elevated
	// shot at roof height so it cannot strike the firing vehicle on ascent.
	height := max(u.EyeHeight(u.gunView()), u.hitHeight(w.Tick))
	p := Projectile{Gun: gun, From: from, Dir: dir, Height: height, Limit: d,
		Speed: d / flight, Slope: (halfGravity*flight*flight - height) / d,
		Indirect: true, Damage: gun.Damage, Round: round}
	if w.human(u) {
		p.PlayerCrew = slices.Index(w.Units[:w.Pilots()], u) + 1
	}
	u.Reload = gun.Delay
	u.spendRound(round)
	if order != nil || u != w.Player() {
		u.Aim = delta.Heading()
	}
	w.gunfire(Event{Shooter: u, Weapon: gun, From: p.From, To: from.Add(dir.Mul(d)), StartY: height, Heavy: true})
	if w.fly(&p, u) {
		w.Shots = append(w.Shots, p)
	}
}

// MortarRange uses the same surface as the shell's firing solution.
func (w *World) MortarRange() (float64, bool) {
	u := w.Player()
	point, ok := w.carrierTarget(u, u.Bore(Mounted))
	if !ok {
		return 0, false
	}
	d := point.Sub(u.SightPosition(Mounted)).Len()
	return d, d >= mortarMinRange && d <= carrierRange
}

func (w *World) carrierTarget(u *Unit, sight Sight) (Vec, bool) {
	h := w.trace(u, u.SightPosition(Mounted), sight, u.EyeHeight(Mounted))
	if h.Unit != nil {
		if h.Unit.Enemy && h.Unit.Garrison != 0 {
			for o := range w.Near(h.Pos, h.Pos, 0) {
				if o.ID == h.Unit.Garrison && o.HP > 0 {
					return o.Vec, true
				}
			}
		}
		return h.Unit.Pos, h.Unit.Enemy
	}
	// The range is the ground point below the arc. Aiming at the near
	// wall would put half the dispersion pattern outside the building.
	if o := h.Object; o != nil && o.HP > 0 && o.building() {
		return o.Vec, true
	}
	return h.Pos, h.Object != nil || h.Height <= .001
}

func (w *World) aimMortar(u *Unit, sight Sight) {
	if point, ok := w.carrierTarget(u, sight); ok {
		w.fireCarrierMortar(u, point)
	} else if u == w.Player() {
		w.Notify("81 mm · Aim at terrain, a building or an enemy")
	}
}
