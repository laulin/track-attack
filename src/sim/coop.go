package sim

import "math"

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

type Control struct {
	Input
	Round             int
	Reload            int // one-based belt station
	Take              int // one-based request to switch vehicles
	Passengers, Flail bool
	CallRecovery      bool `json:",omitempty"`
}

func (c Control) Valid() bool {
	axis := func(v float64) bool { return math.Abs(v) <= 1 }
	return axis(c.Gas) && axis(c.Turn) && axis(c.Turret) && c.View >= Main && c.View <= Glasses &&
		c.Round >= 0 && c.Round <= smoke && c.Reload >= 0 && c.Reload <= 2 && c.Take >= 0 && c.Take <= 9 &&
		(c.Sight == nil || math.Abs(c.Sight.Yaw) <= 1e6 && math.Abs(c.Sight.Pitch) <= 1.5)
}

// RemoteControl accepts controls only for the sender's current assignment.
// It runs on the simulation thread, once per tick, never on a socket reader.
func (w *World) RemoteControl(slot, vehicle int, c Control) {
	if slot <= 0 || vehicle < 0 || w.Vehicle(slot) != vehicle || !c.Valid() || w.Lost {
		return
	}
	p := &w.team[slot]
	if i := c.Take - 1; i >= 0 && i < w.Pilots() && w.driver(i) < 0 && w.present(w.Units[i]) {
		if !w.Units[vehicle].Landing {
			w.Stop(vehicle)
		}
		if !w.Units[i].Landing {
			w.Stop(i)
		}
		*p = crew{connected: true, vehicle: i}
		return
	}
	p.input, p.round = c.Input, c.Round
	if c.Flail && w.Units[vehicle].Role == "CRAB" {
		w.Battle.Flail = !w.Battle.Flail
	}
	if !c.Passengers && c.Reload == 0 && !c.CallRecovery {
		return
	}
	old, cues := w.Active, w.Cues
	w.Active, w.Cues = vehicle, p.cues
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

func (w *World) manual(u *Unit, in Input) {
	if !u.Landing && (in.Gas != 0 || in.Turn != 0 || u.HasDriver() && in.View == Mounted) {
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
	if in.View == Mounted && u.armoured() && !u.HasDriver() {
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
