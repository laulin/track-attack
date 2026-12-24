package sim

import "fmt"

// MissionOpening describes the selected start without spawning units, loading
// terrain or changing a game in progress. Objective numbers match the map.
type MissionOpening struct {
	Operation     *Operation
	Defeat        string
	Entry, First  int
	Required      []bool
	Start, Target Vec
	Hour          float64
	Weather       Weather
	Visibility    float64
}

func (a *Atlas) Opening(n, entry int) MissionOpening {
	op := &a.Missions[n-1]
	b := &Battle{operation: op, Done: make([]bool, len(op.Objectives)), BridgeHP: 300}
	w := World{Battle: b, atlas: a}
	if a.Winter {
		b.WinterMission = n
	} else {
		b.Number, b.Start = n, entry
		e := Entries(n)[entry]
		w.Tick = e.Minutes * minute
		for i := range e.Skip {
			b.Done[i] = true
		}
	}
	return w.Opening()
}

// Opening uses the actual deployment and objective rules for the briefing.
func (w *World) Opening() MissionOpening {
	b := w.Battle
	op := b.Op()
	start := w.DeployPoint()
	if len(w.Units) > 0 {
		start = w.Player().Pos
	}
	required := make([]bool, len(op.Objectives))
	for i := range required {
		required[i] = b.Required(i)
	}
	defeat := op.Defeat
	if b.Number == 30 {
		defeat = fmt.Sprintf("The bridge is destroyed or still in enemy hands after %d min.", (pontaubaultDeadline-w.Tick)/minute)
	}
	return MissionOpening{
		Operation: op, Defeat: defeat, Entry: b.Start, First: b.Next(), Required: required,
		Start: start, Target: w.Target(), Hour: w.Hour(), Weather: w.Weather(), Visibility: w.visibilityAt(start),
	}
}
