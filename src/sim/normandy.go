package sim

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const minute = 60 * 60
const (
	Campaign = "campaign"
	Single   = "mission"
	Sequence = "phase"
)

// Embedding Vec keeps the X and Z fields used by older campaign saves.
type Wreck struct {
	Vec
	Label          string
	Type           Vehicle `json:",omitempty"`
	Role           string  `json:",omitempty"`
	Yaw, Aim       float64 `json:",omitempty"`
	TurretLost     bool    `json:",omitempty"`
	Enemy, MapOnly bool
}

func (u *Unit) wreckMarker() Wreck {
	return Wreck{
		Vec: u.Pos, Type: u.Type, Role: u.Role, Yaw: u.Yaw, Aim: u.Aim,
		Label: u.Label(), Enemy: u.Enemy, MapOnly: u.Infantry() || u.Role == "GOLIATH" || u.Type == Pillbox,
		TurretLost: u.Wreck == TurretLoss,
	}
}

type Result struct {
	Relief                              WinterRelief `json:",omitzero"`
	Crews                               [9]int
	FieldScore                          int
	DeliverySite                        Vec
	Number, Day, Seconds, Losses, Score int
	Achieved                            []bool
	Damage                              map[int]int
	Wrecks                              []Wreck
	Veterans                            []Unit
	Squad                               []campaignVehicle `json:",omitempty"`
	CapturedDepots                      []string          `json:",omitempty"`
	Active                              int               `json:",omitempty"`
}
type Battle struct {
	Winter                                      *WinterFront   `json:",omitempty"`
	Assembly                                    *Assembly      `json:",omitempty"`
	Field                                       *FrontActivity `json:",omitempty"`
	EscortSlot                                  int            `json:",omitempty"` // 1-based index of the Jeep leading the evacuation.
	WinterMission                               int            `json:",omitempty"`
	Urban                                       map[int]bool   `json:",omitempty"`
	Travel                                      *travelState   `json:",omitempty"`
	legacyRoads, legacyBunkers                  bool
	skirmishSites                               []DepotSite
	Skirmish                                    *SkirmishConfig `json:",omitempty"`
	Plan                                        *SkirmishPlan   `json:",omitempty"`
	operation                                   *Operation
	Waves, Raids, NextRaid, TimeShift           int
	Landfall                                    Vec
	TroopCraft                                  []LandingCraft `json:",omitempty"`
	Fast                                        int
	Occupation                                  int
	Liaison, Secured, Recon                     bool
	Number, Day, Start, Count                   int
	Mode                                        string
	History                                     []Result
	Reserve                                     map[int]campaignVehicle `json:",omitempty"`
	Replaced                                    []Wreck                 `json:",omitempty"`
	Done                                        []bool
	Held                                        []int
	Damage                                      map[int]int
	inherited                                   map[int]int
	Logistics                                   Logistics
	Calls                                       [fireModeCount]int
	FireNames                                   [fireModeCount]string
	BridgeHP, LCT, Breaches, Prisoners, Penalty int
	Reason                                      string
	Flail                                       bool
	Mines                                       []Vec
	Smoke                                       Vec
	SmokeUntil, Round                           int
}

func (b *Battle) Op() *Operation {
	if b.operation != nil {
		return b.operation
	}
	return &Normandy.Missions[b.Number-1]
}
func (w *World) goal(i int) Vec { return w.Battle.Op().Objectives[i].XY.Pos() }
func (b *Battle) Required(i int) bool {
	return b.Op().Objectives[i].Type == "P" || b.Number == 42 && b.Start == 2
}
func (b *Battle) Next() int {
	// Until one rescue succeeds, lead with the longer approach. Both
	// alternatives remain visible and can be completed in either order.
	if b.Winter != nil && b.WinterMission == 23 && len(b.Done) == 3 && !b.Done[0] && !b.Done[1] {
		return 0
	}
	if b.Plan != nil && b.Available(b.Plan.Priority) {
		return b.Plan.Priority
	}
	for i := range b.Op().Objectives {
		if b.Required(i) && !b.Done[i] {
			return i
		}
	}
	for i, done := range b.Done {
		if !done {
			return i
		}
	}
	return 0
}
func (b *Battle) NextMission() int {
	if b.WinterMission > 0 {
		if b.Mode == Ardennes && b.WinterMission+1 < len(winterPlans) {
			return b.WinterMission + 1
		}
		return 0
	}
	n := b.Number
	if n == 0 || n >= len(Normandy.Missions) || b.Mode == Single || b.Mode == Sequence && Normandy.Missions[n].Phase != b.Op().Phase {
		return 0
	}
	if b.Mode == Campaign && n <= LastLanding {
		return LastLanding + 1
	}
	return n + 1
}

