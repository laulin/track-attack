package sim

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

const (
	Skirmish     = "skirmish"
	Breakthrough = "Breakthrough"
	Raid         = "Raid"
	Defence      = "Mobile defense"
	Clear        = "Clear"
	Rain         = "Rain"
	Fog          = "Fog"
	Storm        = "Storm"
	Snow         = "Snow"
	Blizzard     = "Blizzard"

	captureSeconds = 15
	defenceSeconds = 90
	reserveGroup   = 100
)

var SkirmishKinds = []string{Breakthrough, Raid, Defence}
var SkirmishWeather = []string{Clear, Rain, Fog, Storm}
var SkirmishVehicles = []string{
	"M4", "M4A1", "M4A2", "M5", "M10", "FIREFLY", "CROMWELL", "CHURCHILL", "ACHILLES",
	"AVRE", "CROC", "DD", "CRAB", "DOZER", "RHINO", "AC", "JEEP", "M8", "M3", "M21", "M16",
}

var winterVehicles = []string{"M4", "M4A1", "JUMBO", "M105", "M5", "M24", "M10", "M18", "M36", "FIREFLY", "JEEP", "M8", "M3", "M21", "M16"}
var winterPresets = []string{Clear, Snow, Fog, Blizzard}

type SkirmishConfig struct {
	Winter                    bool `json:",omitempty"`
	Seed                      uint64
	Kind, Weather             string
	Hour, Minutes, Objectives int
	Vehicles                  []string
	Heavy, Air, Naval         int
}

func DefaultSkirmish(seed uint64) SkirmishConfig {
	return SkirmishConfig{Seed: seed, Kind: Breakthrough, Weather: Clear, Hour: 9, Objectives: 4, Vehicles: []string{"M4", "M4", "FIREFLY", "M5"}, Heavy: 1, Air: 1, Naval: 1}
}

func DefaultWinterSkirmish(seed uint64) SkirmishConfig {
	c := DefaultSkirmish(seed)
	c.Winter, c.Weather, c.Naval = true, Snow, 0
	c.Vehicles = []string{"M4A1", "M4", "M24", "JEEP"}
	return c
}

func (c SkirmishConfig) VehicleChoices() []string {
	if c.Winter {
		return winterVehicles
	}
	return SkirmishVehicles
}

func (c SkirmishConfig) WeatherChoices() []string {
	if c.Winter {
		return winterPresets
	}
	return SkirmishWeather
}

func (c SkirmishConfig) valid() bool {
	if !slices.Contains(SkirmishKinds, c.Kind) || !slices.Contains(c.WeatherChoices(), c.Weather) || c.Winter && c.Naval != 0 ||
		c.Hour < 0 || c.Hour >= 24 || c.Minutes < 0 || c.Minutes > 90 || c.Objectives < 3 || c.Objectives > 5 ||
		len(c.Vehicles) < 1 || len(c.Vehicles) > 6 || c.Heavy < 0 || c.Heavy > 5 || c.Air < 0 || c.Air > 3 || c.Naval < 0 || c.Naval > 2 {
		return false
	}
	for _, role := range c.Vehicles {
		if !slices.Contains(c.VehicleChoices(), role) {
			return false
		}
	}
	return true
}

func atlasXY(p Vec) XY { return XY{p.X, Depth - p.Z} }

type skirmishRoad struct {
	points []Vec
	column [6]Vec
	sites  []DepotSite
}

