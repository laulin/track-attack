package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type mapDrag struct {
	active, box, advance, queue bool
	start, end, point           sim.Vec
	group                       []int
	enemy                       *sim.Unit
}

func (d mapDrag) dragged() bool {
	return d.end.Sub(d.start).Len()*float64(scale) >= 8
}

func (g *game) crewPins() []marker {
	if g.w.Battle == nil {
		return g.chart.markers(g.w)
	}
	return g.chart.pins(g.w)
}

func (g *game) enemyAt(x, y float64) *sim.Unit {
	var closest *sim.Unit
	radius := 11.
	for _, u := range g.w.Units[g.w.Pilots():] {
		if !u.Enemy || !u.Seen || u.HP <= 0 || u.Escaped || u.Arrival > g.w.Tick {
			continue
		}
		a, b := g.chart.project(u.Last)
		if d := math.Hypot(x-a, y-b); d <= radius && g.chart.contains(a, b) {
			radius, closest = d, u
		}
	}
	return closest
}

func (g *game) clickCrew(i int, pins []marker, now float64) {
	if !g.multi && g.lastClick.double(i, now) {
		g.selectCrew(i, false)
		for _, p := range pins {
			if p.index != i && g.available(p.index) && g.w.Units[p.index].VehicleCode() == g.w.Units[i].VehicleCode() {
				g.selectCrew(p.index, true)
			}
		}
		return
	}
	if g.multi {
		g.lastClick = repeatPress{}
	}
	g.selectCrew(i, g.multi)
}

func (g *game) beginSelection(x, y, now float64) {
	pins := g.crewPins()
	if i := markerAt(pins, x, y); i >= 0 {
		g.clickCrew(i, pins, now)
		return
	}
	g.lastClick = repeatPress{}
	if g.sendToRecovery(pins, x, y) {
		return
	}
	if i := g.chart.depotAt(g.chart.depotPins(g.w, pins), x, y); i >= 0 {
		g.showDepot(i)
		return
	}
	if g.enemyAt(x, y) == nil {
		g.drag = mapDrag{active: true, box: true, start: sim.V(x, y), end: sim.V(x, y), queue: g.multi}
	}
}

func (g *game) beginOrder(x, y float64, advance bool) {
	g.lastClick = repeatPress{}
	if g.armed {
		g.armed = false
		return
	}
	group := g.group(false)
	if len(group) == 0 {
		return
	}
	d := mapDrag{active: true, start: sim.V(x, y), end: sim.V(x, y), point: g.chart.point(x, y), group: group, queue: g.multi, advance: advance}
	if !advance {
		d.enemy = g.enemyAt(x, y)
	}
	g.drag = d
}

func (g *game) finishDrag(x, y float64) {
	d := g.drag
	g.drag = mapDrag{}
	if !d.active {
		return
	}
	d.end = sim.V(x, y)
	switch {
	case d.box:
		if !d.queue || !d.dragged() {
			g.clearSelection()
		}
		if d.dragged() {
			for _, p := range g.crewPins() {
				if p.x >= min(x, d.start.X) && p.x <= max(x, d.start.X) && p.y >= min(y, d.start.Z) && p.y <= max(y, d.start.Z) && !g.chosen(p.index) {
					g.selectCrew(p.index, true)
				}
			}
		}
	case d.enemy != nil:
		g.w.MapAttack(d.group, d.enemy, d.queue)
	default:
		var facing sim.Vec
		if d.dragged() {
			facing = d.end.Sub(d.start).Unit()
		}
		g.w.MapMove(d.group, d.point, facing, d.advance, d.queue)
	}
}

func (g *game) mapControls(k bindings) {
	if !rl.IsWindowFocused() {
		g.drag = mapDrag{}
		return
	}
	if rl.IsKeyPressed(rl.KeyS) {
		g.drag = mapDrag{}
		g.armed = false
		for _, i := range g.group(false) {
			g.w.Stop(i)
		}
		return
	}
	x, y := mouse()
	if g.drag.active {
		g.drag.end = sim.V(x, y)
		button := rl.MouseButtonRight
		if g.drag.box || g.drag.advance {
			button = rl.MouseButtonLeft
		}
		if rl.IsMouseButtonReleased(button) {
			g.finishDrag(x, y)
		} else if !rl.IsMouseButtonDown(button) {
			g.drag = mapDrag{}
		}
		return
	}
	g.navigateChart()
	if g.navigationKeys(k) {
		return
	}
	ctrl := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	if ctrl && rl.IsKeyPressed(letterA()) {
		for i := range g.w.Pilots() {
			if g.available(i) && !g.chosen(i) {
				g.selectCrew(i, true)
			}
		}
	}
	for i := range 9 {
		if rl.IsKeyPressed(rl.KeyOne + int32(i)) {
			g.controlGroup(i+1, ctrl, rl.GetTime())
		}
	}
	if !g.empty && rl.IsKeyPressed(rl.KeyEnter) && g.takeControl(g.selected) {
		return
	}
	if !g.depot.open {
		if !g.empty {
			g.choose(g.w)
		}
		if g.w.Battle == nil && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			for i := range g.w.Pilots() {
				if g.available(i) && over(sheetX, observerY(i), sheetW, 33) {
					g.selectCrew(i, g.multi)
					return
				}
			}
		}
	}
	if !g.chart.contains(x, y) || rl.IsMouseButtonDown(rl.MouseButtonMiddle) {
		return
	}
	if k.shortcut(rl.KeyF) && g.w.Battle != nil {
		if g.multi {
			var platoon []int
			for i := range g.w.Pilots() {
				if g.available(i) {
					platoon = append(platoon, i)
				}
			}
			g.w.MapMove(platoon, g.chart.point(x, y), sim.Vec{}, false, true)
		} else {
			g.w.Formation(g.chart.point(x, y))
		}
		return
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		if rl.IsKeyDown(k[support]) {
			g.armed = false
			return
		}
		g.beginOrder(x, y, false)
	} else if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		switch {
		case !g.empty && g.aiming(k):
			if g.w.CallFire(g.selected, g.chart.point(x, y), g.mode) {
				g.armed = false
			}
		case !ctrl && rl.IsKeyDown(letterA()):
			g.beginOrder(x, y, true)
		case rl.IsKeyDown(rl.KeyB):
			if !g.empty {
				g.w.MapArea(g.group(false), g.chart.point(x, y), g.multi)
			}
		default:
			g.beginSelection(x, y, rl.GetTime())
		}
	}
}
