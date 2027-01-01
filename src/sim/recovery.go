package sim

import (
	"fmt"
	"math"
)

const (
	RecoveryRadius   = 50
	ServiceTicks     = 5 * 60
	RecoveryLeg      = 30 * 60
	RecoveryCooldown = 30 * 60
	trainingAmmo     = 32
)

type RecoveryPhase int

const (
	Ready RecoveryPhase = iota
	Inbound
	OnSite
	Returning
	CoolingDown
)

// The unarmed half-track is a support vehicle, outside the numbered combat
// units. Crew is the current slot, or the next slot to check between jobs.
type Recovery struct {
	Phase         RecoveryPhase
	Remaining     int
	Pos, Approach Vec
	Crew          int
	Action        DepotKind
	Progress      int
	Turn          int // Side of the departure loop, or zero in a confined bay.
}

// Pose keeps the map and the 3D model on the same route, including the
// turn from the parked heading onto the outbound leg.
func (r Recovery) Pose(fraction float64) (Vec, float64, bool) {
	in := r.Pos.Sub(r.Approach)
	yaw := in.Heading()
	t := (float64(RecoveryLeg-r.Remaining) + fraction) / RecoveryLeg
	switch r.Phase {
	case Inbound:
		return r.Approach.Add(in.Mul(ease(0, 1, t))), yaw, true
	case OnSite:
		return r.Pos, yaw, true
	case Returning:
		if r.Turn == 0 {
			// Turn in place before pulling out if there is no clear loop.
			return r.Pos.Sub(in.Mul(ease(.1, 1, t))), yaw + math.Pi*ease(0, .1, t), true
		}
		const loop = 2 * math.Pi * turnRadius
		d := (in.Len() + loop - 2*turnRadius) * ease(0, 1, t)
		if d < loop {
			pos, heading := r.turnPose(d / turnRadius)
			return pos, heading, true
		}
		return r.Pos.Sub(in.Unit().Mul(2*turnRadius + d - loop)), yaw + math.Pi, true
	}
	return Vec{}, 0, false
}

const turnRadius = 5.

// A three-quarter circle followed by a quarter circle with opposite
// steering brings the M3 back onto its approach lane facing out.
func (r Recovery) turnPose(angle float64) (Vec, float64) {
	forward := r.Pos.Sub(r.Approach).Unit()
	side := V(-forward.Z, forward.X).Mul(float64(r.Turn))
	sn, cs := math.Sincos(angle)
	x, z := 1-cs, sn
	if angle > 1.5*math.Pi {
		z = -2 - sn
		angle = 3*math.Pi - angle
	}
	offset := side.Mul(x).Add(forward.Mul(z))
	return r.Pos.Add(offset.Mul(turnRadius)), forward.Heading() + float64(r.Turn)*angle
}

func (w *World) departureTurn() int {
	r := w.Recovery
	if r.Approach.Sub(r.Pos).Len() < 2*turnRadius {
		return 0
	}
	truck := &Unit{Type: Jeep}
sides:
	for _, side := range []int{1, -1} {
		r.Turn = side
		for i := 1; i <= 32; i++ {
			p, _ := r.turnPose(float64(i) * math.Pi / 16)
			if !w.Passable(p, truck) {
				continue sides
			}
		}
		return r.Turn
	}
	return 0
}

func (w *World) validRecovery() bool {
	r := w.Recovery
	if r.Phase == Ready {
		return r == (Recovery{})
	}
	if r.Turn != 0 && (r.Phase != Returning || r.Turn < -1 || r.Turn > 1 || r.Approach.Sub(r.Pos).Len() < 2*turnRadius) {
		return false
	}
	if !w.Atlas().Inside(r.Pos) || !w.Atlas().Inside(r.Approach) || r.Crew < 0 || r.Crew >= w.Pilots() {
		return false
	}
	if r.Phase == OnSite {
		if r.Remaining != 0 {
			return false
		}
		switch r.Action {
		case "":
			return r.Progress == 0
		case Workshop, AmmoDepot, FuelDepot:
			return r.Progress >= 0 && r.Progress < ServiceTicks
		}
		return false
	}
	if r.Action != "" || r.Progress != 0 || r.Remaining <= 0 {
		return false
	}
	switch r.Phase {
	case Inbound, Returning:
		return r.Remaining <= RecoveryLeg
	case CoolingDown:
		return r.Remaining <= RecoveryCooldown
	}
	return false
}

