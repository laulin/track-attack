package sim

// Reinforce before spawning enemies so that unit numbers stay contiguous.
func (w *World) reinforce() {
	w.spawn(Sherman, 4, 135, false)
	w.spawn(Sherman, -4, 148, false)
	w.spawn(Stuart, -4, 99, false)
}
func (u *Unit) width() float64 {
	if u.Garrison != 0 {
		return 1.2
	}
	if u.Role == "MG" {
		return 3.2
	}
	switch u.Type {
	case Pillbox:
		return 7.4
	case Jeep:
		return 2.2
	}
	return 3.36
}

func FullPlatoon() *World { return createWorld(true) }

// Infantry teams share the existing light-unit movement model. The Willys
// and Goliath use the same chassis but have different damage effects.
func (u *Unit) Infantry() bool {
	switch u.Role {
	case "RIFLES", "INF", "PZG", "PSK", "SNP", "PARA", "MG", "MORT":
		return true
	}
	return false
}
func (u *Unit) Fortification() bool { return u.Role == "CAS" || u.Role == "BUNK" }
