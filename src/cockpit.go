package main

import (
	_ "embed"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

//go:embed assets/art/hull.png
var hullPNG []byte
var hull rl.Texture2D

// The source is a 1672 by 941 plate. Split at the inner edges of its
// seal so each vehicle retains its own aperture and unobstructed view.
func hullFrame(left, top, bottom float64, kind sim.Vehicle, daylight float64) {
	paint := 0xffffff
	if kind == sim.Stuart {
		paint = 0xd0e6ff
	}
	tint := rgb(toneOf(0x899ac0).mix(toneOf(0xffffff), daylight).tint(paint))
	blit := func(sx, sy, sw, sh, x, y, w, h float64) {
		src := rl.NewRectangle(float32(sx), float32(sy), float32(sw), float32(sh))
		p, q := xy(x, y), xy(x+w, y+h)
		rl.DrawTexturePro(hull, src, rl.NewRectangle(p.X, p.Y, q.X-p.X, q.Y-p.Y), rl.Vector2{}, 0, tint)
	}
	// Extend the dark interior to the edges on non-16:9 screens.
	rect(-1600, -1200, 4480, 1200, 0x151410)
	rect(-1600, 720, 4480, 1200, 0x151410)
	rect(-1600, 0, 1600, 720, 0x151410)
	rect(1280, 0, 1600, 720, 0x151410)
	// Keep the latch and cable proportions fixed on the narrower Stuart port.
	const jamb = 118.
	pad := left - jamb
	if pad > 0 {
		for _, x := range []float64{0, 1280 - pad} {
			// A vertical strip of armour outside the viewing assembly.
			src := rl.NewRectangle(45, 715, 875, 210)
			p := xy(x+pad, 0)
			rl.DrawTexturePro(hull, src, rl.NewRectangle(p.X, p.Y, 720*scale, float32(pad)*scale), rl.Vector2{}, 90, tint)
			panel(x, 0, pad, 720, ink, 96)
			for i := range 5 {
				screw(x+pad/2, 120+float64(i)*87, 8)
			}
		}
	}
	blit(0, 0, 161, 165, pad, 0, jamb, top)
	blit(161, 0, 1350, 165, left, 0, 1280-2*left, top)
	blit(1511, 0, 161, 165, 1280-left, 0, jamb, top)
	blit(0, 165, 161, 485, pad, top, jamb, bottom-top)
	blit(1511, 165, 161, 485, 1280-left, top, jamb, bottom-top)
	blit(0, 650, 161, 63, pad, bottom, jamb, 40)
	blit(161, 650, 1350, 63, left, bottom, 1280-2*left, 40)
	blit(1511, 650, 161, 63, 1280-left, bottom, jamb, 40)
	blit(0, 713, 1672, 228, 0, bottom+40, 1280, 720-bottom-40)
	for i := range 6 {
		panel(left, top+float64(i)*4, 1280-2*left, 4, ink, uint8(75-i*12))
	}
}
func dial(x, y, r, value float64, name string) {
	dot(x+3, y+5, r+6, 0x16140f)
	dot(x, y, r+5, 0x261f17)
	dot(x-1, y-1, r+3, 0xb49861)
	dot(x, y+1, r+2, 0x615239)
	dot(x, y, r, 0x101212)
	dot(x, y-1, r-4, 0x1d201c)
	ring(x, y, r-4, 1, 0x827d69)
	for i := range 21 {
		a := float64(i)*.23 - 3.87
		l := r - 12
		if i%5 == 0 {
			l -= 5
		}
		line(x+math.Cos(a)*l, y+math.Sin(a)*l, x+math.Cos(a)*(r-6), y+math.Sin(a)*(r-6), 2, ivory)
	}
	a := value*4.6 - 3.87
	line(x, y, x+(r-9)*math.Cos(a), y+(r-9)*math.Sin(a), 3, red)
	dot(x, y, 5, 0xa69c79)
	mid(x, y+r*.35, r*.26, ivory, name)
}
func cockpit(u *sim.Unit, daylight float64) {
	if u.Type == sim.Jeep || u.PrimaryMG() {
		fuelGauge(782, 558, u.Fuel)
		equipmentPanel(u)
		return
	}
	left, top, bottom := 118., 110., 524.
	if u.Type == sim.Stuart {
		left = 212
		top = 139
		bottom = 505
	}
	hullFrame(left, top, bottom, u.Type, daylight)
	if u.Type == sim.Sherman || u.Type == sim.HalfTrack {
		dial(122, 621, 66, math.Abs(u.Speed)/15, "KM/H")
		dial(276, 621, 55, float64(u.HP)/float64(u.Spec().MaxHP), "STATUS")
	} else {
		for i := range 2 {
			dial(83+float64(i)*98, 620, 42, math.Abs(u.Speed)/18, fmtf("ENG %d", i+1))
		}
		dial(289, 620, 52, math.Abs(u.Speed)/18, "KM/H")
	}
	fuelGauge(350, 558, u.Fuel)
	equipmentPanel(u)
	for _, x := range []float64{453, 830} {
		line(x+4, 720, x-4, 600, 19, 0x19150f)
		line(x, 720, x-8, 600, 14, 0x3f3c2b)
		line(x-4, 720, x-12, 600, 4, 0x898869)
		rect(x-25, 582, 34, 58, 0x171611)
		rect(x-21, 581, 26, 60, 0x322820)
		rect(x-20, 584, 23, 4, 0x917349)
		for i := range 7 {
			y := 591 + float64(i)*6
			rect(x-22, y, 27, 3, 0x1b1714)
			rect(x-21, y, 6, 2, 0x6a553e)
		}
		rect(x-19, 639, 22, 4, 0x9a7848)
	}
	rect(501, 561, 270, 141, 0x292a20)
	rect(501, 559, 270, 138, 0x937843)
	rect(504, 562, 264, 132, 0x1c1c15)
	for _, x := range []float64{514, 758} {
		for _, y := range []float64{571, 685} {
			screw(x, y, 4.5)
		}
	}
	code(526, 580, 23, gold, fmtf("%s   %02d RDS", u.Gun().Name, u.Ammo))
	rect(526, 615, 217, 9, 0x454d40)
	rect(526, 615, 217*(1-u.Reload/u.Gun().Delay), 9, teal)
	if u.Scope {
		panel(left, top, 1280-left*2, bottom-top, 0x222e27, 203)
		for i := range 13 {
			a := float64(i) * 2.413
			line(689, 293, 689+math.Cos(a)*181, 293+math.Sin(a)*141, 2, ivory)
		}
		mid(640, 388, 23, gold, "Broken periscope   /   Switch stations")
	}
}
func screw(x, y, r float64) {
	dot(x, y+1, r+1, 0x202119)
	dot(x, y-1, r, 0x95917b)
	dot(x, y, r-1, 0x686954)
	line(x-r*.54, y+r*.54, x+r*.54, y-r*.54, 1.8, 0x37362c)
}

// The scale follows the direction of observation. The small brass index
// below the graduations marks the hull when it lies inside the arc.
const compassScale = 4.5

func azimuth(look, hull float64) {
	const w = 432.
	const k = compassScale
	rect(640-w/2-4, 17, w+8, 58, 0x686950)
	rect(640-w/2-4, 15, w+8, 58, 0x22241d)
	rect(640-w/2, 19, w, 49, 0x323428)
	deg := look * 180 / math.Pi
	for i := int(math.Floor(deg/5)) - 9; i <= int(math.Floor(deg/5))+10; i++ {
		x := 640 + (float64(i*5)-deg)*k
		if math.Abs(x-640) > 207 {
			continue
		}
		h := 6.
		if i%3 == 0 {
			h = 11
			v := (i*5%360 + 360) % 360
			s := fmtf("%03d", v)
			if v%45 == 0 {
				s = [8]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}[v/45]
			}
			if math.Abs(x-640) < 198 {
				label(mono, x, 25, 16, ivory, s, true)
			}
		}
		line(x, 45, x, 45+h, 1.6, muted)
	}
	rect(639, 16, 2, 7, gold)
	rect(639, 42, 2, 17, gold)
	x := 640 + max(-205., min(205., sim.Delta(hull, look)*180/math.Pi*k))
	rl.DrawTriangle(xy(x, 55), xy(x-6, 64), xy(x+6, 64), rgb(gold))
}
