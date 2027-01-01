package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Weapon.Name is the simulation identifier, before any HUD translation.
// Indirect batteries launch a shared mortar projectile. Several tank guns
// also share a caliber, so distinguish those mounts by their vehicle role.
func cannonReport(e sim.Event) string {
	if e.Shooter != nil {
		switch e.Shooter.Role {
		case "WESPE":
			return "howitzer_105"
		case "GRILLE", "HUMMEL":
			return "howitzer_150"
		case "PANTHER", "ERSATZ":
			return "gun_75_panther"
		case "TIGER2", "JPANTHER":
			return "gun_88_long"
		}
	}
	if e.Weapon == sim.Guns[sim.Sherman] {
		return "gun_75"
	}
	switch e.Weapon.Name {
	case "20 mm", "Quad 20 mm":
		return "gun_20"
	case "37 mm":
		return "gun_37"
	case "57 mm", "6-pounder":
		return "gun_57"
	case "75 mm M2":
		return "howitzer_75"
	case "75 mm M6":
		return "gun_75"
	case "75 mm", "75 mm PaK 39":
		return "gun_75_long"
	case "76 mm", "3-inch":
		return "gun_76"
	case "17-pdr":
		return "gun_17pdr"
	case "88 mm":
		return "gun_88"
	case "90 mm":
		return "gun_90"
	case "105 mm":
		return "howitzer_105"
	case "150 mm":
		return "howitzer_150"
	}
	// Preserve the Petard mortar, rocket launchers and legacy events.
	return "cannon"
}

type motorID int

const silentMotor motorID = -1

const (
	radial motorID = iota
	twinDiesel
	fordV8
	multibank
	twinCadillac
	meteor
	bedford
	maybach230
	maybach120
	maybachSix
	praga
	frenchLight
	whiteSix
	scoutCar
	truckSix
	willys
	goliath
	marine
	trackLinks
)

var motorProfiles = [...]struct {
	clip       string
	gain, revs float64 // idle gain and pitch increase at full load
}{
	radial:       {"radial", .35, .76},
	twinDiesel:   {"diesel", .30, .58},
	fordV8:       {"ford", .36, .80},
	multibank:    {"multibank", .33, .71},
	twinCadillac: {"cadillac", .28, .85},
	meteor:       {"meteor", .33, .88},
	bedford:      {"bedford", .36, .60},
	maybach230:   {"maybach", .38, .65},
	maybach120:   {"maybach_light", .32, .78},
	maybachSix:   {"maybach_six", .26, .76},
	praga:        {"praga", .28, .75},
	frenchLight:  {"french", .25, .79},
	whiteSix:     {"white", .26, .83},
	scoutCar:     {"scout", .22, .89},
	truckSix:     {"truck", .24, .76},
	willys:       {"willys", .19, .94},
	goliath:      {"goliath", .12, .65},
	marine:       {"marine", .32, .30},
	trackLinks:   {"tracks", .12, .90},
}

// The simulation groups unrelated powerplants under the same chassis.
func engineFamily(u *sim.Unit) motorID {
	switch u.Role {
	case "M4A2", "M10", "ACHILLES":
		return twinDiesel
	case "JUMBO", "M36":
		return fordV8
	case "FIREFLY", "CRAB":
		return multibank
	case "CROMWELL":
		return meteor
	case "CHURCHILL", "AVRE", "CROC":
		return bedford
	case "AC":
		return scoutCar
	case "HT":
		if u.Enemy {
			return maybachSix
		}
		return whiteSix
	case "WESPE":
		return maybachSix
	case "HETZER", "GRILLE":
		return praga
	case "FRTANK", "BECKER":
		return frenchLight
	case "DECOY":
		return willys
	case "GOLIATH":
		return goliath
	}
	switch u.Type {
	case sim.Sherman:
		return radial
	case sim.Stuart:
		return twinCadillac
	case sim.Jeep:
		if u.IsJeep() {
			return willys
		}
	case sim.HalfTrack:
		return whiteSix
	case sim.PanzerII:
		return maybachSix
	case sim.PanzerIV:
		return maybach120
	case sim.Tiger:
		return maybach230
	case sim.Truck:
		return truckSix
	}
	return silentMotor
}

