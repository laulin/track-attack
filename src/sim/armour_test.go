package sim

import (
	"math"
	"testing"
)

func TestPlatePenetration(t *testing.T) {
	w := World{Difficulty: 1}
	for _, tc := range []struct {
		role    string
		bearing float64
		gun     Weapon
		want    int
	}{
		{"TIGER", 0, Guns[Sherman], 34},
		{"TIGER", 35, Guns[Sherman], 0},
		{"TIGER", 90, Guns[Sherman], 68},
		{"TIGER", 180, Guns[Sherman], 68},
		{"TIGER", 90, Guns[Stuart], 0},
		{"PZ4", 0, Guns[Sherman], 68},
		{"PANTHER", 0, Guns[Sherman], 0}, // Same nominal thickness as Panzer IV, steeper slope.
		{"PANTHER", 0, seventeenPounder, 118},
		{"TIGER2", 0, seventeenPounder, 0},
	} {
		u := &Unit{Role: tc.role, Type: enemyType(tc.role), Yaw: .43, Aim: 2.1}
		dir := Forward(u.Yaw + tc.bearing*math.Pi/180 + math.Pi)
		p := Projectile{Gun: tc.gun, Damage: tc.gun.Damage, Dir: dir}
		hit := Hit{Unit: u, Height: 1, Pos: u.Pos.Sub(dir)}
		if got := w.apDamage(p, hit); got != tc.want {
			t.Errorf("%s vs %s at %.0f degrees: got %d, want %d", tc.gun.Name, tc.role, tc.bearing, got, tc.want)
		}
	}
}

func TestRoofContact(t *testing.T) {
	for _, tc := range []struct {
		role            string
		slope, belowTop float64
		destroyed       bool
	}{
		{"TIGER", -2.15, 0, true},
		{"TIGER", -.25, 0, false},
		{"TIGER", -2.15, .1, false},
		{"TIGER2", -2.15, 0, false},
		{"M10", -.25, 0, true},
	} {
		w := &World{Tick: 1}
		u := w.spawn(Tiger, 0, 0, true)
		u.Role = tc.role
		h := Hit{Unit: u, Height: u.hitHeight(w.Tick) - tc.belowTop, Slope: tc.slope}
		w.impact(Projectile{Gun: carrierMortar, Round: highExplosive, Damage: carrierMortar.Damage, Indirect: true}, h)
		if (u.HP == 0) != tc.destroyed {
			t.Errorf("%+v left %d HP", tc, u.HP)
		}
	}
}

func TestCarrierMortarCrossesRoof(t *testing.T) {
	w := &World{Tick: 1}
	u := w.spawnAlly("M21", Vec{})
	target := w.spawn(Tiger, 0, -300, true)
	w.fireCarrierMortar(u, target.Pos)
	if len(w.Shots) != 1 {
		t.Fatal("no mortar round")
	}
	// Remove the random range and bearing error to test a centered hit.
	p := &w.Shots[0]
	p.Dir = target.Pos.Sub(p.From).Unit()
	p.Limit = target.Pos.Sub(p.From).Len()
	for range 360 {
		w.advanceShots()
	}
	if target.HP != 0 {
		t.Fatalf("centered mortar left %d HP", target.HP)
	}
}

func TestSupportRoofHits(t *testing.T) {
	for _, tc := range []struct {
		mode      FireMode
		role      string
		offset    float64
		destroyed bool
	}{
		{Mortars, "TIGER", 0, true},
		{Mortars, "TIGER", 2, false},
		{Mortars, "TIGER2", 0, false},
		{Bomb, "TIGER2", 0, true},
		{Strafe, "TIGER", 0, false},
	} {
		w := Mission(tigerLesson, 1)
		u := w.Units[w.Pilots()]
		u.Role = tc.role
		w.Fire = FireOrder{Mode: tc.mode, Points: []Vec{u.Pos.Add(V(tc.offset, 0))}, Start: w.Tick}
		w.bombard()
		if (u.HP == 0) != tc.destroyed {
			t.Errorf("%+v left %d HP", tc, u.HP)
		}
	}
}
