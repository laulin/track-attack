package main

import (
	"math"
	"testing"
	"trackattack/src/lan"
	"trackattack/src/sim"
)

func TestPlayerMarksFollowSeats(t *testing.T) {
	w := sim.NewSkirmish(sim.DefaultSkirmish(43), 1)
	roster := lan.Roster{{Name: "Scout"}, {Name: "Ranger"}, {Name: "Fox"}, {Name: "Red"}}
	for slot := range roster {
		if slot > 0 && !w.Join(slot) {
			t.Fatalf("cannot join slot %d", slot)
		}
		roster[slot].Vehicle = w.Vehicle(slot)
	}
	marks := markPlayers(w, roster)
	seen := map[int]bool{}
	for slot, player := range roster {
		mark := marks.lookup(w.Units[player.Vehicle])
		if mark.name != player.Name || mark.color != playerColors[slot] || seen[mark.color] || mark.color == 0 {
			t.Fatalf("incorrect or duplicate marking for %s: %+v", player.Name, mark)
		}
		seen[mark.color] = true
	}

	// The host observes a survivor until a guest frees a seat.
	w.Units[0].HP = 0
	w.Step(sim.Input{})
	roster[0].Vehicle = w.Vehicle(0)
	marks = markPlayers(w, roster)
	if marks.lookup(w.Units[0]) != (playerMark{}) || marks.lookup(w.Player()).name == "Scout" {
		t.Fatal("an observer marked the wreck or the vehicle under observation")
	}
	w.Leave(2)
	roster[2] = lan.Player{}
	roster[0].Vehicle = w.Vehicle(0)
	marks = markPlayers(w, roster)
	if mark := marks.lookup(w.Units[2]); mark.name != "Scout" || mark.color != playerColors[0] {
		t.Fatalf("new seat did not inherit the player's color: %+v", mark)
	}
	w.Leave(3)
	roster[3] = lan.Player{}
	marks = markPlayers(w, roster)
	if marks.lookup(w.Units[3]) != (playerMark{}) {
		t.Fatal("disconnected guest left a pennant behind")
	}
	if markPlayers(w, lan.Roster{}) != (playerMarks{}) {
		t.Fatal("offline game retained player marks")
	}
}

func TestPlayableAerials(t *testing.T) {
	for _, card := range catalogue[0] {
		switch card.kind {
		case sim.Sherman, sim.Stuart, sim.HalfTrack, sim.Jeep:
		default:
			continue
		}
		id := vehicleID{card.kind, card.role}
		model := id.finish(false, false)
		mount := model.antenna
		part := &model.hull
		if mount.turret {
			part = &model.turret
		}
		// Check the actual geometry, including the scale of light vehicles.
		onMast := false
		for i := 0; i < len(part.xyz); i += 3 {
			x, y, z := float64(part.xyz[i]), float64(part.xyz[i+1]), float64(part.xyz[i+2])
			if math.Abs(mount.tip.y-y) < .001 && math.Hypot(mount.tip.x-x, mount.tip.z-z) < .02 {
				onMast = true
				break
			}
		}
		if mount.tip.y < 3 || !onMast {
			t.Errorf("%s is missing a pennant mount at its aerial tip: %+v", card.name, mount)
		}
	}
}

func TestAerialFollowsTurretOrHull(t *testing.T) {
	v := pose{unit: &sim.Unit{}, yaw: 0, aim: math.Pi / 2}
	at := p(3, .5, 5)
	mount := aerialMount{tip: p(1, 4, 2)}
	if got := mount.position(v, at); got != p(4, 4.5, 7) {
		t.Fatalf("hull mount moved with gun: %+v", got)
	}
	mount.turret = true
	got := mount.position(v, at)
	if math.Abs(got.x-1) > 1e-6 || got.y != 4.5 || math.Abs(got.z-6) > 1e-6 {
		t.Fatalf("turret mount did not follow gun: %+v", got)
	}
}
