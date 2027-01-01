package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"strings"
	"trackattack/src/sim"
)

func fitCenter(x, y, width, size float64, c int, s string) {
	w := float64(rl.MeasureTextEx(title, s, float32(size), 0).X)
	mid(x, y, min(size, size*width/max(1, w)), c, s)
}

func fit(x, y, width, size float64, c int, s string) {
	w := float64(rl.MeasureTextEx(title, s, float32(size), 0).X)
	txt(x, y, min(size, size*width/max(1, w)), c, s)
}
func paragraph(x, y, width, size float64, c int, s string) float64 {
	row := ""
	for _, word := range strings.Fields(s) {
		if row != "" && float64(rl.MeasureTextEx(title, row+" "+word, float32(size), 0).X) > width {
			txt(x, y, size, c, row)
			y += size + 4
			row = ""
		}
		if row != "" {
			row += " "
		}
		row += word
	}
	txt(x, y, size, c, row)
	return y + size + 4
}
func chip(x, y, w, h float64, label string, active bool) bool {
	hover := over(x, y, w, h)
	bg, fg := 0x404437, ivory
	if active {
		bg, fg = gold, ink
	} else if hover {
		bg = 0x5c6350
	}
	rect(x, y, w, h, bg)
	fit(x+10, y+(h-18)/2, w-20, 18, fg, label)
	return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}
func (a *app) begin(w *sim.World) {
	host := a.host
	a.game.load(w)
	if host != nil {
		if w.CanHost() {
			a.host = host
			host.Reset(w)
		} else {
			host.Close()
		}
	}
	a.lastSave = w.Tick
	a.warning = ""
	if w.Battle.Assembly != nil && w.Battle.Assembly.Editing {
		a.show(assembly)
		return
	}
	if w.ReadyForDebrief() {
		a.show(debrief)
		return
	}
	a.show(playing)
}
func (a *app) plan(n int, mode string) {
	a.op = n
	a.mode = mode
	if mode == sim.Training {
		a.scenario = sim.Mission(n-1, a.p.Difficulty)
		a.opening = a.scenario.Opening()
	}
	a.entry = 0
	a.linked = false
	if mode == sim.Single || mode == sim.Sequence {
		a.entry = 1
	}
	a.show(orders)
}

const objectiveLegend = "[M] Mandatory    [O] Optional"

func objectiveLabel(b *sim.Battle, i int) string {
	tag := "[O]"
	if b.Required(i) {
		tag = "[M]"
	}
	return fmtf("%s  %d. %s", tag, i+1, tr(b.Op().Objectives[i].Text))
}

func (a *app) operationMenu() {
	rect(-1500, -1200, 4400, 3200, ink)
	esc := rl.IsKeyPressed(rl.KeyEscape)
	switch a.screen {
	case operations:
		a.picker(esc)
	case orders:
		a.missionOrders(esc)
	case debrief:
		a.missionResults(esc)
	case newRun:
		txt(58, 85, 42, ivory, tr("Choose your landing beach"))
		txt(60, 151, 22, muted, tr("Secure one beach, then lead your platoon inland from M06 to Rouen."))
		items := []string{}
		for _, op := range sim.Normandy.Missions[:sim.LastLanding] {
			items = append(items, op.ID+"    "+tr(op.Title))
		}
		items = append(items, tr("Back"))
		id := a.buttons(58, 217, 584, 62, items)
		if a.cursor < sim.LastLanding {
			op := sim.Normandy.Missions[a.cursor]
			code(689, 226, 17, gold, openingLine(a.missionOpening(sim.Normandy, a.cursor+1, 0)))
			y := paragraph(689, 272, 508, 23, ivory, tr(op.Victory))
			paragraph(689, y+20, 508, 17, teal, report(op.Allies))
		}
		if a.hasCampaign {
			txt(60, 618, 20, gold, tr("Opening preparation replaces the Normandy campaign save."))
		}
		if esc || id == sim.LastLanding {
			a.show(campaignMenu)
		} else if id >= 0 {
			a.plan(id+1, sim.Campaign)
		}
	}
}

