package main

import (
	"strings"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (a *app) showVehicles() {
	s := &a.garage
	rl.ClearBackground(rgb(0x1e211b))
	fit(26, 19, 255, 36, ivory, "ENCYCLOPEDIA")
	code(300, 32, 18, gold, "TRACK ATTACK   /   RECOGNITION GUIDE")
	if chip(1088, 20, 164, 40, "Esc   Back", false) || rl.IsKeyPressed(rl.KeyEscape) {
		a.show(home)
		a.cursor = 4 // Encyclopedia on the main menu.
		return
	}
	if rl.IsKeyPressed(rl.KeyLeft) || rl.IsKeyPressed(rl.KeyRight) || rl.IsKeyPressed(rl.KeyTab) {
		s.side, a.cursor = 1-s.side, 0
	}
	for i, side := range []string{"ALLIES", "AXIS"} {
		if chip(28+float64(i)*130, 82, 125, 39, side, s.side == i) && s.side != i {
			s.side, a.cursor = i, 0
		}
	}
	list := catalogue[s.side]
	if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressedRepeat(rl.KeyDown) {
		a.cursor = (a.cursor + 1) % len(list)
	}
	if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressedRepeat(rl.KeyUp) {
		a.cursor = (a.cursor + len(list) - 1) % len(list)
	}
	row := min(28., 515./float64(len(list)))
	for i, v := range list {
		y := 130 + float64(i)*row
		col := ivory
		if over(28, y, 255, row) {
			panel(28, y, 255, row, teal, 52)
			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				a.cursor = i
			}
		}
		if i == a.cursor {
			rect(28, y, 255, row, gold)
			col = ink
		}
		txt(39, y+4, 19, col, v.name)
	}
	code(28, 661, 16, muted, "ARROWS   Side and vehicle")
	if chip(300, 654, 169, 40, "R   Reset view", false) || rl.IsKeyPressed(rl.KeyR) {
		s.reset()
	}
	if chip(477, 654, 235, 40, "Space   Auto-rotate", s.spinning) || rl.IsKeyPressed(rl.KeySpace) {
		s.spinning = !s.spinning
	}
	code(733, 654, 16, ivory, "CLICK + DRAG   Rotate")
	code(733, 676, 16, ivory, "WHEEL          Zoom")
	s.orbit()
	v := list[a.cursor]
	rect(300, 82, 680, 556, 0xcac9a9)
	s.drawModel(v)
	panel(314, 96, 98, 27, ink, 205)
	code(326, 101, 16, ivory, fmtf("%02d / %02d", a.cursor+1, len(list)))
	panel(881, 96, 85, 27, ink, 205)
	code(891, 101, 16, ivory, fmtf("× %.2f", s.zoom))
	if v.bothPaints() {
		for j, name := range []string{"Normandy", "Ardennes"} {
			if chip(504+float64(j)*139, 590, 133, 36, name, s.winterPaint == (j == 1)) {
				s.winterPaint = j == 1
			}
		}
	}
	v.details(s.side == 1)
}

func (v vehicleCard) details(enemy bool) {
	const x, width = 1001., 251.
	u := sim.Unit{Type: v.kind, Role: v.role, Enemy: enemy}
	color := teal
	if enemy {
		color = red
	}
	code(x, 87, 16, color, strings.ToUpper(v.class))
	fit(x, 117, width, 32, ivory, v.name)
	rule(x, 161, width, gold)
	paragraph(x, 178, width, 19, ivory, v.note)
	source := "NORMANDY   /   " + v.role
	if v.winter() {
		source = "ARDENNES   /   " + v.role
	} else if v.bothPaints() {
		source = "BOTH CAMPAIGNS   /   " + v.role
	} else if u.IsJeep() {
		source = "NORMANDY   /   JEEP"
	} else if v.role == "" {
		source = "TRAINING"
		if !enemy && v.kind == sim.Stuart {
			source = "SKIRMISH   /   M5"
		}
	}
	code(x, 340, 16, gold, source)
	code(x, 609, 15, gold, "SILHOUETTE")
	paragraph(x, 631, width, 16, muted, v.silhouette)
	stat := func(row int, name, value string, fill float64) {
		y := 375 + float64(row)*38
		txt(x, y, 18, muted, name)
		w := rl.MeasureTextEx(mono, value, 18, 0).X
		code(x+width-float64(w), y, 18, ivory, value)
		if fill > 0 {
			rect(x, y+24, width, 4, 0x444737)
			rect(x, y+24, width*min(1, fill), 4, color)
		}
	}
	if v.role == "LCT" {
		stat(0, "Speed", fmtf("%.1f km/h", sim.SailingSpeed*3.6), 0)
		stat(1, "Capacity", "1 tank", 0)
		stat(2, "Deployment", "Beaches", 0)
		return
	}
	spec := u.Spec()
	stat(0, "Durability", fmtf("%d HP", spec.MaxHP), float64(spec.MaxHP)/200)
	gun := u.Gun()
	if v.role == "NEB" {
		gun.Name, gun.Delay = "150 mm rocket", 20
	}
	if v.role == "GOLIATH" {
		stat(1, "Armament", "Explosive", 0)
		stat(2, "Target", "Landing craft (LCT)", 0)
		return
	}
	if v.kind == sim.Jeep {
		gun = sim.Light
	}
	if gun.Name == "" {
		stat(1, "Armament", "None", 0)
	} else {
		stat(1, "Armament", gun.Name, 0)
		if gun == sim.QuadHeavy {
			stat(2, "Base damage", fmtf("4 × %d", gun.Damage), float64(4*gun.Damage)/160)
		} else {
			stat(2, "Base damage", fmtf("%d", gun.Damage), float64(gun.Damage)/160)
		}
		stat(3, "Shot interval", fmtf("%.2f s", gun.Delay), 0)
	}
	sight, detection := u.CampaignSight(), u.CampaignDetection()
	if enemy && v.role == "" {
		sight, detection = spec.Sight, spec.Detection
	}
	if sight > 0 {
		stat(4, "Observation", fmtf("%.0f m", sight), sight/sim.ScoutSight)
		stat(5, "Detection", fmtf("%.0f m", detection), detection/sim.ScoutSight)
	}
}
