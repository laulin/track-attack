package main

import (
	"math"
	"trackattack/src/sim"
)

const (
	mapLeft      = 76.
	mapTop       = 59.
	mapSize      = 590.
	trainingSize = 354.
	pinRadius    = 14.
)

func trainingChart() chartView {
	return chartView{size: trainingSize, x: mapLeft, y: mapTop, width: mapSize, height: mapSize}
}

func (g *game) mapView() chartView {
	if g.chart.width == 0 {
		g.chart.focus(g.w)
	}
	return g.chart
}
func overMap() bool { return over(mapLeft, mapTop, mapSize, mapSize) }

type marker struct {
	index int
	x, y  float64
}

func (m *marker) move(dx, dy float64) {
	m.x = max(mapLeft+pinRadius, min(mapLeft+mapSize-pinRadius, m.x+dx))
	m.y = max(mapTop+pinRadius, min(mapTop+mapSize-pinRadius, m.y+dy))
}

// Separate the numbered pins when the platoon bunches up. Routes, ranges
// and leaders still start at the actual position of each vehicle.
func (c chartView) markers(w *sim.World) []marker {
	pins := make([]marker, 0, 6)
	for i, u := range w.Units[:w.Pilots()] {
		if u.Enemy || u.HP <= 0 {
			continue
		}
		x, y := c.project(u.Pos)
		if !c.contains(x, y) {
			continue
		}
		m := marker{i, x, y}
		m.move(0, 0)
		pins = append(pins, m)
	}
	for range 24 {
		moved := false
		for i := range pins {
			a := &pins[i]
			for j := 0; j < i; j++ {
				b := &pins[j]
				dx, dy := a.x-b.x, a.y-b.y
				d := math.Hypot(dx, dy)
				if d >= 31.9 {
					continue
				}
				if d == 0 {
					dx, dy, d = 1, 1, math.Sqrt2
				}
				step := (32 - d) / (2 * d)
				a.move(dx*step, dy*step)
				b.move(-dx*step, -dy*step)
				moved = true
			}
		}
		if !moved {
			break
		}
	}
	return pins
}

func markerAt(pins []marker, x, y float64) int {
	return nearestMarker(pins, x, y, pinRadius+2)
}

func nearestMarker(pins []marker, x, y, dist float64) int {
	best := -1
	for _, m := range pins {
		if d := math.Hypot(x-m.x, y-m.y); d <= dist {
			best, dist = m.index, d
		}
	}
	return best
}

func (g *game) mapClick(x, y float64, aiming bool) {
	c := g.mapView()
	pins := c.markers(g.w)
	if i := markerAt(pins, x, y); i >= 0 {
		g.selectCrew(i, g.multi)
		return
	}
	if !aiming {
		if g.sendToRecovery(pins, x, y) {
			return
		}
		if i := c.depotAt(c.depotPins(g.w, pins), x, y); i >= 0 {
			g.showDepot(i)
			return
		}
	}
	target := c.point(x, y)
	if aiming {
		if g.w.CallFire(g.selected, target, g.mode) {
			g.armed = false
		}
	} else {
		g.w.MoveGroup(g.group(false), target)
	}
}

func (g *game) drawPins(pins []marker, hover int) {
	w := g.w
	for _, m := range pins {
		x, y := g.chart.project(w.Units[m.index].Pos)
		line(x, y, m.x, m.y, 2, ink)
		dot(x, y, 3, ink)
	}
	for _, m := range pins {
		x, y := m.x, m.y
		fill, fg := 0x253e38, ivory
		if g.chosen(m.index) {
			fill, fg = 0xf5bd54, ink
		}
		if m.index == hover {
			fill, fg = 0xfff0bf, ink
		}
		dot(x+1.5, y+2, 14, 0x523c25)
		dot(x, y, 14, ink)
		dot(x, y, 12, fill)
		if g.chosen(m.index) {
			ring(x, y, 15, 2, dangerInk)
		}
		mid(x, y-11, 20, fg, fmtf("%d", m.index+1))
	}
}