// Reproduce the original ordered missions for saved games, including the RNG sequence.
func (w *World) skirmishRoute(r *rand.Rand, n int) *skirmishRoad {
	roads := Normandy.axes
	if w.Battle.legacyRoads {
		roads = Normandy.legacyAxes
	}
	turn := n / 2
	// Distances are measured along each road from their common junction.
	distances := make([]float64, n+1)
	for i := turn - 1; i >= 0; i-- {
		distances[i] = distances[i+1] + float64(680+r.IntN(281))
	}
	for i := turn + 1; i <= n; i++ {
		distances[i] = distances[i-1] + float64(530+r.IntN(401))
	}
	for _, j := range r.Perm(len(roads)) {
		s := roads[j]
		for _, pivot := range []Vec{s.A, s.B} {
			from := s.A
			if from == pivot {
				from = s.B
			}
			incoming := from.Sub(pivot)
			if incoming.Len() < distances[0]+100 {
				continue
			}
			for _, k := range r.Perm(len(roads)) {
				t := roads[k]
				end := t.B
				if t.B == pivot {
					end = t.A
				} else if t.A != pivot {
					continue
				}
				outgoing := end.Sub(pivot)
				if outgoing.Len() < distances[n]+100 || incoming.Unit().Sub(outgoing.Unit()).Len() < 1.25 {
					continue
				}
				path := make([]Vec, 0, n+1)
				for i := range n + 1 {
					axis := s
					if i > turn {
						axis = t
					}
					p := axis.at(pivot, distances[i])
					if p.X < 400 || p.X > Width-400 || p.Z < 400 || p.Z > Depth-400 || Sea(p) || Normandy.river(p, 50) {
						break
					}
					path = append(path, p)
				}
				if len(path) == n+1 && s.dry(pivot, distances[0]+55) && t.dry(pivot, distances[n]) {
					// Keep the workshop at its original location for saved games.
					site := func(back float64) XY { return atlasXY(s.at(pivot, distances[1]+back)) }
					road := &skirmishRoad{points: path, sites: []DepotSite{
						{"Forward workshop", site(170), Workshop, 1},
						{"Ammunition depot", site(320), AmmoDepot, 0},
						{"Army camp", site(470), VehiclePark, 0},
					}}
					for j := range road.column {
						road.column[j] = s.at(pivot, distances[0]+float64(j)*10)
					}
					if w.Battle.legacyRoads {
						return road
					}
					// Allow both lead crews a clear field of observation on departure.
					ahead := path[0].Add(path[1].Sub(path[0]).Unit().Mul(280))
					clear := true
					for _, at := range road.column[:2] {
						if _, wall := w.obstacle(at, ahead.Sub(at).Unit(), ahead.Sub(at).Len()); wall != nil {
							clear = false
						}
					}
					if clear {
						return road
					}
				}
			}
		}
	}
	return nil
}

// A target group must be destroyed. A position requires a crew on
// site. Extraction only requires reaching the perimeter.
type skirmishOrder struct {
	text    string
	target  string
	seconds int
}

func (c SkirmishConfig) order(i int) skirmishOrder {
	last := i == c.Objectives-1
	switch {
	case c.Kind == Defence || c.Kind == Breakthrough && last:
		return skirmishOrder{text: "Hold the position for 90 s", seconds: defenceSeconds}
	case c.Kind == Raid && last:
		return skirmishOrder{text: "Reach extraction"}
	case c.Kind == Breakthrough && i == 0:
		return skirmishOrder{text: "Secure the crossing for 15 s", seconds: captureSeconds}
	}
	// Change the target sequence without rerolling the terrain on a loadout change.
	trucks := skirmishOrder{text: "Destroy both trucks", target: "TRUCK"}
	guns := skirmishOrder{text: "Destroy both anti-tank guns", target: "PAK"}
	bunkers := skirmishOrder{text: "Destroy both pillboxes", target: "CAS"}
	if c.Kind == Raid {
		if i%2 == 0 {
			return trucks
		}
		if (c.Seed>>uint(i/2))&1 != 0 {
			return guns
		}
		return bunkers
	}
	targets := [...]skirmishOrder{bunkers, guns, trucks}
	return targets[(i-1+int(c.Seed%3))%len(targets)]
}