func (w *World) CallRecovery(crew int) bool {
	if w.Recovery.Phase != Ready {
		w.Notify(w.RecoveryStatus())
		return false
	}
	if w.DepotClosed() || crew < 0 || crew >= w.Pilots() {
		w.Notify("Recovery unavailable")
		return false
	}
	u := w.Units[crew]
	if !w.present(u) || u.Landing {
		w.Notify("Call from a vehicle on land")
		return false
	}
	for _, enemy := range w.Units[w.Pilots():] {
		if w.recoveryThreat(enemy, u) {
			w.Notify("Recovery denied · Enemy in firing range")
			return false
		}
	}
	pos, approach, ok := w.recoverySite(u)
	if !ok {
		w.Notify("No space for the recovery half-track")
		return false
	}
	w.Recovery = Recovery{Phase: Inbound, Remaining: RecoveryLeg, Pos: pos, Approach: approach, Crew: crew}
	w.Cues.Radio = true
	w.Notify("Recovery dispatched · Stay within 50 m of the marker")
	return true
}

// A crew can be exposed to a gun it has not spotted. Use the same
// observer and target as enemy fire control, including cover and smoke.
func (w *World) recoveryThreat(enemy, caller *Unit) bool {
	if !enemy.Enemy || enemy.Landing || !w.present(enemy) || enemy.Gun().Damage == 0 {
		return false
	}
	if w.Battle != nil {
		if enemy.Role == "MORT" && (w.Battle.secured(silenceMortar) || enemy.Pos.Sub(caller.Pos).Len() < mortarMinRange) {
			return false
		}
		return w.Visible(enemy, caller)
	}
	// Training reserves the full 235 m firing lane for live guns.
	delta := caller.Pos.Sub(enemy.Pos)
	distance := delta.Len()
	if distance > w.gunRange(enemy.Pos) {
		return false
	}
	_, cover := w.obstacle(enemy.Pos, delta.Unit(), distance)
	return cover == nil
}

// Keep the bay clear and spread arriving crews around the half-track.
func (w *World) RallyForRecovery(group []int) {
	r := w.Recovery
	if r.Phase != Inbound && r.Phase != OnSite {
		return
	}
	slot := 1
	for _, i := range group {
		if i < 0 || i >= w.Pilots() || w.Units[i].HP <= 0 {
			continue
		}
		if w.inRecoveryZone(w.Units[i]) {
			w.Stop(i)
			continue
		}
		if !w.parkVehicle(i, slot, r.Pos) {
			w.Notify(fmt.Sprintf("Access blocked · Vehicle %d", i+1))
		}
		slot++
	}
}

// Prefer a 150 m approach for the 30 second drive. In narrow streets use
// the longest clear stretch available near the caller.
func (w *World) recoverySite(u *Unit) (Vec, Vec, bool) {
	truck := &Unit{Type: Jeep} // use the conservative clearance through hedges
	clear := func(p Vec) bool {
		if !w.Passable(p, truck) {
			return false
		}
		for _, v := range w.Units {
			if w.present(v) && !v.Landing && p.Sub(v.Pos).Len() < 7 {
				return false
			}
		}
		return true
	}
	var site, approach Vec
	// Prefer a shoulder over blocking the road for the rest of the squad.
	const approachSteps, shoulderBonus = 75, 6
	best := -1
	for _, radius := range []float64{11, 18, 30, 42} {
	candidate:
		for j := range 24 {
			dir := Forward(u.Yaw + float64((j+1)/2*(1-2*(j%2)))*math.Pi/12)
			p := u.Pos.Add(dir.Mul(radius))
			for _, camp := range w.Camps().Sites {
				for _, tent := range camp.Tents {
					if tent.Sub(p).Len() < 8 {
						continue candidate
					}
				}
			}
			bonus := 0
			if !w.Road(p) {
				bonus = shoulderBonus
			}
			for step := 0; step <= approachSteps; step++ {
				q := p.Add(dir.Mul(float64(step) * 2))
				if !clear(q) {
					break
				}
				if step > 0 && step+bonus > best {
					best, site, approach = step+bonus, p, q
				}
			}
			if best == approachSteps+shoulderBonus {
				break
			}
		}
		if best >= 5+shoulderBonus {
			break
		}
	}
	return site, approach, best >= 0
}

