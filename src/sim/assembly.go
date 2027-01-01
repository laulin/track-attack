package sim

import "slices"

// Crew IDs occupy a stable pool even when the platoon shrinks or changes order.
// The draft belongs to the new operation, after the outgoing result is sealed.
type Assembly struct {
	Winter     int `json:",omitempty"`
	Editing    bool
	Roles      []string
	Crews      [9]int
	Experience [9]int
	Lead       int
}

type Establishment struct {
	Standard, Choices []string
	Minimum, Maximum  int
}

func Issue(n int) Establishment {
	e := Establishment{Standard: formation(n), Minimum: 2, Maximum: 9}
	switch n {
	case 8:
		e.Standard = []string{"M21", "JEEP", "M4", "M4", "M8"}
	case 11:
		e.Standard = []string{"M3", "M3", "M4", "AC"}
	case 12:
		e.Standard = append(e.Standard, "M3")
	case 16, 45:
		e.Minimum = 3
	case 20:
		e.Standard = []string{"M4", "M4", "M8", "M21", "JEEP"}
	case 32:
		e.Standard = []string{"JEEP", "AC", "M4", "M4"}
	case 41:
		e.Standard = []string{"M16", "M16", "M4", "M4", "JEEP"}
	}
	pool := append([]string{}, e.Standard...)
	if n > LastLanding {
		pool = append(pool, "M4", "M5", "M10", "JEEP", "AC", "M8", "M3", "M21", "M16")
	} else {
		pool = append(pool, "DD", "M4")
	}
	for _, v := range pool {
		if !slices.Contains(e.Choices, v) {
			e.Choices = append(e.Choices, v)
		}
	}
	return e
}

// An unfinished draft may temporarily lack a specialist. Its structure,
// crew identities and models must remain valid while saved or shared.
func (a *Assembly) validate(n int, deploy bool) string {
	if a.Winter < 0 || a.Winter >= len(winterPlans) || a.Winter == 0 && (n < 1 || n > len(Normandy.Missions)) {
		return "Vehicle unavailable for this operation"
	}
	e := a.Issue(n)
	if len(a.Roles) < e.Minimum || len(a.Roles) > e.Maximum || a.Lead < 0 || a.Lead >= len(a.Roles) {
		return "Check the platoon size and starting vehicle"
	}
	var seen [9]bool
	for _, c := range a.Crews {
		if c < 0 || c >= 9 || seen[c] || a.Experience[c] < recruit || a.Experience[c] > veteran {
			return "Check crew assignments"
		}
		seen[c] = true
	}
	counts := map[string]int{}
	for _, role := range a.Roles {
		if !slices.Contains(e.Choices, role) {
			return "Vehicle unavailable for this operation"
		}
		counts[role]++
	}
	if !deploy {
		return ""
	}
	if a.Winter != 0 {
		return a.winterCheck()
	}
	switch {
	case n == 8 && counts["M21"] == 0:
		return "Take an M21 to support the assault"
	case n == 11 && counts["M3"] == 0:
		return "Take an M3 to pick up survivors"
	case n == 11 && counts["AC"]+counts["M4"]+counts["M5"]+counts["M10"] == 0:
		return "Add an escort for the transports"
	case n == 11 && counts["M3"] > 3:
		return "Up to three M3 transports available"
	case (n == 16 || n == 45) && (counts["CRAB"] == 0 || counts["AVRE"] < 2):
		return "Take one Crab and two AVREs"
	case n == 32 && counts["JEEP"]+counts["AC"] == 0:
		return "Take a scout for the patrol"
	case n == 41 && counts["M16"] == 0:
		return "Take an M16 to cover the bridge"
	case n != 32 && n != 41 && counts["JEEP"]+counts["M3"]+counts["M16"] == len(a.Roles):
		return "Add a vehicle with a cannon or mortar"
	}
	return ""
}

func (a *Assembly) Reset(n int) {
	a.Roles = a.Issue(n).Standard
	a.Lead = 0
	for i := range a.Crews {
		a.Crews[i] = i
	}
}

func (a *Assembly) CountRole(role string) int {
	count := 0
	for _, r := range a.Roles {
		if r == role {
			count++
		}
	}
	return count
}

// Expand from the default formation, respecting the limited supply of M3s
// on the evacuation mission. Unassigned crews stay in reserve.
func (a *Assembly) Resize(n, size int) {
	e := a.Issue(n)
	size = max(e.Minimum, min(size, e.Maximum))
	for len(a.Roles) < size {
		role := e.Standard[len(a.Roles)%len(e.Standard)]
		if role == "JUMBO" && a.CountRole("JUMBO") > 0 {
			role = "M4"
		}
		if n == 11 && role == "M3" && a.CountRole("M3") >= 3 {
			role = "M4"
		}
		a.Roles = append(a.Roles, role)
	}
	a.Roles = a.Roles[:size]
	a.Lead = min(a.Lead, size-1)
}

func (w *World) ReuseLayout() {
	b := w.Battle
	if len(b.History) == 0 {
		return
	}
	e := b.Assembly.Issue(b.Number)
	a := b.Assembly
	a.Reset(b.Number)
	old := b.History[len(b.History)-1].Squad
	if len(old) == 0 {
		return
	}
	a.Roles = make([]string, max(e.Minimum, min(len(old), e.Maximum)))
	for i := range a.Roles {
		a.Roles[i] = e.Standard[i%len(e.Standard)]
		if i < len(old) && slices.Contains(e.Choices, old[i].Code) {
			a.Roles[i] = old[i].Code
		}
	}
}

