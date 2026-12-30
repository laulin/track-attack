package main

import (
	"strings"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (a *app) showVehicles() {
	s := &a.garage
	rl.ClearBackground(rgb(0x1e211b))
	fit(26, 19, 255, 36, ivory, tr("ENCYCLOPEDIA"))
	code(300, 32, 18, gold, tr("CAMPAIGN"))
	for i, label := range []string{tr("Normandy"), "Ardennes", tr("All vehicles")} {
		if chip(415+float64(i)*190, 20, 185, 40, a.p.Keys.name(menuSlot1+i)+"   "+label, s.campaign == i) || rl.IsKeyPressed(a.p.Keys[menuSlot1+i]) {
			a.cursor = s.switchCampaign(i, a.cursor)
		}
	}
	if chip(1088, 20, 164, 40, tr("Esc   Back"), false) || rl.IsKeyPressed(rl.KeyEscape) {
		a.show(home)
		a.cursor = 4 // Encyclopedia on the main menu.
		return
	}
	if rl.IsKeyPressed(a.p.Keys[gallerySide]) {
		s.side, a.cursor = 1-s.side, 0
	}
	for i, side := range []string{tr("ALLIES"), tr("AXIS")} {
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
		if chip(28, 632, 125, 32, tr("Previous"), false) || rl.IsKeyPressed(a.p.Keys[galleryPrev]) {
			a.cursor = ((a.cursor/pageSize + pages - 1) % pages) * pageSize
		}
		if chip(158, 632, 125, 32, tr("Next"), false) || rl.IsKeyPressed(a.p.Keys[galleryNext]) {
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
		fit(39, y+(row-size)/2, 235, size, col, tr(v.name))
	}
	fit(28, 677, 258, 16, muted, a.p.Keys.name(gallerySide)+tr("  Side    ")+a.p.Keys.name(menuUp)+" / "+a.p.Keys.name(menuDown)+tr("  Vehicle"))
	if chip(300, 654, 146, 40, a.p.Keys.name(galleryReset)+tr("   Reset view"), false) || rl.IsKeyPressed(a.p.Keys[galleryReset]) {
		s.reset()
	}
	if chip(454, 654, 193, 40, a.p.Keys.name(gallerySpin)+tr("   Auto-rotate"), s.spinning) || rl.IsKeyPressed(a.p.Keys[gallerySpin]) {
		s.spinning = !s.spinning
	}
	if chip(655, 654, 157, 40, a.p.Keys.name(galleryArmor)+tr("   Armor zones"), s.armor) || rl.IsKeyPressed(a.p.Keys[galleryArmor]) {
		s.armor = !s.armor
	}
	code(837, 654, 16, ivory, tr("DRAG    Rotate"))
	code(837, 676, 16, ivory, tr("WHEEL   Zoom"))
	s.orbit()
	v := list[a.cursor]
	u := sim.Unit{Type: v.kind, Role: v.role, Enemy: s.side == 1}
	color := teal
	if u.Enemy {
		color = red
	}
	fit(1001, 87, 251, 16, color, strings.ToUpper(tr(v.class)))
	fit(1001, 117, 251, 32, ivory, tr(v.name))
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

func (v vehicleCard) description() string {
	if v.kind == sim.Jeep && v.role == "" {
		return fmtf(v.note, sim.JeepRepairRadius, sim.JeepRepairTicks/60)
	}
	return tr(v.note)
}

func (v vehicleCard) details(u *sim.Unit, campaign, color int) {
	const x, width = 1001., 251.
	enemy := u.Enemy
	paragraph(x, 178, width, 19, ivory, v.description())
	id := v.code()
	source := tr("NORMANDY")
	switch {
	case id == "":
		source = tr("TRAINING")
	case campaign == guideArdennes || !v.available(enemy, false):
		source = tr("ARDENNES")
	case campaign == guideAll && v.available(enemy, true):
		source = tr("BOTH CAMPAIGNS")
	}
	if id != "" {
		source += "   /   " + id
	}
	code(x, 340, 16, gold, source)
	code(x, 609, 15, gold, tr("SILHOUETTE"))
	paragraph(x, 631, width, 16, muted, tr(v.silhouette))
	stat := func(row int, name, value string, fill float64) {
		y := 375 + float64(row)*38
		w := rl.MeasureTextEx(mono, value, 18, 0).X
		fit(x, y, width-float64(w)-8, 18, muted, name)
		code(x+width-float64(w), y, 18, ivory, value)
		if fill > 0 {
			rect(x, y+24, width, 4, 0x444737)
			rect(x, y+24, width*min(1, fill), 4, color)
		}
	}
	if v.kind == fighter {
		stat(0, tr("Guns"), tr(sim.Strafe.Profile().Name), 0)
		stat(1, tr("Rockets"), fmtf("%d per run", sim.Rockets.Profile().Count), 0)
		stat(2, tr("Bomb"), sim.Bomb.Profile().Name, 0)
		stat(3, tr("Turnaround"), fmtf("%d s", sim.AirTurnSeconds), 0)
		return
	}
	if v.role == "LCT" {
		stat(0, tr("Speed"), fmtf("%.1f km/h", sim.SailingSpeed*3.6), 0)
		stat(1, tr("Capacity"), tr("1 tank"), 0)
		stat(2, tr("Deployment"), tr("Beaches"), 0)
		return
	}
	spec := u.Spec()
	if front := u.Armour().Front.MM; front > 0 {
		stat(0, tr("Front armor"), fmtf("%d mm", front), float64(front)/160)
	} else {
		stat(0, tr("Armor"), tr("None"), 0)
	}
	if v.role == "RECOVERY" {
		stat(1, tr("Armament"), tr("None"), 0)
		stat(2, tr("Service radius"), fmtf("%.0f m", float64(sim.RecoveryRadius)), 0)
		return
	}
	gun := u.Gun()
	if v.role == "NEB" {
		gun.Name, gun.Delay = "150 mm rocket", 20
	}
	if v.role == "GOLIATH" {
		stat(1, tr("Armament"), tr("Explosive"), 0)
		stat(2, tr("Target"), tr("Landing craft (LCT)"), 0)
		return
	}
	if v.kind == sim.Jeep {
		gun = sim.Light
	}
	if gun.Name == "" {
		stat(1, tr("Armament"), tr("None"), 0)
	} else {
		stat(1, tr("Armament"), tr(gun.Name), 0)
		switch v.role {
		case "GRILLE", "HUMMEL", "WESPE", "NEB":
			stat(2, tr("Fire"), tr("Indirect"), 0)
		default:
			if rating := gun.Penetration(); rating > 0 && !gun.HEOnly() {
				stat(2, tr("AP penetration"), fmtf("%d mm", rating), float64(rating)/200)
			}
		}
		stat(3, tr("Shot interval"), fmtf("%.2f s", gun.Delay), 0)
	}
	sight, detection := u.CampaignSight(), u.CampaignDetection()
	if enemy && v.role == "" {
		sight, detection = spec.Sight, spec.Detection
	}
	if sight > 0 {
		stat(4, tr("Observation"), fmtf("%.0f m", sight), sight/sim.ScoutSight)
		stat(5, tr("Detection"), fmtf("%.0f m", detection), detection/sim.ScoutSight)
	}
}
