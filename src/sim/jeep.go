package sim

import (
	"fmt"
	"slices"
)

const (
	JeepRepairRadius = 15
	JeepRepairTicks  = 20 * 60
)

// A Jeep stays with its current tank until completion or separation. Idle
// teams pick the nearest damaged tank without doubling up on a repair.
func (w *World) jeepRepairs() {
	crews := w.Units[:w.Pilots()]
	for _, jeep := range crews {
		if !jeep.IsJeep() {
			continue
		}
		target := w.repairTarget(jeep, crews)
		if jeep.RepairCrew != target {
			jeep.RepairCrew, jeep.RepairTicks = target, 0
		}
		if target == 0 {
			continue
		}
		jeep.RepairTicks++
		if jeep.RepairTicks == JeepRepairTicks {
			tank := crews[target-1]
			tank.repair()
			jeep.RepairCrew, jeep.RepairTicks = 0, 0
			w.Notify(fmt.Sprintf("Jeep · Vehicle %d repaired", target))
		}
	}
}

func (w *World) repairTarget(jeep *Unit, crews []*Unit) int {
	if !w.stationary(jeep) {
		return 0
	}
	target, best := 0, float64(JeepRepairRadius)
	for i, tank := range crews {
		if !tank.IsTank() || !w.stationary(tank) || tank.HP >= tank.Spec().MaxHP && !tank.needsRepair() {
			continue
		}
		// Let the half-track own its queue, including waiting tanks.
		if w.Recovery.Phase == OnSite && w.inRecoveryZone(tank) {
			continue
		}
		d := tank.Pos.Sub(jeep.Pos).Len()
		if d > JeepRepairRadius {
			continue
		}
		if jeep.RepairCrew == i+1 {
			return i + 1
		}
		if d <= best && !slices.ContainsFunc(crews, func(u *Unit) bool { return u.RepairCrew == i+1 }) {
			target, best = i+1, d
		}
	}
	return target
}

func (w *World) RepairStatus(crew int) string {
	for i, u := range w.Units[:w.Pilots()] {
		if u.RepairCrew != 0 && (i == crew || u.RepairCrew == crew+1) {
			return fmt.Sprintf("Jeep %d · Repairing vehicle %d · %d s", i+1, u.RepairCrew, (JeepRepairTicks-u.RepairTicks+59)/60)
		}
	}
	return ""
}
