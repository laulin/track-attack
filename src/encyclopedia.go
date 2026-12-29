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
	code(300, 32, 18, gold, "CAMPAIGN")
	for i, label := range []string{"Normandy", "Ardennes", "All vehicles"} {
		if chip(415+float64(i)*190, 20, 185, 40, a.p.Keys.name(menuSlot1+i)+"   "+label, s.campaign == i) || rl.IsKeyPressed(a.p.Keys[menuSlot1+i]) {
			a.cursor = s.switchCampaign(i, a.cursor)
		}
	}
	if chip(1088, 20, 164, 40, "Esc   Back", false) || rl.IsKeyPressed(rl.KeyEscape) {
		a.show(home)
		a.cursor = 4 // Encyclopedia on the main menu.
		return
	}
	if rl.IsKeyPressed(a.p.Keys[gallerySide]) {
		s.side, a.cursor = 1-s.side, 0
	}
	for i, side := range []string{"ALLIES", "AXIS"} {
		key := []int{menuLeft, menuRight}[i]
		if (chip(28+float64(i)*130, 82, 125, 39, a.p.Keys.name(key)+"  "+side, s.side == i) || rl.IsKeyPressed(a.p.Keys[key])) && s.side != i {
			s.side, a.cursor = i, 0
		}
	}
	list := s.cards()
	if rl.IsKeyPressed(a.p.Keys[menuDown]) || rl.IsKeyPressedRepeat(a.p.Keys[menuDown]) {
		a.cursor = (a.cursor + 1) % len(list)
	}
	if rl.IsKeyPressed(a.p.Keys[menuUp]) || rl.IsKeyPressedRepeat(a.p.Keys[menuUp]) {
		a.cursor = (a.cursor + len(list) - 1) % len(list)
	}
	const pageSize = 22
	if len(list) > pageSize {
		pages := (len(list) + pageSize - 1) / pageSize
		if over(28, 130, 255, 515) {
			a.cursor = min(len(list)-1, max(0, a.cursor-int(rl.GetMouseWheelMove())))
		}
		if chip(28, 632, 125, 32, "Previous", false) || rl.IsKeyPressed(a.p.Keys[galleryPrev]) {
			a.cursor = ((a.cursor/pageSize + pages - 1) % pages) * pageSize
		}
		if chip(158, 632, 125, 32, "Next", false) || rl.IsKeyPressed(a.p.Keys[galleryNext]) {
			a.cursor = ((a.cursor/pageSize + 1) % pages) * pageSize
		}
	}
	first := a.cursor / pageSize * pageSize
	row := min(28., 500./float64(min(pageSize, len(list))))
	size := min(19., row-2)
	for i := first; i < min(first+pageSize, len(list)); i++ {
		v := list[i]
		y := 130 + float64(i-first)*row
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
		fit(39, y+(row-size)/2, 235, size, col, v.name)
	}
	fit(28, 677, 258, 16, muted, a.p.Keys.name(gallerySide)+"  Side    "+a.p.Keys.name(menuUp)+" / "+a.p.Keys.name(menuDown)+"  Vehicle")
	if chip(300, 654, 146, 40, a.p.Keys.name(galleryReset)+"   Reset view", false) || rl.IsKeyPressed(a.p.Keys[galleryReset]) {
		s.reset()
	}
	if chip(454, 654, 193, 40, a.p.Keys.name(gallerySpin)+"   Auto-rotate", s.spinning) || rl.IsKeyPressed(a.p.Keys[gallerySpin]) {
		s.spinning = !s.spinning
	}
	if chip(655, 654, 157, 40, a.p.Keys.name(galleryArmor)+"   Armor zones", s.armor) || rl.IsKeyPressed(a.p.Keys[galleryArmor]) {
		s.armor = !s.armor
	}
	code(837, 654, 16, ivory, "DRAG    Rotate")
	code(837, 676, 16, ivory, "WHEEL   Zoom")
	s.orbit()
	v := list[a.cursor]
	u := sim.Unit{Type: v.kind, Role: v.role, Enemy: s.side == 1}
	color := teal
	if u.Enemy {
		color = red
	}
	code(1001, 87, 16, color, strings.ToUpper(v.class))
	fit(1001, 117, 251, 32, ivory, v.name)
	rule(1001, 161, 251, gold)
	var armor armorPaint
	if s.armor {
		armor = s.armorPanel(v, &u)
	} else {
		v.details(&u, s.campaign, color)
	}
	rect(300, 82, 680, 556, 0xcac9a9)
	s.drawModel(v, armor)
	panel(314, 96, 98, 27, ink, 205)
	code(326, 101, 16, ivory, fmtf("%02d / %02d", a.cursor+1, len(list)))
	panel(881, 96, 85, 27, ink, 205)
	code(891, 101, 16, ivory, fmtf("× %.2f", s.zoom))
}

func (v vehicleCard) details(u *sim.Unit, campaign, color int) {
	const x, width = 1001., 251.
	enemy := u.Enemy
	paragraph(x, 178, width, 19, ivory, v.note)
	id := v.code()
	source := "NORMANDY"
	switch {
	case id == "":
		source = "TRAINING"
	case campaign == guideArdennes || !v.available(enemy, false):
		source = "ARDENNES"
	case campaign == guideAll && v.available(enemy, true):
		source = "BOTH CAMPAIGNS"
	}
	if id != "" {
		source += "   /   " + id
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
	if v.kind == fighter {
		stat(0, "Guns", sim.Strafe.Profile().Name, 0)
		stat(1, "Rockets", fmtf("%d per run", sim.Rockets.Profile().Count), 0)
		stat(2, "Bomb", sim.Bomb.Profile().Name, 0)
		stat(3, "Turnaround", fmtf("%d s", sim.AirTurnSeconds), 0)
		return
	}
	if v.role == "LCT" {
		stat(0, "Speed", fmtf("%.1f km/h", sim.SailingSpeed*3.6), 0)
		stat(1, "Capacity", "1 tank", 0)
		stat(2, "Deployment", "Beaches", 0)
		return
	}
	spec := u.Spec()
	if front := u.Armour().Front.MM; front > 0 {
		stat(0, "Front armor", fmtf("%d mm", front), float64(front)/160)
	} else {
		stat(0, "Armor", "None", 0)
	}
	if v.role == "RECOVERY" {
		stat(1, "Armament", "None", 0)
		stat(2, "Service radius", fmtf("%.0f m", float64(sim.RecoveryRadius)), 0)
		return
	}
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
		switch v.role {
		case "GRILLE", "HUMMEL", "WESPE", "NEB":
			stat(2, "Fire", "Indirect", 0)
		default:
			if rating := gun.Penetration(); rating > 0 && !gun.HEOnly() {
				stat(2, "AP penetration", fmtf("%d mm", rating), float64(rating)/200)
			}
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
