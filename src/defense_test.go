package main

import (
	"testing"
	"trackattack/src/sim"
)

func TestDefenseMarkerLeavesRoomForCrewOrders(t *testing.T) {
	w := sim.Deploy(9, 1, sim.Single, 0, nil)
	w.Battle.Done[0], w.Battle.Secured = true, true
	d, ok := w.Defense()
	if !ok {
		t.Fatal("expected a defense marker after the first order")
	}
	var c chartView
	c.focus(w)
	c.focusObjective(d.Center, w.Perimeter(d.Objective))
	w.Player().Pos = d.Center
	x, y := c.project(d.Center)
	pins := c.pins(w)
	if markerAt(pins, x, y) != -1 {
		t.Fatal("clicking the defense marker would select a crew")
	}
	for _, pin := range pins {
		if pin.index == w.Active && markerAt(pins, pin.x, pin.y) == w.Active {
			return
		}
	}
	t.Fatal("defending crew is no longer selectable")
}
