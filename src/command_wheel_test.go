package main

import (
	"math"
	"testing"
	"trackattack/src/sim"
)

func TestCommandWheelDirections(t *testing.T) {
	for _, test := range []struct {
		x, y float64
		want command
	}{
		{0, 0, noCommand}, {5, -8, noCommand},
		{0, -60, designate}, {100, -20, call75}, {60, 75, callRecovery},
		{-60, 75, halt}, {-100, -20, follow},
	} {
		var c commandWheel
		c.move(sim.V(test.x, test.y))
		if got := c.selection(); got != test.want {
			t.Errorf("motion (%g, %g) selected %d, want %d", test.x, test.y, got, test.want)
		}
	}
	var c commandWheel
	c.move(sim.V(0, -1000))
	c.move(sim.V(0, wheelReach))
	if c.selection() != noCommand {
		t.Error("returning to the center should cancel even after a long sweep")
	}
}

func TestCommandWheelSight(t *testing.T) {
	w := sim.Mission(0, 1)
	g := game{w: w, selected: 1}
	g.reset(w.Player())
	target := w.Units[w.Pilots()]
	g.issueCommand(designate)
	if w.AttackTarget(w.Units[1]) != target || w.Player().Attacking() || w.Units[2].Attacking() {
		t.Fatal("only the selected crew should engage the sighted tank")
	}
	g.look.Yaw += math.Pi
	g.issueCommand(call75)
	if w.Fire.Active() || w.Message != "No target spotted" {
		t.Fatal("a previous designation must not substitute for a target in the sight")
	}
	g.reset(w.Player())
	g.issueCommand(call75)
	if !w.Fire.Active() || w.Fire.Mode != sim.LightArtillery || w.Fire.Target != target.Pos {
		t.Fatal("expected a 75 mm fire mission at the sighted tank")
	}
}

func TestCommandWheelPlatoon(t *testing.T) {
	w := sim.Mission(0, 1)
	g := game{w: w, selected: w.Active}
	g.issueCommand(follow)
	if w.Units[1].Leader != w.Active+1 || w.Units[2].Leader != w.Active+1 || w.Player().Leader != 0 {
		t.Fatal("selecting only the player should address every other crew")
	}
	g.selectCrew(1, false)
	g.issueCommand(halt)
	if w.Units[1].Leader != 0 || len(w.Units[1].Path) != 0 || w.Units[2].Leader == 0 {
		t.Fatal("halt should clear orders for the selected crew only")
	}
	for _, u := range w.Units[w.Pilots():] {
		u.HP = 0
	}
	g.issueCommand(callRecovery)
	if w.Recovery.Phase != sim.Inbound || w.Recovery.Crew != w.Active {
		t.Fatal("recovery should go to the player even with another crew selected")
	}
}

func TestMapRightClickOnlyCancelsArtillery(t *testing.T) {
	w := sim.Mission(0, 1)
	g := game{w: w, tactical: true, selected: 1}
	w.FollowMe([]int{1})
	g.armed = true
	for range 2 {
		g.beginMapDrag(200, 200)
		g.moveMapDrag(200, 200, true)
		if g.armed || w.Units[1].Leader == 0 {
			t.Fatal("right-click should clear artillery targeting and preserve platoon orders")
		}
	}
}
