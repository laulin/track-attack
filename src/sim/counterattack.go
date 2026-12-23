package sim

import (
	"fmt"
	"math"
)

// Group numbers match the briefing (one-based). Objectives are map indices.
type attack struct{ group, trigger, objective int }

const (
	atStart = iota
	afterFirst
	afterSecond
	afterThird
	onContact
	onApproach
	afterWaveOne
	afterWaveTwo
)

var attacks = map[int][]attack{
	1:  {{4, onContact, -1}},
	3:  {{5, afterSecond, 2}},
	4:  {{6, afterSecond, 2}},
	5:  {{4, afterSecond, 2}, {5, afterWaveOne, 0}},
	6:  {{1, atStart, 0}, {3, afterFirst, 1}},
	7:  {{2, afterFirst, 1}, {3, afterWaveOne, 1}},
	9:  {{1, atStart, 0}, {2, afterFirst, 1}},
	10: {{1, onContact, 0}},
	11: {{1, afterFirst, 1}},
	12: {{1, atStart, 0}, {2, afterFirst, 1}, {3, afterFirst, 1}},
	13: {{2, afterFirst, 0}},
	15: {{2, atStart, 2}},
	19: {{5, afterThird, 1}, {6, afterThird, 1}},
	20: {{2, afterFirst, 0}},
	21: {{3, afterFirst, 1}},
	22: {{2, afterFirst, 1}},
	24: {{3, afterFirst, 1}},
	26: {{3, afterFirst, 1}},
	27: {{2, afterFirst, 1}},
	29: {{2, onApproach, 1}},
	30: {{2, onApproach, 1}},
	32: {{3, afterSecond, 2}},
	34: {{1, atStart, 0}, {2, atStart, 1}, {3, afterSecond, 2}},
	35: {{2, afterFirst, 1}},
	36: {{1, atStart, 0}, {2, onContact, 0}},
	37: {{4, afterSecond, 2}},
	39: {{1, afterFirst, 1}, {2, afterWaveOne, 1}, {3, afterWaveTwo, 1}},
	40: {{2, afterSecond, 0}, {1, afterWaveOne, 0}, {3, afterWaveTwo, 0}},
	43: {{2, afterSecond, 2}},
}

const pendingWave = math.MaxInt32

func (w *World) wave(group int) (int, Vec) {
	for _, a := range attacks[w.Battle.Number] {
		if a.group != group {
			continue
		}
		p := w.Battle.Landfall
		if a.objective >= 0 {
			p = w.goal(a.objective)
		}
		if a.trigger == atStart {
			return 0, p
		}
		return pendingWave, p
	}
	return 0, Vec{}
}

func (w *World) readyForAttack(a attack) bool {
	b := w.Battle
	switch a.trigger {
	case onContact:
		if b.Number == 1 {
			return w.defending(b.Landfall)
		}
		return w.defending(w.goal(0))
	case onApproach:
		// Leave the column time to reach the next position on long drives.
		return b.Done[0] && (b.Done[a.objective] || w.allies(w.goal(a.objective), 400, "") > 0)
	case afterFirst, afterSecond, afterThird:
		// Beach objectives can be taken out of order.
		if b.Number <= 5 && w.defending(w.goal(a.objective)) {
			return true
		}
		for _, done := range b.Done[:a.trigger] {
			if !done {
				return false
			}
		}
		return true
	case afterWaveOne:
		return b.Waves >= 1
	case afterWaveTwo:
		return b.Waves >= 2
	}
	return false
}

// Only pending units can be brought forward. Already visible enemies never
// teleport, even when the platoon returns to a position or reloads a save.
func (w *World) launchGroup(group int) bool {
	launched := false
	for _, u := range w.Units {
		if !u.Enemy || u.Group != group || u.HP <= 0 || u.Escaped || u.Arrival <= w.Tick {
			continue
		}
		u.Arrival = w.Tick
		launched = true
		// Stage distant reserves on their original axis within striking range.
		d := u.Pos.Sub(u.Assault)
		if d.Len() > 380 {
			w.place(u, u.Assault.Add(d.Unit().Mul(350)))
		} else if u.armoured() && w.occupiedByTank(u) {
			w.place(u, u.Pos)
		}
	}
	return launched
}

func (w *World) advanceWave(waves []attack) {
	b := w.Battle
	if b.Waves >= len(waves) {
		return
	}
	a := waves[b.Waves]
	p := w.goal(a.objective)
	if !w.repelled(a.group, p) {
		return
	}
	w.withdraw(a.group)
	b.Waves++
	if b.Number == 40 && b.Waves == 1 {
		w.advancePhase(24)
	}
	if b.Number == 39 && w.allies(p, w.objectiveArea(3).Radius, "") > 0 {
		b.Prisoners += 20
	}
}

func (w *World) triggerAssaults() {
	b := w.Battle
	waves := attacks[b.Number]
	switch b.Number {
	case 5, 7, 39, 40:
		w.advanceWave(waves)
	}
	for _, a := range waves {
		if !w.readyForAttack(a) || !w.launchGroup(a.group) {
			continue
		}
		w.Cues.Radio = true
		switch b.Number {
		case 1:
			w.Notify("Goliaths approaching · Protect the landing craft")
		case 5:
			if a.group == 4 {
				w.Notify("Counterattack on Périers Ridge")
			} else {
				w.Notify("Breakthrough toward the beach · Intercept the Panzers")
			}
		case 7:
			if a.group == 3 {
				w.relief(w.goal(1), "M10", 2)
			} else {
				w.Notify("Counterattack · Fall back to Les Buissons")
			}
		case 9:
			w.Notify("Keep defending Bretteville · Stop the charge on Norrey")
		case 10:
			w.Notify(ranvilleAttack)
		case 19:
			w.Notify("Counterattack · Return to Tourmauville Bridge")
		case 36:
			w.relief(w.goal(0), "M4", 2)
		case 39:
			w.Notify(fmt.Sprintf("Saint-Lambert · Wave %d of 3", b.Waves+1))
		case 40:
			w.Notify(map[int]string{
				2: "Mont-Ormel · Supply line cut",
				1: "Mont-Ormel · Support available",
				3: "Mont-Ormel · Final wave",
			}[a.group])
		default:
			w.Notify("Counterattack · " + Sector(w.goal(a.objective)))
		}
	}
}

func (w *World) withdraw(group int) {
	for _, u := range w.Units {
		if u.Enemy && u.Group == group && u.HP > 0 && !u.Escaped {
			u.Assault = w.Battle.Op().Enemies[group-1].XY.Pos()
		}
	}
}

// A scattered infantry remnant outside the defended position should not
// force the player to leave it to chase the last rifleman.
func (w *World) repelled(group int, center Vec) bool {
	total, remaining := 0, 0
	for _, u := range w.Units {
		if !u.Enemy || u.Escort || u.Group != group {
			continue
		}
		total++
		if u.HP <= 0 || u.Escaped {
			continue
		}
		if u.Arrival > w.Tick || !u.Infantry() || u.Pos.Sub(center).Len() <= 150 {
			return false
		}
		remaining++
	}
	return total > 0 && 3*remaining <= total
}
