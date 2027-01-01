package sim

// The western approach has a long sight line from the north shoulder.
// Start facing an approaching M10. The next vehicles round the bend in
// single file, with the other genuine M10 among the infiltrators.
var (
	malmedyPost = V(19097, 9623)
	malmedyLead = V(19046, 9749.5)
)

func (w *World) stageCheckpoint(u *Unit, index int, center Vec) {
	infiltrator := u.Enemy
	slot := index + 1
	if !infiltrator {
		slot = index * 2
	} else if slot >= 2 {
		slot++
	}
	positions := [...]Vec{malmedyLead, V(18711, 9977), V(18684, 9957), V(18655, 9932), V(18632, 9947.5), V(18609, 9963), V(18586, 9978.6)}
	u.Type, u.Role, u.Enemy = Sherman, "M10", false
	u.HP = u.Spec().MaxHP
	w.winterPlace(u, positions[slot])
	u.Yaw = center.Sub(u.Pos).Heading()
	u.Aim = u.Yaw
	delay := 0
	if slot > 0 {
		delay = 16 + (slot-1)*15
	}
	w.party(u, "check", slot, delay*60, center)
	u.Detail.Uncertain = true
	u.Detail.Infiltrator = infiltrator
}

const checkDuration = 150 // two and a half seconds at normal speed

func (w *World) AtCheckpoint() bool {
	b := w.Battle
	return b != nil && b.Winter != nil && b.WinterMission == 8 && !w.Won && !w.Lost
}

// CheckpointContact is local to the observer. The map can share a
// platoon sighting, but a vehicle marker must never show through cover.
func (w *World) CheckpointContact(observer, u *Unit, view int) bool {
	return u.Detail != nil && u.Detail.Name == "check" && !u.Detail.Finished && w.exposed(observer, u, view)
}

func (u *Unit) Checking() bool {
	return u.Uncertain() && u.Detail.CheckUntil > 0
}

func (w *World) CheckProgress(u *Unit) float64 {
	return 1 - min(1., max(0., float64(u.Detail.CheckUntil-w.Tick)/checkDuration))
}

func (w *World) beginCheck(u *Unit) {
	u.Detail.CheckUntil = w.Tick + checkDuration
	// An authentic crew obeys the halt signal. An infiltrator tries to
	// run the checkpoint while the radio operator waits for an answer.
	if !u.Detail.Infiltrator {
		u.Moving = false
		u.March = Vec{}
	}
	w.Cues.Radio = true
	w.resumeNormalSpeed()
}

func (w *World) challengeColumn() {
	if w.Player().Radio {
		w.Notify("Radio damaged · Inspect with binoculars")
		return
	}
	w.Cues.Radio = true
	for _, u := range w.Units {
		if u.Uncertain() && !u.Checking() && w.CheckpointSight(u) {
			w.beginCheck(u)
		}
	}
}

// A last call from the post gives a warning even if the player never
// used the radio. Keep a little time to engage before the crossing.
func (w *World) checkingColumn(u *Unit) bool {
	if !u.Uncertain() {
		return false
	}
	// Give the driver a chance to react even at accelerated speed.
	if !u.Reported && w.CheckpointSight(u) {
		u.Reported = true
		w.resumeNormalSpeed()
	}
	// Honor outstanding formation-wide orders from earlier saves.
	legacy := w.Battle.Winter.Challenge
	answered := u.Checking() && w.Tick >= u.Detail.CheckUntil
	if answered || u.HP < u.Spec().MaxHP || legacy > 0 && w.Tick >= legacy {
		w.identify(u)
		return false
	}
	if !u.Checking() && (u.Pos.Sub(w.goal(0)).Len() < 130 || w.nearPlatoon(u.Pos, 55, "")) {
		w.beginCheck(u)
	}
	return u.Checking() && !u.Detail.Infiltrator
}

func (w *World) inspectColumn(in Input) {
	for slot, v := range w.drivers() {
		control := in
		if slot > 0 {
			control = w.team[slot].input
		}
		if control.View != Glasses || control.Sight == nil {
			continue
		}
		from := v.SightPosition(Glasses)
		h := w.castRay(v, from, *control.Sight, v.EyeHeight(Glasses), w.sightLimit(v, from))
		if u := h.Unit; u != nil && u.Uncertain() && w.CheckpointContact(v, u, Glasses) {
			w.identify(u)
		}
	}
}

func (w *World) identify(u *Unit) {
	u.Detail.Uncertain = false
	u.Detail.CheckUntil = 0
	if u.Detail.Infiltrator {
		u.Enemy = true
		u.Role = "ERSATZ"
		// The crew needs time to bring the concealed gun into action.
		u.Reload = max(u.Reload, 6)
		u.Type = enemyType(u.Role)
		u.HP = max(1, u.Spec().MaxHP-(newAlly("M10", Vec{}).Spec().MaxHP-u.HP))
		if w.CheckpointSight(u) {
			w.spotEnemy(u, false)
		}
	}
	w.Cues.Radio = true
	w.resumeNormalSpeed()
}

func (w *World) CheckpointScore() (passed, stopped int) {
	for _, u := range w.Units {
		if a := u.Detail; a != nil && a.Name == "check" {
			if u.Enemy && u.HP <= 0 {
				stopped++
			} else if !u.Enemy && a.Finished && u.HP > 0 {
				passed++
			}
		}
	}
	return
}
