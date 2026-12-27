package sim

import (
	"math"
	"math/rand/v2"
	"slices"
)

const reinforcementGroup = 400

// A nil plan identifies an older, sequential skirmish. Priority only guides
// the compass. Presence, combat and occupation are evaluated independently.
type SkirmishPlan struct {
	Generated bool
	Priority  int
	Overrun   [5]int
	effects   [5]sectorEffect
}

type sectorEffect int

const (
	deployMortars sectorEffect = iota
	fasterFire
	cutReserves
	silenceMortar
	reconnaissance
	extract
)

// The map and the field reports use separate random streams. A raid
// reserves its final position for extraction. Rebuild the same reports
// from the seed when loading an operation.
func (b *Battle) assignSectors() {
	seed := b.Skirmish.Seed
	roles := &b.Plan.effects
	n := len(b.Done)
	if b.Skirmish.Kind == Raid {
		n--
	}
	if b.Plan.Generated {
		*roles = [5]sectorEffect{deployMortars, cutReserves, fasterFire, silenceMortar, reconnaissance}
		r := rand.New(rand.NewPCG(seed, 1945))
		r.Shuffle(3, func(i, j int) { roles[i+2], roles[j+2] = roles[j+2], roles[i+2] })
		r.Shuffle(n, func(i, j int) { roles[i], roles[j] = roles[j], roles[i] })
	} else {
		// Pre-generator games used a fixed rotation and a gated workshop.
		roles[0] = deployMortars
		for i := 1; i < n; i++ {
			roles[i] = fasterFire + sectorEffect((i-1+int(seed%uint64(n-1)))%(n-1))
		}
	}
	if b.Skirmish.Kind == Raid {
		roles[n] = extract
	}
}

func (b *Battle) secured(effect sectorEffect) bool {
	if b.Plan != nil {
		for i, done := range b.Done {
			if done && b.Plan.effects[i] == effect {
				return true
			}
		}
	}
	return false
}

func (b *Battle) extraction(i int) bool {
	return b.Skirmish.Kind == Raid && i == len(b.Done)-1
}

func (b *Battle) Available(i int) bool {
	if i < 0 || i >= len(b.Done) || b.Done[i] {
		return false
	}
	return b.Plan == nil || !b.extraction(i) || !slices.Contains(b.Done[:i], false)
}

func (w *World) Prioritize(i int) bool {
	b := w.Battle
	if b == nil || b.Plan == nil || w.Won || w.Lost || !b.Available(i) {
		return false
	}
	b.Plan.Priority = i
	w.Flag = w.Target()
	return true
}

// Brief crews on the situation on the ground, never on future outcomes.
func (b *Battle) FieldNote(i int) string {
	if b.Plan.effects[i] == extract {
		return "Rally here after destroying the targets."
	}
	notes := [...][2]string{
		deployMortars:  {"Our mortars are waiting for the area to clear.", "The mortar section cannot deploy here yet."},
		fasterFire:     {"The battery's line is cut at the relay.", "Artillery signalers are waiting under cover."},
		cutReserves:    {"Tank tracks converge on the crossroads.", "Armored unit couriers use this road."},
		silenceMortar:  {"An enemy observer directs indirect fire here.", "Scouts spotted an enemy observation post."},
		reconnaissance: {"Patrols left their survey notes here.", "The last patrol hid its marked maps here."},
	}
	return notes[b.Plan.effects[i]][(b.Skirmish.Seed>>(8+i))&1]
}

func (w *World) reinforcementTarget(from int) int {
	b := w.Battle
	if b.Plan == nil || from < 0 || from >= len(b.Done) || b.extraction(from) || b.Plan.effects[from] == cutReserves || b.secured(cutReserves) {
		return -1
	}
	best, nearest := math.Inf(1), -1
	for _, u := range w.Units[b.Count:] {
		i := u.Group - reinforcementGroup
		if i == from || !b.Available(i) || b.extraction(i) || u.Arrival != pendingWave || u.HP <= 0 {
			continue
		}
		if d := w.goal(i).Sub(w.goal(from)).Len(); d < best {
			best, nearest = d, i
		}
	}
	return nearest
}

func (w *World) completeSector(i int) {
	b := w.Battle
	target := w.reinforcementTarget(i)
	w.captured(i)
	switch b.Plan.effects[i] {
	case reconnaissance:
		for _, u := range w.Units[b.Count:] {
			if u.Enemy && w.present(u) {
				u.Last, u.SeenAt = u.Pos, max(1, w.Tick)
			}
		}
	case deployMortars:
		b.FireNames[Mortars] = Mortars.Profile().Name
		b.Calls[Mortars] = Unlimited
	}
	if target >= 0 {
		w.launchGroup(reinforcementGroup + target)
	}
}

// Only suggest a new bearing once the player's priority has been achieved.
// Keep it stable while the player manoeuvres or splits the platoon.
func (w *World) suggestSector() {
	b := w.Battle
	best := math.Inf(1)
	for i := range b.Done {
		if b.Available(i) {
			for _, u := range w.drivers() {
				if d := w.goal(i).Sub(u.Pos).Len(); d < best {
					best, b.Plan.Priority = d, i
				}
			}
		}
	}
}
