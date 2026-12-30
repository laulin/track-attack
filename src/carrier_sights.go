package main

import (
	"math"
	"trackattack/src/sim"
)

func mortarMask() {
	const r, dark = 302., 0x0d100e
	rect(-1500, -1200, 4400, 1560-r, dark)
	rect(-1500, 360+r, 4400, 1300, dark)
	for i := -302; i < 302; i += 2 {
		y := float64(i + 1)
		d := math.Sqrt(r*r - y*y)
		rect(-1500, 360+y-1, 2140-d, 3, dark)
		rect(640+d, 360+y-1, 2000, 3, dark)
	}
	ring(640, 360, r+9, 17, 0x292d25)
	ring(640, 360, r+14, 2, 0x545744)
	ring(640, 360, r+5, 3, 0x171915)
	ring(640, 360, r, 2, 0x898260)
}

func (o optics) mortarSight(w *sim.World) {
	mortarMask()
	const x, y = 640., 360.
	col := toneOf(0xf6c783).mix(toneOf(0x171711), w.Daylight()).tint(0xffffff)
	for _, sign := range sides {
		line(x+sign*6, y, x+sign*295, y, 1.6, col)
		line(x, y+sign*6, x, y+sign*158, 1.6, col)
		for i := 1; i <= 12; i++ {
			tick := 5.
			if i%4 == 0 {
				tick = 12
			}
			d := sign * float64(i) * 21
			line(x+d, y-tick, x+d, y+tick, 1.6, col)
			if i <= 7 {
				line(x-tick, y+d, x+tick, y+d, 1.6, col)
			}
		}
	}
	dot(x, y, 2, col)
	d, ok := w.MortarRange()
	value, color := tr("NO TARGET"), gold
	if d > 0 {
		value, color = fmtf("%.0f m", d), red
		if ok {
			color = teal
		}
	}
	panel(550, 534, 180, 40, ink, 205)
	mid(640, 542, 20, color, value)
}
