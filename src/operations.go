package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"strings"
	"trackattack/src/sim"
)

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
	a.game.load(w)
	a.lastSave = w.Tick
	a.warning = ""
	if w.ReadyForDebrief() {
		a.show(debrief)
		return
	}
	a.show(playing)
}
func (a *app) plan(n int, mode string) {
	a.op = n
	a.mode = mode
	a.entry = 0
	a.linked = false
	if mode != sim.Campaign {
		a.entry = 1
	}
	a.show(orders)
}

var phases = []string{"", "D-Day", "The beachhead", "Hedgerows and Caen", "The breakout", "Mortain and Falaise", "To the Seine", "Le Havre"}

const objectiveLegend = "[M] Mandatory    [O] Optional"

func objectiveLabel(b *sim.Battle, i int) string {
	tag := "[O]"
	if b.Required(i) {
		tag = "[M]"
	}
	return fmtf("%s  %d. %s", tag, i+1, b.Op().Objectives[i].Text)
}

func (a *app) normandyMenu() {
	rect(-1500, -1200, 4400, 3200, ink)
	esc := rl.IsKeyPressed(rl.KeyEscape)
	winter := a.mode == sim.Ardennes || a.mode == sim.ArdennesSingle
	if a.screen == debrief {
		winter = a.w.Winter()
	}
	if winter {
		code(58, 35, 17, gold, "TRACK ATTACK    /    ARDENNES    /    1944–45")
		if a.screen == orders {
			a.winterOrders(esc)
			return
		}
	} else {
		code(58, 35, 17, gold, "TRACK ATTACK    /    NORMANDY    /    1944")
	}
	if a.screen == orders || a.screen == debrief && a.w.Battle.Skirmish == nil {
		code(564, 35, 17, ivory, objectiveLegend)
	}
	if a.screen == debrief && a.w.Battle.Mode != sim.Campaign {
		mode := "SINGLE MISSION"
		if a.w.Battle.Mode == sim.Ardennes {
			mode = "CAMPAIGN"
		} else if a.w.Battle.Mode == sim.Sequence {
			mode = "PHASE"
		} else if a.w.Battle.Mode == sim.Skirmish {
			mode = "SKIRMISH"
		}
		code(946, 35, 17, teal, a.w.Battle.Op().ID+"   /   "+mode)
	} else {
		if winter {
			a.picker(esc)
			return
		}
		completed := a.p.NormandyCompleted
		if a.screen == debrief || a.screen == orders && a.linked {
			completed = a.w.Battle.Number
		} else if a.screen == newRun || a.screen == orders && a.mode == sim.Campaign {
			completed = 0
		}
		if completed > 0 {
			completed = 1 + max(0, min(44, completed)-sim.LastLanding)
		}
		code(946, 35, 17, teal, fmtf("%02d / %02d    +    BONUS", completed, 45-sim.LastLanding))
	}
	if a.screen == newRun {
		txt(58, 85, 42, ivory, "Choose your landing beach")
		txt(60, 151, 22, muted, "Secure one beach, then lead your platoon inland from M06 to Rouen.")
		items := []string{}
		for _, op := range sim.Normandy.Missions[:sim.LastLanding] {
			items = append(items, op.ID+"    "+op.Title)
		}
		items = append(items, "Back")
		id := a.buttons(58, 217, 584, 62, items)
		if a.cursor < sim.LastLanding {
			op := sim.Normandy.Missions[a.cursor]
			code(689, 226, 17, gold, fmtf("%s   /   %s   /   DIFFICULTY %d/5", op.Date, op.Duration, op.Difficulty))
			y := paragraph(689, 272, 508, 23, ivory, op.Victory)
			paragraph(689, y+20, 508, 17, teal, op.Allies)
		}
		if a.hasCampaign {
			txt(60, 618, 20, gold, "Deploying will replace your saved campaign.")
		}
		if esc || id == sim.LastLanding {
			a.show(campaignMenu)
		} else if id >= 0 {
			a.plan(id+1, sim.Campaign)
		}
		return
	}
	if a.screen == operations {
		a.picker(esc)
		return
	}
	if a.screen == debrief {
		b := a.w.Battle
		r := a.w.Result()
		next := b.NextMission()
		title := "Operation complete"
		if b.Mode == sim.Ardennes && next == 0 {
			title = "Dasburg · End of campaign"
		}
		if b.Number == 44 && b.Mode == sim.Campaign {
			title = "Rouen liberated · Campaign complete"
		}
		if b.Number == 45 {
			title = "Le Havre · End of campaign"
		}
		fit(58, 99, 1160, 46, ivory, title)
		fit(60, 182, 1150, 30, gold, b.Op().Title)
		score, seconds, losses := r.Score, r.Seconds, r.Losses
		for _, past := range b.History {
			score += past.Score
			seconds += past.Seconds
			losses += past.Losses
		}
		summary := "TIME"
		if len(b.History) > 0 {
			summary = fmtf("TOTAL    %d OPERATIONS", len(b.History)+1)
		}
		code(62, 249, 21, teal, fmtf("%s    %02dh %02dm    LOSSES   %d    SCORE   %d", summary, seconds/3600, seconds/60%60, losses, score))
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
			code(838, 250, 17, muted, fmtf("INFANTRY TEAMS LOST   %d / %d", lost, total))
		}
		for i, g := range b.Op().Objectives {
			label, c := "—", muted
			if b.Done[i] {
				label, c = "OK", teal
			}
			task := g.Text
			if b.Skirmish == nil {
				task = objectiveLabel(b, i)
			}
			fit(63, 301+float64(i)*32, 1100, 19, c, label+"    "+task)
		}
		l := &b.Logistics
		if n := l.Captures(); n > 0 {
			code(566, 536, 17, teal, fmtf("CAMPS TAKEN   %d / %d", n, len(l.Sites)))
		}
		label := "Back to missions"
		if b.Mode == sim.Skirmish {
			label = "New skirmish"
		}
		if winter && next > 0 {
			label = fmtf("Continue · A%02d", next)
		} else if next > 0 {
			label = fmtf("Continue · M%02d", next)
		}
		if a.w.CanContinueCampaign() && !a.w.ReadyForDebrief() {
			if chip(566, 580, 321, 42, "Esc   Return to the field · Camps", false) || esc {
				a.show(playing)
				return
			}
		}
		switch a.buttons(60, 523, 460, 55, []string{label, "Replay operation", "Main menu"}) {
		case 0:
			if b.Skirmish != nil {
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
			a.show(home)
		}
		return
	}
	op := sim.Normandy.Missions[a.op-1]
	fit(56, 76, 1160, 41, ivory, op.ID+"   "+op.Title)
	code(59, 139, 17, gold, fmtf("%s   /   %s   /   %s   /   %s", op.Date, sim.Sector(op.Start.Pos()), op.Duration, strings.ToUpper(phases[op.Phase])))
	fit(59, 175, 1150, 21, teal, op.Unit)
	rule(59, 213, 1150, muted)
	y := 233.
	e := sim.Entries(a.op)[a.entry]
	briefing := sim.Battle{Number: a.op, Start: a.entry}
	for i := range op.Objectives {
		c := ivory
		if !briefing.Required(i) {
			c = muted
		}
		if i < e.Skip {
			c = teal
		}
		ring(73, y+10, 6, 2, c)
		if i < e.Skip {
			dot(73, y+10, 4, c)
		}
		y = paragraph(101, y, 675, 18, c, objectiveLabel(&briefing, i)) + 7
	}
	txt(811, 234, 20, gold, "Deployment")
	allies := op.Allies
	if a.linked && a.mode == sim.Campaign {
		allies = a.w.NextDeployment()
	}
	next := paragraph(811, 269, 391, 17, ivory, allies)
	txt(811, next+12, 20, gold, "Defeat")
	paragraph(811, next+43, 390, 17, ivory, op.Defeat)
	if a.linked {
		note := "RELIEF    Terrain and campaign log retained"
		if a.mode == sim.Campaign {
			note = "PLATOON    Vehicles, damage, fuel and ammunition carry over"
		} else if a.op == 29 {
			note = "2ND ARMORED    Cobra survivors and reinforcements"
		}
		code(60, 494, 16, teal, note)
	}
	items := []string{"Deploy platoon", "Difficulty  /  " + difficulty[a.p.Difficulty], "Back"}
	chooseTravel := a.linked && a.w.CanContinueCampaign() && !a.w.ReadyForDebrief()
	if chooseTravel {
		items[0] = "Choose how to travel"
	}
	if a.mode != sim.Campaign && !a.linked {
		items = []string{"Deploy platoon", "Start  /  " + e.Name, "Difficulty  /  " + difficulty[a.p.Difficulty], "Back"}
	}
	id := a.buttons(59, 516, 491, 48, items)
	if id == 0 {
		if chooseTravel {
			a.show(travel)
			return
		}
		if a.linked {
			a.begin(a.w.Advance())
		} else {
			a.begin(sim.Deploy(a.op, a.p.Difficulty, a.mode, a.entry, nil))
		}
		a.saveBattle()
		return
	}
	if id == len(items)-2 {
		a.p.Difficulty = (a.p.Difficulty + 1) % 3
		a.save()
		if a.linked {
			a.w.Difficulty = a.p.Difficulty
		}
	} else if id == 1 {
		a.entry = (a.entry + 1) % len(sim.Entries(a.op))
	}
	if a.mode != sim.Campaign && !a.linked {
		if chip(583, 521, 318, 37, "Single mission", a.mode == sim.Single) {
			a.mode = sim.Single
		}
		if chip(912, 521, 297, 37, "Play to end of phase", a.mode == sim.Sequence) {
			a.mode = sim.Sequence
		}
	}
	code(586, 566, 15, muted, "F   Formation    Y   Time    G   Flail    X   Shell    F5   Save")
	fit(586, 589, 622, 17, teal, op.Victory)
	fit(586, 611, 622, 16, gold, fmtf("CAMPS   Park for %d s · Map %s     Hold %s for orders", sim.CaptureTicks/60, a.p.Keys.name(openMap), a.p.Keys.name(openWheel)))
	for i, d := range sim.DepotSites(a.op) {
		condition := "Open"
		if d.After > e.Skip {
			condition = fmtf("After objective %d", d.After)
		}
		if a.op == 40 {
			if e.Minutes >= 12 {
				condition = "Cut off"
			} else {
				condition += " · before day 2"
			}
		}
		y := 632 + float64(i)*19
		fit(586, y, 263, 16, ivory, d.Name)
		fit(858, y, 139, 16, teal, string(d.Kind))
		fit(1005, y, 205, 16, ivory, condition)
	}
	if esc || id == len(items)-1 {
		if a.linked {
			a.show(debrief)
		} else if a.mode == sim.Campaign {
			a.show(newRun)
			a.cursor = a.op - 1
		} else {
			a.show(operations)
		}
	}
}
func (a *app) picker(esc bool) {
	winter := a.mode == sim.Ardennes || a.mode == sim.ArdennesSingle
	atlas := sim.Normandy
	if winter {
		atlas = sim.ArdennesAtlas()
	}
	title, resume, slot, saved := "Normandy missions", "Resume mission", sim.Single, a.hasQuick
	switch a.mode {
	case sim.Ardennes:
		title, resume, slot, saved = "Ardennes campaign", "Resume Ardennes", sim.Ardennes, a.hasArdennes
	case sim.ArdennesSingle:
		title, slot = "Ardennes missions", sim.ArdennesSingle
	}
	txt(56, 67, 41, ivory, title)
	if saved && (chip(886, 75, 324, 39, "E    "+resume, false) || rl.IsKeyPressed(rl.KeyE)) {
		a.resume(slot)
		return
	}
	all := atlas.Missions
	step := 0
	if rl.IsKeyPressed(rl.KeyDown) {
		step++
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		step--
	}
	if rl.IsKeyPressed(rl.KeyRight) {
		step += 10
	}
	if rl.IsKeyPressed(rl.KeyLeft) {
		step -= 10
	}
	step -= int(math.Round(float64(rl.GetMouseWheelMove())))
	a.cursor = min(len(all)-1, max(0, a.cursor+step))
	first := max(0, min(a.cursor-5, len(all)-11))
	for i := first; i < first+11; i++ {
		m := all[i]
		s := m.ID + "   " + m.Title
		if i == 44 && a.p.NormandyCompleted < 44 {
			s = "M45   Le Havre · Complete the campaign"
		}
		if chip(58, 143+float64(i-first)*43, 562, 39, s, a.cursor == i) {
			a.cursor = i
		}
	}
	m := all[a.cursor]
	phase := strings.ToUpper(phases[m.Phase])
	if winter {
		phase = fmtf("PHASE %d", m.Phase)
	}
	code(650, 144, 17, gold, phase+"   /   "+m.Date)
	c := chartView{center: sim.V(21000, 15000), size: 44000, x: 650, y: 185, width: 561, height: 397}
	if winter {
		lo, hi := atlas.Bounds()
		c.center, c.size = lo.Add(hi).Mul(.5), 38000
	}
	c.paper(atlas, m, false)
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
		fit(650, 597, 560, 18, muted, atlas.Sector(m.Start.Pos())+"   /   "+m.Victory)
	} else {
		code(650, 597, 17, muted, fmtf("%s    %s    %s    DIFFICULTY %d/5", m.ID, sim.Sector(m.Start.Pos()), m.Duration, m.Difficulty))
	}
	if chip(58, 644, 154, 42, "Back", false) || esc {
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
	code(232, 657, 15, teal, "WHEEL   Browse    LEFT / RIGHT   ±10")
	if chip(886, 644, 325, 42, "View mission orders", true) || rl.IsKeyPressed(rl.KeyEnter) {
		if winter {
			a.plan(a.cursor+1, a.mode)
		} else if a.cursor < 44 || a.p.NormandyCompleted >= 44 {
			a.plan(a.cursor+1, sim.Single)
		} else {
			a.warning = "Liberate Rouen to unlock Le Havre."
		}
	}
}

