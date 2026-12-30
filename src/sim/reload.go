package sim

// Cues accumulate across simulation ticks until the display and audio consume them.
// A held trigger can fire again on the very tick the breech closes.
type Cues struct {
	Selector                                          bool `json:",omitempty"`
	IncomingAt                                        Vec
	EquipmentDamage, Hit                              bool
	Eject, Breech, Brass, Belt, Cock, Incoming, Radio bool
}

const (
	BeltSize       = 50
	TracerInterval = 3
	beltTime       = 3.24 // Full duration of belt.wav, including the bolt lock.
)

type Belt struct {
	// Count rounds fired independently of belt changes and resupply.
	TracerPhase int `json:",omitempty"`
	Used        int
	Shots       [4]int // newest first, or one tick per M16 barrel
	Wait        float64
}

// The main weapon belt stays in slot zero across station changes and saves.
func (u *Unit) BeltStation(view int) int {
	if u.PrimaryMG() {
		return Main
	}
	if u.Type == Jeep {
		return Mounted
	}
	return view
}

func (u *Unit) BeltCapacity() int {
	if u.Role == "M16" {
		return 500
	}
	return BeltSize
}

func (u *Unit) cycle(dt float64, cues *Cues) {
	if u.Reload > 0 {
		u.Reload = max(0, u.Reload-dt)
		if u.Reload == 0 && u.Ammo > 0 && cues != nil {
			cues.Breech = true
		}
	}
	for i := range u.Belts {
		b := &u.Belts[i]
		b.Wait = max(0, b.Wait-dt)
		if b.Wait == 0 && b.Used == u.BeltCapacity() {
			b.Used = 0
			if cues != nil {
				cues.Cock = true
			}
		}
	}
}

func (b *Belt) fire(delay float64, capacity int, cues *Cues) {
	b.Wait = delay
	b.Used++
	b.TracerPhase = (b.TracerPhase + 1) % TracerInterval
	if cues != nil {
		cues.Brass = true
	}
	if b.Used == capacity {
		b.change(capacity, cues)
	}
}

func (w *World) ReloadMG(station int) {
	u := w.Player()
	if u.Role == "M21" || w.Lost || u.HP <= 0 || station != Main && station != Mounted || u.GunFault(station, true) {
		return
	}
	b := &u.Belts[u.BeltStation(station)]
	if b.Used > 0 && b.Used < u.BeltCapacity() {
		b.change(u.BeltCapacity(), &w.Cues)
	}
}

func (b *Belt) change(capacity int, cues *Cues) {
	// Remove the current belt. Both manual and automatic changes finish
	// in cycle(), including after switching vehicles or loading a save.
	b.Used, b.Wait = capacity, beltTime
	if cues != nil {
		cues.Belt = true
	}
}

func (w *World) cuesFor(u *Unit) *Cues {
	if w.team != nil && u != w.Player() {
		for i := 1; i < MaxPlayers; i++ {
			if v := w.Vehicle(i); v >= 0 && w.Units[v] == u {
				return &w.team[i].cues
			}
		}
	}
	if u == w.Player() {
		return &w.Cues
	}
	return nil
}

func (w *World) ClearEvents() {
	if w.team != nil && w.Cues.Radio {
		for i := 1; i < MaxPlayers; i++ {
			if w.team[i].connected {
				w.team[i].cues.Radio = true
			}
		}
	}
	w.Events = w.Events[:0]
	w.TracerEnds = w.TracerEnds[:0]
	w.Cues = Cues{}
}
