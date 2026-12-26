package main

import (
	"testing"
	"trackattack/src/lan"
	"trackattack/src/sim"
)

func TestWaypointColors(t *testing.T) {
	local, old := sim.V(15, 30), sim.V(1, 2)
	g := game{w: &sim.World{Waypoint: &local}}
	if point := g.waypoints()[0]; point.pos != &local || point.color != waypointColor {
		t.Fatal("solo waypoint changed")
	}
	g.guest = &lan.Client{Slot: 2, Players: lan.Roster{
		{Name: "Host", Waypoint: &old},
		{Name: "Guest", Waypoint: &old},
		{Name: "Viewer", Waypoint: &old},
		{Name: "Scout", Waypoint: &old},
	}}
	points := g.waypoints()
	if points[0].pos != &local || points[0].color != playerColors[2] {
		t.Fatal("old snapshot displaced local edit")
	}
	for i, slot := range []int{2, 1, 0, 3} {
		if points[i].color != playerColors[slot] || points[i].name != g.guest.Players[slot].Name {
			t.Errorf("wrong owner or color on marker %d", i)
		}
	}
	g.w.Waypoint = nil
	if g.waypoints()[0].pos != nil {
		t.Fatal("old snapshot restored deleted marker")
	}
}

func TestWaypointBearings(t *testing.T) {
	p := sim.V(0, -100)
	var points waypoints
	for i := range points {
		points[i] = waypoint{pos: &p, color: playerColors[i]}
	}
	for _, look := range []float64{-2, 0, 2} {
		bearings := points.bearings(sim.Vec{}, look)
		if len(bearings) != len(points) {
			t.Fatal("shared bearing hid a marker")
		}
		for i, b := range bearings {
			if b.x < 435 || b.x > 845 || i > 0 && b.x-bearings[i-1].x < 16 || b.color != playerColors[i] || b.priority != (i == 0) {
				t.Fatalf("incorrect compass markers at %f: %+v", look, bearings)
			}
		}
	}
}
