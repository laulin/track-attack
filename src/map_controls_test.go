package main

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func trainingMap(t *testing.T) *game {
	t.Helper()
	old := scale
	scale = 1
	t.Cleanup(func() { scale = old })
	g := &game{w: sim.Mission(0, 1), tactical: true}
	g.chart.focus(g.w)
	return g
}

func TestSelectionGestures(t *testing.T) {
	g := trainingMap(t)
	check := func(want ...int) {
		t.Helper()
		if got := g.group(false); !slices.Equal(got, want) {
			t.Fatalf("selected %v, want %v", got, want)
		}
	}
	pins := g.crewPins()
	g.beginSelection(pins[1].x, pins[1].y, 1)
	check(1)
	g.multi = true
	g.beginSelection(pins[0].x, pins[0].y, 1.1)
	check(0, 1)
	g.beginSelection(pins[1].x, pins[1].y, 1.2)
	check(0)
	g.beginSelection(pins[0].x, pins[0].y, 1.3)
	g.updateSelection()
	check()
	g.beginOrder(300, 300, false)
	if g.drag.active {
		t.Fatal("started an order without a selection")
	}
	g.multi = false
	for _, now := range []float64{2, 2.2} {
		g.beginSelection(pins[0].x, pins[0].y, now)
	}
	check(0, 1)
	g.beginSelection(240, 320, 3)
	g.finishDrag(244, 325)
	check()
	g.beginSelection(480, 600, 4)
	g.finishDrag(300, 100)
	check(0, 1, 2)
	g.w.Units[1].Pos = sim.V(800, 800)
	for _, now := range []float64{5, 5.2} {
		g.clickCrew(0, g.crewPins(), now)
	}
	check(0)
}

func TestControlGroups(t *testing.T) {
	g := trainingMap(t)
	center := g.chart.center
	g.selectCrew(1, true)
	g.controlGroup(9, true, 0)
	g.selectCrew(2, false)
	g.controlGroup(1, true, 1)
	g.controlGroup(9, false, 2)
	if !slices.Equal(g.group(false), []int{0, 1}) || g.chart.center != center {
		t.Fatal("single recall")
	}
	g.controlGroup(9, false, 2.2)
	want := g.w.Units[0].Pos.Add(g.w.Units[1].Pos).Mul(.5)
	if g.chart.center != want {
		t.Fatal("group center", g.chart.center, want)
	}
	g.w.Units[1].HP = 0
	g.controlGroup(9, false, 4)
	if !slices.Equal(g.group(false), []int{0}) {
		t.Fatal("recalled a lost crew")
	}
	g.controlGroup(1, true, 5)
	if g.w.Units[2].ControlGroups != 0 || g.w.Units[0].ControlGroups != 1 {
		t.Fatal("group replacement did not move the selected crew")
	}
}

func TestControlGroupReassignment(t *testing.T) {
	g := trainingMap(t)
	g.controlGroup(1, true, 0)
	g.selectCrew(1, true)
	g.controlGroup(2, true, 1)
	g.controlGroup(1, false, 2)
	if got := g.group(false); len(got) != 0 {
		t.Fatalf("group 1 still contains %v", got)
	}
	g.controlGroup(2, false, 3)
	if got := g.group(false); !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("group 2 contains %v, want [0 1]", got)
	}

	g.selectCrew(0, false)
	g.selectCrew(2, true)
	g.controlGroup(1, true, 4)
	g.controlGroup(2, false, 5)
	if got := g.group(false); !slices.Equal(got, []int{1}) {
		t.Fatalf("group 2 contains %v, want [1]", got)
	}
}

func TestMapOrderPressAndThreshold(t *testing.T) {
	g := trainingMap(t)
	w := g.w
	u := w.Player()
	x, y := g.chart.project(u.Pos.Add(sim.V(0, -100)))
	p := g.chart.point(x, y)
	for _, factor := range []float32{1, 2} {
		scale = factor
		g.beginOrder(x, y, false)
		g.finishDrag(x+7/float64(factor), y)
		if u.CurrentOrder == nil || u.Goal != p || u.CurrentOrder.Facing != (sim.Vec{}) {
			t.Fatal("short click", u.CurrentOrder)
		}
		g.beginOrder(x, y, false)
		g.finishDrag(x+8/float64(factor), y)
		if u.Goal != p || u.CurrentOrder.Facing != sim.V(1, 0) {
			t.Fatal("oriented drag", u.CurrentOrder)
		}
	}
	enemy := w.Units[w.Pilots()]
	enemy.Seen, enemy.Last, enemy.SeenAt = true, enemy.Pos, 1
	a, b := g.chart.project(enemy.Last)
	g.beginOrder(a, b, false)
	enemy.Last.X += 30
	g.finishDrag(x, y)
	if w.AttackTarget(u) != enemy {
		t.Fatal("target changed between press and release")
	}
	g.beginOrder(x, y, false)
	g.finishDrag(g.chart.project(enemy.Last))
	if u.Attacking() || u.Goal != p || math.Abs(u.CurrentOrder.Facing.Len()-1) > .0001 {
		t.Fatal("release over enemy changed movement order")
	}
	g.multi = true
	g.beginOrder(x, y, true)
	g.finishDrag(x, y)
	if len(u.Queue) != 1 || u.Queue[0].Kind != sim.AttackMove {
		t.Fatal("attack-move was not queued")
	}
}

func TestAreaFireOverridesArmedSupport(t *testing.T) {
	for _, role := range []string{"M8", "M105", "AVRE", "M21"} {
		t.Run(role, func(t *testing.T) {
			config := sim.DefaultSkirmish(43)
			if role == "M105" {
				config = sim.DefaultWinterSkirmish(43)
			}
			config.Vehicles[1] = role
			w := sim.NewSkirmish(config, 1)
			g := game{w: w, tactical: true, selected: 1}
			g.chart.focus(w)
			g.armed = true
			u := w.Units[1]
			x, y := g.chart.project(u.Pos.Add(sim.V(260, 0)))
			point := g.chart.point(x, y)
			keys := defaults
			if role == "M105" {
				keys.set(areaKey, rl.KeyF3)
			}
			rl.PlayAutomationEvent(rl.AutomationEvent{Type: 2, Params: [4]int32{keys[areaKey]}})
			defer rl.PlayAutomationEvent(rl.AutomationEvent{Type: 1, Params: [4]int32{keys[areaKey]}})
			if g.aiming(keys) {
				t.Error("support preview hid the area fire preview")
			}
			g.mapLeftClick(keys, x, y)
			w.Step(sim.Input{})
			if g.armed || w.Fire.Active() || len(w.Shots) != 1 || !w.Shots[0].Indirect ||
				w.Shots[0].Gun != u.Gun() || w.Shots[0].AreaTarget == nil || *w.Shots[0].AreaTarget != point {
				t.Fatal("expected one vehicle round at the clicked position", w.Message)
			}
		})
	}
}

func TestSupportCanUseShift(t *testing.T) {
	for _, key := range []int32{rl.KeyLeftShift, rl.KeyRightShift} {
		keys := defaults
		keys.set(support, key)
		keys.set(fire, rl.KeyT)
		data, err := json.Marshal(keys)
		if err != nil {
			t.Fatal(err)
		}
		var got bindings
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if got != keys || got[support] != key || got[mapQueue] == key || got[fire] != rl.KeyT {
			t.Fatal("support migration", got)
		}
	}
}
