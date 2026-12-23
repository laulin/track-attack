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

	a.drawView(a.p.Keys, false)
	panel(-1500, -1200, 4400, 3200, ink, 180)
	panel(269, 143, 758, 452, 0x000000, 110)
	rect(261, 134, 758, 452, ink)
	rect(261, 134, 758, 4, gold)
	code(301, 165, 17, gold, b.Op().ID+" COMPLETE    /    NEXT MISSION")
	fit(299, 198, 680, 34, ivory, next.ID+"   "+next.Title)
	code(301, 247, 17, teal, fmtf("SECTOR %s    /    %s in a straight line", sim.Sector(dest), distanceLabel(dest.Sub(w.Player().Pos))))
	code(872, 247, 17, gold, fmtf("FUEL  %.0f%%", w.Player().Fuel))
	rule(301, 286, 678, muted)
	txt(301, 307, 23, ivory, "How do you want to get there?")

	drive := "Drive manually"
	if b.Liaison {
		drive = "Keep driving"
	}
	choice := a.buttons(301, 352, 245, 58, []string{drive, "Fast travel", "Mission report"})
	txt(569, 356, 18, ivory, "Drive to the red marker. Watch for ambushes.")
	txt(569, 379, 17, muted, fmtf("The mission starts within %d m of the marker.", sim.RendezvousRadius))
	txt(569, 414, 18, ivory, "Deploy the platoon at the next start point now.")
	txt(569, 437, 17, muted, "Damage, fuel and ammunition carry over.")
	txt(569, 481, 18, ivory, "Review your results and the next briefing.")
	rule(301, 529, 678, muted)
	code(301, 547, 15, muted, "UP / DOWN   Select    ENTER   Confirm")
	if chip(706, 538, 273, 36, "Esc   Return to field and camps", false) || rl.IsKeyPressed(rl.KeyEscape) {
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
