package sim

import (
	"math"
	"slices"
)

// The gunner scans at 7.5 Hz, but the motors run on every simulation tick.
// Track identifies a change of target. Only a fresh scan authorizes a shot.
type gunner struct {
	Track, ScanAt, ReactAt, Steady int
	Aim                            Sight
	BearingOnly                    bool `json:",omitempty"`
}

func (u *Unit) reaction() int { return 64 - 21*(u.Experience-recruit) }

func (u *Unit) turretRate() float64 {
	rate := .65
	switch u.Type {
	case Stuart:
		rate = .76
	case PanzerIV:
		rate = .34
	case Tiger:
		rate = .21
	}
	if u.Traverse {
		rate *= .2
	}
	return rate
}

// A reported contact supplies a bearing, never a clear shot. Test the same
// gun-height rays for the driver deciding to halt and the gunner opening fire.
func (w *World) assignedLine(u *Unit, c Contact) (aim Sight, clear, masked bool) {
	if c == (Contact{}) {
		return
	}
	view := u.gunView()
	if u.Role == "M21" {
		d := c.Position().Sub(u.SightPosition(view))
		spotted := c.Bunker != nil || c.Unit.Seen && !c.Unit.ProximityOnly
		distance := d.Len()
		return Sight{Yaw: d.Heading()}, spotted && distance >= mortarMinRange && distance <= carrierRange, false
	}
	from := u.SightPosition(view)
	limit := w.gunRange(from)
	if c.Position().Sub(from).Len() > limit || w.obscured(from, c.Position()) {
		return
	}
	if c.fortified() {
		if aim, clear = w.bunkerLine(u, view, c, limit); clear {
			return
		}
	} else if !c.Unit.Seen && !w.Visible(u, c.Unit) {
		return
	}
	return w.unitLine(u, view, c)
}

// Test the same points for manual identification and an assigned gunner.
// A vehicle between the crews can hide the hull but leave the turret clear.
func (w *World) unitLine(u *Unit, view int, c Contact) (aim Sight, clear, masked bool) {
	from, height := u.SightPosition(view), u.EyeHeight(view)
	d := c.Position().Sub(from)
	top := c.height(w.Tick)
	for _, y := range [...]float64{min(1.5, top-.2), top - .08} {
		aim = Sight{d.Heading(), math.Atan2(y-height, d.Len())}
		h := w.castRay(u, from, aim, height, d.Len())
		if h.Unit != nil && h.Unit == c.Unit {
			return aim, true, false
		}
		masked = masked || h.Unit != nil && h.Unit.Enemy == u.Enemy
	}
	return
}

func (w *World) scanTank(u *Unit) (Contact, int, Sight) {
	c := w.assigned(u)
	if aim, clear, _ := w.assignedLine(u, c); clear {
		return c, -1, aim
	}
	t, visible := w.nearestContact(u)
	if t == nil || t == c.Unit && visible {
		return Contact{}, 0, Sight{}
	}
	d := t.Pos.Sub(u.SightPosition(Main))
	if !visible {
		return Contact{Unit: t}, 0, Sight{Yaw: d.Heading()}
	}
	height := min(1.5, t.hitHeight(w.Tick)-.2)
	return Contact{Unit: t}, slices.Index(w.Units, t) + 1, Sight{d.Heading(), math.Atan2(height-u.EyeHeight(Main), d.Len())}
}

const stugTraverse = 10 * math.Pi / 180

func (u *Unit) limitStuGGun() {
	yaw := Delta(u.Aim, u.Yaw)
	if math.Abs(yaw) > stugTraverse {
		u.Aim = u.Yaw + math.Copysign(stugTraverse, yaw)
	}
	u.Pitch = max(-6*math.Pi/180, min(20*math.Pi/180, u.Pitch))
}

func (u *Unit) layGun(goal float64, tick int) {
	step := u.turretRate() * DT
	if u.CasemateGun() {
		// Traverse inside the casemate first. Only the stopped chassis
		// can take up the excess angle, never fight the march controller.
		offset := Delta(goal, u.Yaw)
		if math.Abs(offset) > stugTraverse && u.Speed == 0 && u.Tactics.Action == hold && (!u.Moving || u.haltToFire(tick)) {
			turn := math.Copysign(min(u.turnRate()*DT, math.Abs(offset)-stugTraverse), offset)
			u.Yaw += turn
			u.Aim += turn
		}
		goal = u.Yaw + max(-stugTraverse, min(stugTraverse, offset))
	}
	u.Aim += max(-step, min(step, Delta(goal, u.Aim)))
}