// Losses stay at the destruction site, independently of the last radio contact.
func (w *World) BattleWrecks(yield func(Wreck) bool) {
	for _, v := range w.Battle.Replaced {
		if !yield(v) {
			return
		}
	}
	for _, u := range w.Units {
		if !u.Enemy && (u.Infantry() || u.Detail != nil) {
			continue
		}
		if u.HP <= 0 && !u.Escaped && u.Arrival <= w.Tick && !yield(u.wreckMarker()) {
			return
		}
	}
}

func (w *World) Result() Result {
	b := w.Battle
	r := Result{Number: b.Number, Day: b.Day, Seconds: w.Tick / 60, Achieved: append([]bool(nil), b.Done...), Damage: map[int]int{}, Score: -b.Penalty}
	if b.WinterMission > 0 {
		r.Number = b.WinterMission
	}
	for id, hp := range b.Damage {
		if old, ok := b.inherited[id]; !ok || old != hp {
			r.Damage[id] = hp
		}
	}
	if b.Winter != nil {
		r.Relief = w.winterRelief()
		r.Score += w.winterBonus()
	}
	if b.Mode == Campaign || b.Mode == Ardennes && b.Winter != nil {
		r.Squad, r.Active = w.campaignSquad(), w.Active
		if a := b.Assembly; a != nil {
			r.Crews = a.Experience
			for i, v := range r.Squad {
				r.Crews[a.Crews[i]] = v.Experience
			}
		}
		if b.Field != nil {
			r.FieldScore = b.Field.Delivered
			r.DeliverySite = b.Field.DeliverySite
			r.Score += 50 * r.FieldScore
		}
		for _, d := range b.Logistics.Sites {
			if d.Captured() {
				r.CapturedDepots = append(r.CapturedDepots, d.ID)
			}
		}
	} else if b.Number == 28 {
		for _, u := range w.Units[:b.Count] {
			if u.HP == 0 {
				continue
			}
			old := *u
			old.Path = nil
			old.Directive = Directive{}
			old.CurrentOrder, old.Queue = nil, nil
			old.ReplaceAt = max(0, old.ReplaceAt-w.Tick)
			r.Veterans = append(r.Veterans, old)
		}
	}
	for i, ok := range b.Done {
		if ok {
			r.Score += 100
			if b.Op().Objectives[i].Type == "S" {
				r.Score += 50
			}
		}
	}
	for v := range w.BattleWrecks {
		if !v.Enemy {
			r.Losses++
		}
		r.Wrecks = append(r.Wrecks, v)
	}
	return r
}
func (w *World) Advance() *World {
	if !w.Won || w.Battle == nil || w.Battle.NextMission() == 0 {
		return nil
	}
	b := w.Battle
	if b.WinterMission > 0 {
		return PrepareArdennes(b.NextMission(), w.Difficulty, Ardennes, append(slices.Clone(b.History), w.Result()))
	}
	if b.Assembly != nil {
		return w.Muster()
	}
	return Deploy(b.NextMission(), w.Difficulty, b.Mode, 0, append(b.History, w.Result()))
}
func (w *World) Restart() *World {
	if b := w.Battle; b != nil && b.Mode != Training {
		if b.WinterMission > 0 {
			return winterDeployment(b.WinterMission, w.Difficulty, b.Mode, b.History, b.Assembly)
		}
		if b.Skirmish != nil {
			return newSkirmish(*b.Skirmish, w.Difficulty, b.legacyRoads, b.Plan)
		}
		return deployNormandy(b.Number, w.Difficulty, b.Mode, b.Start, b.History, b.Assembly)
	}
	return Mission(w.Mission, w.Difficulty)
}

type Entry struct {
	Name          string
	Skip, Minutes int
}

