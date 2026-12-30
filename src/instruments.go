package main

import (
	"math"
	"strings"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func ammoReadout(u *sim.Unit) string {
	if u.IsJeep() || u.PrimaryMG() {
		return fmtf("%d rounds", u.BeltCapacity()-u.Belts[u.BeltStation(sim.Mounted)].Used)
	}
	return fmtf("%d shells", u.Ammo)
}

// Matching metal lips around the instruments on the lower armour plate.
func instrumentCase(x, y, w, h float64) {
	rect(x+1, y+3, w+2, h+2, 0x15130e)
	rect(x, y, w, h, 0x6a5938)
	rect(x, y, w, 2, 0xc0a570)
	rect(x, y, 2, h-1, 0x9f875b)
	rect(x+3, y+3, w-6, h-6, 0x10120f)
	rect(x+5, y+5, w-10, h-10, 0x25261e)
}

func fuelGauge(x, y, fuel float64) {
	const width, height = 66., 144.
	instrumentCase(x, y, width, height)
	mid(x+33, y+7, 16, ivory, tr("FUEL"))
	// The pointer can travel all the way to either end of the sight glass.
	const travel = 86.
	top := y + 29
	bottom := top + travel
	level := max(0., min(100., fuel))
	pointer := bottom - travel*level/100
	rect(x+26, top-3, 16, travel+6, 0x706649)
	rect(x+27, top-2, 14, travel+4, 0x101411)
	rect(x+29, pointer, 10, bottom-pointer, 0xbe883b)
	rect(x+31, pointer, 4, bottom-pointer, 0xf2c66d)
	rect(x+28, top, 1, travel, 0x877f63)
	for i := range 9 {
		v := top + travel*float64(i)/8
		length := 4.
		if i%2 == 0 {
			length = 7
		}
		line(x+25-length, v, x+25, v, 1.5, ivory)
	}
	mid(x+11, top-7, 14, ivory, "F")
	mid(x+11, bottom-7, 14, ivory, "E")
	rl.DrawTriangle(xy(x+38, pointer), xy(x+59, pointer+10), xy(x+59, pointer-10), rgb(0x160d08))
	rl.DrawTriangle(xy(x+41, pointer), xy(x+57, pointer+8), xy(x+57, pointer-8), rgb(0xff3727))
	line(x+46, pointer-1, x+56, pointer-6, 1.3, 0xff9880)
	label(mono, x+33, y+121, 17, ivory, fmtf("%.0f%%", level), true)
}

func faultLamp(x, y float64, on bool) {
	dot(x, y+1, 10.5, 0x10110e)
	dot(x, y-1, 9.5, 0x988663)
	dot(x, y+1, 9, 0x534833)
	dot(x, y, 8, 0x110e0a)
	if on {
		red := rgb(0xff1d0b)
		rl.DrawCircleGradient(xy(x, y), 19*scale, rl.Fade(red, .79), rl.Fade(red, 0))
		dot(x, y, 7.3, 0xe91208)
		rl.DrawCircleGradient(xy(x, y-1), 6.5*scale, rgb(0xffad81), rgb(0xff2112))
		dot(x-2, y-3, 1.9, 0xffead2)
	} else {
		dot(x, y, 6.6, 0x361a14)
		dot(x, y+1, 5, 0x221510)
		dot(x-2, y-3, 1.6, 0x826455)
	}
}

func equipmentPanel(u *sim.Unit) {
	equipmentPanelAt(u, 858, 388)
}

func equipmentPanelAt(u *sim.Unit, x, width float64) {
	column := (width - 10) / 3
	parts := u.Components()
	rows := (len(parts) + 2) / 3
	height := 40 + float64(rows)*26
	y := 702 - height
	instrumentCase(x, y, width, height)
	rect(x+5, y+5, width-10, 25, 0x35362a)
	screw(x+14, y+17, 4)
	screw(x+width-14, y+17, 4)
	fit(x+27, y+8, width-230, 17, ivory, strings.ToUpper(tr(u.Label())))
	code(x+width-195, y+8, 16, ivory, fmtf("%3d HP", u.HP))
	code(x+width-108, y+8, 16, gold, fmtf("%2d km/h", int(math.Round(math.Abs(u.Speed)*3.6))))
	rect(x+5, y+30, width-10, 1, 0x695b40)
	for i := 1; i < 3; i++ {
		rect(x+5+column*float64(i), y+35, 1, float64(rows)*26-3, 0x464536)
	}
	for i, part := range parts {
		cx, cy := x+22+column*float64(i%3), y+46+26*float64(i/3)
		name := tr(part.Name)
		switch part.Fault {
		case &u.Transmission:
			name = tr("Gearbox")
		case &u.Traverse:
			name = tr("Traverse")
		case &u.Cannon:
			name = tr("Main gun")
		case &u.Coax:
			name = tr("Coax .30")
		}
		color := muted
		if *part.Fault {
			color = 0xffbea4
		}
		faultLamp(cx, cy, *part.Fault)
		fit(cx+16, cy-8, column-36, 16, color, strings.ToUpper(name))
	}
}
