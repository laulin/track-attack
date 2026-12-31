package sim

import (
	"encoding/json"
	"fmt"
	"iter"
	"math"
	"sort"
	source "trackattack/docs/normandie_campaign"
)

const (
	Width    = 42000
	Depth    = 30000
	TileSize = 250
)

type XY [2]float64

func (p XY) Pos() Vec { return V(p[0], Depth-p[1]) }
func Sector(v Vec) string {
	return fmt.Sprintf("%c%d", 'A'+min(13, max(0, int(v.X/3000))), min(10, max(1, 1+int((Depth-v.Z)/3000))))
}
func Inside(p Vec) bool { return p.X >= 0 && p.X <= Width && p.Z >= 0 && p.Z <= Depth }

type Place struct {
	ID, Type string
	Name     string `json:"nom"`
	X, Y     float64
}

func (l Place) Pos() Vec { return V(l.X, Depth-l.Y) }

type Zone struct {
	Type    string
	Polygon []XY `json:"polygone"`
}
type Front struct {
	Line []XY `json:"ligne"`
}
type Goal struct {
	Type string
	Text string `json:"-"`
	XY   XY
}
type Group struct {
	Composition string
	XY          XY
}
type Operation struct {
	ID                                         string
	Title, Date, Unit, Victory, Defeat, Allies string `json:"-"`
	Duration                                   string `json:"duree"`
	Phase                                      int
	Difficulty                                 int `json:"difficulte"`
	Start                                      XY  `json:"start_xy"`
	BBox                                       [4]float64
	Objectives                                 []Goal  `json:"objectifs"`
	Enemies                                    []Group `json:"ennemis"`
}
type Atlas struct {
	Generated, Winter bool
	Locations         []Place `json:"lieux"`
	Routes            map[string][]string
	Rivers            map[string][]XY `json:"fleuves"`
	Zones             []Zone
	Fronts            []Front
	Missions          []Operation
	Roads, Water      []Strip
	Places            map[string]Vec
	axes, legacyAxes  []roadAxis
	links             map[Vec][]Vec
	index             map[TileID]*features
}
type Strip struct {
	A, B  Vec
	Width float64
}

func (s Strip) Closest(p Vec) Vec {
	d := s.B.Sub(s.A)
	t := d.dot(p.Sub(s.A))
	if t <= 0 {
		return s.A
	}
	if t >= d.dot(d) {
		return s.B
	}
	return s.A.Add(d.Mul(t / d.dot(d)))
}
func (s Strip) Distance(p Vec) float64 { return s.Closest(p).Sub(p).Len() }
func (v Vec) dot(b Vec) float64        { return v.X*b.X + v.Z*b.Z }
func (v Vec) Unit() Vec                { return v.Mul(1 / max(.000001, v.Len())) }

type TileID struct{ X, Z int }

func TileAt(v Vec) TileID {
	id := TileID{int(math.Floor(v.X / TileSize)), int(math.Floor(v.Z / TileSize))}
	if v.X == Width {
		id.X--
	}
	if v.Z == Depth {
		id.Z--
	}
	return id
}
func (t TileID) Center() Vec { return V(float64(t.X*TileSize)+125, float64(t.Z*TileSize)+125) }
func (t TileID) Valid() bool {
	return t.X >= 0 && t.X < Width/TileSize && t.Z >= 0 && t.Z < Depth/TileSize
}

type features struct {
	woods        [][]XY
	crossroads   []Vec
	roads, water []Strip
	sites        []Place
	signs        []Sign
	lots         []Object
	approaches   []Vec
	coastal      bool
}

