package main

import (
	_ "embed"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	buildDate   = "dev"
	buildCommit = "unknown"
	buildTag    string
	buildLabel  = formatBuildLabel(buildDate, buildCommit, buildTag)
)

func formatBuildLabel(date, commit, tag string) string {
	label := date + " · " + runtime.GOOS + "/" + runtime.GOARCH + " · " + commit
	if tag != "" {
		label += " · " + tag
	}
	return label
}

func drawBuildInfo() {
	size := max(12, 14*scale)
	pos := xy(1256, 694)
	pos.X -= rl.MeasureTextEx(mono, buildLabel, size, 0).X
	pos.Y -= size / 2
	rl.DrawTextEx(mono, buildLabel, rl.NewVector2(pos.X+1, pos.Y+1), size, 0, rgb(0x151611))
	rl.DrawTextEx(mono, buildLabel, pos, size, 0, rgb(muted))
}

//go:embed assets/art/armour.png
var coverPNG []byte

func loadArt(data []byte) rl.Texture2D {
	img := rl.LoadImageFromMemory(".png", data, int32(len(data)))
	defer rl.UnloadImage(img)
	tex := rl.LoadTextureFromImage(img)
	rl.SetTextureFilter(tex, rl.FilterPoint)
	return tex
}

// Nine rows of seven pixels per letter, with breaks for the stencil bridges.
var stencil = map[rune][9]byte{
	'T': {127, 127, 28, 28, 28, 28, 28, 28, 28},
	'R': {126, 127, 99, 99, 126, 124, 110, 103, 99},
	'A': {62, 127, 99, 99, 99, 127, 127, 99, 99},
	'C': {62, 127, 99, 96, 96, 96, 99, 127, 62},
	'K': {99, 103, 110, 124, 120, 124, 110, 103, 99},
}

func stencilWord(s string, y, dx float64, c int) {
	for i, ch := range s {
		x := 72 + float64(i)*dx*8
		for row, mask := range stencil[ch] {
			for col := 0; col < 7; {
				if mask&(64>>col) == 0 {
					col++
					continue
				}
				start := col
				for col < 7 && mask&(64>>col) != 0 {
					col++
				}
				rect(x+float64(start)*dx, y+float64(row)*10, float64(col-start)*dx, 10.2, c)
			}
		}
		if ch == 'A' || ch == 'R' {
			rect(x+dx*3.3, y, dx*.42, 20, 0x29291f)
			if ch == 'A' {
				rect(x+dx*3.3, y+50, dx*.42, 20, 0x29291f)
			}
		}
	}
}
func (a *app) backdrop() {
	t := a.cover
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	// Preserve the artwork on narrow monitors, with dark margins if needed.
	rl.ClearBackground(rgb(0x151611))
	size := min(w/float32(t.Width), h/float32(t.Height))
	tw, th := size*float32(t.Width), size*float32(t.Height)
	rl.DrawTexturePro(t, rl.NewRectangle(0, 0, float32(t.Width), float32(t.Height)), rl.NewRectangle((w-tw)/2, (h-th)/2, tw, th), rl.Vector2{}, 0, rl.White)
	shade := rgb(0x15170f)
	shade.A = 173
	edge := int32(xy(214, 0).X)
	rl.DrawRectangle(0, 0, edge, int32(h), shade)
	rl.DrawRectangleGradientH(edge, 0, int32(scale*320), int32(h), shade, rl.Fade(shade, 0))
	for _, shadow := range []float64{6, 0} {
		c1, c2 := ivory, gold
		if shadow > 0 {
			c1 = 0x1d1b14
			c2 = 0x1d1b14
		}
		stencilWord("TRACK", 94+shadow, 9.65, c1)
		stencilWord("ATTACK", 196+shadow, 8, c2)
	}
	rect(72, 311, 42, 3, gold)
	code(128, 302, 20, ivory, tr("ARMORED COMMAND"))
	rect(405, 311, 42, 3, gold)
}