func (w *World) tankFire(u *Unit) {
	g := &u.Gunner
	var c Contact
	if w.Tick >= g.ScanAt {
		var id int
		c, id, g.Aim = w.scanTank(u)
		g.BearingOnly = id == 0 && c.Unit != nil
		if id != g.Track {
			g.Track, g.Steady, g.ReactAt = id, 0, w.Tick+u.reaction()
			// Autonomous crews need time to recognise armour. A designated
			// target (id == -1) has already been identified by the player.
			if !u.Enemy && id > 0 && c.Unit.IsTank() {
				g.ReactAt += [...]int{0, 24, 60}[w.Difficulty]
			}
		}
		g.ScanAt = w.Tick + 8
	}
	if g.Track == 0 {
		// Traverse towards a reported bearing, but wait for visual contact.
		if g.BearingOnly {
			u.layGun(g.Aim.Yaw, w.Tick)
			return
		}
		a := &u.Tactics
		var point Vec
		switch {
		case a.ReactAt == 0 && w.Tick < a.AlertUntil:
			point = a.Threat
		case w.Tick >= a.ReportAt && w.Tick < a.ReportUntil:
			point = a.Report
		default:
			return
		}
		u.layGun(point.Sub(u.Pos).Heading(), w.Tick)
		return
	}
	if w.Tick < g.ReactAt {
		return
	}
	u.layGun(g.Aim.Yaw, w.Tick)
	step := u.turretRate() * DT
	u.Pitch += max(-step, min(step, g.Aim.Pitch-u.Pitch))
	if u.CasemateGun() {
		u.limitStuGGun()
		if math.Abs(Delta(g.Aim.Yaw, u.Yaw)) > stugTraverse+1e-8 {
			g.Steady = 0
			return
		}
	}
	if math.Abs(Delta(g.Aim.Yaw, u.Aim)) > .012 || math.Abs(g.Aim.Pitch-u.Pitch) > .005 {
		g.Steady = 0
		return
	}
	g.Steady++
	if c == (Contact{}) || g.Steady < 9+16*(u.Experience-recruit) {
		return
	}
	gun := u.Gun()
	soft := c.Unit != nil && (c.Unit.Infantry() || c.Unit.lightVehicle())
	if c.Unit != nil && u.HasCoax() && !u.Coax && c.Unit.Pos.Sub(u.Pos).Len() < 220 &&
		(soft || u.Reload > 0 && u.Tactics.covering(w.Tick)) && (w.Tick-g.ReactAt)%90 < 36 {
		gun = Light
	} else if u.Reload > 0 || u.Cannon || !u.Enemy && !u.hasCombatRounds() ||
		u.Experience == veteran && math.Abs(u.Speed) > .5 {
		return
	}
	// Check the actual bore, including any friendly vehicle now in the way.
	h := w.trace(u, u.SightPosition(Main), u.Bore(Main), u.EyeHeight(Main))
	if !(h.Unit != nil && h.Unit == c.Unit || h.Object != nil && h.Object == c.Bunker) {
		return
	}
	// Novices rush the shot. Motion adds its own error at launch.
	spread := 1.0
	if u.Enemy {
		spread = 1.28 - .39*float64(u.Experience-recruit)
	}
	w.fireAtContact(u, gun, u.Bore(Main), u.EyeHeight(Main), spread, c)
	if gun != Light && u.Reload > 0 {
		g.Steady = 0
	}
}

// Automated crews can fall back to their other combat ammunition, but
// never use smoke or risk an HE blast close to a friendly vehicle.
func (w *World) fireAtContact(u *Unit, gun Weapon, sight Sight, height, spread float64, c Contact) {
	round := armourPiercing
	if !gun.machineGun() && !w.human(u) && (!u.Enemy || u.IsTank()) {
		stock := u.ShellStock()
		ap := !gun.HEOnly() && (u.Enemy || stock[armourPiercing] > 0)
		he := u.Enemy || stock[highExplosive] > 0
		if (!ap || c.Bunker != nil || !c.Unit.tankArmour()) && he && w.clearBlast(u, c.Position(), gun.blastRadius(false)) {
			round = highExplosive
		} else if !ap {
			return
		}
	}
	w.fireRound(u, gun, sight, height, false, spread, round, c.Unit)
}

// Check the intended target before applying dispersion, including the
// firing vehicle itself at point-blank range.
func (w *World) clearBlast(u *Unit, point Vec, radius float64) bool {
	for _, ally := range w.Units {
		if ally.Enemy == u.Enemy && w.present(ally) && ally.Pos.Sub(point).Len() < radius {
			return false
		}
	}
	return true
}