func motorSpeed(u *sim.Unit) float64 {
	// Marching transports move directly by their planned velocity.
	if u.Moving && (!u.IsTank() || u.Detail != nil) {
		return max(math.Abs(u.Speed), u.March.Len())
	}
	return math.Abs(u.Speed)
}

func engineMix(u *sim.Unit, distance float64, inside bool) (gain, pitch float64) {
	id := engineFamily(u)
	if id == silentMotor {
		return 0, 1
	}
	profile := motorProfiles[id]
	load := math.Sqrt(min(1, motorSpeed(u)/u.Spec().Road))
	pitch = .95 + profile.revs*load
	gain = profile.gain * (1 + .38*load)
	if distance > 0 {
		gain *= .46 / (1 + distance/10)
	}
	if inside {
		gain *= .84
	}
	if u.Engine {
		pitch *= .77
		gain *= .86
	}
	return gain, pitch
}

type motorTarget struct {
	gain, pitch, pan float64
}

// Keep one stream per family. A moving vehicle can be louder than a
// slightly closer idle. The player's own engine always has priority.
func motorTargets(w *sim.World, o optics) [len(motorProfiles)]motorTarget {
	var targets [len(motorProfiles)]motorTarget
	player := w.Player()
	yaw := o.direction(player).Yaw
	inside := o.view == sim.Main && !player.HasDriver()
	add := func(id motorID, delta sim.Vec, gain, pitch float64) {
		if gain <= targets[id].gain {
			return
		}
		pan := 0.
		if delta.Len() > 1 {
			pan = .76 * stereoPan(delta.Heading(), yaw)
		}
		targets[id] = motorTarget{gain, pitch, pan}
	}
	vehicle := func(u *sim.Unit) {
		delta := u.Pos.Sub(player.Pos)
		d := delta.Len()
		if d >= 52 && (w.Battle == nil || w.Battle.Winter == nil || !u.Moving || d > 180) {
			return
		}
		id := engineFamily(u)
		if id == silentMotor {
			return
		}
		gain, pitch := engineMix(u, d, inside)
		add(id, delta, gain, pitch)
		if id != willys && (u.IsTank() || u.Type == sim.HalfTrack || u.Role == "HT" || id == goliath) {
			speed := min(1, motorSpeed(u)/10)
			links := motorProfiles[trackLinks]
			add(trackLinks, delta, gain*links.gain/motorProfiles[id].gain*math.Sqrt(speed), .62+links.revs*speed)
		}
	}
	craft := func(c *sim.LandingCraft) {
		delta := c.Pos.Sub(player.Pos)
		if !c.Sunk && !c.Beached && delta.Len() < 52 {
			add(marine, delta, motorProfiles[marine].gain/(1+delta.Len()/10), 1)
		}
	}
	for _, u := range w.Units {
		if u.HP <= 0 || u.Escaped || u.Arrival > w.Tick {
			continue
		}
		if u.Landing && u.Craft != nil && !u.Craft.Beached {
			craft(u.Craft)
			continue
		}
		vehicle(u)
	}
	if w.Battle != nil {
		for i := range w.Battle.TroopCraft {
			craft(&w.Battle.TroopCraft[i])
		}
	}
	if pos, _, ok := w.Recovery.Pose(0); ok {
		next, _, _ := w.Recovery.Pose(1)
		vehicle(&sim.Unit{Type: sim.HalfTrack, Pos: pos, Speed: next.Sub(pos).Len() / sim.DT})
	}
	return targets
}

func (s *sounds) engines(w *sim.World, o optics) {
	dt := float64(rl.GetFrameTime())
	for i, t := range motorTargets(w, o) {
		if t.gain == 0 {
			t.pitch = 1
		}
		s.motors[i].mix(t.gain, t.pitch, t.pan, dt)
	}
}
