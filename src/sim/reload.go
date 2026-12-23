package sim

// Cues accumulate across simulation ticks until the display and audio consume them.
// A held trigger can fire again on the very tick the breech closes.
type Cues struct {
	IncomingAt                                        Vec
	EquipmentDamage, Hit                              bool
	Eject, Breech, Brass, Belt, Cock, Incoming, Radio bool
}

const (
	BeltSize       = 50
	TracerInterval = 3
	beltTime       = 1.65
)

type Belt struct {
	// Count rounds fired independently of belt changes and resupply.
	TracerPhase int `json:",omitempty"`
	Used        int
	Shots       [3]int // most recent shot ticks, newest first
	Wait        float64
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
		if b.Wait == 0 && b.Used == BeltSize {
			b.Used = 0
			if cues != nil {
				cues.Cock = true
			}
		}
	}
}

func (b *Belt) fire(delay float64, cues *Cues) {
	b.Wait = delay
	b.Used++
	b.TracerPhase = (b.TracerPhase + 1) % TracerInterval
	if cues != nil {
		cues.Brass = true
	}
	if b.Used == BeltSize {
		b.change(cues)
	}
}

func (w *World) ReloadMG(station int) {
	u := w.Player()
	if w.Lost || u.HP <= 0 || station != Main && station != Mounted || u.GunFault(station, true) {
		return
	}
	b := &u.Belts[station]
	if b.Used > 0 && b.Used < BeltSize {
		b.change(&w.Cues)
	}
}

func (b *Belt) change(cues *Cues) {
	// Remove the current belt. Both manual and automatic changes finish
	// in cycle(), including after switching vehicles or loading a save.
	b.Used, b.Wait = BeltSize, beltTime
	if cues != nil {
		cues.Belt = true
	}
}

func (w *World) cuesFor(u *Unit) *Cues {
	if u == w.Player() {
		return &w.Cues
	}
	return nil
}

func (w *World) ClearEvents() {
	w.Events = w.Events[:0]
	w.TracerEnds = w.TracerEnds[:0]
	w.Cues = Cues{}
}