func Entries(n int) []Entry {
	e := []Entry{{"Mission start", 0, 0}, {"At contact", 0, 0}}
	switch n {
	case 14:
		e = append(e, Entry{"Montebourg", 2, 14}, Entry{"Valognes", 3, 24})
	case 19:
		e = append(e, Entry{"Day 2 · Odon", 1, 10}, Entry{"Day 3 · Hill 112", 2, 20}, Entry{"Day 4 · Bridge defense", 3, 30})
	case 30:
		e = append(e, Entry{"Avranches", 1, 12}, Entry{"Pontaubault", 2, 16})
	case 40:
		e = append(e, Entry{"Day 2 · Siege", 2, 12}, Entry{"Day 3 · Relief", 2, 24})
	case 42:
		e = append(e, Entry{"Pursuit to the Touques", 2, 18})
	}
	return e
}

var days = []int{0, 606, 606, 606, 606, 606, 607, 607, 607, 608, 610, 612, 613, 614, 609, 614, 617, 621, 625, 626, 703, 704, 707, 708, 710, 711, 718, 718, 725, 728, 730, 730, 805, 802, 807, 807, 809, 811, 814, 818, 818, 819, 817, 825, 824, 910}

// One token per vehicle in the initial armoured formation.
var formations = []string{"",
	"DD DD DD DD", "M4 M4 M4 M4 M4 M4", "DD DD DD DD AVRE CRAB", "DD DD DD DD AVRE", "FIREFLY FIREFLY FIREFLY DD DD AVRE",
	"M4 M4 M4", "M4 M4 M4 M4 M4", "M4 M4 M4 M4", "FIREFLY FIREFLY FIREFLY M4 M4 M4", "M4 M4 M4 M4",
	"M4 M4 M4 M4 M4 M4", "FIREFLY FIREFLY CROMWELL CROMWELL CROMWELL", "FIREFLY M4 M4 M4", "M4 M4 M4 M4 M4", "M4 M4 M4 M4",
	"CRAB CRAB AVRE AVRE AVRE AVRE", "M4A1 M4 M4 M4 M4 M4", "M4 M4 M4 M4 ACHILLES ACHILLES", "M4 M4 M4 M4 M4 M4 FIREFLY",
	"M4 M4 M4 M4", "M4 M4 M4 M4 CROC CROC", "M4 M4 M4 M4 M10 M10", "M4 M4 M4 M4 DOZER", "M4 M4 M4 M4 CHURCHILL CHURCHILL CHURCHILL", "M4 M4 M4 DOZER",
	"M4 M4 M4 M4 M4 M4 M4 FIREFLY FIREFLY", "M4 M4 M4 M4 M4", "RHINO M4 M4 M4 M4 M4 M4", "M4 M4 M4 M4 M4", "M4A1 M4 M4 M4 M4 M4 M4",
	"M4 M4 M4 M4 AC", "M4 M4 M4", "M4 M4 M4 M4", "M4 M4 M4 M4 M4 M10 M10", "FIREFLY FIREFLY FIREFLY FIREFLY M4 M4 M4",
	"M4 M4 M4 M4 M4 M4", "M4A2 M4 M4 M4 M4 M4 M10 M10", "M4 M4 M4 M4 M4 M4", "M4 M4 M4 M4 M4", "M4 M4 M4 M4 M4 M4 FIREFLY",
	"M4 M4 M4 M4", "FIREFLY FIREFLY FIREFLY CROMWELL CROMWELL", "M4 M4 M4 M4", "M4 M4 M4 M4 M4", "CRAB CRAB CRAB AVRE AVRE AVRE AVRE CROC CROC",
}
var forceRE = regexp.MustCompile(`([0-9]+) × ([A-Z0-9]+)`)

// Keep the original tank shortcuts and reserve slots for reinforcements.
func formation(n int) []string {
	roles := strings.Fields(formations[n])
	limit := 9
	if n == 7 || n == 36 || n == 40 {
		limit -= 2
	}
	if n <= LastLanding || len(roles) >= limit {
		return roles
	}
	roles = append(roles, "JEEP")
	if len(roles) < limit && !slices.Contains(roles, "AC") {
		roles = append(roles, "AC")
	}
	// Keep the original numbered crews and add support at the rear.
	switch n {
	case 8:
		roles = append(roles, "M21")
	case 11:
		roles = append(roles, "M3")
	case 25:
		roles = append(roles, "M8")
	case 33:
		roles = append(roles, "M16")
	}
	return roles
}

