package main

import (
	"math"
	"testing"
	"trackattack/src/sim"
)

func TestCompassOrdersAtNorrey(t *testing.T) {
	w := sim.Deploy(9, 1, sim.Single, 0, nil)
	b := w.Battle
	b.Secured, b.Done[0], b.Done[3] = true, true, true
	from := w.Player().Pos
	look := w.Target().Sub(from).Heading()
	orders := compassOrders(w, look, from)
	if len(orders) != 3 {
		t.Fatalf("expected a shield and two unfinished orders, got %v", orders)
	}
	for _, o := range orders {
		switch o.number {
		case 1:
			if o.shield == nil || o.shield.Name != "Bretteville" || o.priority {
				t.Fatal("completed defense was not retained as a shield")
			}
		case 2:
			if !o.priority || o.x != 640 || o.color != carmin {
				t.Fatal("the mandatory order at Norrey should be centered and highlighted")
			}
		case 3:
			if o.priority || o.color != sepia {
				t.Fatal("optional order has the wrong style")
			}
		default:
			t.Fatalf("unexpected order %d", o.number)
		}
	}
	w.Won, b.Done[1] = true, true
	if left := compassOrders(w, look, from); len(left) != 1 || left[0].number != 3 {
		t.Fatal("only the uncompleted optional order should remain after victory")
	}
	b.Liaison = true
	if travel := compassOrders(w, look, from); len(travel) != 1 || travel[0].number != 0 || travel[0].offset != waypointOffset(w.Flag.Sub(from), look) {
		t.Fatal("travel should point only to the rendezvous")
	}
}

func TestCompassRaidOrders(t *testing.T) {
	cfg := sim.DefaultSkirmish(43)
	cfg.Kind = sim.Raid
	w := sim.NewSkirmish(cfg, 0)
	if !w.Prioritize(1) {
		t.Fatal("could not select a raid target")
	}
	orders := compassOrders(w, 0, w.Player().Pos)
	if len(orders) != cfg.Objectives-1 {
		t.Fatal("expected every available raid target")
	}
	for _, o := range orders {
		if o.number == cfg.Objectives || o.priority != (o.number == 2) {
			t.Fatal("locked extraction or incorrect priority on compass")
		}
	}
	for i := range cfg.Objectives - 1 {
		w.Battle.Done[i] = true
	}
	if exit := compassOrders(w, 0, w.Player().Pos); len(exit) != 1 || exit[0].number != cfg.Objectives {
		t.Fatal("extraction marker missing after raid")
	}
}

func TestCompassSpacing(t *testing.T) {
	w := sim.Deploy(5, 1, sim.Single, 0, nil)
	from := w.Player().Pos
	for degrees := range 360 {
		look := float64(degrees) * math.Pi / 180
		orders := compassOrders(w, look, from)
		if len(orders) != len(w.Battle.Done) {
			t.Fatal("missing beach objectives")
		}
		label := waypointLabelX(640, orders)
		for i, o := range orders {
			if o.x < 435 || o.x > 845 || math.Abs(o.x-label) < 37+18*compassIconScale {
				t.Fatalf("badge outside compass or under waypoint at %d degrees", degrees)
			}
			if i > 0 && (o.offset < orders[i-1].offset || o.x-orders[i-1].x < 33*compassIconScale) {
				t.Fatalf("badges overlap or swap bearings at %d degrees", degrees)
			}
		}
	}
}
