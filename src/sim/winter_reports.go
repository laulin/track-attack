package sim

import "fmt"

func (w *World) WinterPocket() []XY {
	b := w.Battle
	if b.Winter != nil && b.WinterMission >= 23 && b.WinterMission <= 28 && b.Day >= 1220 && b.Day <= 1226 {
		return winterData().pocket
	}
	return nil
}

// An unidentified vehicle has no friendly location feed. A map viewer
// only gets a question mark while a crew can actually see it.
func (w *World) CheckpointSight(u *Unit) bool {
	for _, v := range w.Units[:w.Pilots()] {
		if w.CheckpointContact(v, u, v.spottingView()) || w.CheckpointContact(v, u, Glasses) {
			return true
		}
	}
	return false
}
func (w *World) ColumnTail() *Unit {
	var tail *Unit
	for _, u := range w.Units[w.Pilots():] {
		a := u.Detail
		if a == nil || a.Finished || a.Cleared || !w.present(u) || a.Name != "salm" && a.Name != "hogan" && a.Name != "foy" {
			continue
		}
		if tail == nil || a.Leg < tail.Detail.Leg || a.Leg == tail.Detail.Leg && a.Destination.Sub(u.Pos).Len() > tail.Detail.Destination.Sub(tail.Pos).Len() {
			tail = u
		}
	}
	return tail
}
func (w *World) gunCrews() int {
	count := 0
	for _, u := range w.Units[w.Pilots():] {
		if !u.Enemy && u.Group > 0 && w.present(u) && (u.Role == "AT3" || u.Role == "AT57" || u.Role == "M36") {
			count++
		}
	}
	return count
}
func (w *World) WinterReport() string {
	b := w.Battle
	switch b.WinterMission {
	case 1, 3:
		return fmt.Sprintf("Gun crews · %d", w.gunCrews())
	case 8:
		return fmt.Sprintf("M10 · %d/2", w.intactM10s())
	case 10:
		return fmt.Sprintf("%s · Rear guard · %d/2 · Bridge demolished", w.CrossingStatus(), w.tally("guard").Arrived)
	case 14:
		return fmt.Sprintf("Hogan · %d/8", w.tally("hogan").Arrived)
	case 22:
		alive, safe := 0, 0
		for _, u := range w.Units[b.Count:] {
			if u.Role == "M18" && u.Detail != nil && u.Detail.Name == "foy" && u.HP > 0 {
				alive++
				if u.Detail.Finished {
					safe++
				}
			}
		}
		return fmt.Sprintf("M18 · Foy · %d/2 · Lost · %d", safe, 2-alive)
	case 23:
		return fmt.Sprintf("Convoy · %d/8 · Command post · %d/1", w.tally("supply").Arrived, min(1, w.tally("radio").Arrived))
	case 31:
		return fmt.Sprintf("Convoy · %d/5", w.tally("supply").Arrived)
	case 32:
		return fmt.Sprintf("Tiger II · Destroyed · %d", w.winterCount(destroy("TIGER2", 2), Vec{}))
	case 38:
		t := w.tally("retreat")
		return fmt.Sprintf("Escaped · %d · Surrendered · %d · Destroyed · %d", t.Escaped, t.Surrendered, t.Lost)
	}
	return ""
}
func (w *World) intactM10s() int {
	count := 0
	for _, u := range w.Units {
		if a := u.Detail; a != nil && a.Name == "check" && !a.Infiltrator && a.Finished && u.HP == u.Spec().MaxHP {
			count++
		}
	}
	return count
}
func (w *World) winterBonus() int {
	b := w.Battle
	if !w.Won {
		return 0
	}
	switch b.WinterMission {
	case 1, 3:
		return 25 * w.gunCrews()
	case 8:
		if w.intactM10s() == 2 {
			return 100
		}
	case 10:
		if w.tally("salm").Arrived == 12 {
			return 100
		}
	case 32:
		if w.winterCount(destroy("TIGER2", 2), Vec{}) >= 2 {
			return 100
		}
	}
	return 0
}
func (b *Battle) WinterHandover() string {
	if b.NextMission() == 0 {
		return ""
	}
	if winterDays[b.NextMission()] < b.Day {
		return "Earlier date · Report to the new camp"
	}
	if !b.WinterDrive() {
		return "Change of command · Report to the new camp"
	}
	return "Same formation · Drive or regroup at camp"
}

// Resolve place names from the active atlas. Saves and replicas only carry
// positions, unit codes and the time of the report.
func (w *World) PassageName(r Passage) string {
	nearest := func(point Vec) string {
		name := w.Atlas().Sector(point)
		distance := 1800.
		for _, place := range w.Atlas().Locations {
			if d := place.Pos().Sub(point).Len(); d < distance && place.Type != "M" {
				name = place.Name
				distance = d
			}
		}
		return name
	}
	a, b := nearest(r.From), nearest(r.To)
	if a == b {
		return b
	}
	return a + " → " + b
}
