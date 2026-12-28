package sim

import "math"

// A damaged running gear pulls the vehicle towards that side. The same
// fields represent tyres on scouts and tracks on tanks.
type Equipment struct {
	Radio, Engine, Scope, Left, Right, Transmission, Tank bool
	Cannon, Traverse, Coax, MountFault                    bool
	Spares, ReplaceAt                                     int
	Fuel                                                  float64
}

func stocked() Equipment { return Equipment{Fuel: 100, Spares: 2} }

type Component struct {
	Name  string
	Fault *bool
}

func (u *Unit) periscope() Component { return Component{"Periscope", &u.Scope} }

func (u *Unit) hasEquipment() bool {
	return u.armoured() || u.IsJeep() || u.Type == Truck && u.Role != "FUEL"
}

func (u *Unit) runningGear() (Component, Component) {
	if u.Type == Jeep || u.Type == Truck || u.Role == "AC" || u.Role == "DECOY" {
		return Component{"Left tires", &u.Left}, Component{"Right tires", &u.Right}
	}
	return Component{"Left track", &u.Left}, Component{"Right track", &u.Right}
}

func (u *Unit) Components() []Component {
	if !u.hasEquipment() {
		return nil
	}
	left, right := u.runningGear()
	list := []Component{{"Engine", &u.Engine}, {"Transmission", &u.Transmission}, {"Fuel tank", &u.Tank}}
	if u.Type != Truck && (!u.Enemy || u.IsTank()) {
		list = append(list, Component{"Radio", &u.Radio})
	}
	list = append(list, left, right)
	if u.Type == Truck {
		return list
	}
	if u.Enemy {
		list = append(list, u.periscope(), Component{"Main gun", &u.Cannon})
		if u.IsTank() && u.HasCoax() && !u.indirectBattery() {
			list = append(list, Component{"Coaxial MG", &u.Coax})
		}
		if !u.indirectBattery() {
			list = append(list, Component{"Gun traverse", &u.Traverse})
		}
		return list
	}
	if u.Type == Jeep {
		return append(list, Component{"Mounted .30", &u.MountFault})
	}
	if u.Role == "M21" {
		list = append(list, Component{"Mortar sight", &u.Scope})
	} else if !u.PrimaryMG() {
		list = append(list, u.periscope())
	}
	traverse := "Turret traverse"
	if u.Type == HalfTrack {
		traverse = "Gun traverse"
	}
	list = append(list, Component{traverse, &u.Traverse}, Component{"Main gun " + u.Gun().Name, &u.Cannon})
	if u.HasCoax() {
		list = append(list, Component{"Coaxial .30", &u.Coax})
	}
	if u.Type != HalfTrack {
		list = append(list, Component{"Mounted .50", &u.MountFault})
	}
	return list
}

func (w *World) breakPart(u *Unit, externalOnly bool) {
	parts := u.Components()
	available := parts[:0]
	for _, part := range parts {
		if *part.Fault {
			continue
		}
		if externalOnly {
			switch part.Fault {
			case &u.Engine, &u.Transmission, &u.Tank, &u.Radio, &u.Coax:
				continue
			}
		}
		available = append(available, part)
	}
	if len(available) > 0 {
		w.disablePart(u, available[int(w.random()*float64(len(available)))])
	}
}

// Mines can keep a track disabled across several frames.
func (w *World) markFault(u *Unit, fault *bool) {
	if *fault {
		return
	}
	*fault = true
	if u.Enemy {
		return
	}
	if c := w.cuesFor(u); c != nil {
		c.EquipmentDamage = true
	}
}

func (w *World) disablePart(u *Unit, part Component) {
	w.markFault(u, part.Fault)
	if part.Fault == &u.Scope && u.ReplaceAt == 0 && u.Spares > 0 {
		u.ReplaceAt = w.Tick + 8*60
	}
	if !u.Enemy {
		w.Notify(u.Label() + " · Damage · " + part.Name)
	}
}

func (u *Unit) maintain(tick int) {
	use := .007 + .012*math.Abs(u.Speed)
	if u.Role != "" {
		use *= .46
	}
	if u.Enemy {
		// Enemy reserves have no resupply orders. Only leaks drain fuel.
		use = 0
	}
	if u.Tank {
		use += .8
	}
	u.Fuel = max(0, u.Fuel-use*DT)
	if u.Scope && u.ReplaceAt > 0 && tick >= u.ReplaceAt && u.Spares > 0 {
		u.Scope = false
		u.Spares--
		u.ReplaceAt = 0
	}
}

func (u *Unit) GunFault(view int, coax bool) bool {
	if u.Type == HalfTrack || u.Enemy && !u.IsTank() {
		return u.Cannon
	}
	if view == Mounted || u.Type == Jeep {
		return u.MountFault
	}
	if coax && u.HasCoax() {
		return u.Coax
	}
	return u.Cannon
}

func (u *Unit) needsRepair() bool {
	e := u.Equipment
	e.Fuel = 100
	return e != stocked()
}