func (a *Atlas) features(t TileID) *features {
	if f := a.index[t]; f != nil {
		return f
	}
	f := &features{}
	a.index[t] = f
	return f
}
func (a *Atlas) add(s Strip, layer string) {
	if s.A == s.B {
		return
	}
	switch layer {
	case "road":
		a.Roads = append(a.Roads, s)
	case "river":
		a.Water = append(a.Water, s)
	}
	for _, t := range tiles(s.A, s.B, s.Width+20) {
		if s.Distance(t.Center()) > 180+s.Width+20 {
			continue
		}
		f := a.features(t)
		switch layer {
		case "road":
			f.roads = append(f.roads, s)
		case "river":
			f.water = append(f.water, s)
		case "coast":
			f.coastal = true
		}
	}
}
func tiles(a, b Vec, pad float64) []TileID {
	lo := TileAt(V(min(a.X, b.X)-pad, min(a.Z, b.Z)-pad))
	hi := TileAt(V(max(a.X, b.X)+pad, max(a.Z, b.Z)+pad))
	var out []TileID
	for x := max(0, lo.X); x <= min(Width/TileSize-1, hi.X); x++ {
		for z := max(0, lo.Z); z <= min(Depth/TileSize-1, hi.Z); z++ {
			out = append(out, TileID{x, z})
		}
	}
	return out
}
func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func readAtlas() *Atlas {
	a := &Atlas{Places: map[string]Vec{}, index: map[TileID]*features{}}
	if err := json.Unmarshal(source.Data, a); err != nil {
		panic(err)
	}
	// Translate the source data before indexing or copying any map features.
	applyBriefings(a)
	for i, z := range a.Zones {
		switch z.Type {
		case "foret":
			a.Zones[i].Type = "forest"
		case "plaine":
			a.Zones[i].Type = "plain"
		case "marais":
			a.Zones[i].Type = "marsh"
		}
	}
	for i, place := range a.Locations {
		if name, ok := landmarkNames[place.ID]; ok {
			a.Locations[i].Name = name
		}
	}
	for _, l := range a.Locations {
		a.Places[l.ID] = l.Pos()
		for _, t := range tiles(l.Pos(), l.Pos(), radius(l.Type)) {
			a.features(t).sites = append(a.features(t).sites, l)
		}
	}
	// Separate the Mantes approach, construction site and far bank.
	seine := a.Rivers["Seine"]
	seine[len(seine)-2] = XY{41830, 11450}
	a.Rivers["Sarthe"] = []XY{{33000, 440}, {33890, 530}, {35000, 620}}
	a.Rivers["Ay"] = []XY{{3140, 18780}, {4610, 18900}, {5610, 18750}}
	for _, k := range sortedKeys(a.Rivers) {
		water := a.Rivers[k]
		width := 12.
		switch k {
		case "Seine":
			width = 120
		case "Orne", "Vire", "Dives":
			width = 25
		}
		for j := 1; j < len(water); j++ {
			a.add(Strip{water[j-1].Pos(), water[j].Pos(), width}, "river")
		}
	}
	for j := 1; j < len(Shore); j++ {
		a.add(Strip{Shore[j-1], Shore[j], 0}, "coast")
	}
	a.skirmishSeeds()
	// Keep the M12 and M22 staging areas on dry ground beside the
	// Seulles and Vire, within the original rendezvous radius.
	a.Missions[11].Start[0] += 30
	a.Missions[21].Start[0] += 30
	var lines []struct {
		Width  float64
		Points []XY
	}
	if err := json.Unmarshal(source.Roads, &lines); err != nil {
		panic(err)
	}
	var routes []roadAxis
	for _, line := range lines {
		points := make([]Vec, len(line.Points))
		for i, p := range line.Points {
			points[i] = p.Pos()
			if i > 0 {
				a.add(Strip{points[i-1], points[i], line.Width}, "road")
			}
		}
		routes = append(routes, roadAxis{Strip{points[0], points[len(points)-1], line.Width}, points})
	}
	// The wartime engineer crossings are beyond the ends of the mapped
	// routes. Their availability is controlled by ClosedCrossing.
	mantes, vernon := a.Missions[40], a.Missions[42]
	a.add(Strip{a.Places["MANTES"], mantes.Objectives[2].XY.Pos(), 5}, "road")
	a.add(Strip{vernon.Objectives[0].XY.Pos(), a.Places["VERNON"], 5}, "road")
	a.add(Strip{a.Places["VERNON"], vernon.Objectives[2].XY.Pos(), 5}, "road")
	for _, l := range a.Locations {
		if l.Settlement() {
			a.streets(l)
		}
	}
	a.junctions()
	a.indexCrossroads()
	a.signposts(routes)
	a.frontages()
	a.reserveApproaches()
	a.beachExits()
	// M13 defends the captured village. The source pin lies 212 m
	// along the Panther approach, outside the defense perimeter.
	lingevres := a.Missions[12].Objectives
	lingevres[1].XY = lingevres[0].XY
	return a
}

