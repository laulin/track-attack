package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var hideControl bool

func (c chartView) territory(t *sim.Territory, atlas *sim.Atlas) {
	if t == nil || hideControl {
		return
	}
	opacity := uint8(86)
	if c.size < 3500 {
		opacity = 62
	}
	lo, hi := atlas.Bounds()
	// Coalesce adjacent samples into runs. Roads and the coastline are
	// painted afterwards, preserving narrow bridges at theatre scale.
	for y := c.y; y < c.y+c.height; y += 6 {
		var prev byte
		left := c.x
		for x := c.x; x < c.x+c.width+6; x += 6 {
			v := c.point(x+3, y+3)
			var side byte
			if x < c.x+c.width && v.X >= lo.X && v.Z >= lo.Z && v.X <= hi.X && v.Z <= hi.Z {
				side = t.At(v)
			}
			if prev == side {
				continue
			}
			if prev != 0 {
				color := 0x2063af
				if prev == 'D' {
					color = 0xc63834
				}
				if prev == 'C' {
					color = 0xce8622
				}
				panel(left, y, x-left, 6, color, opacity)
				if prev == 'C' {
					if x-left < 12 {
						line(left, y+6, x, y, 1, 0x956217)
					}
					for k := left + math.Mod(y-c.y, 12); k+6 <= x; k += 12 {
						line(k, y+6, k+6, y, 1, 0x956217)
					}
				}
			}
			prev, left = side, x
		}
	}
}

func controlLegend(x, y, width float64, op sim.Operation) {
	if hideControl {
		return
	}
	panel(x, y, width, 23, ink, 205)
	if day, month := sim.FrontDate(op); day != 0 {
		fit(x+width-104, y+3, 99, 15, ivory, fmtf("Front %02d/%02d", day, month))
		width -= 106
	}
	for i, item := range []struct {
		name  string
		color int
	}{{"US / Allies", 0x8bc4ff}, {"German", 0xff9585}, {"Contested", 0xffc460}, {"Unknown", ivory}} {
		fit(x+6+float64(i)*width/4, y+3, width/4-10, 15, item.color, tr(item.name))
	}
}

func (a *app) travelChart(dest sim.Vec) {
	w := a.w
	p := w.Player().Pos
	d := dest.Sub(p)
	center := p.Add(dest).Mul(.5)
	size := max(1500, math.Abs(d.X)*1.25, math.Abs(d.Z)*1.65)
	for _, point := range a.transferRoute {
		delta := point.Sub(center)
		size = max(size, math.Abs(delta.X)*2.2, math.Abs(delta.Z)*2.8)
	}
	c := chartView{x: 40, y: 173, width: 434, height: 340, center: center, size: size}
	c.controlPaper(w.Atlas(), *w.Battle.Op(), w.Battle, false, p, dest)
	x, y := c.project(p)
	u, v := c.project(dest)
	if len(a.transferRoute) > 0 {
		c.clip()
		lastX, lastY := x, y
		for _, point := range a.transferRoute {
			nextX, nextY := c.project(point)
			line(lastX, lastY, nextX, nextY, 3, ink)
			line(lastX, lastY, nextX, nextY, 1, ivory)
			lastX, lastY = nextX, nextY
		}
		rl.EndScissorMode()
	} else {
		for i := 0; i < 32; i += 2 {
			r, q := float64(i)/32, float64(i+1)/32
			line(x+(u-x)*r, y+(v-y)*r, x+(u-x)*q, y+(v-y)*q, 2, ink)
		}
	}
	dot(x, y, 7, 0x286382)
	dot(u, v, 8, carmin)
	controlLegend(40, 513, 434, *w.Battle.Op())
	fit(40, 546, 434, 18, ivory, tr(w.Battle.AssemblyName(w.Battle.NextMission())))
}
