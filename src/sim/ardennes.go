package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"

	source "trackattack/docs/ardennes_campaign"
)

const (
	Ardennes       = "ardennes"
	ArdennesSingle = "ardennes-mission"
)

// Keep the existing XY conversion and tile numbering. North is Z=4000
// and south is Z=30000. The winter grid numbers rows from the north.
const winterNorth = Depth - 26000

type winterGroup struct {
	Side  string `json:"camp"`
	Count int    `json:"nombre"`
	Type  string
	X, Y  float64
}
type winterMission struct {
	Number int    `json:"numero"`
	Site   string `json:"lieu"`
	Base   string
	Groups []winterGroup `json:"groupes"`
}
type winterMap struct {
	atlas    *Atlas
	pocket   []XY
	missions []winterMission
	names    map[string]string
	control  map[string]string
}

var winterData = sync.OnceValue(readWinterMap)

func ArdennesAtlas() *Atlas { return winterData().atlas }

func readWinterMap() *winterMap {
	var data struct {
		Pocket []XY `json:"poche_bastogne"`
		Places []struct {
			Place
			Control string `json:"controle"`
		} `json:"lieux"`
		Rivers []struct {
			Width  float64 `json:"largeur"`
			Points []XY
		} `json:"rivieres"`
		Woods    []Zone `json:"forets"`
		Fronts   []struct{ Points []XY }
		Missions []winterMission
	}
	var roads struct {
		Roads []struct {
			Width  float64
			Points []XY
		}
	}
	if err := json.Unmarshal(source.Data, &data); err != nil {
		panic(err)
	}
	if err := json.Unmarshal(source.Roads, &roads); err != nil {
		panic(err)
	}
	a := &Atlas{Winter: true, index: map[TileID]*features{}, Places: map[string]Vec{}}
	d := &winterMap{a, data.Pocket, data.Missions, map[string]string{}, map[string]string{}}
	names := map[string]string{"crete_elsenborn": "Elsenborn Ridge", "depot_franco": "Francorchamps depot", "gare_stoumont": "Stoumont station", "neufmoulin": "Neufmoulin bridge"}
	for _, raw := range data.Places {
		l := raw.Place
		if name := names[l.ID]; name != "" {
			l.Name = name
		}
		switch l.Type {
		case "V", "B":
			l.Type = "VM"
		case "v", "P":
			l.Type = "VL"
		case "H":
			l.Type = "CT"
		}
		a.Places[l.ID] = l.Pos()
		d.names[l.ID], d.control[l.ID] = l.Name, raw.Control
		a.Locations = append(a.Locations, l)
		for _, t := range tiles(l.Pos(), l.Pos(), radius(l.Type)) {
			f := a.features(t)
			f.sites = append(f.sites, l)
		}
	}
	for _, z := range data.Woods {
		a.addWoods(z)
	}
	for _, f := range data.Fronts {
		a.Fronts = append(a.Fronts, Front{f.Points})
	}
	for _, r := range data.Rivers {
		for i := 1; i < len(r.Points); i++ {
			a.add(Strip{r.Points[i-1].Pos(), r.Points[i].Pos(), r.Width}, "river")
		}
	}
	var axes []roadAxis
	for _, r := range roads.Roads {
		var points []Vec
		for i, p := range r.Points {
			points = append(points, p.Pos())
			if i > 0 {
				a.add(Strip{points[i-1], points[i], r.Width}, "road")
			}
		}
		axes = append(axes, roadAxis{Strip{points[0], points[len(points)-1], r.Width}, points})
	}
	for _, l := range a.Locations {
		if l.Settlement() {
			a.streets(l)
		}
	}
	a.junctions()
	a.signposts(axes)
	a.frontages()
	for _, m := range d.missions {
		start := a.Places[m.Base]
		if m.Number == 28 {
			start = a.Places["clochimont"]
		}
		if m.Base == m.Site {
			start = start.Add(V(0, 220))
		}
		plan := winterPlans[m.Number]
		op := Operation{ID: fmt.Sprintf("A%02d", m.Number), Title: plan.title, Date: plan.date, Phase: plan.phase,
			Start: atlasXY(start), Allies: deploymentList(Battle{WinterMission: m.Number}, winterRoster(m.Number)), Defeat: winterDefeat(m.Number)}
		for _, task := range plan.tasks {
			id := task.place
			if id == "" {
				id = m.Site
			}
			pos, ok := a.Places[id]
			if !ok {
				panic("Unknown Ardennes objective: " + id)
			}
			op.Objectives = append(op.Objectives, Goal{"P", task.label(d.names[id]), atlasXY(pos)})
		}
		op.Victory = op.Objectives[0].Text
		a.Missions = append(a.Missions, op)
	}
	return d
}

