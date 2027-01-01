package sim

import (
	"iter"
	"math"
	"slices"
)

const MaxPlayers = 4

// Slot zero is the host. A negative vehicle means the player watches a
// surviving crew. Active always remains a valid camera and save-game index.
type crew struct {
	connected bool
	vehicle   int
	input     Input
	round     int
	cues      Cues
}
type crewTable [MaxPlayers]crew

func (w *World) CanHost() bool {
	return w != nil && !w.replica && w.Battle != nil && w.Battle.Mode != Training
}

func (w *World) Join(slot int) bool {
	if !w.CanHost() || slot <= 0 || slot >= MaxPlayers {
		return false
	}
	if w.team == nil {
		w.team = new(crewTable)
		w.team[0] = crew{connected: true, vehicle: w.Active}
		w.Battle.Fast = 1
	}
	if w.team[slot].connected {
		return false
	}
	w.team[slot] = crew{connected: true, vehicle: -1}
	w.assignCrews()
	return true
}

func (w *World) Leave(slot int) {
	if w.team == nil || slot <= 0 || slot >= MaxPlayers {
		return
	}
	if i := w.Vehicle(slot); i >= 0 && !w.Units[i].Landing {
		w.Stop(i)
	}
	w.team[slot] = crew{}
	w.assignCrews()
	for _, c := range w.team[1:] {
		if c.connected {
			return
		}
	}
	w.team = nil
}

func (w *World) Vehicle(slot int) int {
	if w.team == nil {
		if slot == 0 {
			return w.Active
		}
		return -1
	}
	if slot < 0 || slot >= MaxPlayers || !w.team[slot].connected {
		return -1
	}
	return w.team[slot].vehicle
}

func (w *World) driver(i int) int {
	if w.team == nil {
		if i == w.Active {
			return 0
		}
		return -1
	}
	for slot, c := range w.team {
		if c.connected && c.vehicle == i {
			return slot
		}
	}
	return -1
}

func (w *World) human(u *Unit) bool {
	if w.team == nil {
		return u == w.Player()
	}
	for _, c := range w.team {
		if c.connected && c.vehicle >= 0 && w.Units[c.vehicle] == u {
			return true
		}
	}
	return false
}

// Observers share a camera with a driver. They do not contribute a
// second line of sight or trigger events from the vehicle they watch.
func (w *World) drivers() iter.Seq2[int, *Unit] {
	return func(yield func(int, *Unit) bool) {
		for slot := range MaxPlayers {
			if i := w.Vehicle(slot); i >= 0 && w.present(w.Units[i]) && !yield(slot, w.Units[i]) {
				return
			}
		}
	}
}

func (w *World) closestDriver(point Vec, radius float64) *Unit {
	var nearest *Unit
	for _, u := range w.drivers() {
		if d := u.Pos.Sub(point).Len(); d <= radius {
			nearest, radius = u, d
		}
	}
	return nearest
}

// Reserve surviving seats first, including those of later joiners. Only
// then give free vehicles to displaced crews and waiting observers.
func (w *World) assignCrews() bool {
	for slot := range w.team {
		c := &w.team[slot]
		if c.connected && c.vehicle >= 0 && !w.present(w.Units[c.vehicle]) {
			*c = crew{connected: true, vehicle: -1}
		}
	}
	for slot := range w.team {
		c := &w.team[slot]
		if !c.connected || c.vehicle >= 0 {
			continue
		}
		for i := range w.Pilots() {
			if w.present(w.Units[i]) && w.driver(i) < 0 {
				c.vehicle = i
				if !w.Units[i].Landing {
					w.Stop(i)
				}
				break
			}
		}
	}
	if i := w.Vehicle(0); i >= 0 {
		w.Active = i
		return true
	}
	return w.Watch(0)
}

// Watch cycles the local camera without changing any vehicle assignment.
func (w *World) Watch(direction int) bool {
	n := w.Pilots()
	start := w.Active
	if direction == 0 {
		start--
		direction = 1
	}
	for offset := 1; offset <= n; offset++ {
		i := (start + offset*direction + n) % n
		if w.present(w.Units[i]) {
			w.Active = i
			return true
		}
	}
	return false
}