func (a *app) winterOrders(esc bool) {
	atlas := sim.ArdennesAtlas()
	op := atlas.Missions[a.op-1]
	fit(56, 76, 1160, 41, ivory, op.ID+"   "+op.Title)
	code(59, 139, 17, gold, fmtf("%s   /   %s   /   PHASE %d", op.Date, atlas.Sector(op.Start.Pos()), op.Phase))
	var names []string
	roles := strings.Fields(op.Allies)
	for i := 0; i < len(roles); {
		j := i + 1
		for j < len(roles) && roles[j] == roles[i] {
			j++
		}
		names = append(names, fmtf("%d × %s", j-i, vehicleNames[roles[i]]))
		i = j
	}
	fit(59, 178, 1150, 22, teal, strings.Join(names, "    ·    "))
	code(710, 139, 17, gold, op.Unit)
	rule(59, 213, 1150, muted)
	for i, o := range op.Objectives {
		fit(60, 246+float64(i)*47, 615, 23, ivory, fmtf("%d.  %s", i+1, o.Text))
	}
	if a.op == 1 {
		fit(60, 350, 615, 19, teal, fmtf("Move within %d m of Höfen to draw out the StuGs.", sim.DefenseRadius))
	} else if a.op == 2 {
		fit(60, 350, 615, 19, teal, "Two M10 Wolverines cover the north. Flank the three Panthers.")
	}
	start, target := op.Start.Pos(), op.Objectives[0].XY.Pos()
	c := chartView{center: start.Add(target).Mul(.5), size: max(1350, start.Sub(target).Len()*1.7), x: 709, y: 237, width: 495, height: 353}
	c.paper(atlas, op, false)
	for i, pos := range []sim.Vec{start, target} {
		x, y := c.project(pos)
		dot(x, y, 8, ink)
		dot(x, y, 6, []int{teal, carmin}[i])
	}
	code(710, 604, 15, teal, "BLUE   Allied    RED   German    OCHRE   Contested")
	fit(60, 401, 615, 19, gold, "Defeat if "+op.Defeat)
	if a.mode == sim.ArdennesSingle {
		txt(60, 456, 18, muted, "Single mission · Campaign progress is saved separately.")
	} else if !a.linked && a.hasArdennes {
		txt(60, 456, 18, muted, "Deployment replaces the Ardennes save.")
	}
	id := a.buttons(59, 517, 505, 49, []string{"Deploy platoon", "Difficulty  /  " + difficulty[a.p.Difficulty], "Back"})
	switch id {
	case 0:
		if a.linked {
			a.w.Difficulty = a.p.Difficulty
			a.begin(a.w.Advance())
		} else if a.mode == sim.ArdennesSingle {
			a.begin(sim.ArdennesMission(a.op, a.p.Difficulty))
		} else {
			a.begin(sim.DeployArdennes(a.op, a.p.Difficulty, nil))
		}
		a.saveBattle()
		return
	case 1:
		a.p.Difficulty = (a.p.Difficulty + 1) % 3
		a.save()
	}
	if id == 2 || esc {
		if a.linked {
			a.show(debrief)
		} else {
			a.show(operations)
		}
	}
}
