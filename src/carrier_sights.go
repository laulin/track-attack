package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A central reflector replaces the individual Brownings' iron sights.
// The cradle and the projected reticle follow the guns through traverse.
func (o optics) quadSight() {
	const x, y = 640., 360.
	z := o.magnification()
	r := 78 * z
	// Two braces hold the glass clear of the paired barrels.
	for _, side := range sides {
		for _, edge := range []struct {
			width float64
			color int
		}{{15, 0x171b18}, {10, 0x474e3e}, {3, 0x72765c}} {
			line(x+side*.64*r, y+.77*r, x+side*1.35*r, y+4.7*r, edge.width*z, edge.color)
		}
	}
	rl.DrawCircleV(xy(x, y), float32(r)*scale, rl.NewColor(77, 131, 119, 30))
	ring(x, y, r+3*z, 8*z, 0x151b18)
	ring(x, y, r+3*z, 4*z, 0x545e50)
	ring(x, y, r, 1.3*z, 0x999c82)
	for _, side := range sides {
		dot(x+side*.64*r, y+.8*r, 4*z, 0x242724)
		dot(x+side*.64*r, y+.8*r, 2*z, 0x8c8f76)
	}
	for i, col := range []int{0x552310, 0xffae51} {
		stroke := float64(3-2*i) * math.Sqrt(z)
		ring(x, y, 27*z, stroke, col)
		ring(x, y, 12*z, stroke, col)
		for _, sign := range sides {
			line(x+sign*20*z, y, x+sign*40*z, y, stroke, col)
			line(x, y+sign*20*z, x, y+sign*40*z, stroke, col)
		}
	}
	dot(x, y, 2.4*math.Sqrt(z), 0x6a200b)
	dot(x, y, 1.4*math.Sqrt(z), 0xffcf6e)
}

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
	value, color := "NO TARGET", gold
	if d > 0 {
		value, color = fmtf("%.0f m", d), red
		if ok {
			color = teal
		}
	}
	panel(550, 534, 180, 40, ink, 205)
	mid(640, 542, 20, color, value)
}
