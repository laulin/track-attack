package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

func (a *app) travelMenu() {
	w := a.w
	b := w.Battle
	next := &sim.Normandy.Missions[b.NextMission()-1]
	dest := next.Start.Pos()

	a.drawView(a.p.Keys)
	panel(-1500, -1200, 4400, 3200, ink, 180)
	panel(269, 143, 758, 452, 0x000000, 110)
	rect(261, 134, 758, 452, ink)
	rect(261, 134, 758, 4, gold)
	code(301, 165, 17, gold, b.Op().ID+tr(" COMPLETE    /    NEXT MISSION"))
	fit(299, 198, 680, 34, ivory, next.ID+"   "+tr(next.Title))
	code(301, 247, 17, teal, fmtf("SECTOR %s    /    %s in a straight line", sim.Sector(dest), distanceLabel(dest.Sub(w.Player().Pos))))
	code(872, 247, 17, gold, fmtf("FUEL  %.0f%%", w.Player().Fuel))
	rule(301, 286, 678, muted)
	txt(301, 307, 23, ivory, tr("How do you want to get there?"))

	drive := tr("Drive manually")
	if b.Liaison {
		drive = tr("Keep driving")
	}
	choice := a.buttons(301, 352, 245, 58, []string{drive, tr("Fast travel"), tr("Mission report")})
	txt(569, 356, 18, ivory, tr("Drive to the red marker. Watch for ambushes."))
	txt(569, 379, 17, muted, fmtf("The mission starts within %d m of the marker.", sim.RendezvousRadius))
	txt(569, 414, 18, ivory, tr("Deploy the platoon at the next start point now."))
	txt(569, 437, 17, muted, tr("Damage, fuel and ammunition carry over."))
	txt(569, 481, 18, ivory, tr("Review your results and the next briefing."))
	rule(301, 529, 678, muted)
	fit(301, 547, 385, 15, muted, a.p.Keys.menuHint(tr("Confirm")))
	if chip(706, 538, 273, 36, tr("Esc   Return to field and camps"), false) || rl.IsKeyPressed(rl.KeyEscape) {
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