func (w *World) spawnAlly(role string, p Vec) *Unit {
	u := newAlly(role, p)
	w.Units = append(w.Units, u)
	return u
}

func newAlly(role string, p Vec) *Unit {
	k := Sherman
	switch role {
	case "M3", "M21", "M16":
		k = HalfTrack
	case "M24", "M8", "AC":
		k = Stuart
	case "M5":
		k, role = Stuart, ""
	case "JEEP":
		k, role = Jeep, ""
	}
	u := &Unit{Type: k, Role: role, Pos: p, Equipment: stocked(),
		Ammo: FullAmmo, Experience: trained, Pitch: -.001, Mount: Sight{Pitch: -.021}}
	if k == HalfTrack {
		u.Pitch = -.018
	}
	u.HP = u.Spec().MaxHP
	return u
}

func deployment(n int) string {
	return deploymentList(Battle{Number: n}, formation(n))
}

func (w *World) NextDeployment() string {
	if w.Winter() && w.Battle.NextMission() > 0 {
		return w.Atlas().Missions[w.Battle.NextMission()-1].Allies
	}
	b := Battle{Number: w.Battle.NextMission(), Mode: Campaign}
	if b.Number == 0 {
		return ""
	}
	roles := Issue(b.Number).Standard
	slices.Sort(roles)
	return deploymentList(b, roles)
}

func deploymentList(b Battle, roles []string) string {
	names := map[string]string{
		"M4": "M4 Sherman", "DD": "Sherman DD", "M4A1": "M4A1 Sherman", "M4A2": "M4A2 Sherman",
		"M5": "M5 Stuart", "M24": "M24 Chaffee", "M105": "M4 (105)", "JUMBO": "M4A3E2 Jumbo",
		"M18": "M18 Hellcat", "M36": "M36 Jackson", "M10": "M10 Wolverine", "CRAB": "Sherman Crab",
		"FIREFLY": "Firefly", "CROMWELL": "Cromwell", "CROC": "Crocodile",
		"CHURCHILL": "Churchill", "ACHILLES": "Achilles", "RHINO": "Sherman Rhino",
		"DOZER": "Sherman Dozer", "AC": "armored car", "JEEP": "Willys Jeep",
	}
	var parts []string
	for len(roles) > 0 {
		role := roles[0]
		count := 1
		for count < len(roles) && roles[count] == role {
			count++
		}
		name := names[role]
		if name == "" {
			name = newAlly(role, Vec{}).Label()
		}
		parts = append(parts, fmt.Sprintf("%d × %s", count, name))
		roles = roles[count:]
	}
	b.setSupport()
	if b.FireNames[Naval] != "" {
		parts = append(parts, "Naval support")
	}
	if b.FireNames[Strafe] != "" {
		parts = append(parts, "Air support")
	}
	return strings.Join(parts, " · ")
}

