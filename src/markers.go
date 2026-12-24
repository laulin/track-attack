package main

import (
	"math"
)

const (
	mapLeft = 76.

	mapSize = 590.

	pinRadius = 14.
)

func (g *game) mapView() chartView {
	if g.chart.width == 0 {
		g.chart.focus(g.w)
	}
	return g.chart
}

type marker struct {
	index int
	x, y  float64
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
