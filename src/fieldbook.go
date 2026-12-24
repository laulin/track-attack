package main

import (
	_ "embed"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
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

// Keep the folds visible through the cartography on the tactical map.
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
