package sim

import "slices"

// Commands are gameplay groupings. A returning formation keeps its own
// reserve, even if the player has since fought in a different sector.
func winterCommand(n int) int {
	switch n {
	case 1, 2, 3:
		return 1
	case 4, 5, 6, 7:
		return 4
	case 9, 10:
		return 9
	case 11, 12:
		return 11
	case 13, 14, 15:
		return 13
	case 16, 17:
		return 16
	case 19, 20, 21:
		return 19
	case 22, 23, 24, 25:
		return 22
	case 26, 27, 28:
		return 26
	case 31, 32, 36:
		return 31
	case 33, 35:
		return 33
	case 37, 38:
		return 37
	}
	return n
}

func (b *Battle) WinterDrive() bool {
	n := b.WinterMission
	if n < 1 || n+1 >= len(winterDays) || b.Mode != Ardennes || b.Assembly == nil || winterCommand(n) != winterCommand(n+1) || winterDays[n+1] < winterDays[n] {
		return false
	}
	// Only links with a road approach to the next staging area.
	switch n {
	case 1, 2, 4, 5, 6, 9, 11, 13, 14, 16, 19, 20, 23, 24, 26, 27, 31, 37:
		return true
	}
	return false
}

func (b *Battle) AssemblyName(n int) string {
	if b.WinterMission > 0 {
		d := winterData()
		if n == 28 {
			return d.names["clochimont"]
		}
		return d.names[d.missions[n-1].Base]
	}
	return AssemblySite(n).Name
}

func (a *Assembly) Issue(n int) Establishment {
	if a.Winter == 0 {
		return Issue(n)
	}
	e := Establishment{Standard: winterRoster(a.Winter), Minimum: 2, Maximum: 9}
	for _, v := range winterVehicles {
		if v == "JUMBO" && a.Winter != 28 || v == "M24" && a.Winter < 32 || v == "FIREFLY" && !slices.Contains(e.Standard, v) {
			continue
		}
		e.Choices = append(e.Choices, v)
	}
	return e
}
func (a *Assembly) winterCheck() string {
	tanks := 0
	for _, r := range a.Roles {
		if newAlly(r, Vec{}).IsTank() {
			tanks++
		}
	}
	switch n := a.Winter; {
	case n == 28 && (a.Roles[0] != "JUMBO" || a.CountRole("JUMBO") != 1):
		return "Assign Cobra King to slot one only"
	case (n == 14 || n == 36) && a.CountRole("JEEP") == 0:
		return "Take a Jeep for the rendezvous"
	case (n == 2 || n == 9) && tanks < 2:
		return "Take at least two tanks"
	case tanks < 1:
		return "Take at least one tank"
	}
	return ""
}

func PrepareArdennes(n, difficulty int, mode string, history []Result) *World {
	if n < 1 || n >= len(winterPlans) || mode != Ardennes && mode != ArdennesSingle || mode == ArdennesSingle && len(history) > 0 {
		return nil
	}
	a := &Assembly{Winter: n, Editing: true}
	a.Reset(0)
	for i := range a.Experience {
		a.Experience[i] = trained
	}
	for i := len(history) - 1; i >= 0; i-- {
		r := history[i]
		if winterCommand(r.Number) == winterCommand(n) && r.Day <= winterDays[n] && r.Crews[0] != 0 {
			a.Experience = r.Crews
			break
		}
	}
	return winterDeployment(n, difficulty, mode, history, a)
}