// Shorten the chase camera arm near buildings and raise the viewing
// angle to keep the roof of the followed vehicle in the frame.
func (w *World) ChaseDistance(at Vec, yaw float64) float64 {
	d, wall := w.obstacle(at, Forward(yaw).Mul(-1), 10)
	if wall != nil {
		return max(1, d-.6)
	}
	return 10
}

// These commands execute immediately. Only movement and fire orders can
// enter a vehicle's saved MapOrder queue.
const (
	MoveFormation OrderKind = Halt + 1 + iota
	Rally
	Follow
	DesignateTarget
	FireAtSight
	RequestFire
	RecallAir
	RequestRecovery
	SetPriority
	DriveToRoncey
)

// Group keeps selection order for formation placement. Sight and smoke
// are sampled at the click, independently of later driving inputs.
type VehicleOrder struct {
	MapOrder
	Group     []int
	Queue     bool
	Mode      FireMode
	Sight     Sight
	View      int
	Objective int
}

// A wheel command to the rest of the platoon leaves the driver moving.
func (o VehicleOrder) ControlsRoute(vehicle int) bool {
	switch o.Kind {
	case Move, AttackMove, Engage, AreaFire, Halt, MoveFormation, Rally, DriveToRoncey:
		return o.Group == nil || slices.Contains(o.Group, vehicle)
	}
	return false
}

func (o VehicleOrder) valid() bool {
	return o.Kind >= Move && o.Kind <= DriveToRoncey && len(o.Group) <= 9 &&
		o.Facing.Len() <= 1.000001 && o.Mode >= 0 && o.Mode < fireModeCount &&
		o.View >= Main && o.View <= Glasses && math.Abs(o.Sight.Yaw) <= 1e6 && math.Abs(o.Sight.Pitch) <= 1.5
}

type Control struct {
	Input
	Round             int
	Reload            int // one-based belt station
	Take              int // one-based request to switch vehicles
	Passengers, Flail bool
	WinterOrder       bool          `json:",omitempty"`
	CallRecovery      bool          `json:",omitempty"`
	Order             *VehicleOrder `json:",omitempty"`
}

func (c Control) Valid() bool {
	axis := func(v float64) bool { return math.Abs(v) <= 1 }
	return axis(c.Gas) && axis(c.Turn) && axis(c.Turret) && c.View >= Main && c.View <= Glasses &&
		(c.Order == nil || c.Order.valid()) &&
		c.Round >= 0 && c.Round <= smoke && c.Reload >= 0 && c.Reload <= 2 && c.Take >= 0 && c.Take <= 9 &&
		(c.Sight == nil || math.Abs(c.Sight.Yaw) <= 1e6 && math.Abs(c.Sight.Pitch) <= 1.5)
}

// RemoteControl binds driving and sight controls to the sender's current
// assignment. It runs once per tick on the simulation thread.
func (w *World) RemoteControl(slot, vehicle int, c Control) {
	if slot <= 0 || vehicle < 0 || w.Vehicle(slot) != vehicle || !c.Valid() || w.Lost {
		return
	}
	p := &w.team[slot]
	if i := c.Take - 1; i >= 0 && i < w.Pilots() && w.driver(i) < 0 && w.present(w.Units[i]) {
		w.leaveSeat(vehicle)
		*p = crew{connected: true, vehicle: i}
		return
	}
	p.input, p.round = c.Input, c.Round
	if c.Flail && w.Units[vehicle].Role == "CRAB" {
		w.Battle.Flail = !w.Battle.Flail
	}
	if !c.WinterOrder && !c.Passengers && c.Reload == 0 && !c.CallRecovery && c.Order == nil {
		return
	}
	old, cues := w.Active, w.Cues
	w.Active, w.Cues = vehicle, p.cues
	if c.Order != nil {
		w.IssueOrder(slot, *c.Order)
	}
	if c.WinterOrder {
		w.IssueWinterOrder()
	}
	if c.Passengers {
		w.TogglePassengers()
	}
	if c.Reload != 0 {
		w.ReloadMG(c.Reload - 1)
	}
	if c.CallRecovery {
		w.CallRecovery(vehicle)
	}
	p.cues = w.Cues
	w.Active, w.Cues = old, cues
}