// Control is a phase snapshot. Memorials are neutral and have no garrison.
func (a *Atlas) Control(l Place, phase int) byte {
	if !a.Winter || a.Generated || l.Type == "M" {
		return 0
	}
	s := winterData().control[l.ID]
	if phase < 0 || phase >= len(s) {
		return 0
	}
	return s[phase]
}

func (a *Atlas) addWoods(z Zone) {
	z.Type = "forest"
	a.Zones = append(a.Zones, z)
	lo, hi := z.Polygon[0].Pos(), z.Polygon[0].Pos()
	for _, xy := range z.Polygon {
		p := xy.Pos()
		lo = V(min(lo.X, p.X), min(lo.Z, p.Z))
		hi = V(max(hi.X, p.X), max(hi.Z, p.Z))
	}
	for _, t := range tiles(lo, hi, 0) {
		f := a.features(t)
		f.woods = append(f.woods, z.Polygon)
	}
}

func (a *Atlas) wooded(p Vec) bool {
	if f := a.index[TileAt(p)]; f != nil {
		for _, poly := range f.woods {
			if inPoly(p, poly, XY.Pos) {
				return true
			}
		}
	}
	return false
}

func (a *Atlas) deepWoods(p Vec) bool {
	if !a.wooded(p) || a.road(p, 4) {
		return false
	}
	for i := range 8 {
		if !a.wooded(p.Add(Forward(float64(i) * math.Pi / 4).Mul(15))) {
			return false
		}
	}
	return true
}

func (w *World) winterSetup(n int) {
	d := winterData()
	w.atlas = d.atlas
	b := w.Battle
	b.operation = &d.atlas.Missions[n-1]
	if b.Winter != nil {
		b.winterOrders()
	}
	m := d.missions[n-1]
	if b.Winter != nil && n == 28 {
		m.Base = "clochimont"
	}
	b.skirmishSites = []DepotSite{{d.names[m.Base], atlasXY(w.atlas.Places[m.Base]), VehiclePark, 0}}
}

// The scenario uses its own unit vocabulary. Keep it at the input boundary.
var winterRoles = map[string]string{
	"M10": "M10", "M36": "M36", "M18": "M18",
	"canon 3 pouces": "AT3", "canon 57 mm": "AT57", "canon 6 pounder": "AT6",
	"obusier de 105 mm": "ART", "M12 155 mm": "ART",
	"véhicule de convoi": "CONVOY", "îlot de carburant": "FUEL", "groupe d'exfiltration": "INF",
	"Panzer IV": "PZ4", "Panther": "PANTHER", "Tiger II": "TIGER2", "StuG III": "STUG",
	"half-track": "HT", "section": "INF", "PaK 40": "PAK", "Flak 88": "FLAK88",
	"Jagdpanzer IV": "JPZ4", "Jagdpanther": "JPANTHER", "Nebelwerfer": "NEB",
	"camion": "TRUCK", "casemate": "CAS", "Flak automotrice": "WIRBELWIND",
	"Panther maquillé (Ersatz M10)": "ERSATZ", "jeep déguisée": "DECOY",
}

// Issue support and specialist vehicles for new operations. In-progress
// operations keep the roster they were saved with.
func winterRoster(n int) []string {
	roles := strings.Fields(winterPlans[n].roster)
	switch n {
	case 5:
		return append(roles, "M16")
	case 8:
		// The lead gun faces the Panthers head-on along the approach.
		roles[0] = "M36"
	case 11:
		return append(roles, "M21")
	case 20:
		return append(roles, "M8")
	case 26:
		return append(roles, "M3")
	}
	return roles
}

func DeployArdennes(n, difficulty int, history []Result) *World {
	return deployArdennes(n, difficulty, Ardennes, history)
}

func ArdennesMission(n, difficulty int) *World {
	return deployArdennes(n, difficulty, ArdennesSingle, nil)
}

