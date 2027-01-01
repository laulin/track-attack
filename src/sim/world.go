package sim

import "math"

const (
	Limit        = 174
	River        = 55
	Radius       = 1.55
	acceleration = 11.
	hullTurnRate = 1.22
)

type Kind int

const (
	Hedge Kind = iota
	Tree
	House
	Church
	Hangar
	Bunker
	Bridge
	Barricade
	Crater
	DragonTeeth
	BarbedWire
	Hedgehog
)

type Rect struct {
	Vec
	W, D float64
}

func (r Rect) Contains(v Vec, pad float64) bool {
	return math.Abs(v.X-r.X) < r.W/2+pad && math.Abs(v.Z-r.Z) < r.D/2+pad
}

type Object struct {
	Axis      Vec // local X direction of a roadside building, zero for axis-aligned objects
	ID        int
	Protected bool
	Destroyed int
	Rect
	Kind  Kind
	Rural RuralModel
	HP    int
}
type Vehicle int

const (
	Sherman Vehicle = iota
	Stuart
	Jeep
	PanzerII
	PanzerIV
	Tiger
	Pillbox
	Truck
	HalfTrack
)

type Spec struct {
	Name                          string
	MaxHP                         int
	Road, Field, Sight, Detection float64
}

var Specs = []Spec{
	{"M4 Sherman", 140, 48 / 3.6, 7, 112, 24},
	{"M5 Stuart", 95, 15, 12, 152, 36},
	{"Willys MB", 40, 100 / 3.6, 8, 320, 72},
	{"Panzer II", 55, 11, 7, 90, 36},
	{"Panzer IV", 110, 10, 6, 104, 24},
	{"Tiger I", 190, 9, 5, 120, 24},
	{"Pillbox", 100, 0, 0, 80, 0},
	{"Truck", 32, 9, 5, 60, 0},
	{"M3 Half-track", 58, 72 / 3.6, 9, 142, 32},
}

type WreckKind int

const (
	Burn WreckKind = iota
	CookOff
	TurretLoss
)

type Unit struct {
	Detail                             *detachment   `json:",omitempty"`
	ControlGroups                      uint16        `json:",omitempty"`
	CurrentOrder                       *MapOrder     `json:",omitempty"`
	Queue                              []MapOrder    `json:",omitempty"`
	Garrison                           int           `json:",omitempty"` // terrain ID of the occupied house
	GrenadeAt                          int           `json:",omitempty"`
	Encounter                          encounterKind `json:",omitempty"`
	Reported                           bool          `json:",omitempty"`
	RepairCrew                         int           `json:",omitempty"` // one-based tank number assigned to this Jeep
	RepairTicks                        int           `json:",omitempty"`
	Experience                         int
	Gunner                             gunner
	Tactics                            tactics
	Escort                             bool          `json:",omitempty"`
	SuppressedSince                    int           `json:",omitempty"`
	SuppressedUntil                    int           `json:",omitempty"`
	Craft                              *LandingCraft `json:",omitempty"`
	Role                               string
	Group, Arrival, LastOrder          int
	Assault, March                     Vec
	Stride                             float64
	Landing, Moving, Escaped, Sweeping bool

	Directive
	Equipment
	Wreck                     WreckKind
	Destroyed                 int
	Pitch                     float64
	Mount                     Sight
	Path                      []Vec
	Goal, Last                Vec
	Wait, PlanVersion, SeenAt int
	Seen                      bool
	FireSeenUntil             int  `json:",omitempty"`
	ProximityOnly             bool `json:",omitempty"`
	Pos                       Vec
	Type                      Vehicle
	Yaw, Aim, Speed           float64
	HP                        int
	Enemy                     bool
	Reload                    float64
	Belts                     [2]Belt // coaxial and pintle mount
	Ammo                      int
	Shells                    ShellStock `json:",omitzero"`
}