func (u *Unit) Label() string {
	if u.Uncertain() {
		return "Unidentified"
	}
	switch u.Role {
	case "M24", "M8", "M3", "M16", "M21":
		return u.Spec().Name
	case "RIFLES":
		return "Rifle team"
	case "AT3", "AT57", "AT6":
		return u.Gun().Name + " AT gun"
	case "PAK":
		if !u.Enemy {
			return "Allied AT gun"
		}
		return "PaK 40"
	case "STUG":
		return "StuG III"
	case "PZ4":
		return "Panzer IV"
	case "HETZER":
		return "Hetzer"
	case "BRUMMBAR":
		return "Brummbär"
	case "WIRBELWIND":
		return "Wirbelwind"
	case "NEB":
		return "Nebelwerfer"
	case "WESPE":
		return "Wespe"
	case "HUMMEL":
		return "Hummel"
	case "GRILLE":
		return "Grille"
	case "M105":
		return "M4 (105)"
	case "JUMBO":
		return "M4A3E2 Jumbo"
	case "ERSATZ":
		return "Ersatz M10"
	case "DECOY":
		return "Disguised Jeep"
	case "INF":
		if u.Garrison != 0 {
			return "House garrison"
		}
		if !u.Enemy {
			return "Allied infantry"
		}
	case "MG":
		return "Machine gun nest"
	case "HT":
		return "Half-track"
	case "FUEL":
		return "Fuel stock"
	case "CONVOY":
		return "Convoy truck"
	case "TRUCK":
		return "Truck"
	case "MORT":
		return "Mortar"
	}
	if u.Role == "" || u.Role == "M4" || u.Role == "AC" {
		return u.Spec().Name
	}
	return u.Role
}
func (w *World) Pilots() int {
	if w.Battle != nil {
		return w.Battle.Count
	}
	n := 0
	for _, u := range w.Units {
		if !u.Enemy && !u.Infantry() {
			n++
		}
	}
	return n
}
func (w *World) DeployPoint() Vec {
	b := w.Battle
	op := b.Op()
	if b.Number >= 1 && b.Number <= LastLanding {
		dir := w.goal(0).Sub(op.Start.Pos()).Unit()
		return w.landingLane(op.Start.Pos(), dir).Sub(dir.Mul(b.crossing()))
	}
	if b.Assembly != nil {
		return w.assemblyPoint(max(b.Number, b.WinterMission))
	}
	if b.Start == 0 {
		return op.Start.Pos()
	}
	if b.Number == 8 {
		// The usual 340 m shortcut lands among the MG teams east of
		// Pointe du Hoc. Stay on the approach road outside Maisy's barrage.
		hoc := w.goal(0)
		return hoc.Add(op.Start.Pos().Sub(hoc).Unit().Mul(1050))
	}
	e := Entries(b.Number)[b.Start]
	target := w.Target()
	from := op.Start.Pos()
	if e.Skip > 0 {
		from = w.goal(e.Skip - 1)
	}
	v := from.Sub(target)
	dist := min(340., v.Len()*.76)
	return target.Add(v.Unit().Mul(dist))
}
func Deploy(n, difficulty int, mode string, start int, history []Result) *World {
	return deployNormandy(n, difficulty, mode, start, history, nil)
}
func deployNormandy(n, difficulty int, mode string, start int, history []Result, assembly *Assembly) *World {
	if n < 1 || n > len(Normandy.Missions) || start < 0 || start >= len(Entries(n)) {
		return nil
	}
	b := &Battle{Number: n, Day: days[n], Mode: mode, Start: start, History: history, Damage: map[int]int{}, BridgeHP: 300, Flail: n == 16 || n == 45}
	b.Assembly = assembly
	if assembly != nil {
		b.Field = &FrontActivity{}
		b.fieldOrders()
	}
	op := b.Op()
	e := Entries(n)[start]
	w := &World{Battle: b, Mission: n - 1, Difficulty: max(0, min(2, difficulty)), Tick: e.Minutes * minute, seed: uint32(n) * 37}
	b.Done = make([]bool, len(op.Objectives))
	b.Held = make([]int, len(b.Done))
	for i := range e.Skip {
		b.Done[i] = true
	}
	b.inherit()
	for id, hp := range b.inherited {
		b.Damage[id] = hp
	}
	for _, r := range history {
		if r.Number == 4 && n == 16 && len(r.Achieved) > 4 && r.Achieved[4] {
			b.Recon = true
			w.Notify("Juno reconnaissance · Radar station spotted")
		}
	}
	b.setSupport()
	b.initDepots()
	w.initCamps()
	w.Flag = w.Target()
	origin := w.DeployPoint()
	dir := w.Flag.Sub(origin).Unit()
	right := V(-dir.Z, dir.X)
	roles := formation(n)
	var squad []campaignVehicle
	if assembly != nil {
		roles = assembly.Roles
		w.Active = assembly.Lead
	} else {
		squad = b.incomingSquad()
	}
	if len(squad) > 0 {
		roles = make([]string, len(squad))
		for i, v := range squad {
			roles[i] = v.Code
		}
		w.Active = history[len(history)-1].Active
	}
	for i, role := range roles {
		p := origin.Add(right.Mul(float64((i+1)/2*(1-2*(i%2))) * 9)).Sub(dir.Mul(float64((i+1)/2) * 10))
		if n == 22 {
			p = origin.Add(dir.Mul(10 * float64(i)))
		}
		u := w.spawnAlly(role, p)
		if assembly != nil {
			u.Experience = assembly.Experience[assembly.Crews[i]]
		}
		u.Landing = n <= LastLanding && Sea(p)
		w.placeIf(u, p, func(at Vec) bool {
			for _, d := range b.Logistics.Sites {
				if at.Sub(d.XY.Pos()).Len() <= BlockRadius {
					return false
				}
			}
			return true
		})
		u.Yaw = dir.Heading()
		u.Aim = u.Yaw
		u.Mount.Yaw = u.Yaw
		if len(squad) > 0 {
			squad[i].apply(u)
			continue
		}
		if n == 36 || n == 40 {
			u.Ammo = 24
		}
		if e.Skip > 0 {
			u.Ammo -= 4 * e.Skip
			u.Fuel -= float64(e.Skip) * 10
		}
	}
	b.Count = len(w.Units)
	if len(squad) > 0 {
		w.transferCrew()
	} else if assembly == nil && n == 29 && len(history) > 0 && history[len(history)-1].Number == 28 {
		// Fill tank slots in order of survival, and return scouts to their
		// own chassis even when the number of tank slots changes.
		nextTank := 0
		for _, v := range history[len(history)-1].Veterans {
			i := nextTank
			if v.IsTank() {
				nextTank++
			} else {
				i = slices.IndexFunc(w.Units, func(u *Unit) bool { return u.Type == v.Type && u.Role == v.Role })
			}
			if i < 0 || i >= b.Count || w.Units[i].Type != v.Type {
				continue
			}
			u := w.Units[i]
			u.Shells = v.Shells
			u.HP, u.Ammo, u.Equipment, u.Role = v.HP, v.Ammo, v.Equipment, v.Role
		}
	}
	w.launchCraft(false)
	for j, g := range op.Enemies {
		if strings.HasPrefix(g.Composition, "MINE") {
			for k := range 7 {
				p := g.XY.Pos().Add(right.Mul(float64(k-3) * 14))
				for j := 0; j < 32 && !w.canCross(p, w.Player()); j++ {
					p = p.Add(dir.Mul(-1))
				}
				if !w.canCross(p, w.Player()) {
					p = g.XY.Pos()
				}
				b.Mines = append(b.Mines, p)
			}
			continue
		}
		forts, nests, squads := 0, 0, 0
		battery := g.battery()
		var front Vec
		if battery {
			front = w.approach(g.XY.Pos()).Sub(g.XY.Pos()).Unit()
		}
		for _, part := range forceRE.FindAllStringSubmatch(g.Composition, -1) {
			count, _ := strconv.Atoi(part[1])
			role := part[2]
			count = max(1, int(math.Round(float64(count)*[]float64{.7, 1, 1.3}[w.Difficulty])))
			if role == "GOLIATH" || n == 7 && role == "PZ4" || n == 11 && role == "STUG" || n == 16 && role == "FLAK20" {
				count, _ = strconv.Atoi(part[1])
			}
			for range count {
				p := g.XY.Pos()
				u := w.spawn(enemyType(role), p.X, p.Z, true)
				u.Role = role
				if battery && u.Type == Pillbox {
					if role == "MG" {
						p = batterySlot(p, front, nests, true)
						nests++
					} else {
						p = batterySlot(p, front, forts, false)
						forts++
					}
				} else if battery && u.Infantry() {
					// Disperse rifle squads between the gun line and the wire.
					side := float64(2*(squads%2) - 1)
					p = p.Add(V(-front.Z, front.X).Mul(side * (6 + float64(squads/2)*11))).Add(front.Mul(15 + float64(squads%3)*3))
					squads++
				} else if (n == 4 || n == 5) && j == 0 {
					// WN31 and Cod cover the exit from either side. Leave
					// the road open even when their guns are silenced.
					if n == 5 {
						p = b.Landfall.Add(dir.Mul(codDepth))
					}
					side := float64(2*(forts%2) - 1)
					p = p.Add(right.Mul(side * float64(30+forts/2*12))).Sub(dir.Mul(float64(forts%3) * 7))
					forts++
				} else if n <= LastLanding && u.Fortification() {
					// Separate adjacent firing positions across the beach instead
					// of stacking the next gun immediately behind the first one.
					axis := p.Sub(w.goal(0)).Unit()
					if axis.Len() < .5 {
						axis = dir
					}
					offset := float64((forts+1)/2*(1-2*(forts%2))) * 18
					p = p.Add(V(-axis.Z, axis.X).Mul(offset))
					forts++
				}
				u.Group = j + 1
				u.Arrival, u.Assault = w.wave(j + 1)
				u.Moving = u.Assault != (Vec{})
				u.Aim = origin.Sub(p).Heading()
				if battery {
					u.Aim = front.Heading()
				}
				u.Yaw = u.Aim
				if n == 26 && j < 2 {
					u.HP = u.HP * 3 / 10
				}
				if e.Skip > 0 {
					for x := range e.Skip {
						if p.Sub(w.goal(x)).Len() < 260 {
							u.Escaped = true
							u.HP = 0
						}
					}
				}
				if battery && u.Type == Pillbox {
					w.placeIf(u, p, offRoad)
				} else {
					w.place(u, p)
				}
			}
		}
	}
	w.guardBatteries()
	if n <= LastLanding {
		w.fortifyBeach()
	}
	w.siteNests()
	w.motorise()
	if n <= LastLanding {
		w.launchInfantry()
	}
	if b.Recon {
		for _, u := range w.Units {
			if u.Enemy && !u.Moving {
				u.Last = u.Pos
				u.SeenAt = 1
			}
		}
	}
	w.Flag = w.Target()
	w.defendStreets()
	if b.Field != nil {
		w.startField()
		w.Flag = w.Target()
	}
	return w
}
func (b *Battle) inherit() {
	b.inherited = map[int]int{}
	for _, r := range b.History {
		if r.Day > b.Day {
			continue
		}
		for id, hp := range r.Damage {
			if old, ok := b.inherited[id]; !ok || hp < old {
				b.inherited[id] = hp
			}
		}
	}
}
func enemyType(role string) Vehicle {
	switch role {
	case "ERSATZ", "TIGER", "TIGER2", "JPANTHER", "PANTHER":
		return Tiger
	case "HETZER", "WIRBELWIND", "WESPE", "HUMMEL", "GRILLE", "BRUMMBAR", "PZ4", "JPZ4", "STUG", "BECKER":
		return PanzerIV
	case "DECOY", "HT", "AC", "FRTANK":
		return PanzerII
	case "TRUCK":
		return Truck
	case "INF", "PZG", "PSK", "SNP", "MORT", "GOLIATH":
		return Jeep
	default:
		return Pillbox
	}
}
func (w *World) place(u *Unit, center Vec) {
	w.placeIf(u, center, nil)
}
func (w *World) placeIf(u *Unit, center Vec, accept func(Vec) bool) bool {
	for j := range 500 {
		p := center
		if j > 0 {
			p = p.Add(Forward(float64(j) * 2.39996).Mul(4 * math.Sqrt(float64(j))))
		}
		if !w.Passable(p, u) {
			continue
		}
		// Tanks can drive through hedges, but until they move a hedge
		// across the sight blinds the crew in every direction.
		free := true
		for o := range w.Near(p, p, 1.3) {
			if o.Kind == Hedge && o.Blocks(p, 1.3) {
				free = false
				break
			}
		}
		for _, v := range w.Units {
			if v != u && v.Pos.Sub(p).Len() < 7 {
				free = false
				break
			}
		}
		if free && (accept == nil || accept(p)) {
			u.Pos = p
			return true
		}
	}
	return false
}

func (b *Battle) setSupport() {
	navy, air := false, false
	switch b.Number {
	case 1, 2, 3, 4, 5, 14, 17, 45:
		navy = true
	}
	switch b.Number {
	case 13, 17, 22, 26, 28, 29, 34, 37:
		air = true
	}
	air = air || winterAirSupport(b.WinterMission)
	heavy := true
	if c := b.Skirmish; c != nil {
		heavy, navy, air = c.Heavy > 0, c.Naval > 0, c.Air > 0
	}
	b.FireNames = [fireModeCount]string{LightArtillery: "75 mm", Barrage: "105 mm"}
	if heavy {
		b.FireNames[Concentrated] = "155 mm"
	}
	if navy {
		b.FireNames[Naval] = "380 mm"
	}
	b.Calls = [fireModeCount]int{}
	for _, m := range b.batteries() {
		b.Calls[m] = Unlimited
	}
	if air {
		b.loadAircraft()
	}
}

func (w *World) TimeScale() int {
	if w.Battle != nil {
		return max(1, w.Battle.Fast)
	}
	return 1
}

func (w *World) resumeNormalSpeed() {
	if w.Battle != nil {
		w.Battle.Fast = 1
	}
}
