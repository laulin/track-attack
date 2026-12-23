package main

import (
	_ "embed"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

//go:embed assets/art/folio.png
var folioPNG []byte
var folio rl.Texture2D

const (
	sepia  = 0x503b28
	pencil = 0x383128
	carmin = 0x852f20
	sheetX = 755.
	sheetW = 430.
)

func rule(x, y, w float64, c int) {
	line(x, y, x+w, y-.6, 1.35, c)
	panel(x+1, y+1, w*.62, 1, c, 70)
}

func drawFolio() {
	rl.ClearBackground(rgb(0x171710))
	rl.DrawTexturePro(folio, rl.NewRectangle(0, 0, float32(folio.Width), float32(folio.Height)), rl.NewRectangle(offsetX, offsetY, 1280*scale, 720*scale), rl.Vector2{}, 0, rgb(0xe4f1ff))
}

// Keep the folds visible through the cartography on both tactical maps.
func mapWash(left, top, width, height float64) {
	panel(left, top, width, height, 0xb7b781, 67)
	for i := range 8 {
		for j := range 8 {
			x, y := left+float64(i)*width/8, top+float64(j)*height/8
			if (i*7+j*3)%5 == 0 {
				for n := range 10 {
					b := float64(n) * 6
					line(x+8+b, y+61, x+16+b, y+12, 1, 0xbaaa73)
				}
			}
		}
	}
}

func (chart chartView) mapPaper(w *sim.World) {
	mapScale := chart.width / chart.size
	drawFolio()
	clipMap()
	mapWash(mapLeft, mapTop, mapSize, mapSize)
	left, top := chart.project(sim.V(-trainingSize/2, -trainingSize/2))
	span := trainingSize * mapScale
	for pass := range 2 {
		for _, road := range w.Lanes {
			x, y := chart.project(road.A)
			z, v := chart.project(road.B)
			width, c := road.Width*mapScale, 0xeed4a1
			if pass == 0 {
				width += 2
				c = sepia
			}
			line(x, y, z, v, width, c)
			dot(x, y, width/2, c)
			dot(z, v, width/2, c)
		}
		for _, road := range w.Roads {
			x, y := chart.project(road.Vec)
			width, depth := road.W*mapScale, road.D*mapScale
			if pass == 0 {
				panel(x-width/2-1, y-depth/2-1, width+2, depth+2, sepia, 165)
			} else {
				rect(x-width/2, y-depth/2, width, depth, 0xeed4a1)
			}
		}
	}
	_, ry := chart.project(sim.V(0, sim.River))
	panel(left, ry-10*mapScale, span, 20*mapScale, 0x45767b, 210)
	for _, s := range []float64{-1, 1} {
		y := ry + s*10*mapScale
		line(left, y, left+span, y, 2, 0x395555)
	}
	for i := range 52 {
		x, y := left+span*float64(i*83%580)/mapSize, ry+float64(i*19%23-11)*span/mapSize
		panel(x, y, 5+float64(i%13), 1, 0xece4b4, 105)
	}
	for i, o := range w.Objects {
		x, y := chart.project(o.Vec)
		dx, dy := o.W*mapScale/2, o.D*mapScale/2
		if o.HP == 0 {
			if o.Kind == sim.House || o.Kind == sim.Church || o.Kind == sim.Hangar {
				panel(x-dx, y-dy, 2*dx, 2*dy, sepia, 68)
				line(x-dx, y-dy, x+dx, y+dy, 1, sepia)
				line(x-dx, y+dy, x+dx, y-dy, 1, sepia)
			}
			continue
		}
		switch o.Kind {
		case sim.Hedge:
			panel(x-dx, y-dy, 2*dx, 2*dy, 0x4d542b, 196)
			dot(x+dx*math.Sin(float64(i)), y+dy*.5, 1.9, 0x606739)
		case sim.Tree:
			dot(x, y+1, 3.3, 0x4e572f)
			dot(x-.7, y-.6, 2.4, 0x858350)
		case sim.Bridge:
			rect(x-dx, y-dy, 2*dx, 2*dy, 0xedd09a)
			for _, s := range []float64{-1, 1} {
				line(x+s*dx, y-dy, x+s*dx, y+dy, 2, pencil)
				for _, t := range []float64{-1, 1} {
					line(x+s*dx, y+t*dy, x+s*(dx+4), y+t*(dy+4), 2, pencil)
				}
			}
		default:
			rect(x-dx, y-dy, 2*dx, 2*dy, sepia)
			panel(x-dx+1, y-dy+1, 2*dx-3, 2*dy-3, 0xbd8156, 158)
			if o.Kind == sim.Church {
				line(x, y-8, x, y+6, 2, ivory)
				line(x-5, y-3, x+5, y-3, 2, ivory)
			}
		}
	}
	step := span / 8
	for i := range 9 {
		x, y := left+float64(i)*step, top+float64(i)*step
		alpha := uint8(82)
		if i == 0 || i == 8 {
			alpha = 220
		}
		panel(x, top, 1.3, span, pencil, alpha)
		panel(left, y, span, 1.3, pencil, alpha)
	}
	rl.EndScissorMode()
	for i := range 8 {
		x, y := left+(float64(i)+.5)*step, top+(float64(i)+.5)*step
		if x >= mapLeft && x <= mapLeft+mapSize {
			mid(x, 38, 16, sepia, string(rune('A'+i)))
		}
		if y >= mapTop && y <= mapTop+mapSize {
			mid(68, y-9, 16, sepia, fmtf("%d", i+1))
		}
	}
	compassRose(623, 111)
	code(82, 649, 15, pencil, "× Allied wreck")
	code(254, 649, 15, carmin, "× Enemy wreck")
	metres := 50.
	if 50*mapScale > 115 {
		metres = 20
	}
	width := metres * mapScale
	rect(598-width, 660, width, 6, pencil)
	rect(599-width, 661, width/2, 4, ivory)
	code(607, 654, 15, pencil, fmtf("%.0f m", metres))
	code(82, 665, 14, pencil, "WHEEL  Zoom    HOLD RIGHT BUTTON  Pan    HOME  Center")
}

func compassRose(cx, cy float64) {
	discs(cx, cy, 26, 0xe5ca8c, 180)
	ring(cx, cy, 20, 1.4, sepia)
	mid(cx, cy-44, 16, pencil, "N")
	for i := range 8 {
		a := float64(i) * math.Pi / 4
		dx, dy := math.Sin(a), -math.Cos(a)
		l := 15.
		if i%2 == 0 {
			l = 25
		}
		tip := xy(cx+l*dx, cy+l*dy)
		rl.DrawTriangle(tip, xy(cx+dy*5, cy-dx*5), xy(cx, cy), rgb(pencil))
		rl.DrawTriangle(tip, xy(cx, cy), xy(cx-dy*5, cy+dx*5), rgb(ivory))
	}
}

func (g *game) roster(hover int) {
	w := g.w
	txt(754, 90, 21, pencil, fmtf("Tactical map   /   %02d", w.Mission+1))
	code(755, 115, 15, pencil, "P   Marker    DEL   Clear")
	txt(1010, 95, 21, carmin, localTime(w))
	watch(1141, 108, 24, w.Hour())
	rule(sheetX, 137, sheetW, pencil)
	code(757, 144, 16, sepia, "OBSERVER")
	code(961, 144, 16, sepia, "RANGE")
	code(1043, 144, 16, sepia, "STATUS")
	code(1156, 144, 16, sepia, "HP")
	for i, u := range w.Units {
		if u.Enemy {
			continue
		}
		y := observerY(i)
		fg := pencil
		if g.chosen(i) && u.HP > 0 {
			panel(sheetX, y, sheetW, 33, rangeInk, 221)
			fg = ivory
		} else if i == hover || (u.HP > 0 && over(sheetX, y, sheetW, 33)) {
			panel(sheetX, y, sheetW, 33, rangeInk, 48)
		}
		if u.HP <= 0 {
			fg = carmin
		}
		panel(sheetX, y+33, sheetW, 1, sepia, 94)
		ring(772, y+16, 11, 1.5, fg)
		mid(772, y+7, 17, fg, fmtf("%d", i+1))
		txt(794, y+6, 18, fg, u.Spec().Name)
		status := "GUARD"
		switch {
		case u.HP == 0:
			status = "LOST"
		case w.RepairStatus(i) != "":
			status = "REPAIR"
		case u.Radio:
			status = "RADIO OUT"
		case i == w.Active:
			status = "DRIVER"
		case len(u.Path) > 0:
			status = "MOVING"
		}
		reach := fmtf("%.0f m", u.Spec().Sight)
		if u.Radio || u.HP <= 0 {
			reach = "-"
		}
		code(961, y+8, 16, fg, reach)
		code(1043, y+8, 15, fg, status)
		code(1147, y+8, 17, fg, fmtf("%3d", u.HP))
	}
}
