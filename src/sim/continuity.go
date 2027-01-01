package sim

import "slices"

const LastLanding = 5

// Only durable vehicle state crosses an operation boundary. Orders, targets,
// landing craft and positions belong to the old battlefield.
type campaignVehicle struct {
	Code                 string
	HP, Ammo, Experience int
	Shells               ShellStock `json:",omitzero"`
	Equipment
	Used        [2]int
	TracerPhase [2]int `json:",omitempty"`
}

func vehicleState(u *Unit, tick int) campaignVehicle {
	v := campaignVehicle{Code: u.VehicleCode(), HP: u.HP, Ammo: u.Ammo, Shells: u.Shells, Experience: u.Experience, Equipment: u.Equipment}
	if v.ReplaceAt > 0 {
		v.ReplaceAt = max(1, v.ReplaceAt-tick)
	}
	for i, belt := range u.Belts {
		v.Used[i], v.TracerPhase[i] = belt.Used, belt.TracerPhase
	}
	return v
}

func (v campaignVehicle) valid() bool { return v.validFor(SkirmishVehicles) }
func (v campaignVehicle) validFor(pool []string) bool {
	u := newAlly(v.Code, Vec{})
	for i, used := range v.Used {
		if used < 0 || used > u.BeltCapacity() || v.TracerPhase[i] < 0 || v.TracerPhase[i] >= TracerInterval {
			return false
		}
	}
	return slices.Contains(pool, v.Code) && v.HP >= 0 && v.HP <= u.Spec().MaxHP &&
		v.Experience >= recruit && v.Experience <= veteran && v.Ammo >= 0 && v.Ammo <= FullAmmo && v.Shells.valid(v.Ammo) &&
		v.Fuel >= 0 && v.Fuel <= 100 && v.ReplaceAt >= 0 && v.Spares >= 0
}

func (v campaignVehicle) apply(u *Unit) {
	u.Shells = v.Shells
	u.HP, u.Ammo, u.Experience, u.Equipment = v.HP, v.Ammo, v.Experience, v.Equipment
	for i, used := range v.Used {
		u.Belts[i].Used, u.Belts[i].TracerPhase = used, v.TracerPhase[i]
	}
	// The wreck already exists in the operation where it was lost.
	u.Escaped = v.HP == 0
}

func (w *World) campaignSquad() []campaignVehicle {
	b := w.Battle
	squad := make([]campaignVehicle, b.Count)
	for i, u := range w.Units[:b.Count] {
		squad[i] = vehicleState(u, w.Tick)
		if parked, ok := b.Reserve[i]; ok {
			squad[i] = parked
		}
	}
	return squad
}

// Apply service to the new deployment only. Vacant slots and the previous
// operation's record stay intact for a later restart in original condition.
func (w *World) ResupplyPlatoon() {
	if w.Battle == nil || w.Battle.Mode != Campaign && w.Battle.Winter == nil {
		return
	}
	for _, u := range w.Units[:w.Pilots()] {
		if u.HP > 0 {
			u.fullService()
		}
	}
	// Temporary engineers can occupy the slots of vehicles in reserve.
	for i, v := range w.Battle.Reserve {
		if v.HP > 0 {
			u := newAlly(v.Code, Vec{})
			v.apply(u)
			u.fullService()
			w.Battle.Reserve[i] = vehicleState(u, 0)
		}
	}
}

func (b *Battle) incomingSquad() []campaignVehicle {
	if b.Mode != Campaign || b.Number <= LastLanding || len(b.History) == 0 {
		return nil
	}
	last := b.History[len(b.History)-1]
	squad := slices.Clone(last.Squad)
	if len(squad) == 0 {
		return nil // Legacy mission starts use the original formation.
	}
	if !slices.ContainsFunc(squad, func(v campaignVehicle) bool { return v.HP > 0 }) {
		// The last vehicle can be lost while pursuing a secondary objective.
		squad[0] = vehicleState(newAlly("M4", Vec{}), 0)
	}
	if b.Number == 16 || b.Number == 45 {
		squad = b.attachEngineers(squad)
	}
	return squad
}

// Douvres and Le Havre cannot be played without mine flails and AVREs.
// Use free slots first. If the platoon is full, keep displaced vehicles
// in reserve and return them intact after the assault.
func (b *Battle) attachEngineers(squad []campaignVehicle) []campaignVehicle {
	need := []string{"CRAB", "AVRE", "AVRE"}
	if b.Number == 16 {
		need = append(need, "AVRE", "AVRE") // optional objective
	}
	var slots []int
	for i, v := range squad {
		if v.HP == 0 {
			continue
		}
		if j := slices.Index(need, v.Code); j >= 0 {
			need = slices.Delete(need, j, j+1)
		} else {
			slots = append(slots, i)
		}
	}
	for i, v := range squad {
		if v.HP == 0 {
			slots = append(slots, i)
		}
	}
	for _, role := range need {
		v := vehicleState(newAlly(role, Vec{}), 0)
		if len(squad) < 9 {
			squad = append(squad, v)
			continue
		}
		i := slots[len(slots)-1]
		slots = slots[:len(slots)-1]
		if b.Reserve == nil {
			b.Reserve = make(map[int]campaignVehicle)
		}
		b.Reserve[i] = squad[i]
		squad[i] = v
	}
	return squad
}