// These axes are part of the save format for seeded skirmishes. They never
// enter the campaign road, routing, frontage or signage layers.
func (a *Atlas) skirmishSeeds() {
	var original []Strip
	plan := func(s Strip) {
		if s.A != s.B {
			original = append(original, s)
		}
	}
	for _, k := range sortedKeys(a.Routes) {
		route := a.Routes[k]
		width := 5.
		if k == "RN13" || k == "Caen-Falaise-Alençon" {
			width = 7
		}
		for j := 1; j < len(route); j++ {
			plan(Strip{a.Places[route[j-1]], a.Places[route[j]], width})
		}
	}
	// Recreate mission access lanes only for decoding old skirmish seeds.
	for _, op := range a.Missions {
		last := op.Start.Pos()
		if op.Phase == 1 {
			last = op.Objectives[0].XY.Pos()
		}
		for _, g := range op.Objectives {
			p := g.XY.Pos()
			if g.Type == "P" || op.ID == "M42" {
				plan(Strip{last, p, 7})
				last = p
			}
		}
	}
	// Cobra and Roncey are linked by the same armoured formation.
	plan(Strip{a.Missions[27].Objectives[2].XY.Pos(), a.Missions[28].Start.Pos(), 7})
	bridge := a.Missions[14].Objectives[0].XY.Pos()
	ford := bridge.Add(V(-120, 135))
	plan(Strip{a.Missions[14].Start.Pos(), ford, 5})
	plan(Strip{ford, a.Missions[14].Objectives[1].XY.Pos(), 5})
	// The original save format stored only the seed. Keep its exact
	// permutation of straight axes, including duplicate mission approaches.
	for _, s := range a.withAccessRoads(original) {
		a.legacyAxes = append(a.legacyAxes, roadAxis{Strip: s})
	}
	for _, s := range original {
		a.highway(s)
	}
}

var Normandy = readAtlas()

func radius(kind string) float64 {
	switch kind {
	case "GV":
		return 900
	case "VM":
		return 450
	case "BG":
		return 250
	case "AE", "PL", "PO":
		return 370
	case "CT":
		return 300
	case "BT":
		return 200
	}
	return 120
}
func inPoly[T any](p Vec, poly []T, point func(T) Vec) bool {
	inside := false
	a := point(poly[len(poly)-1])
	for _, v := range poly {
		b := point(v)
		if (a.Z > p.Z) != (b.Z > p.Z) && p.X < (b.X-a.X)*(p.Z-a.Z)/(b.Z-a.Z)+a.X {
			inside = !inside
		}
		a = b
	}
	return inside
}

var seaPoly = append(append([]Vec{}, Shore...), V(36310, 0), V(0, 0))

func Sea(p Vec) bool { return inPoly(p, seaPoly, func(v Vec) Vec { return v }) }

// BridgeShoulder includes the clearance on each side of the traffic lane.
const BridgeShoulder = Radius + .35

// OpenWater excludes intact decks, including the shoulders outside the
// drivable lane. A missing bridge exposes the water beneath it.
func (w *World) OpenWater(p Vec) bool {
	if w.Battle == nil {
		if math.Abs(p.Z-River) > 10 {
			return false
		}
		for _, o := range w.Objects {
			if o.Kind == Bridge && o.HP > 0 && o.Contains(p, 0) {
				return false
			}
		}
		return true
	}
	a := w.Atlas()
	if a.river(p, 0) {
		return !a.road(p, BridgeShoulder) || w.ClosedCrossing(p, 0)
	}
	return a.sea(p)
}

// WaterDistances measures from the water's edge, including across tile
// boundaries. A landing craft is already at sea, however far offshore.
func (w *World) WaterDistances(p Vec) (coast, bank float64) {
	coast, bank = math.Inf(1), math.Inf(1)
	if w.Battle == nil {
		return coast, max(0, math.Abs(p.Z-River)-10)
	}
	a := w.Atlas()
	if a.sea(p) {
		coast = 0
	} else if !a.Generated && !a.Winter {
		for i := 1; i < len(Shore); i++ {
			coast = min(coast, Strip{Shore[i-1], Shore[i], 0}.Distance(p))
		}
	}
	for _, s := range a.Water {
		bank = min(bank, max(0, s.Distance(p)-s.Width/2))
	}
	return
}

func Terrain(p Vec) string { return Normandy.terrain(p) }
func (a *Atlas) terrain(p Vec) string {
	if a.Winter {
		if a.wooded(p) {
			return "forest"
		}
		return "plain"
	}
	for _, z := range a.Zones {
		if inPoly(p, z.Polygon, XY.Pos) {
			return z.Type
		}
	}
	return "field"
}
func (a *Atlas) Coastal(t TileID) bool { f := a.index[t]; return f != nil && f.coastal }
func (a *Atlas) ClearVerge(p Vec) bool {
	return !a.road(p, 1) && !a.river(p, 13)
}
func (a *Atlas) road(p Vec, pad float64) bool {
	if f := a.index[TileAt(p)]; f != nil {
		for _, s := range f.roads {
			if s.Distance(p) <= s.Width/2+pad {
				return true
			}
		}
	}
	return false
}