func (u *Unit) Spec() Spec {
	s := Specs[u.Type]
	switch u.Role {
	case "M8":
		s.Name, s.MaxHP = "M8 Scott", 88
	case "M3":
		s.Name = "M3 Transport"
	case "M21":
		s.Name, s.Road = "M21 Mortar", 16
	case "M16":
		s.Name, s.MaxHP, s.Road = "M16 Quad .50", 64, 16
	case "M24":
		s.Name, s.MaxHP, s.Road = "M24 Chaffee", 98, 17
	case "M18":
		s.MaxHP, s.Road = 86, 20
	case "JUMBO":
		s.MaxHP, s.Road = 235, 10
	case "HETZER":
		s.MaxHP = 105
	case "WESPE", "GRILLE", "HUMMEL":
		s.MaxHP = 65
	case "WIRBELWIND":
		s.MaxHP = 90
	case "BRUMMBAR":
		s.MaxHP = 160
	}
	if u.Role == "AC" {
		s.Name, s.Road = "Armored car", 89/3.6
		s.Sight, s.Detection = Specs[Jeep].Sight, Specs[Jeep].Detection
	} else if u.Type == Jeep && !u.IsJeep() {
		s.Road, s.Detection = 19, 0
	}
	return s
}

// Infantry and remote-controlled mines also use the Jeep chassis.
func (u *Unit) IsJeep() bool { return u.Type == Jeep && u.Role == "" }

func (u *Unit) armoured() bool {
	switch u.Type {
	case Sherman, Stuart, HalfTrack, PanzerII, PanzerIV, Tiger:
		return true
	}
	return false
}

func (u *Unit) Suppressed(tick int) bool { return tick < u.SuppressedUntil }

func (u *Unit) lightVehicle() bool {
	return u.Type == HalfTrack || u.Type == Truck || u.Role == "HT" || u.Role == "AC" || u.IsJeep()
}

// Tank contacts include assault guns and tank destroyers. Scouts and
// half-tracks only share their damage model.
func (u *Unit) IsTank() bool {
	return u.armoured() && !u.lightVehicle()
}

type World struct {
	replica      bool
	team         *crewTable
	predicting   bool
	Recovery     Recovery
	trainingCamp Logistics
	Waypoint     *Vec `json:",omitempty"`
	Battle       *Battle
	atlas        *Atlas
	cache        map[TileID]*Tile
	weatherCache weatherCache
	trails       snowTrails
	seenBunkers  map[Vec]bool
	sighted      Contact

	readyAt     [fireModeCount]int
	Flight      *AirRun `json:",omitempty"`
	RefuelUntil int     `json:",omitempty"`

	Mission     int
	Fire        FireOrder
	Won, Lost   bool
	Objects     []Object
	Roads       []Rect
	Lanes       []Strip
	Units       []*Unit
	Active      int
	Flag, Depot Vec
	Revision    int
	Tick        int
	Difficulty  int
	Captured    bool
	Shots       []Projectile `json:",omitempty"`
	TracerEnds  []Projectile `json:"-"` // last visible segment, even for impacts within one frame
	Events      []Event
	Cues        Cues
	Message     string
	Until       int
	seed        uint32
}

func (w *World) Player() *Unit { return w.Units[w.Active] }

// Zero is reserved for saves from before crew experience was introduced.
const (
	recruit = iota + 1
	trained
	veteran
)

func crewExperience(enemy bool, seed uint32, index int) int {
	if enemy {
		return recruit + int((seed+uint32(index))%3)
	}
	return trained
}

