package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

func (a *app) travelMenu() {
	w := a.w
	b := w.Battle
	next := &w.Atlas().Missions[b.NextMission()-1]
	dest := w.TravelTarget()

	a.drawView(a.p.Keys)
	panel(-1500, -1200, 4400, 3200, ink, 180)
	panel(499, 143, 758, 452, 0x000000, 110)
	rect(491, 134, 758, 452, ink)
	rect(491, 134, 758, 4, gold)
	a.travelChart(dest)
	code(531, 165, 17, gold, b.Op().ID+tr(" COMPLETE    /    NEXT MISSION"))
	fit(529, 198, 680, 34, ivory, next.ID+"   "+tr(next.Title))
	code(531, 247, 17, teal, fmtf("SECTOR %s    /    %s in a straight line", w.Atlas().Sector(dest), distanceLabel(dest.Sub(w.Player().Pos))))
	code(1102, 247, 17, gold, fmtf("FUEL  %.0f%%", w.Player().Fuel))
	rule(531, 286, 678, muted)
	txt(531, 307, 23, ivory, tr("How do you want to get there?"))

	drive := tr("Drive manually")
	if b.Liaison {
		drive = tr("Keep driving")
	}
	choice := a.buttons(531, 352, 245, 58, []string{drive, tr("Fast travel"), tr("Mission report")})
	txt(799, 356, 18, ivory, tr("Drive to the red marker. Watch for ambushes."))
	txt(799, 379, 17, muted, fmtf("Reach the assembly point within %d m.", sim.RendezvousRadius))
	txt(799, 414, 18, ivory, tr("Go directly to platoon preparation."))
	txt(799, 437, 17, muted, tr("New vehicles await your crews at camp."))
	txt(799, 481, 18, ivory, tr("Review your results and the next briefing."))
	rule(531, 529, 678, muted)
	fit(531, 547, 385, 15, muted, a.p.Keys.menuHint(tr("Confirm")))
	fit(40, 577, 434, 17, teal, report(w.NextDeployment()))
	if chip(936, 538, 273, 36, tr("Esc   Return to field and camps"), false) || rl.IsKeyPressed(rl.KeyEscape) {
		a.show(playing)
		return
	}
	switch choice {
	case 0:
		w.Transfer()
		a.tactical = false
		b.Fast = 1
		a.show(playing)
		a.saveBattle()
	case 1:
		a.continueCampaign()
	case 2:
		a.finishBattle()
	}
}
