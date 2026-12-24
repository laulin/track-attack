package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const moveInk = 0x13733d

func (g *game) groupBadge(m marker, pins []marker) {
	mask := g.w.Units[m.index].ControlGroups
	if mask == 0 {
		return
	}
	digits := ""
	for i := range 9 {
		if mask&(1<<i) != 0 {
			digits += fmtf("%d", i+1)
		}
	}
	width := float64(len(digits))*8 + 6
	// Put the badge on the least crowded corner of the numbered pin.
	var x, y float64
	best := -1.
	for _, corner := range []sim.Vec{sim.V(1, -1), sim.V(-1, -1), sim.V(1, 1), sim.V(-1, 1)} {
		a := m.x + corner.X*(9+width/2) - width/2
		b := m.y + corner.Z*16 - 7.5
		a = max(g.chart.x, min(a, g.chart.x+g.chart.width-width))
		b = max(g.chart.y, min(b, g.chart.y+g.chart.height-15))
		gap := 40.
		for _, p := range pins {
			gap = min(gap, math.Hypot(p.x-a-width/2, p.y-b-7.5))
		}
		if gap > best {
			best, x, y = gap, a, b
		}
	}
	rect(x, y, width, 15, ink)
	label(mono, x+width/2, y, 14, gold, digits, true)
}

func (g *game) drawRoute(u *sim.Unit) {
	c := g.chart
	color := moveInk
	if u.Attacking() || u.Advancing() {
		color = carmin
	}
	x, y := c.project(u.Pos)
	leg := func(p sim.Vec, col int) {
		a, b := c.project(p)
		line(x, y, a, b, 2.4, col)
		x, y = a, b
	}
	for _, p := range u.Path {
		leg(p, color)
	}
	if len(u.Path) > 0 {
		ring(x, y, 5, 2, color)
	}
	if enemy := g.w.AttackTarget(u); enemy != nil {
		a, b := x, y
		leg(enemy.Last, carmin)
		x, y = a, b
	} else if order := u.CurrentOrder; order != nil && order.Kind == sim.AreaFire {
		a, b := x, y
		leg(order.Point, carmin)
		ring(x, y, 7, 2, carmin)
		x, y = a, b
	}
	for _, order := range u.Queue {
		col := moveInk
		if order.Kind != sim.Move {
			col = carmin
		}
		a, b := x, y
		leg(order.Point, col)
		ring(x, y, 4, 1.8, col)
		if order.Kind == sim.AreaFire || order.Kind == sim.Engage {
			x, y = a, b
		}
	}
}

func tankPreview(x, y float64, dir sim.Vec, col int, radius float64) {
	right := sim.V(-dir.Z, dir.X)
	mark := func(side, from, to, width float64, color int) {
		p := sim.V(x, y).Add(right.Mul(side * radius))
		a, b := p.Add(dir.Mul(from*radius)), p.Add(dir.Mul(to*radius))
		line(a.X, a.Z, b.X, b.Z, width*radius, color)
	}
	for _, side := range []float64{-1, 1} {
		mark(side*.57, -.88, .88, .36, ink)
	}
	mark(0, -.8, .82, 1.04, col)
	dot(x, y, radius*.46, ink)
	dot(x, y, radius*.3, ivory)
	mark(0, .15, 1.55, .24, ink)
}