func (a *app) missionResults(esc bool) {
	winter := a.w.Winter()
	b := a.w.Battle
	r := a.w.Result()
	next := b.NextMission()
	title := tr("Operation complete")
	if b.Mode == sim.Ardennes && next == 0 {
		title = tr("Dasburg · End of campaign")
	}
	if b.Number == 44 && b.Mode == sim.Campaign {
		title = tr("Rouen liberated · Campaign complete")
	}
	if b.Number == 45 && b.Mode == sim.Campaign {
		title = tr("Le Havre · End of campaign")
	}
	txt(58, 41, 28, gold, title)
	fit(58, 90, 1150, 40, ivory, b.Op().ID+"   "+report(b.Op().Title))
	score, seconds, losses := r.Score, r.Seconds, r.Losses
	for _, past := range b.History {
		score += past.Score
		seconds += past.Seconds
		losses += past.Losses
	}
	summary := tr("TIME")
	if len(b.History) > 0 {
		summary = fmtf("TOTAL    %d OPERATIONS", len(b.History)+1)
	}
	code(62, 166, 21, teal, fmtf("%s    %02dh %02dm    LOSSES   %d    SCORE   %d", summary, seconds/3600, seconds/60%60, losses, score))
	if b.Winter != nil {
		fit(62, 382, 1150, 20, teal, report(a.w.WinterReport()))
		fit(62, 421, 1150, 18, muted, report(b.WinterHandover()))
	} else if f := b.Field; f != nil && len(b.TroopCraft) == 0 {
		fit(838, 167, 372, 17, muted, fmtf("In position %d    ·    Supplies %d    ·    Raids stopped %d", f.Arrived, f.Delivered, f.Repulsed))
	}
	if len(b.TroopCraft) > 0 {
		lost, total := 0, 0
		for _, u := range a.w.Units {
			if !u.Enemy && u.Infantry() {
				total++
				if u.HP <= 0 {
					lost++
				}
			}
		}
		fit(838, 167, 372, 17, muted, fmtf("INFANTRY TEAMS LOST   %d / %d", lost, total))
	}
	for i, g := range b.Op().Objectives {
		label, c := "—", muted
		if b.Done[i] {
			label, c = "OK", teal
		}
		y := 230 + float64(i)*36
		code(60, y, 18, c, label)
		fit(112, y, 1090, 19, c, tr(g.Text))
	}
	l := &b.Logistics
	if n := l.Captures(); n > 0 && b.WinterMission == 0 {
		code(566, 536, 17, teal, fmtf("CAMPS TAKEN   %d / %d", n, len(l.Sites)))
	}
	label := tr("Back to missions")
	if b.Mode == sim.Training {
		label = tr("Back to training")
		if a.w.Mission+1 < len(sim.Missions) {
			label = tr("Next training mission")
		}
	}
	if b.Mode == sim.Skirmish {
		label = tr("New skirmish")
	}
	if winter && next > 0 {
		label = fmtf("Continue · A%02d", next)
	} else if next > 0 {
		label = fmtf("Continue · M%02d", next)
	}
	if a.w.CanContinueCampaign() && !a.w.ReadyForDebrief() {
		if chip(566, 580, 321, 42, tr("Esc   Return to the field · Camps"), false) || esc {
			a.show(playing)
			return
		}
	}
	switch a.buttons(60, 523, 460, 55, []string{label, tr("Replay operation"), tr("Main menu")}) {
	case 0:
		if b.Mode == sim.Training {
			if a.w.Mission+1 < len(sim.Missions) {
				a.plan(a.w.Mission+2, sim.Training)
			} else {
				a.show(training)
			}
		} else if b.Skirmish != nil {
			a.planSkirmish(*b.Skirmish, a.w.Difficulty)
		} else if next == 0 {
			a.op, a.mode = b.Number, sim.Single
			if winter {
				a.op, a.mode = b.WinterMission, b.Mode
			}
			a.show(operations)
		} else {
			a.plan(next, b.Mode)
			a.entry = 0
			a.linked = true
		}
	case 1:
		a.requestRestart()
	case 2:
		a.show(home)
	}
	if esc {
		if b.Mode == sim.Training {
			a.show(training)
		} else {
			a.show(home)
		}
	}
}