// IssueOrder runs on the authoritative world, with the caller's vehicle
// active. Recheck the entire selection in case someone took a seat in transit.
func (w *World) IssueOrder(slot int, order VehicleOrder) bool {
	if w.replica || w.Lost || w.Vehicle(slot) != w.Active || !order.valid() {
		return false
	}
	group := order.Group
	if group == nil && order.Kind <= Halt {
		group = []int{w.Active}
	}
	var seen uint16
	for _, i := range group {
		if i < 0 || i >= w.Pilots() || !w.present(w.Units[i]) || w.Units[i].Enemy || seen&(1<<i) != 0 {
			return false
		}
		if driver := w.driver(i); driver >= 0 && driver != slot {
			return false
		}
		seen |= 1 << i
	}
	switch order.Kind {
	case Halt:
		for _, i := range group {
			w.Stop(i)
		}
	case AreaFire:
		w.mapArea(group, order.Point, order.Queue, order.Smoke)
	case Engage:
		target := w.enemyByID(order.Enemy)
		if target == nil || !target.Seen {
			return false
		}
		w.MapAttack(group, target, order.Queue)
	case Move, AttackMove, MoveFormation:
		if !w.OnMap(order.Point) {
			return false
		}
		if order.Kind == MoveFormation && !order.Queue {
			w.MoveGroup(group, order.Point)
		} else {
			w.MapMove(group, order.Point, order.Facing, order.Kind == AttackMove, order.Queue)
		}
	case Rally:
		w.RallyForRecovery(group)
	case Follow:
		w.FollowMe(group)
	case DesignateTarget:
		return w.Designate(group, order.Sight, order.View)
	case FireAtSight:
		target := w.SightContact(order.Sight, order.View)
		if !target.Hostile() {
			w.Notify("No target spotted")
			return false
		}
		return w.CallFire(w.Active, target.Position(), LightArtillery)
	case RequestFire:
		return len(group) == 1 && w.CallFire(group[0], order.Point, order.Mode)
	case RecallAir:
		return w.RecallAircraft()
	case RequestRecovery:
		return len(group) == 1 && w.CallRecovery(group[0])
	case SetPriority:
		return w.Prioritize(order.Objective)
	case DriveToRoncey:
		if w.Battle == nil || w.Battle.Number != 28 || !w.CanTransfer() {
			return false
		}
		w.Transfer()
		w.MoveGroup(group, w.Flag)
	}
	return true
}

func (w *World) manual(u *Unit, in Input) {
	// Returning to the mortar sight after a map click leaves the gunner
	// free to finish the salvo. Driving still cancels it.
	firing := u.CurrentOrder != nil && u.CurrentOrder.Kind == AreaFire ||
		u.CurrentOrder == nil && len(u.Queue) > 0 && u.Queue[0].Kind == AreaFire
	if !u.Landing && (in.Gas != 0 || in.Turn != 0 || u.HasDriver() && in.View == Mounted && !firing) {
		u.Directive = Directive{}
		u.CurrentOrder, u.Queue = nil, nil
		u.Path = nil
		u.Sweeping = false
	}
}

func (w *World) drivePlayer(u *Unit, in Input, yaw float64) {
	if u.HasDriver() && in.View != Main {
		u.Speed = 0
	} else if len(u.Path) == 0 {
		w.Drive(u, in.Gas, in.Turn)
	}
	if (in.View == Mounted || in.Periscope && in.View == Main) && u.armoured() && !u.HasDriver() {
		u.Aim += Delta(u.Yaw, yaw)
	}
}

// Only local motion and gun traverse are speculative. Damage, projectiles,
// inventory, AI, terrain changes and mission scripts belong to the host.
func (w *World) Predict(in Input) {
	u := w.Player()
	if w.Lost || u.HP <= 0 {
		return
	}
	w.manual(u, in)
	if !u.Landing {
		w.predicting = true
		w.drivePlayer(u, in, u.Yaw)
		w.predicting = false
	}
	in.Fire, in.MG = false, false
	w.operate(u, in)
}
