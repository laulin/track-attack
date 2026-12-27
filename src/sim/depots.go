package sim

import (
	"fmt"
	"math"
	"slices"
)

const (
	CaptureRadius = 50
	BlockRadius   = 70
	CaptureTicks  = 5 * 60
)

type Depot struct {
	DepotSite `json:"-"`
	Tents     []Vec `json:"-"`
	Operation int   `json:"-"`
	ID        string
	Held      int
}

func (d Depot) Captured() bool { return d.Held == CaptureTicks }

type Logistics struct {
	Sites []Depot
}

func (b *Battle) addSites(n int, sites []DepotSite, captured []string) {
	var achieved []bool
	if n != b.Number {
		for _, r := range b.History {
			if r.Number == n {
				achieved = r.Achieved
				break
			}
		}
	}
	// Completing one landing opens the other beaches on the inland route.
	beach := n <= LastLanding && b.Number > LastLanding
	for i, site := range sites {
		completed := site.After > 0 && site.After <= len(achieved) && achieved[site.After-1]
		if b.Skirmish != nil || beach || completed {
			site.After = 0
		}
		d := Depot{DepotSite: site, Operation: n, ID: fmt.Sprintf("M%02d-%c", n, 'A'+i)}
		if slices.Contains(captured, d.ID) {
			d.Held = CaptureTicks
		}
		b.Logistics.Sites = append(b.Logistics.Sites, d)
	}
}

func (w *World) Camps() *Logistics {
	if w.Battle == nil {
		return &w.trainingCamp
	}
	return &w.Battle.Logistics
}

func (b *Battle) initDepots() {
	b.loadSites()
	b.keepCamps()
}

func (b *Battle) keepCamps() {
	sites := b.Logistics.Sites
	b.Logistics.Sites = sites[:0]
	for _, d := range sites {
		if d.isCamp() {
			d.Kind = VehiclePark
			b.Logistics.Sites = append(b.Logistics.Sites, d)
		}
	}
}

func (b *Battle) loadSites() {
	if b.Number == 0 {
		b.addSites(b.Number, b.skirmishSites, nil)
		return
	}
	var captured []string
	if b.Mode == Campaign && len(b.History) > 0 {
		captured = b.History[len(b.History)-1].CapturedDepots
	}
	// Local sites come first, in the same order as the briefing and older saves.
	b.addSites(b.Number, depotSites[b.Number], captured)
	if b.Mode == Campaign {
		for i := range Normandy.Missions {
			if i+1 != b.Number {
				b.addSites(i+1, depotSites[i+1], captured)
			}
		}
	}
}

// Reattach the immutable catalogue after loading. Old saves have no sites.
func (b *Battle) restoreDepots(version int) bool {
	saved := b.Logistics.Sites
	b.Logistics.Sites = nil
	b.loadSites()
	// Validate older saves against their full catalogue before filtering.
	if version >= 5 {
		b.keepCamps()
	} else {
		defer b.keepCamps()
	}
	if saved == nil {
		return true
	}
	// The current mission comes first. Older saves can have just that
	// mission, or the whole catalog without the new fuel stops.
	local := 0
	byID := make(map[string]*Depot)
	for i := range b.Logistics.Sites {
		d := &b.Logistics.Sites[i]
		if version < 3 && d.Kind == FuelDepot {
			continue
		}
		byID[d.ID] = d
		if d.Operation == b.Number {
			local++
		}
	}
	localOnly := b.Mode == Campaign && len(saved) == local
	workshopOnly := b.Skirmish != nil && len(saved) == 1 && saved[0].ID == "M00-A"
	if len(saved) != len(byID) && !localOnly && !workshopOnly {
		return false
	}
	limit := CaptureTicks
	if version < 3 {
		limit = 20 * 60
	}
	for _, d := range saved {
		site := byID[d.ID]
		if site == nil || localOnly && site.Operation != b.Number || d.Held < 0 || d.Held > limit {
			return false
		}
		held := d.Held * CaptureTicks / limit
		if held < site.Held {
			return false
		}
		site.Held = held
		delete(byID, d.ID)
	}
	return true
}

func (l *Logistics) Captures() int {
	n := 0
	for _, d := range l.Sites {
		if d.Captured() {
			n++
		}
	}
	return n
}

func (w *World) DepotClosed() bool {
	// Clearing the beach exit both wins the mission and unlocks its camp.
	// Logistics stay available while crews can pursue optional objectives.
	return w.Lost || w.SupplyCutOff() || w.Won && (w.Battle == nil || w.ReadyForDebrief())
}

func (w *World) SupplyCutOff() bool {
	return w.Battle != nil && w.Battle.Number == 40 && w.scenarioMinutes() >= 12 && !w.CanContinueCampaign()
}