func (w *World) spawn(k Vehicle, x, z float64, enemy bool) *Unit {
	u := &Unit{Equipment: stocked(), Pos: V(x, z), Type: k, HP: Specs[k].MaxHP, Enemy: enemy, Ammo: trainingAmmo, Pitch: -.009, Mount: Sight{Pitch: -.021}}
	// Vary crews within each formation without consuming combat randomness.
	u.Experience = crewExperience(enemy, w.seed, len(w.Units))
	if enemy {
		u.Yaw = math.Pi
		u.Aim = u.Yaw
	}
	w.Units = append(w.Units, u)
	return u
}
func (w *World) add(k Kind, x, z, width, depth float64) {
	w.Objects = append(w.Objects, Object{Rect: Rect{V(x, z), width, depth}, Kind: k, HP: []int{12, 24, 80, 120, 105, 100, 150}[k]})
}
func Village() *World { return createWorld(false) }
func createWorld(full bool) *World {
	w := &World{Flag: V(0, -95), Depot: V(19, -96)}
	w.trainingCamp.Sites = []Depot{{ID: "Base", DepotSite: DepotSite{"Training camp", atlasXY(V(-73, 108)), VehiclePark, 0}, Tents: []Vec{V(-59, 115), V(-86, 120)}}}
	w.Roads = []Rect{
		{V(0, -60), 27, 30}, {V(10, -95), 35, 15},
	}
	w.lane(10, V(0, 182), V(0, 95), V(0, 14), V(0, -66), V(0, -112), V(3, -130), V(10, -145), V(24, -160), V(52, -180))
	w.lane(8, V(-73, -66), V(-73, -9), V(-72, 0), V(-69, 7), V(-63, 12), V(-55, 14), V(0, 14), V(34, 14), V(41, 13), V(47, 10), V(51, 4), V(52, -3), V(52, -66))
	w.lane(9, V(-73, -66), V(0, -66), V(52, -66))
	w.lane(6, V(-73, -28), V(-81, -33), V(-92, -36), V(-106, -35), V(-122, -28), V(-143, -14), V(-162, -7), V(-181, -6))
	w.add(Bridge, 0, River, 11, 24)
	w.add(Church, 22, -51, 13, 17)
	w.add(Hangar, w.Depot.X, w.Depot.Z, 15, 14)
	for _, v := range []Vec{V(-16, -14), V(16, -9), V(-16, -34), V(17, -30), V(-21, -55), V(-16, -82), V(17, -79), V(-16, -103), V(34, -17), V(37, -38), V(-88, -61), V(67, -45), V(65, 0), V(-86, 0)} {
		w.add(House, v.X, v.Z, 12, 10)
		if v == V(-16, -14) || v == V(37, -38) || v == V(-88, -61) || v == V(17, -79) {
			o := &w.Objects[len(w.Objects)-1]
			o.HP, o.Destroyed = 0, -600
		}
	}
	for _, x := range []float64{-9, 9, -42, 46, -113, 110} {
		for z := -150.; z < 155; z += 6 {
			if math.Abs(z-River) < 16 || math.Abs(z-14) < 8 || math.Abs(z+66) < 8 || math.Abs(x) < 15 && z < 20 && z > -116 || x == 46 && z < 24 && z > -75 {
				continue
			}
			if !w.onLane(V(x, z), 3) {
				w.add(Hedge, x, z, 2.1, 6)
			}
		}
	}
	for _, z := range []float64{-118, -43, 26, 86, 143} {
		for x := -157.; x <= 157; x += 6 {
			if math.Abs(x) < 14 || math.Abs(x+73) < 7 || math.Abs(x-52) < 8 || z == -43 && math.Abs(x) < 46 {
				continue
			}
			if !w.onLane(V(x, z), 3) {
				w.add(Hedge, x, z, 6, 2)
			}
		}
	}
	for i := range 19 {
		for j := range 15 {
			x, z := float64(i*18-164+(i*j%7)), float64(j*22-155+(i+j)%5)
			if math.Abs(z-River) < 13 || math.Abs(x) < 12 || math.Abs(x) < 45 && z < 20 && z > -120 || w.onLane(V(x, z), 1.5) || i%3 != 0 && j%3 != 0 && x > -40 {
				continue
			}
			w.add(Tree, x, z, 1.3, 1.3)
		}
	}
	for _, v := range []Vec{V(-11, 78), V(13, 93), V(-12, 103), V(10, 32), V(-13, 25), V(9, -17), V(-10, -48), V(10, -41), V(-13, -71), V(35, -74)} {
		w.add(Tree, v.X, v.Z, 1.4, 1.4)
	}
	w.spawn(Sherman, 0, 113, false)
	w.spawn(Sherman, -4, 125, false)
	w.spawn(Jeep, 4, 103, false)
	if full {
		w.reinforce()
		w.spawn(Tiger, 35, -66, true)
	}
	w.spawn(PanzerII, 0, 4, true)
	w.spawn(Pillbox, 13, 17, true)
	w.spawn(PanzerIV, -4, -71, true)
	return w
}
func (w *World) lane(width float64, points ...Vec) {
	for i, v := range points[1:] {
		w.Lanes = append(w.Lanes, Strip{points[i], v, width})
	}
}
func (w *World) onLane(v Vec, pad float64) bool {
	for _, s := range w.Lanes {
		if s.Distance(v) <= s.Width/2+pad {
			return true
		}
	}
	return false
}
func (w *World) Road(v Vec) bool {
	if w.Battle != nil {
		return w.Atlas().road(v, 0)
	}
	if w.onLane(v, 0) {
		return true
	}
	for _, r := range w.Roads {
		if r.Contains(v, 0) {
			return true
		}
	}
	return false
}
func (w *World) Passable(v Vec, u *Unit) bool {
	// Route around the parked half-track. Let a vehicle already in the
	// bay when it arrived move away without trapping it.
	if r := &w.Recovery; r.Phase == OnSite {
		d, prev := v.Sub(r.Pos), u.Pos.Sub(r.Pos)
		if d.dot(d) < 5.5*5.5 && d.dot(d) < prev.dot(prev) {
			return false
		}
	}
	if w.Battle != nil {
		return w.canCross(v, u)
	}
	if math.Max(math.Abs(v.X), math.Abs(v.Z)) > Limit {
		return false
	}
	if math.Abs(v.Z-River) < 11 {
		onBridge := false
		for _, o := range w.Objects {
			if o.Kind == Bridge && o.HP > 0 && math.Abs(v.X-o.X) < o.W/2-Radius {
				onBridge = true
				break
			}
		}
		if !onBridge {
			return false
		}
	}
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Kind == Bridge || o.Kind == Hedge && u.Type != Jeep || o.Kind == Barricade && u.IsTank() {
			continue
		}
		if o.Blocks(v, Radius) {
			return false
		}
	}
	return true
}
func (w *World) Drive(u *Unit, gas, turn float64) {
	if u.Landing {
		return
	}
	if u.Left != u.Right {
		pull := .45
		if u.Left {
			pull = -pull
		}
		turn += gas * pull
	}
	if u.HasDriver() {
		turn *= math.Min(1, math.Abs(u.Speed)/3)
	}
	w.turnHull(u, turn*u.turnRate())
	limit := w.speedLimit(u)
	if gas < 0 {
		limit *= .6
	}
	w.advanceHull(u, gas*limit, acceleration)
}