func NewSkirmish(c SkirmishConfig, difficulty int) *World {
	return newSkirmish(c, difficulty, false, &SkirmishPlan{Generated: true})
}
func newSkirmish(c SkirmishConfig, difficulty int, legacy bool, plan *SkirmishPlan) *World {
	if !c.valid() || c.Winter && (plan == nil || !plan.Generated) || difficulty < 0 || difficulty > 2 {
		return nil
	}
	c.Vehicles = slices.Clone(c.Vehicles)
	b := &Battle{
		legacyRoads: legacy, Mode: Skirmish, Skirmish: &c, Count: len(c.Vehicles),
		Done: make([]bool, c.Objectives), Held: make([]int, c.Objectives),
		Damage: map[int]int{}, BridgeHP: 300, Fast: 1,
	}
	w := &World{Battle: b, Mission: -1, Difficulty: difficulty, seed: uint32(c.Seed) ^ uint32(c.Seed>>32)}
	b.inherit()
	r := rand.New(rand.NewPCG(c.Seed, 1944))
	var road *skirmishRoad
	open := plan != nil
	if open {
		b.Plan = &SkirmishPlan{Generated: plan.Generated}
		b.assignSectors()
		if plan.Generated {
			road = w.generateField(c.Seed, c.Objectives)
		} else {
			road = w.skirmishSector(r, c.Objectives)
		}
	} else {
		road = w.skirmishRoute(r, c.Objectives)
	}
	if road == nil {
		return nil
	}
	column, route := road.column, road.points
	b.skirmishSites = road.sites
	op := &Operation{
		ID: "SKM", Title: c.Kind + " · " + w.Atlas().Sector(route[0]), Date: "Skirmish",
		Start: atlasXY(route[0]), Victory: "Complete the objectives in order", Defeat: "Platoon lost",
	}
	if c.Winter {
		op.Phase = 4 // Frozen roads and short days.
		op.Date = "Ardennes skirmish"
	}
	if open {
		op.Victory = "Complete the objectives in any order"
		if c.Kind == Raid {
			op.Victory = "Destroy the targets in any order, then reach extraction"
		}
	}
	for i, p := range route[1:] {
		op.Objectives = append(op.Objectives, Goal{Type: "P", Text: c.order(i).text, XY: atlasXY(p)})
	}
	b.operation = op
	b.initDepots()
	w.initCamps()
	b.setSupport()
	w.Flag = w.Target()
	dir := column[0].Sub(column[1]).Unit()
	for i, role := range c.Vehicles {
		p := column[i]
		u := w.spawnAlly(role, p)
		if legacy && !w.Passable(p, u) {
			w.place(u, p)
		}
		u.Yaw, u.Aim, u.Mount.Yaw = dir.Heading(), dir.Heading(), dir.Heading()
	}
	approach := func(i int) Vec {
		if open {
			return route[0]
		}
		return route[i]
	}
	for i, p := range route[1:] {
		w.skirmishDefenders(r, i, p, approach(i))
	}
	// Append new teams after the original roster to keep saved target indices stable.
	for i, p := range route[1:] {
		if i%2 == 1 {
			continue
		}
		dir := p.Sub(approach(i)).Unit()
		right := V(-dir.Z, dir.X)
		role, group := "INF", 200+i
		pos := p.Add(right.Mul(50))
		if i > 0 {
			role = "PZG"
		}
		if c.Kind == Defence {
			pos = p.Add(dir.Mul(170))
			group = reserveGroup + i
		}
		u := w.spawn(Jeep, pos.X, pos.Z, true)
		u.Role, u.Group = role, group
		u.Yaw = approach(i).Sub(pos).Heading()
		u.Aim = u.Yaw
		if c.Kind == Defence {
			u.Assault, u.Arrival, u.Moving = p, pendingWave, true
		}
		w.placeSkirmishUnit(u, pos, p)
	}
	// A battery covers the junction from the far side.
	pivot := c.Objectives / 2
	axis := route[pivot+1].Sub(route[pivot]).Unit()
	if open {
		axis = route[pivot].Sub(route[0]).Unit()
	}
	at := route[pivot].Add(axis.Mul(170)).Add(V(-axis.Z, axis.X).Mul(40))
	battery := "MORT"
	if c.Winter {
		battery = []string{"WESPE", "NEB", "HUMMEL", "GRILLE"}[c.Seed%4]
	}
	crew := w.spawn(enemyType(battery), at.X, at.Z, true)
	crew.Role, crew.Group = battery, 300
	crew.HP = crew.Spec().MaxHP
	crew.Aim = route[pivot].Sub(at).Heading()
	crew.Yaw = crew.Aim
	w.place(crew, at)
	if !w.Passable(crew.Pos, crew) {
		w.place(crew, route[pivot])
	}
	if open {
		// Each sector can receive one armoured reinforcement. Keep it
		// distinct from the wave triggered by a defence or extraction.
		for i, p := range route[1:] {
			if b.extraction(i) {
				continue
			}
			at := p.Add(p.Sub(route[0]).Unit().Mul(320))
			u := w.spawn(PanzerIV, at.X, at.Z, true)
			u.Role, u.Group, u.Assault = "PZ4", reinforcementGroup+i, p
			u.Moving, u.Arrival = true, pendingWave
			u.Yaw = p.Sub(at).Heading()
			u.Aim = u.Yaw
			w.placeSkirmishUnit(u, at, p)
		}
	}
	w.siteNests()
	w.motorise()
	return w
}

