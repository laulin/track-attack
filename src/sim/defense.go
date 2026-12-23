package sim

import "fmt"

// Keep the site name with the order that can be lost. Several objectives
// can share a sector, and the nearest landmark may be a different village.
var defended = map[int]struct {
	objective int
	name      string
}{
	3:  {2, "Crépon"},
	6:  {0, "Sainte-Mère-Église"},
	7:  {1, "Les Buissons"},
	9:  {0, "Bretteville"},
	10: {0, "Ranville"},
	11: {0, "Carentan"},
	13: {0, "Lingèvres"},
	19: {1, "Tourmauville Bridge"},
	22: {0, "Saint-Jean-de-Daye"},
	31: {1, "Souleuvre Bridge"},
	34: {2, "Hill 314"},
	35: {0, "Saint-Aignan"},
	39: {0, "Saint-Lambert-sur-Dive"},
	40: {0, "Hill 262"},
}

const (
	DefenseRadius    = 120
	OccupationRadius = 55
	OccupationTicks  = minute
)

type DefenseState int

const (
	SecurePosition DefenseState = iota
	Defended
	Unguarded
	UnderAttack
	LosingPosition
)

// Defense is a read-only view of the existing mission and occupation clock.
type Defense struct {
	Objective int
	Name      string
	Center    Vec
	State     DefenseState
	Remaining int // simulation ticks
}

func (d Defense) Seconds() int { return (d.Remaining + 59) / 60 }

func (w *World) Defense() (Defense, bool) {
	b := w.Battle
	if b == nil || b.Skirmish != nil || w.Won || w.Lost {
		return Defense{}, false
	}
	site, ok := defended[b.Number]
	if !ok {
		return Defense{}, false
	}
	d := Defense{Objective: site.objective, Name: site.name, Center: w.goal(site.objective)}
	switch {
	case !b.Secured && !b.Done[d.Objective]:
		d.State = SecurePosition
		return d, b.Next() == d.Objective
	case b.Occupation > 0:
		d.State = LosingPosition
		d.Remaining = max(0, OccupationTicks-b.Occupation)
	case !w.defending(d.Center):
		d.State = Unguarded
	case w.threats(d.Center, contestedRadius) > 0:
		d.State = UnderAttack
	default:
		d.State = Defended
	}
	return d, true
}

func (w *World) updateDefense() {
	b := w.Battle
	site, ok := defended[b.Number]
	if !ok || b.Skirmish != nil {
		return
	}
	p := w.goal(site.objective)
	radius := 65.
	if b.Number == 9 || b.Number == 10 {
		radius = DefenseRadius
	}
	if b.Done[site.objective] || w.allies(p, radius, "") > 0 {
		b.Secured = true
	}
	if !b.Secured || w.defending(p) || w.threats(p, OccupationRadius) == 0 {
		b.Occupation = 0
		return
	}
	b.Occupation += objectiveTicks
	switch b.Occupation {
	case objectiveTicks, OccupationTicks - 30*60, OccupationTicks - 10*60:
		if b.Occupation == objectiveTicks {
			w.resumeNormalSpeed()
		}
		w.Cues.Radio = true
		w.Notify(fmt.Sprintf("%s · Send a unit within %d m", site.name, DefenseRadius))
	}
	if b.Occupation >= OccupationTicks {
		w.fail(site.name + " lost · " + Sector(p))
	}
}

func (w *World) PositionLost() bool {
	b := w.Battle
	return w.Lost && b != nil && b.Skirmish == nil && b.Occupation >= OccupationTicks
}