func (a *app) missionAtlas() *sim.Atlas {
	if a.mode == sim.Ardennes || a.mode == sim.ArdennesSingle {
		return sim.ArdennesAtlas()
	}
	return sim.Normandy
}

func (a *app) picker(esc bool) {
	atlas := a.missionAtlas()
	winter := atlas.Winter
	title, resume, slot, saved := tr("Normandy missions"), tr("Resume mission"), sim.Single, a.hasQuick
	switch a.mode {
	case sim.Ardennes:
		title, resume, slot, saved = tr("Ardennes campaign"), tr("Resume Ardennes"), sim.Ardennes, a.hasArdennes
	case sim.ArdennesSingle:
		title, slot = tr("Ardennes missions"), sim.ArdennesSingle
	}
	txt(56, 43, 41, ivory, title)
	if saved && (chip(886, 46, 324, 39, a.p.Keys.name(menuResume)+"    "+resume, false) || rl.IsKeyPressed(a.p.Keys[menuResume])) {
		a.resume(slot)
		return
	}
	all := atlas.Missions
	step := 0
	if rl.IsKeyPressed(a.p.Keys[menuDown]) {
		step++
	}
	if rl.IsKeyPressed(a.p.Keys[menuUp]) {
		step--
	}
	if rl.IsKeyPressed(a.p.Keys[menuRight]) {
		step += 10
	}
	if rl.IsKeyPressed(a.p.Keys[menuLeft]) {
		step -= 10
	}
	step -= int(math.Round(float64(rl.GetMouseWheelMove())))
	a.cursor = min(len(all)-1, max(0, a.cursor+step))
	first := max(0, min(a.cursor-5, len(all)-11))
	for i := first; i < first+11; i++ {
		m := all[i]
		s := m.ID + "   " + tr(m.Title)
		if i == 44 && a.p.NormandyCompleted < 44 {
			s = tr("M45   Le Havre · Complete the campaign")
		}
		if chip(58, 124+float64(i-first)*46, 562, 42, s, a.cursor == i) {
			a.cursor = i
		}
	}
	m := all[a.cursor]
	code(650, 129, 18, gold, openingLine(a.missionOpening(atlas, a.cursor+1, 0)))
	c := chartView{center: sim.V(21000, 15000), size: 44000, x: 650, y: 169, width: 561, height: 397}
	if winter {
		lo, hi := atlas.Bounds()
		c.center, c.size = lo.Add(hi).Mul(.5), 38000
	}
	c.paper(atlas, m, false)
	controlLegend(c.x, c.y, c.width, m)
	for i, o := range all {
		x, y := c.project(o.Start.Pos())
		if over(x-5, y-5, 10, 10) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			a.cursor = i
		}
		if i != a.cursor {
			dot(x, y, 4, ink)
			dot(x, y, 2, ivory)
		}
	}
	x, y := c.project(m.Start.Pos())
	dot(x, y, 10, ink)
	dot(x, y, 7, carmin)
	ring(x, y, 12, 2, ivory)
	if winter {
		m = *atlas.FieldOpening(a.cursor + 1).Operation
	}
	paragraph(650, 582, 560, 18, ivory, tr(m.Victory))
	if chip(58, 644, 154, 42, tr("Back"), false) || esc {
		if a.mode == sim.Ardennes {
			a.show(campaignMenu)
		} else {
			a.show(missionTheater)
		}
		if winter {
			a.cursor = 1
		}
		return
	}
	if !winter && (a.cursor < 44 || a.p.NormandyCompleted >= 44) && chip(590, 644, 281, 42, tr("Prepare field mission"), false) {
		a.op, a.mode = a.cursor+1, sim.Single
		a.begin(sim.PrepareSingle(a.op, a.p.Difficulty))
		return
	}
	if chip(886, 644, 325, 42, tr("View mission orders"), true) || rl.IsKeyPressed(a.p.Keys[menuConfirm]) {
		if winter {
			a.plan(a.cursor+1, a.mode)
		} else if a.cursor < 44 || a.p.NormandyCompleted >= 44 {
			a.plan(a.cursor+1, sim.Single)
		} else {
			a.warning = "Liberate Rouen to unlock Le Havre."
		}
	}
}