func (g *game) drawGesture() {
	d := g.drag
	if !d.active || !d.dragged() || d.enemy != nil {
		return
	}
	x, y, a, b := d.start.X, d.start.Z, d.end.X, d.end.Z
	if d.box {
		panel(min(x, a), min(y, b), math.Abs(x-a), math.Abs(y-b), moveInk, 45)
		for _, v := range []float64{x, a} {
			line(v, y, v, b, 2, moveInk)
		}
		for _, v := range []float64{y, b} {
			line(x, v, a, v, 2, moveInk)
		}
		return
	}
	dir := d.end.Sub(d.start).Unit()
	color := moveInk
	if d.advance {
		color = carmin
	}
	line(x, y, a, b, 5, ivory)
	line(x, y, a, b, 2.8, color)
	for _, s := range []float64{-1, 1} {
		line(a, b, a-dir.X*10+s*dir.Z*6, b-dir.Z*10-s*dir.X*6, 3, color)
	}
	size := min(10., max(4., 4*g.chart.width/g.chart.size))
	places := g.w.Places(d.group, d.point, dir)
	for _, slot := range places {
		px, py := g.chart.project(slot.Point)
		if slot.Valid {
			tankPreview(px, py, dir, color, size)
		} else {
			ring(px, py, 7, 2, carmin)
			line(px-5, py-5, px+5, py+5, 2, carmin)
		}
	}
	// At theatre scale the true positions can be less than a pixel apart.
	// Keep them on the map and add a local view at the same bearing.
	if len(places) > 1 && g.chart.size > g.chart.width {
		cx, cy := g.chart.x+76, g.chart.y+86
		if x < g.chart.x+g.chart.width/2 {
			cx = g.chart.x + g.chart.width - 76
		}
		if y < g.chart.y+g.chart.height/2 {
			cy = g.chart.y + g.chart.height - 70
		}
		panel(cx-66, cy-77, 132, 137, ink, 235)
		mid(cx, cy-76, 15, ivory, "Formation")
		rect(cx-63, cy-57, 126, 114, 0xe4cf98)
		line(cx-6, cy, cx+6, cy, 1, sepia)
		line(cx, cy-6, cx, cy+6, 1, sepia)
		extent := 17.
		for _, slot := range places {
			extent = max(extent, slot.Point.Sub(d.point).Len())
		}
		for _, slot := range places {
			offset := slot.Point.Sub(d.point).Mul(44 / extent)
			if slot.Valid {
				tankPreview(cx+offset.X, cy+offset.Z, dir, color, min(9., max(4., 160/extent)))
			} else {
				ring(cx+offset.X, cy+offset.Z, 5, 2, carmin)
			}
		}
	}
}

func (g *game) drawOrders(k bindings, pins []marker) {
	for _, m := range pins {
		g.groupBadge(m, pins)
	}
	c := g.chart
	for _, s := range g.w.Shots {
		if s.Indirect && !s.Enemy {
			point, _ := s.At(s.Limit)
			x, y := c.project(point)
			a, b := c.project(s.From)
			line(a, b, x, y, 2, carmin)
			ring(x, y, max(5., 12*c.width/c.size), 2, carmin)
		}
	}
	g.drawGesture()
	cursor := int32(rl.MouseCursorArrow)
	x, y := mouse()
	if c.contains(x, y) && !g.empty && !g.drag.box {
		p := c.point(x, y)
		switch {
		case g.aiming(k):
			cursor = rl.MouseCursorCrosshair
		case rl.IsKeyDown(rl.KeyB):
			cursor = rl.MouseCursorNotAllowed
			guns := 0
			for _, i := range g.group(false) {
				u := g.w.Units[i]
				if g.w.OnMap(p) && u.AreaInRange(p) && u.Ammo > 0 && !u.Cannon {
					cursor = rl.MouseCursorCrosshair
					guns++
				}
			}
			r := max(6., 12*c.width/c.size)
			discs(x, y, r, carmin, 58)
			ring(x, y, r, 2, carmin)
			round := "HE"
			if g.w.AreaSmoke() {
				round = "Smoke"
			}
			hint := fmtf("%s  ·  %d in range  ·  65–1200 m", round, guns)
			if danger := dangerLabel(g.w, p, 12); danger != "" && !g.w.AreaSmoke() {
				hint = danger
			}
			tx, ty := min(x+13, c.x+c.width-252), max(y-37, c.y+3)
			panel(tx, ty, 249, 24, ink, 235)
			fit(tx+6, ty+4, 237, 15, ivory, hint)
		case g.drag.enemy != nil || !g.drag.active && g.enemyAt(x, y) != nil:
			cursor = rl.MouseCursorCrosshair
		case g.drag.active:
			cursor = rl.MouseCursorResizeAll
		case markerAt(pins, x, y) >= 0:
			cursor = rl.MouseCursorArrow
		case !g.w.Passable(p, g.w.Units[g.selected]):
			cursor = rl.MouseCursorNotAllowed
		default:
			cursor = rl.MouseCursorResizeAll
		}
	}
	if g.mapCursor != cursor {
		rl.SetMouseCursor(cursor)
		g.mapCursor = cursor
	}
}
