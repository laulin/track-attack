package main

import (
	"math"
	"trackattack/src/sim"
)

// This overlay records reports from friendly parties, independently of
// the ownership tint. Direction and time describe the last confirmed trip.
func (c *chartView) winterTraffic(w *sim.World) {
	f := w.Battle.Winter
	if f == nil {
		return
	}
	pocket := w.WinterPocket()
	for i, v := range pocket {
		if i%2 != 0 {
			continue
		}
		x, y := c.project(v.Pos())
		a, b := c.project(pocket[(i+1)%len(pocket)].Pos())
		line(x, y, a, b, 2, 0x904536)
	}
	if w.Battle.WinterMission == 37 {
		x, y := c.project(sim.BornStaging)
		ring(x, y, 7, 2, rangeInk)
		code(x+9, y-9, 15, ink, "Born")
	}
	for i, r := range f.Roads {
		if w.Tick-r.Tick > 5*3600 {
			continue
		}
		x, y := c.project(r.To)
		u, v := c.project(r.From)
		col := rangeInk
		state := "Road open"
		if r.Blocked {
			col = carmin
			state = "Road cut"
		}
		angle := math.Atan2(y-v, x-u)
		length := min(52., math.Hypot(y-v, x-u))
		line(x-length*math.Cos(angle), y-length*math.Sin(angle), x, y, 3, col)
		for _, s := range sides {
			line(x, y, x-9*math.Cos(angle+s*.5), y-9*math.Sin(angle+s*.5), 2, col)
		}
		if c.size < 5200 && (i == len(f.Roads)-1 || over(x-14, y-14, 28, 28)) {
			label := fmtf("%s  %02d:%02d  %s", tr(state), r.Tick/3600, r.Tick/60%60, tr(r.Unit))
			location := w.PassageName(r)
			x = max(c.x+104, min(c.x+c.width-104, x))
			panel(x-103, y-62, 206, 39, ink, 205)
			fitCenter(x, y-61, 200, 15, gold, location)
			fitCenter(x, y-43, 200, 15, ivory, label)
		}
	}
	if tail := w.ColumnTail(); tail != nil {
		x, y := c.project(tail.Pos)
		ring(x, y, 10, 2, ink)
		code(x+11, y+10, 14, ink, tr("Tail"))
	}
}