// Sections assigns each piece to one tile by its midpoint. The map and
// the terrain mesh use the same cuts even when a bridge spans several tiles.
func (s Strip) Sections(id TileID) iter.Seq[Strip] {
	return func(yield func(Strip) bool) {
		const step = 12.
		dir := s.B.Sub(s.A).Unit()
		length := s.B.Sub(s.A).Len()
		near := s.Closest(id.Center()).Sub(s.A).Len()
		for f := max(0, math.Floor((near-300)/step)*step); f < min(length, near+300); f += step {
			a, b := s.A.Add(dir.Mul(f)), s.B
			if f+step < length {
				b = s.A.Add(dir.Mul(f + step))
			}
			if TileAt(a.Add(b).Mul(.5)) == id && !yield(Strip{a, b, s.Width}) {
				return
			}
		}
	}
}

// SpansWater tests a road section against the rivers in its tile.
// Sections are no longer than the narrowest river is wide. If the axes
// cross, at least one road endpoint is in the water. Otherwise the closest
// pair includes an endpoint of either axis.
func (road Strip) SpansWater(water []Strip) bool {
	for _, river := range water {
		reach := (road.Width + river.Width) / 2
		if river.Distance(road.A) <= reach || river.Distance(road.B) <= reach ||
			road.Distance(river.A) <= reach || road.Distance(river.B) <= reach {
			return true
		}
	}
	return false
}

// Leave enough room to turn a tank onto the deck from a side road.
func (a *Atlas) ClearRailing(p Vec) bool { return !a.road(p, Radius) }

func (a *Atlas) river(p Vec, pad float64) bool {
	if f := a.index[TileAt(p)]; f != nil {
		for _, s := range f.water {
			if s.Distance(p) <= s.Width/2+pad {
				return true
			}
		}
	}
	return false
}
func (a *Atlas) Site(p Vec) (Place, bool) {
	var best Place
	d := math.Inf(1)
	if f := a.index[TileAt(p)]; f != nil {
		for _, s := range f.sites {
			if r := s.Pos().Sub(p).Len(); r <= radius(s.Type) && r < d {
				best, d = s, r
			}
		}
	}
	return best, d < math.Inf(1)
}

func (a *Atlas) Strips(id TileID) ([]Strip, []Strip) {
	if f := a.index[id]; f != nil {
		return f.roads, f.water
	}
	return nil, nil
}

var frontDays = [...]int{612, 630, 724, 808, 816, 821}

func frontIndex(op Operation) int {
	if len(op.ID) != 3 || op.ID[0] != 'M' {
		return -1
	}
	n := operationNumber(op.ID)
	if n < 1 || n >= len(days) {
		return -1
	}
	for i := len(frontDays) - 1; i >= 0; i-- {
		if days[n] >= frontDays[i] {
			return i
		}
	}
	return -1
}

func FrontFor(op Operation) *Front {
	if i := frontIndex(op); i >= 0 {
		return &Normandy.Fronts[i]
	}
	return nil
}

// FrontDate returns the effective day and month of the last strategic
// report. Beachhead estimates before the first report use the operation date.
func FrontDate(op Operation) (int, int) {
	if i := frontIndex(op); i >= 0 {
		return frontDays[i] % 100, frontDays[i] / 100
	}
	if len(op.ID) == 3 && op.ID[0] == 'M' {
		if n := operationNumber(op.ID); n > 0 && n < len(days) {
			return days[n] % 100, days[n] / 100
		}
	}
	return 0, 0
}
func operationNumber(id string) int { return int(id[1]-'0')*10 + int(id[2]-'0') }

func (a *Atlas) withAccessRoads(roads []Strip) []Strip {
	// Each new spur can itself serve the next hamlet.
	roads = roads[:len(roads):len(roads)]
	for _, l := range a.Locations {
		if l.Type == "PL" || l.ID == "STMARCOUF" {
			continue
		}
		nearest := roads[0].Closest(l.Pos())
		for _, road := range roads {
			if p := road.Closest(l.Pos()); p.Sub(l.Pos()).Len() < nearest.Sub(l.Pos()).Len() {
				nearest = p
			}
		}
		if nearest.Sub(l.Pos()).Len() > 10 {
			roads = append(roads, Strip{l.Pos(), nearest, 5})
		}
	}
	return roads
}
