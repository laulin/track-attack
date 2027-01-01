package sim

// ObjectiveArea describes the ground checked by the mission. A zero radius
// means the objective has no local presence or targeting requirement.
type ObjectiveArea struct {
	Center            Vec
	Radius            float64
	Outer             float64 // additional escort or holding area
	Label, OuterLabel string
}

func (w *World) objectiveArea(i int) ObjectiveArea {
	b := w.Battle
	a := ObjectiveArea{Center: w.goal(i), Radius: 58, Label: "Objective radius"}
	if b.Mode == Training {
		a.Radius = Missions[w.Mission].tasks[i].radius
		if w.Mission == scoutLesson && i == 1 {
			a.Center = w.Units[1].Pos
		}
		return a
	}
	if b.WinterMission > 0 {
		if _, ok := winterChanges[b.WinterMission*10+i]; b.Winter != nil && ok {
			switch b.WinterMission*10 + i {
			case 51:
				a.Radius = deckRadius
				a.Outer = 85
				a.OuterLabel = "Engineers"
			case 101:
				a.Radius = deckRadius
			case 260:
				a.Radius = 100
			case 220:
				a.Radius = 220
			case 200, 201:
				a.Radius = 350
			case 360:
				a.Outer = 500
				a.OuterLabel = "Radio contact"
			case 162, 261, 262, 122:
				a.Outer = 150
				a.OuterLabel = "Clear hostiles"
			case 40, 90, 110, 120, 130, 180, 190, 202, 210, 231, 232, 241, 290, 300, 301, 341, 350, 351, 370:
				a.Radius = 120
			case 320, 330, 331:
				a.Radius = 120
				a.Outer = 280
				a.OuterLabel = "M24 Chaffee"
			case 100, 150, 160, 170, 230, 240, 250, 271, 291, 310:
				a.Radius = 0
			}
			return a
		}
		switch winterPlans[b.WinterMission].tasks[i].kind {
		case "destroy":
			a.Radius = 0
			if b.WinterMission == 1 {
				a.Radius, a.Label = DefenseRadius, "Defend Höfen"
			} else if b.WinterMission == 2 && !b.Secured {
				a.Radius, a.Label = DefenseRadius, "Defend Krinkelt"
			}
		case "capture":
			a.Outer, a.OuterLabel = 150, "Clear hostiles"
		}
		return a
	}
	if b.Field != nil {
		switch b.Number*10 + i {
		case 110, 112, 123:
			if p, ok := w.PassengerTarget(); ok {
				a.Center = p
				if p != b.Field.Drop {
					a.Radius = 15
					a.Label = "Pickup"
				}
			}
			return a
		case 80, 151, 200, 281, 342:
			a.Radius = 54
			return a
		case 261, 322:
			a.Radius = 100
			return a
		case 321:
			a.Radius = 145
			return a
		case 411:
			a.Radius = 0
			return a
		}
	}
	if destructionTargets[b.Number*10+i] != nil {
		a.Radius = 0
		return a
	}
	switch b.Number*10 + i {
	case 14, 55, 62, 72, 91, 112, 121, 141, 152,
		160, 162, 182, 292, 303, 351, 361, 443, 450:
		a.Radius = 0
	case 10, 20, 30, 40, 50:
		a.Radius, a.Label = 45, "Beach exit"
	case 42:
		a.Radius = 100
	case 44, 374:
		a.Radius = 260
	case 90, 100, 131:
		a.Radius = DefenseRadius
	case 150:
		if b.BridgeHP == 0 {
			a.Center, a.Radius = w.detour(), 60
		}
	case 161, 451:
		a.Label, a.OuterLabel = "Position", "AVRE escort"
		a.Outer = 140
	case 193:
		a.Center, a.Radius = w.goal(1), 175
	case 253:
		a.Label, a.OuterLabel = "Position", "Hold"
		a.Outer = holdRadius
	case 262:
		a.Label = "Detour"
		a.Center, a.Radius = w.goal(3), 200 // bypass Cagny
	case 344:
		a.Label = "Smoke round"
		a.Radius = 100
	case 393:
		a.Center, a.Radius = w.goal(1), 240
	case 402:
		a.Center, a.Radius = w.goal(0), 200
	case 403:
		a.Label = "Artillery fire"
		a.Radius = 175
	case 411:
		a.Radius = 265
	case 432:
		a.OuterLabel = "Bridge defense"
		if b.Done[0] && b.Done[1] && !w.groupDown(2) {
			a.Outer = 220
		}
	}
	return a
}

// Perimeter keeps a captured site on the map only while it can still be lost.
func (w *World) Perimeter(i int) ObjectiveArea {
	b := w.Battle
	if b.Number == 39 && i == 3 && b.Waves == 3 {
		return ObjectiveArea{}
	}
	if b.Number == 43 && i == 2 && b.Done[i] && !w.Won {
		a := w.objectiveArea(i)
		return ObjectiveArea{Center: a.Center, Radius: a.Outer, Label: a.OuterLabel}
	}
	if b.Done[i] {
		if site, ok := defended[b.Number]; ok && site.objective == i && !w.Won {
			return ObjectiveArea{Center: w.goal(i), Radius: DefenseRadius, Label: "Defense"}
		}
		return ObjectiveArea{}
	}
	return w.objectiveArea(i)
}
