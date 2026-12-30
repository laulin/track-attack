package main

import (
	"math"
	"slices"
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
	if i := markerAt(pins, x, y); i >= 0 && g.available(i) {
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
	for _, i := range d.group {
		if !g.available(i) {
			return
		}
	}
	switch {
	case d.box:
		if !d.queue || !d.dragged() {
			g.clearSelection()
		}
		if d.dragged() {
			for _, p := range g.crewPins() {
				if p.x >= min(x, d.start.X) && p.x <= max(x, d.start.X) && p.y >= min(y, d.start.Z) && p.y <= max(y, d.start.Z) && g.available(p.index) && !g.chosen(p.index) {
					g.selectCrew(p.index, true)
				}
			}
		}
	case d.enemy != nil:
		id := slices.Index(g.w.Units[g.w.Pilots():], d.enemy) + 1
		g.order(sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.Engage, Enemy: id}, Group: d.group, Queue: d.queue})
	default:
		order := sim.MapOrder{Kind: sim.Move, Point: d.point}
		if d.dragged() {
			order.Facing = d.end.Sub(d.start).Unit()
		}
		if d.advance {
			order.Kind = sim.AttackMove
		}
		g.order(sim.VehicleOrder{MapOrder: order, Group: d.group, Queue: d.queue})
	}
}

func (g *game) mapControls(k bindings) {
	if !rl.IsWindowFocused() {
		g.drag = mapDrag{}
		return
	}
	if rl.IsKeyPressed(k[mapStop]) {
		g.drag = mapDrag{}
		g.armed = false
		if group := g.group(false); len(group) > 0 {
			g.order(sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.Halt}, Group: group})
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
	g.navigateChart(k)
	if g.navigationKeys(k) {
		return
	}
	ctrl := rl.IsKeyDown(k[groupKey])
	if !g.spectator() && g.platoonKeys(k, ctrl) {
		return
	}
	formationPressed := !g.spectator() && rl.IsKeyPressed(k[formationKey])
	area := rl.IsKeyDown(k[areaKey])
	if formationPressed && area {
		g.w.ToggleAreaRound()
	}
	if !g.chart.contains(x, y) || rl.IsMouseButtonDown(rl.MouseButtonMiddle) {
		return
	}
	if formationPressed && !area {
		g.formation(sim.MoveFormation, g.chart.point(x, y), g.multi)
		return
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		if rl.IsKeyDown(k[support]) {
			g.armed = false
			return
		}
		g.beginOrder(x, y, false)
	} else if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		g.mapLeftClick(k, x, y)
	}
}

func (g *game) mapLeftClick(k bindings, x, y float64) {
	switch {
	case rl.IsKeyDown(k[areaKey]):
		if !g.empty {
			g.armed = false
			g.areaFire(g.chart.point(x, y))
		}
	case !g.empty && g.aiming(k):
		if g.requestFire(g.chart.point(x, y)) {
			g.armed = false
		}
	case !rl.IsKeyDown(k[groupKey]) && rl.IsKeyDown(k[attackMove]):
		g.beginOrder(x, y, true)
	default:
		g.beginSelection(x, y, rl.GetTime())
	}
}

func (g *game) platoonKeys(k bindings, ctrl bool) bool {
	if ctrl && rl.IsKeyPressed(k[attackMove]) {
		for i := range g.w.Pilots() {
			if g.available(i) && !g.chosen(i) {
				g.selectCrew(i, true)
			}
		}
	}
	for i := range 9 {
		if rl.IsKeyPressed(k[slot1+i]) {
			g.controlGroup(i+1, ctrl, rl.GetTime())
		}
	}
	if !g.empty && rl.IsKeyPressed(k[battleConfirm]) && g.takeControl(g.selected) {
		return true
	}
	if !g.depot.open && !g.empty {
		g.choose()
	}
	return false
}

func (g *game) areaFire(point sim.Vec) {
	g.order(sim.VehicleOrder{
		MapOrder: sim.MapOrder{Kind: sim.AreaFire, Point: point, Smoke: g.w.AreaSmoke()},
		Group:    g.group(false), Queue: g.multi,
	})
}