// A blocked staging area (often at the coast) should not cause a
// counterattack to materialise inside the perimeter being defended.
func (w *World) placeSkirmishUnit(u *Unit, at, goal Vec) {
	if w.placeIf(u, at, nil) || w.Passable(u.Pos, u) {
		return
	}
	offset := at.Sub(goal)
	if w.Battle.Plan != nil && offset.Len() >= 160 {
		for range 3 {
			offset = V(-offset.Z, offset.X)
			if w.placeIf(u, goal.Add(offset), nil) {
				return
			}
		}
	}
	w.place(u, goal)
}

func (w *World) skirmishDefenders(r *rand.Rand, i int, p, from Vec) {
	c := w.Battle.Skirmish
	dir := p.Sub(from).Unit()
	right := V(-dir.Z, dir.X)
	spawn := func(role string, offset Vec, group int) *Unit {
		at := p.Add(offset)
		u := w.spawn(enemyType(role), at.X, at.Z, true)
		u.Role, u.Group = role, group
		u.HP = u.Spec().MaxHP
		u.Yaw, u.Aim = from.Sub(at).Heading(), from.Sub(at).Heading()
		w.placeSkirmishUnit(u, at, p)
		return u
	}
	tank := func() string {
		types := []string{"PZ4", "STUG", "PANTHER", "TIGER", "TIGER2"}
		if c.Winter {
			types = []string{"PZ4", "HETZER", "WIRBELWIND", "STUG", "BRUMMBAR", "PANTHER", "TIGER2"}
			return types[r.IntN(min(len(types), 3+w.Difficulty+i/2))]
		}
		return types[r.IntN(min(len(types), 2+w.Difficulty+i/2))]
	}
	order := c.order(i)
	side := float64(1 - 2*r.IntN(2))
	if order.target != "" {
		for _, d := range []float64{-1, 1} {
			offset := right.Mul(25 * d)
			if order.target == "TRUCK" {
				offset = dir.Mul(11 * d)
			}
			spawn(order.target, offset, i+1)
		}
	} else if c.Kind != Defence {
		spawn([]string{"PAK", "CAS", "MG"}[r.IntN(3)], right.Mul(30*side), 0)
	}
	if c.Kind != Defence {
		for j := range w.Difficulty + 1 {
			spawn(tank(), right.Mul(float64(35+j*26)*-side).Add(dir.Mul(float64(r.IntN(140)-70))), 0)
		}
	}
	if order.seconds == defenceSeconds || c.Kind == Raid && i == c.Objectives-1 {
		for j := range 2 + w.Difficulty {
			axis := dir
			if j%2 == 1 {
				axis = dir.Add(right.Mul(side * 1.35)).Unit()
			}
			offset := axis.Mul(float64(205 + 25*j + r.IntN(35)))
			u := spawn(tank(), offset, reserveGroup+i)
			u.Moving, u.Assault, u.Arrival = true, p, pendingWave
		}
	}
}

