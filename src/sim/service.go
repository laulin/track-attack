package sim

import (
	"fmt"
	"slices"
)

const FullAmmo = 56

func (u *Unit) repair() {
	fuel := u.Fuel
	u.HP = u.Spec().MaxHP
	u.Equipment = stocked()
	u.Fuel = fuel
}

// Refill the belts without bypassing the gun's firing interval.
func (u *Unit) rearm(rounds int) {
	u.Ammo = rounds
	u.Shells = ShellStock{}
	for i := range u.Belts {
		u.Belts[i].Used = 0
	}
}

func (u *Unit) fullService() {
	u.rearm(FullAmmo)
	u.Fuel = 100
	u.repair()
}

func (w *World) depotReady(d Depot) bool {
	return d.Captured() && !w.DepotClosed() && w.CampUnlocked(d) && !w.DepotContested(d)
}

// VehicleCode maps a playable chassis back to its loadout selector.
func (u *Unit) VehicleCode() string {
	if u.Role != "" {
		return u.Role
	}
	switch u.Type {
	case Jeep:
		return "JEEP"
	case Stuart:
		return "M5"
	}
	return "M4"
}

func (w *World) CampOpen(site int) bool {
	if site < 0 || site >= len(w.Camps().Sites) {
		return false
	}
	d := w.Camps().Sites[site]
	if d.Kind != VehiclePark || !w.depotReady(d) {
		return false
	}
	for _, u := range w.Units[:w.Pilots()] {
		if w.Parked(u, d.XY.Pos(), CaptureRadius) {
			return true
		}
	}
	return false
}

func (w *World) CampVehicles() []string {
	if w.Battle == nil {
		return []string{"M4", "M5", "JEEP", "M8", "M3", "M21", "M16"}
	}
	if w.Winter() {
		return winterVehicles
	}
	return SkirmishVehicles
}

// A camp editor can stay open while another player rebuilds the squad.
// An empty slot in Before represents a loss, even for a like-for-like replacement.
type SquadChange struct {
	Site          int
	Before, Roles []string
}

func (w *World) SquadRoster() []string {
	roles := make([]string, w.Pilots())
	for i, u := range w.Units[:w.Pilots()] {
		if u.HP > 0 {
			roles[i] = u.VehicleCode()
		}
	}
	return roles
}

func (w *World) ApplySquadChange(slot int, change SquadChange) error {
	if w.team != nil && !slices.Equal(change.Before, w.SquadRoster()) {
		return fmt.Errorf("Squad changed · Reopen Manage squad")
	}
	return w.reformSquad(slot, change.Site, change.Roles)
}

// ReformSquad keeps the numbered slots and enemy indices stable. Stage all
// replacements before committing, including space for every returning crew.
func (w *World) ReformSquad(site int, roles []string) error {
	return w.reformSquad(0, site, roles)
}

func (w *World) reformSquad(caller, site int, roles []string) error {
	if w.Guest() || !w.CampOpen(site) || len(roles) != w.Pilots() {
		return fmt.Errorf("Camp or squad unavailable")
	}
	b := w.Battle
	if w.trainingRange() {
		for i, role := range trainingRoster(w.Mission) {
			if roles[i] != role {
				return fmt.Errorf("Keep the exercise vehicle in slot %d", i+1)
			}
		}
	}
	if b != nil && b.WinterMission > 0 {
		jeeps, tanks := 0, 0
		for _, role := range roles {
			if role == "JEEP" {
				jeeps++
			} else if newAlly(role, Vec{}).IsTank() {
				tanks++
			}
		}
		n := b.WinterMission
		switch {
		case n == 28 && roles[0] != "JUMBO":
			return fmt.Errorf("Keep Cobra King in slot 1")
		case b.EscortSlot > 0 && roles[b.EscortSlot-1] != "JEEP":
			return fmt.Errorf("Keep the escort Jeep in slot %d", b.EscortSlot)
		case (n == 14 || n == 36) && jeeps == 0:
			return fmt.Errorf("Keep a Jeep for the rendezvous")
		case tanks == 0 || (n == 2 || n == 9) && tanks < 2:
			return fmt.Errorf("Keep enough tanks for this operation")
		}
	}
	camp := w.Camps().Sites[site]
	center := camp.XY.Pos()
	next := make([]*Unit, w.Pilots())
	for i, role := range roles {
		old := w.Units[i]
		if !slices.Contains(w.CampVehicles(), role) {
			return fmt.Errorf("Unknown vehicle in slot %d", i+1)
		}
		if old.HP > 0 && old.VehicleCode() == role {
			continue
		}
		if old.HP > 0 && !w.Parked(old, center, CaptureRadius) {
			return fmt.Errorf("Park vehicle %d at camp", i+1)
		}
		u := newAlly(role, old.Pos)
		if b == nil {
			u.Ammo = trainingAmmo
			if role == "M4" {
				u.Role = ""
			}
		}
		u.Experience = old.Experience
		u.Yaw, u.Aim, u.Mount.Yaw = old.Yaw, old.Yaw, old.Yaw
		free := func(p Vec) bool {
			if p.Sub(center).Len() >= CaptureRadius {
				return false
			}
			for _, tent := range camp.Tents {
				if tent.Sub(p).Len() < 8 {
					return false
				}
			}
			for j, v := range w.Units {
				if j < i && next[j] != nil {
					v = next[j]
				}
				if v != old && v.HP > 0 && !v.Escaped && v.Arrival <= w.Tick && v.Pos.Sub(p).Len() < separation(u, v) {
					return false
				}
			}
			return true
		}
		if old.HP <= 0 || !w.Passable(u.Pos, u) || !free(u.Pos) {
			if !w.placeIf(u, center, free) {
				return fmt.Errorf("Clear space at camp for vehicle %d", i+1)
			}
		}
		next[i] = u
	}
	for i, u := range next {
		old := w.Units[i]
		if u == nil {
			if driver := w.driver(i); (driver < 0 || driver == caller) && w.Parked(old, center, CaptureRadius) {
				w.Stop(i)
			}
			continue
		}
		if b != nil && old.HP <= 0 && !old.Escaped {
			b.Replaced = append(b.Replaced, old.wreckMarker())
		}
		*old = *u
		if slot := w.driver(i); w.team != nil && slot >= 0 {
			// Keep the driver, but discard the previous vehicle's controls.
			w.team[slot] = crew{connected: true, vehicle: i}
		}
		if b != nil {
			delete(b.Reserve, i)
		}
	}
	for _, u := range w.Units[:w.Pilots()] {
		if u.RepairCrew > 0 && next[u.RepairCrew-1] != nil {
			u.RepairCrew, u.RepairTicks = 0, 0
		}
	}
	w.Notify("Squad rebuilt")
	return nil
}