func (w *World) ammoCapacity() int {
	if w.Battle == nil {
		return trainingAmmo
	}
	return FullAmmo
}

func (w *World) inRecoveryZone(u *Unit) bool {
	return w.present(u) && !u.Landing && u.Pos.Sub(w.Recovery.Pos).Len() <= RecoveryRadius
}

func (w *World) nextService(u *Unit) DepotKind {
	switch {
	case u.HP < u.Spec().MaxHP || u.needsRepair():
		return Workshop
	case !u.IsJeep() && !u.PrimaryMG() && u.Ammo < w.ammoCapacity() || u.Belts[Main].Used > 0 || u.Belts[Mounted].Used > 0:
		return AmmoDepot
	case u.Fuel < 99.5: // Ignore idle consumption while the gauge still reads full.
		return FuelDepot
	}
	return ""
}

// ServiceIcon returns the current or queued task for the HUD and map.
func (w *World) ServiceIcon(i int) (DepotKind, bool) {
	r := w.Recovery
	if r.Phase != OnSite || !w.inRecoveryZone(w.Units[i]) {
		return "", false
	}
	if r.Action != "" && r.Crew == i {
		return r.Action, true
	}
	return w.nextService(w.Units[i]), false
}

func (w *World) tickRecovery() {
	r := &w.Recovery
	if r.Phase == Ready {
		return
	}
	if r.Remaining > 0 {
		r.Remaining--
		if r.Remaining > 0 {
			return
		}
		switch r.Phase {
		case Inbound:
			r.Phase = OnSite
			w.Cues.Radio = true
			w.selectService()
			return
		case Returning:
			if w.Battle != nil && w.Battle.Winter != nil && w.Battle.Winter.Recovery {
				w.Battle.Winter.Recovery = false
				*r = Recovery{}
				w.Notify("Recovery half-track ready")
				return
			}
			r.Phase, r.Remaining, r.Turn = CoolingDown, RecoveryCooldown, 0
			return
		case CoolingDown:
			*r = Recovery{}
			w.Notify("Recovery half-track ready")
			return
		}
	}
	u := w.Units[r.Crew]
	if r.Action == "" || !w.inRecoveryZone(u) || w.nextService(u) != r.Action {
		w.selectService()
		if r.Action == "" {
			return
		}
		u = w.Units[r.Crew]
	}
	r.Progress++
	if r.Progress < ServiceTicks {
		return
	}
	switch r.Action {
	case Workshop:
		u.repair()
	case AmmoDepot:
		u.rearm(w.ammoCapacity())
	case FuelDepot:
		u.Fuel = 100
	}
	r.Crew = (r.Crew + 1) % w.Pilots()
	w.selectService()
}

// Rotate after each completed job. A departing crew forfeits its progress,
// but a fully supplied crew still keeps the half-track on site.
func (w *World) selectService() {
	r := &w.Recovery
	r.Action, r.Progress = "", 0
	n := w.Pilots()
	occupied := false
	for offset := range n {
		i := (r.Crew + offset) % n
		u := w.Units[i]
		if !w.inRecoveryZone(u) {
			continue
		}
		occupied = true
		if task := w.nextService(u); task != "" {
			r.Crew, r.Action = i, task
			return
		}
	}
	if !occupied {
		r.Phase, r.Remaining = Returning, RecoveryLeg
		r.Turn = w.departureTurn()
		w.Cues.Radio = true
	}
}

func (w *World) RecoveryStatus() string {
	r := w.Recovery
	seconds := (r.Remaining + 59) / 60
	switch r.Phase {
	case Inbound:
		return fmt.Sprintf("Recovery inbound · %d s · Stay within 50 m", seconds)
	case OnSite:
		if r.Action == "" {
			return "Recovery on site · 50 m · Leave the zone to dismiss"
		}
		return fmt.Sprintf("Recovery · No. %d · %s · %d s", r.Crew+1, r.Action, (ServiceTicks-r.Progress+59)/60)
	case Returning:
		return fmt.Sprintf("Recovery returning · %d s", seconds)
	case CoolingDown:
		return fmt.Sprintf("Recovery cooldown · %d s", seconds)
	}
	return ""
}