func deployArdennes(n, difficulty int, mode string, history []Result) *World {
	return winterDeployment(n, difficulty, mode, history, nil)
}
func winterDeployment(n, difficulty int, mode string, history []Result, a *Assembly) *World {
	if n < 1 || n >= len(winterPlans) {
		return nil
	}
	plan := winterPlans[n]
	roster := winterRoster(n)
	if a != nil {
		roster = a.Roles
	}
	b := &Battle{Assembly: a, Mode: mode, WinterMission: n, Day: winterDays[n], Count: len(roster), History: history,
		Done: make([]bool, len(plan.tasks)), Held: make([]int, len(plan.tasks)), Damage: map[int]int{}, BridgeHP: 300, Fast: 1}
	w := &World{Battle: b, Mission: -1, Difficulty: difficulty, seed: uint32(19441216 + n)}
	if a != nil {
		b.Field = &FrontActivity{}
		b.Winter = &WinterFront{}
		w.Active = a.Lead
	}
	w.winterSetup(n)
	b.inherit()
	for id, hp := range b.inherited {
		b.Damage[id] = hp
	}
	b.initDepots()
	b.Logistics.Sites[0].Held = CaptureTicks
	w.initCamps()
	b.setSupport()
	w.Flag = w.Target()
	m := winterData().missions[n-1]
	at := b.Op().Start.Pos()
	center := w.atlas.Places[m.Site]
	dir := center.Sub(at).Unit()
	if a != nil && n == 8 {
		// Face the stretch between the lead vehicle and the next bend.
		dir = V(18975, 9798.4).Sub(at).Unit()
	}
	if a != nil && n == 10 {
		dir = winterDeck(n).Sub(at).Unit()
	}
	for i, role := range roster {
		p := at.Sub(dir.Mul(float64(i) * 12))
		u := w.spawnAlly(role, p)
		if a != nil {
			u.Experience = a.Experience[a.Crews[i]]
		}
		u.Yaw, u.Aim, u.Mount.Yaw = dir.Heading(), dir.Heading(), dir.Heading()
		w.winterPlace(u, p)
	}
	spawn := func(role string, p Vec, group int) *Unit {
		u := w.spawn(enemyType(role), p.X, p.Z, true)
		u.Role, u.Group = role, group
		u.HP = u.Spec().MaxHP
		w.winterPlace(u, p)
		u.Yaw = at.Sub(u.Pos).Heading()
		u.Aim = u.Yaw
		return u
	}
	for i, g := range m.Groups {
		pos := XY{g.X, g.Y}.Pos()
		if g.Type == "mines" {
			if g.Side == "D" {
				b.Mines = append(b.Mines, pos)
			}
			continue
		}
		role := winterRoles[g.Type]
		if role == "" {
			panic("Unknown Ardennes group: " + g.Type)
		}
		for j := range g.Count {
			p := pos.Add(Forward(float64(j) * 2.4).Mul(12 * math.Sqrt(float64(j))))
			if g.Side == "A" {
				var u *Unit
				switch role {
				case "M10", "M36", "M18":
					u = w.spawnAlly(role, p)
				case "CONVOY", "FUEL":
					u = w.spawn(Truck, p.X, p.Z, false)
				default:
					u = w.spawn(enemyType(role), p.X, p.Z, false)
				}
				u.Role, u.Group = role, i+1
				w.winterPlace(u, p)
				u.Yaw, u.Aim = dir.Heading(), dir.Heading()
				continue
			}
			if n == 1 && role == "HT" {
				// Bring the half-tracks into view as the platoon reaches Höfen.
				p = p.Add(center.Sub(p).Unit().Mul(240))
			}
			u := spawn(role, p, i+1)
			if n == 1 {
				// Three assaults, with the last pair of StuGs in reserve.
				wave := 0
				switch role {
				case "STUG":
					wave = 1 + j/2
				case "INF":
					wave = j / 2
				}
				u.Arrival = wave * 4 * minute
			}
			switch n {
			case 1, 3, 9, 11, 13, 24, 25, 29, 31, 34:
				if u.armoured() || n == 1 && u.Infantry() {
					u.Moving, u.Assault = true, center.Add(Forward(float64(i+j)*2.4).Mul(28))
					if n == 24 && role == "PZ4" && g.Count == 6 {
						u.Arrival = 4 * minute
					}
					if n == 34 || n == 9 {
						u.Arrival = j * 90 * 60
					}
				}
			}
		}
	}
	// Additional batteries and tank destroyers cover the approach. The source
	// lists ten of twelve required vehicles at Dom and nine of fifteen at St Vith.
	for i, role := range strings.Fields(plan.reserves) {
		u := spawn(role, center.Add(Forward(float64(i)*2.4).Mul(300)), 100+i)
		if n == 9 || n == 3 {
			u.Moving, u.Assault = true, center
			u.Arrival = (i + 1) * 45 * 60
		}
	}
	if n == 2 {
		w.prepareKrinkelt()
	}
	if a != nil {
		w.startWinterFront()
	}
	return w
}

func (w *World) winterPlace(u *Unit, p Vec) {
	// Keep dug-in teams near the edge where they can be approached.
	var accept func(Vec) bool
	if u.Infantry() {
		accept = func(q Vec) bool { return !w.atlas.deepWoods(q) }
	}
	if w.placeIf(u, p, accept) {
		return
	}
	// Some supplied group centres fall deep in woods or on a wide river.
	best := math.Inf(1)
	var road Vec
	for _, s := range w.atlas.Roads {
		if d := s.Distance(p); d < best {
			road, best = s.Closest(p), d
		}
	}
	w.placeIf(u, road, nil)
}
