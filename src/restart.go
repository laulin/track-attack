package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

func (a *app) requestRestart() {
	start := a.w.Restart()
	if start.Battle == nil || start.Battle.Mode != sim.Campaign && start.Battle.Winter == nil {
		a.begin(start)
		return
	}
	// Preview the arrival roster without touching the current attempt.
	a.scenario = start
	a.show(restart)
}

func (a *app) restartMenu() {
	start := a.scenario
	op := start.Battle.Op()
	height := 368 + 26*float64(start.Pilots())
	y := (720 - height) / 2
	a.drawView(a.p.Keys)
	panel(-1500, -1200, 4400, 3200, ink, 180)
	panel(221, y+9, 854, height, 0x000000, 110)
	rect(213, y, 854, height, ink)
	rect(213, y, 854, 4, gold)
	heading := "NORMANDY CAMPAIGN    /    RESTART MISSION"
	if start.Winter() {
		heading = "ARDENNES    /    RESTART MISSION"
	}
	code(249, y+26, 17, gold, tr(heading))
	fit(247, y+55, 782, 34, ivory, op.ID+"   "+tr(op.Title))
	y += 113
	code(249, y, 16, teal, tr("PLATOON AT MISSION START"))
	code(523, y, 16, teal, tr("HULL"))
	code(635, y, 16, teal, tr("AMMO"))
	code(770, y, 16, teal, tr("FUEL"))
	code(863, y, 16, teal, tr("EQUIPMENT"))
	rule(249, y+23, 782, 0x655f46)
	y += 32
	for i, u := range start.Units[:start.Pilots()] {
		restartRow(y, i, u)
		y += 26
	}
	rule(249, y+5, 782, 0x655f46)
	y += 24
	choice := a.buttons(249, y, 286, 62, []string{tr("Original condition"), tr("Repair and resupply")})
	txt(558, y+4, 18, ivory, tr("Start with the vehicles and supplies shown above."))
	if start.Battle.Assembly != nil {
		if chip(558, y+27, 460, 30, tr("Change starting platoon"), false) {
			if start.Winter() {
				a.begin(sim.PrepareArdennes(start.Battle.WinterMission, start.Difficulty, start.Battle.Mode, start.Battle.History))
			} else {
				a.begin(sim.Prepare(start.Battle.Number, start.Difficulty, start.Battle.History))
			}
			a.saveBattle()
			return
		}
	} else {
		txt(558, y+28, 17, muted, tr("Damage from earlier missions carries over."))
	}
	txt(558, y+66, 18, ivory, tr("Repair all vehicles and equipment."))
	txt(558, y+90, 17, muted, tr("Refill ammunition, fuel and spare parts."))
	rule(249, y+132, 782, 0x655f46)
	fit(249, y+153, 610, 15, muted, a.p.Keys.menuHint(tr("Restart")))
	if chip(889, y+142, 142, 36, tr("Esc   Cancel"), false) || rl.IsKeyPressed(rl.KeyEscape) {
		a.scenario = nil
		a.show(a.previous)
		a.cursor = 1
		return
	}
	if choice < 0 {
		return
	}
	if choice == 1 {
		start.ResupplyPlatoon()
	}
	a.scenario = nil
	a.begin(start)
	a.saveBattle()
}

func restartRow(y float64, i int, u *sim.Unit) {
	code(249, y, 16, muted, fmtf("%d", i+1))
	if u.HP == 0 {
		txt(278, y, 17, muted, tr("Vacant"))
		return
	}
	fit(278, y, 232, 17, ivory, report(u.Label()))
	hp := u.Spec().MaxHP
	color := ivory
	if u.HP < hp {
		color = red
	}
	code(523, y, 16, color, fmtf("%d/%d", u.HP, hp))
	ammo := ammoReadout(u)
	code(635, y, 16, ivory, ammo)
	code(770, y, 16, ivory, fmtf("%.0f%%", u.Fuel))
	for _, part := range u.Components() {
		if *part.Fault {
			txt(863, y, 17, red, tr("Damaged"))
			return
		}
	}
	txt(863, y, 17, teal, tr("Ready"))
}