// Co-op waives objective prerequisites without changing the saved campaign.
func (w *World) CampUnlocked(d Depot) bool {
	if w.team != nil || w.Guest() {
		return true
	}
	b := w.Battle
	return d.Captured() || d.After == 0 || b != nil && d.Operation == b.Number && b.Done[d.After-1]
}

func (w *World) DepotContested(d Depot) bool {
	p := d.XY.Pos()
	for _, u := range w.Units[w.Pilots():] {
		if u.Enemy && !(u.Escort && u.Type == Truck) && !u.Escaped && u.HP > 0 && u.Arrival <= w.Tick && u.Pos.Sub(p).Len() <= BlockRadius {
			return true
		}
	}
	return false
}

func (w *World) stationary(u *Unit) bool {
	return u.HP > 0 && !u.Enemy && !u.Landing && !u.Escaped && u.Arrival <= w.Tick && math.Abs(u.Speed) < .5
}

func (w *World) Parked(u *Unit, pos Vec, radius float64) bool {
	return w.stationary(u) && u.Pos.Sub(pos).Len() < radius
}

func (w *World) holdingDepot(d *Depot) bool {
	for _, u := range w.Units[:w.Pilots()] {
		if w.Parked(u, d.XY.Pos(), CaptureRadius) {
			return !w.DepotContested(*d)
		}
	}
	return false
}

func (w *World) tickDepots() {
	sites := w.Camps().Sites
	closed := w.DepotClosed()
	for i := range sites {
		d := &sites[i]
		if !d.Captured() {
			if closed || !w.CampUnlocked(*d) || !w.holdingDepot(d) {
				if d.Held > 0 && !closed {
					w.Notify("Capture interrupted · " + d.Name)
				}
				d.Held = 0
				continue
			}
			d.Held++
			if !d.Captured() {
				continue
			}
			w.Cues.Radio = true
			w.Notify("Camp open · " + d.Name)
		}
	}
}

// Keep the centre for the selected vehicle and leave space to drive out.
// Each wingman has a separate sector, including when a building blocks
// the preferred spot. Never send a blocked wingman back to the centre.
func (w *World) parkGroup(group []int, target Vec) {
	slot := 0
	for _, i := range group {
		if i < 0 || i >= w.Pilots() || w.Units[i].HP <= 0 {
			continue
		}
		if !w.parkVehicle(i, slot, target) {
			w.Notify(fmt.Sprintf("Access blocked · Vehicle %d", i+1))
		}
		slot++
	}
}

func (w *World) parkVehicle(i, slot int, target Vec) bool {
	// A hedge can block the flag itself for a Jeep (west bank of the Douve).
	// Keep the alternative positions inside the wingmen's parking ring.
	if slot == 0 {
		if w.Order(i, target) {
			return true
		}
		dir := w.Units[i].Pos.Sub(target).Heading()
		for _, offset := range []float64{0, math.Pi / 2, -math.Pi / 2, math.Pi} {
			p := target.Add(Forward(dir + offset).Mul(9))
			if w.Passable(p, w.Units[i]) && w.Order(i, p) {
				return true
			}
		}
		return false
	}
	for _, radius := range []float64{28, 18} {
		for _, offset := range []float64{0, .12, -.12, .24, -.24} {
			angle := float64(slot-1)*math.Pi/4 + offset
			p := target.Add(Forward(angle).Mul(radius))
			if w.Passable(p, w.Units[i]) && w.Order(i, p) {
				return true
			}
		}
	}
	return false
}

func (w *World) initCamps() {
	for i := range w.Battle.Logistics.Sites {
		d := &w.Battle.Logistics.Sites[i]
		if d.Kind == VehiclePark {
			d.Tents = w.campTents(d.XY.Pos())
		}
	}
}

// Pitch tents off the road facing the flag. Keep the centre clear for
// replacements and the 28 m ring for the column's parking positions.
func (w *World) campTents(center Vec) []Vec {
	var tents []Vec
	for _, radius := range []float64{19, 39} {
		for j := range 24 {
			at := center.Add(Forward(float64(j) * math.Pi / 12).Mul(radius))
			if !w.Atlas().Inside(at) || w.Atlas().sea(at) || w.Atlas().road(at, 4) || w.Atlas().river(at, 4) {
				continue
			}
			clear := true
			for _, other := range tents {
				if at.Sub(other).Len() < 12 {
					clear = false
				}
			}
			for o := range w.Near(at, at, 5) {
				if o.Contains(at, 5) {
					clear = false
					break
				}
			}
			if clear {
				tents = append(tents, at)
				if len(tents) == 3 {
					return tents
				}
			}
		}
	}
	return tents
}