func (w *World) evaluateSkirmish() {
	b := w.Battle
	c := b.Skirmish
	if w.Won {
		return
	}
	if c.Minutes > 0 && w.Tick >= c.Minutes*minute {
		w.fail("Time expired")
		return
	}
	if b.Plan == nil {
		i := b.Next()
		if w.skirmishObjective(i, &b.Occupation) {
			b.Done[i] = true
			w.captured(i)
		}
	} else {
		// Resolve simultaneous captures as a batch: a tank must never be
		// dispatched to a position that fell on the very same tick.
		var complete [5]bool
		for i := range b.Done {
			if b.Available(i) {
				complete[i] = w.skirmishObjective(i, &b.Plan.Overrun[i])
				if w.Lost {
					return
				}
			}
		}
		for i, ok := range complete {
			if ok {
				b.Done[i] = true
			}
		}
		for i, ok := range complete {
			if ok {
				w.completeSector(i)
			}
		}
	}
	w.Won = !slices.Contains(b.Done, false)
	if !w.Won {
		if b.Plan != nil && !b.Available(b.Plan.Priority) {
			w.suggestSector()
		}
		w.Flag = w.Target()
	}
}

func (w *World) skirmishObjective(i int, occupation *int) bool {
	b := w.Battle
	c := b.Skirmish
	p := w.goal(i)
	radius := w.objectiveArea(i).Radius
	present := w.allies(p, radius, "") > 0
	contested := w.threats(p, radius) > 0
	order := c.order(i)
	seconds := order.seconds
	if (seconds == defenceSeconds && present || c.Kind == Raid && i == c.Objectives-1) && w.launchGroup(reserveGroup+i) {
		w.Cues.Radio = true
		w.Notify("Counterattack · " + w.Atlas().Sector(p))
	}
	switch {
	case seconds > 0:
		if present && !contested {
			b.Held[i] += 15
		} else if seconds == captureSeconds {
			b.Held[i] = 0
		}
		if seconds == defenceSeconds && !present && contested && b.Held[i] > 0 {
			*occupation += 15
			if *occupation >= 30*60 {
				w.fail("Position overrun")
				return false
			}
		} else {
			*occupation = 0
		}
		return b.Held[i] >= seconds*60
	case order.target == "":
		return present
	default:
		return w.groupDown(i + 1)
	}
}

func (w *World) skirmishDispatch() string {
	b := w.Battle
	c := b.Skirmish
	i := b.Next()
	occupation := b.Occupation
	if b.Plan != nil {
		for j, ticks := range b.Plan.Overrun[:len(b.Done)] {
			if ticks > occupation {
				i, occupation = j, ticks
			}
		}
	}
	status := fmt.Sprintf("%d/%d · ", i+1, c.Objectives)
	if b.Plan != nil {
		status = fmt.Sprintf("No. %d · ", i+1)
	}
	status += w.SkirmishProgress(i)
	if c.Minutes > 0 {
		left := max(0, c.Minutes*60-w.Tick/60)
		status += fmt.Sprintf(" · %02d:%02d", left/60, left%60)
	}
	return status
}

func (w *World) SkirmishProgress(i int) string {
	b := w.Battle
	order := b.Skirmish.order(i)
	occupation := b.Occupation
	if b.Plan != nil {
		occupation = b.Plan.Overrun[i]
	}
	var status string
	switch {
	case occupation > 0:
		status += fmt.Sprintf("Retake the position within %d s", 30-occupation/60)
	case order.seconds > 0:
		status += fmt.Sprintf("Hold the area · %d/%d s", b.Held[i]/60, order.seconds)
		area := w.objectiveArea(i)
		if (b.Plan == nil || w.allies(area.Center, area.Radius, "") > 0) && w.threats(area.Center, area.Radius) > 0 {
			status += " · Contested"
		}
	case order.target != "":
		count := 0
		for _, u := range w.Units {
			if u.Enemy && u.Group == i+1 && u.HP <= 0 {
				count++
			}
		}
		label := "Trucks destroyed"
		if order.target == "PAK" {
			label = "Guns neutralized"
		} else if order.target == "CAS" {
			label = "Pillboxes destroyed"
		}
		status += fmt.Sprintf("%s · %d/2", label, count)
	default:
		status += order.text
	}
	return status
}

func (r roadAxis) dry(pivot Vec, distance float64) bool {
	for d := 0.; d <= distance; d += 8 {
		p := r.at(pivot, d)
		if !Inside(p) || Sea(p) {
			return false
		}
	}
	return true
}