func (u *Unit) turnRate() float64 {
	if u.Transmission {
		return hullTurnRate * .58
	}
	return hullTurnRate
}

func (w *World) turnHull(u *Unit, rate float64) {
	delta := rate * DT
	u.Yaw += delta
	if !w.human(u) || u.Type == HalfTrack {
		u.Aim += delta
	}
	u.Mount.Yaw += delta
}

func (w *World) speedLimit(u *Unit) float64 {
	return u.equipmentSpeed(w.terrainSpeed(u))
}

func (u *Unit) equipmentSpeed(limit float64) float64 {
	if u.Engine {
		limit *= .42
	}
	if u.Left || u.Right {
		limit *= .62
	}
	if u.Transmission {
		limit *= .66
	}
	if u.Fuel == 0 {
		limit *= .22
	}
	return limit
}

func (w *World) advanceHull(u *Unit, target, rate float64) {
	if math.Abs(target) < math.Abs(u.Speed) {
		rate *= w.brakeGrip(u)
	}
	u.Speed += max(-rate*DT, min(rate*DT, target-u.Speed))
	if u.Speed == 0 {
		return
	}
	next := u.Pos.Add(Forward(u.Yaw).Mul(u.Speed * DT))
	if !w.Passable(next, u) {
		u.Speed = 0
		return
	}
	if w.blocker(u, u.Pos, next) != nil {
		u.Speed = 0
		return
	}
	u.Pos = next
	if w.predicting {
		return
	}
	w.crushBarricades(u)
	for o := range w.Near(next, next, 6) {
		if o.Kind == BarbedWire && o.Blocks(next, 1.3) {
			o.HP = 0
		} else if o.Kind == Hedge && o.HP > 0 && o.Contains(next, 1.3) {
			w.damageObject(o, o.HP)
		}
	}
}