func Prepare(n, difficulty int, history []Result) *World {
	return prepareOperation(n, difficulty, Campaign, history)
}

func prepareOperation(n, difficulty int, mode string, history []Result) *World {
	if n < 1 || n > len(Normandy.Missions) {
		return nil
	}
	a := &Assembly{Editing: true}
	a.Reset(n)
	for i := range a.Experience {
		a.Experience[i] = trained
	}
	if len(history) > 0 {
		last := history[len(history)-1]
		if last.Crews[0] != 0 {
			a.Experience = last.Crews
		} else {
			for i, v := range last.Squad {
				a.Experience[i] = v.Experience
			}
		}
	}
	return deployNormandy(n, difficulty, mode, 0, history, a)
}

func (w *World) Muster() *World {
	if !w.CanContinueCampaign() {
		return nil
	}
	if w.Winter() {
		return w.Advance()
	}
	return Prepare(w.Battle.NextMission(), w.Difficulty, append(slices.Clone(w.Battle.History), w.Result()))
}

func (w *World) DeployDraft() *World {
	b := w.Battle
	if b.Assembly == nil || !b.Assembly.Editing || b.Assembly.Check(b.Number) != "" {
		return nil
	}
	a := *b.Assembly
	a.Editing = false
	a.Roles = slices.Clone(a.Roles)
	if w.Winter() {
		return winterDeployment(b.WinterMission, w.Difficulty, b.Mode, b.History, &a)
	}
	return deployNormandy(b.Number, w.Difficulty, b.Mode, 0, b.History, &a)
}

func AssemblySite(n int) DepotSite {
	for _, d := range depotSites[n] {
		if d.isCamp() && d.After == 0 {
			return d
		}
	}
	return DepotSite{Name: "Landing craft", XY: Normandy.Missions[n-1].Start}
}

// Prefer the rear approach, keeping the capture circle clear. Test the actual
// terrain again during the drive because roads and enemies can change.
func (w *World) assemblyPoint(n int) Vec {
	if w.Winter() {
		if n == w.Battle.WinterMission {
			return w.Battle.Op().Start.Pos()
		}
		return w.Atlas().Missions[n-1].Start.Pos()
	}
	site := AssemblySite(n)
	p := site.XY.Pos()
	op := Normandy.Missions[n-1]
	start := op.Start.Pos()
	// The outgoing battlefield cannot see the next operation's positions.
	// Keep the entire column out of range of the authored opening ambush.
	margin := 420.
	if n == 37 {
		// Use the forest north of the camp. The Panthers have a clear
		// line of fire over the southern road, even at long range.
		q := p.Add(V(0, -450))
		if w.Passable(q, &Unit{Type: Sherman}) && w.threats(q, 120) == 0 {
			return q
		}
		margin = 700
	}
	clearance := func(q Vec) float64 {
		d := margin
		for _, enemy := range op.Enemies {
			d = min(d, q.Sub(enemy.XY.Pos()).Len())
		}
		return d
	}
	best, room := start, 0.
	dir := start.Sub(p).Unit()
	if dir.Len() < .5 {
		dir = V(1, 0)
	}
	for _, radius := range []float64{105, 180, 300, 480} {
		for _, turn := range []float64{0, .65, -.65, 1.3, -1.3, 2, -2, 3.14} {
			q := p.Add(Forward(dir.Heading() + turn).Mul(radius))
			if Inside(q) && w.Passable(q, &Unit{Type: Sherman}) && w.threats(q, 120) == 0 {
				d := clearance(q)
				if d >= margin {
					return q
				}
				if d > room {
					best, room = q, d
				}
			}
		}
	}
	return best
}

func (w *World) TravelTarget() Vec {
	if w.Battle.Liaison || w.Battle.NextMission() == 0 {
		return w.Flag
	}
	if w.Battle.Assembly == nil {
		return w.Atlas().Missions[w.Battle.NextMission()-1].Start.Pos()
	}
	return w.assemblyPoint(w.Battle.NextMission())
}

// Preview only. Confirming manual travel leaves all driving orders intact.
func (w *World) TransferRoute() []Vec {
	return w.roadRoute(w.Player(), w.TravelTarget())
}

func (a *Assembly) Check(n int) string { return a.validate(n, true) }

// A practice run has the same field orders, without touching campaign progress.
func PrepareSingle(n, difficulty int) *World {
	return prepareOperation(n, difficulty, Single, nil)
}

func (a *Atlas) FieldOpening(n int) MissionOpening {
	if a.Winter {
		b := &Battle{WinterMission: n, Winter: &WinterFront{}, Day: winterDays[n], Mode: Ardennes, Done: make([]bool, len(winterPlans[n].tasks)), BridgeHP: 300}
		w := World{Battle: b}
		w.winterSetup(n)
		return w.Opening()
	}
	b := &Battle{Number: n, Day: days[n], Mode: Campaign, Assembly: &Assembly{}, Field: &FrontActivity{}, Done: make([]bool, len(a.Missions[n-1].Objectives)), Damage: map[int]int{}, BridgeHP: 300}
	b.fieldOrders()
	w := World{Battle: b, atlas: a}
	m := w.Opening()
	if n == 11 {
		// Match the nearest pickup in the deployed operation. All three
		// groups form a line perpendicular to the approach.
		m.Target = m.Target.Add(m.Start.Sub(m.Target).Unit().Mul(235))
	}
	return m
}
