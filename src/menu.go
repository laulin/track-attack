package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"os"
	"strings"
	"trackattack/src/sim"
)

type page int

const (
	home page = iota
	campaignMenu
	resumeMenu
	playMenu
	missionTheater
	skirmishTheater
	skirmishSetup
	training
	briefing
	playing
	pause
	report
	options
	encyclopedia
	travel
	restart
	operations
	orders
	debrief
	newRun
)

type app struct {
	opening                                         sim.MissionOpening
	scenario                                        *sim.World
	preview                                         bool
	lastSave, op, entry                             int
	mode                                            string
	linked                                          bool
	hasCampaign, hasArdennes, hasQuick, hasSkirmish bool

	captured bool
	cover    rl.Texture2D
	garage   showroom
	previous page
	binding  int
	audio    *sounds
	game
	screen          page
	p               profile
	path            string
	cursor, mission int
	quit            bool
	warning         string
}

var difficulty = []string{"Recruit", "Standard", "Veteran"}

func (a *app) save() {
	if err := a.p.save(a.path); err != nil {
		a.warning = "Save failed · " + err.Error()
	}
}
func (a *app) usesMenuMusic() bool {
	switch a.screen {
	case home, campaignMenu, resumeMenu, playMenu, missionTheater, skirmishTheater, skirmishSetup, training, briefing, encyclopedia, operations, orders, newRun:
		return true
	case options:
		return a.previous != pause
	}
	return false
}

func (a *app) show(screen page) {
	if a.screen == encyclopedia {
		a.garage.close()
	}
	if screen == encyclopedia {
		a.garage.reset()
	}
	if a.screen == playing && screen != playing {
		a.wheel = commandWheel{}
		a.audio.stop()
	}
	if screen == options || screen == restart {
		a.previous = a.screen
	}
	a.screen = screen
	if screen == home || screen == operations || screen == skirmishSetup {
		a.refreshSlots()
	}
	a.cursor = 0
	if a.buttonDisabled(0) {
		a.cursor++
	}
	if screen == operations {
		a.cursor = a.op - 1
	}
	if screen == training {
		for a.cursor < len(sim.Missions)-1 && a.p.Training[a.cursor] {
			a.cursor++
		}
	}
}
func (a *app) launch() {
	a.game.start(a.mission, a.p.Difficulty)
	a.show(playing)
}

func (a *app) buttonDisabled(i int) bool {
	return a.screen == home && i == 0 && !a.hasCampaign && !a.hasArdennes
}

func (a *app) moveButton(step, count int) {
	for range count {
		a.cursor = (a.cursor + step + count) % count
		if !a.buttonDisabled(a.cursor) {
			return
		}
	}
}

func (a *app) buttons(x, y, width, gap float64, items []string) int {
	if rl.IsKeyPressed(rl.KeyDown) {
		a.moveButton(1, len(items))
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		a.moveButton(-1, len(items))
	}
	hit := -1
	for i, s := range items {
		top := y + gap*float64(i)
		if a.buttonDisabled(i) {
			center := top + (gap-8)/2
			panel(x, top, width, gap-8, ink, 130)
			txt(x+18, center-12, 23, 0x999582, strings.ToUpper(s))
			code(x+width-80, center-8, 16, muted, "NO SAVE")
			continue
		}
		if over(x, top, width, gap-8) {
			if rl.GetMouseDelta() != (rl.Vector2{}) {
				a.cursor = i
			}
			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				hit = i
			}
		}
		if a.screen == home || a.screen == campaignMenu || a.screen == resumeMenu || a.screen == playMenu || a.screen == missionTheater || a.screen == skirmishTheater {
			center := top + (gap-8)/2
			if a.cursor == i {
				rect(x, top, width, gap-8, gold)
				for j := 0; j < 4; j++ {
					rect(x+18+float64(j)*4, center-11+float64(j)*3, 4, 23-float64(j)*6, ink)
				}
				txt(x+48, center-12, 23, ink, strings.ToUpper(s))
			} else {
				panel(x, top, width, gap-8, ink, 178)
				txt(x+18, center-12, 23, ivory, strings.ToUpper(s))
			}
			continue
		}
		c := ivory
		if a.cursor == i {
			rect(x, top, width, gap-8, gold)
			c = ink
			txt(x+width-41, top+11, 24, c, "→")
		} else {
			panel(x, top, width, gap-8, 0x414232, 215)
		}
		txt(x+18, top+10, 23, c, s)
	}
	if rl.IsKeyPressed(rl.KeyEnter) && !a.buttonDisabled(a.cursor) {
		hit = a.cursor
	}
	return hit
}
func (a *app) refreshSlots() {
	saved := func(mode string) bool {
		for _, file := range a.saveFiles(mode) {
			if _, err := os.Stat(file); err == nil {
				return true
			}
		}
		return false
	}
	a.hasCampaign = saved(sim.Campaign)
	a.hasArdennes = saved(sim.Ardennes)
	if a.screen == operations {
		a.hasQuick = saved(a.mode)
	}
	if a.screen == skirmishSetup {
		a.hasSkirmish = saved(battleSlot(a.scenario.Battle))
	}
}
func (a *app) leaveTheaterMenu() {
	switch a.screen {
	case missionTheater:
		a.show(playMenu)
	case skirmishTheater:
		a.show(playMenu)
		a.cursor = 2
	case resumeMenu:
		a.show(home)
	case campaignMenu:
		a.show(home)
		a.cursor = 1
	}
}

func (a *app) selectTheater(winter bool) {
	switch a.screen {
	case missionTheater:
		a.op, a.mode = 1, sim.Single
		if winter {
			a.mode = sim.ArdennesSingle
		}
		a.show(operations)
	case skirmishTheater:
		defaults := sim.DefaultSkirmish
		if winter {
			defaults = sim.DefaultWinterSkirmish
		}
		a.planSkirmish(defaults(0), a.p.Difficulty)
	case resumeMenu:
		if winter {
			a.resume(sim.Ardennes)
		} else {
			a.resume(sim.Campaign)
		}
	case campaignMenu:
		if winter {
			a.op, a.mode = 1, sim.Ardennes
			a.show(operations)
		} else {
			a.mode = sim.Campaign
			a.show(newRun)
		}
	}
}

func (a *app) menu() {
	if a.screen == restart {
		a.restartMenu()
		return
	}
	if a.screen == travel {
		a.travelMenu()
		return
	}
	if a.screen == encyclopedia {
		a.showVehicles()
		return
	}
	if a.screen >= operations {
		a.operationMenu()
		return
	}
	if a.screen == options {
		a.settings()
		return
	}
	esc := rl.IsKeyPressed(rl.KeyEscape)
	if a.screen == skirmishSetup {
		a.configureSkirmish()
		return
	}
	switch a.screen {
	case campaignMenu, resumeMenu, missionTheater, skirmishTheater:
		a.backdrop()
		heading := map[page]string{
			campaignMenu:    "CHOOSE A CAMPAIGN",
			resumeMenu:      "RESUME CAMPAIGN",
			missionTheater:  "MISSIONS",
			skirmishTheater: "SKIRMISH    /    CHOOSE A THEATER",
		}
		code(74, 357, 18, gold, heading[a.screen])
		id := a.buttons(72, 390, 412, 60, []string{"Normandy", "Ardennes", "Back"})
		if esc || id == 2 {
			a.leaveTheaterMenu()
		} else if id >= 0 {
			a.selectTheater(id == 1)
		}
		code(73, 686, 15, ivory, "ARROWS   Select     ENTER   Confirm     ESC   Back")
		return
	}
	if a.screen == playMenu {
		a.backdrop()
		code(74, 357, 18, gold, "PLAY")
		switch a.buttons(72, 390, 412, 60, []string{"Missions", "Training", "Skirmish", "Back"}) {
		case 0:
			a.show(missionTheater)
		case 1:
			a.mission = 0
			a.show(training)
		case 2:
			a.show(skirmishTheater)
		case 3:
			a.show(home)
		}
		if esc {
			a.show(home)
		}
		code(73, 686, 15, ivory, "ARROWS   Select     ENTER   Confirm")
		return
	}
	if a.screen == home {
		a.backdrop()
		items := []string{"Resume campaign", "New campaign", "Play", "Settings", "Encyclopedia", "Quit"}
		switch a.buttons(72, 352, 412, 53, items) {
		case 0:
			if a.hasCampaign && a.hasArdennes {
				a.show(resumeMenu)
			} else if a.hasArdennes {
				a.resume(sim.Ardennes)
			} else {
				a.resume(sim.Campaign)
			}
		case 1:
			a.show(campaignMenu)
		case 2:
			a.show(playMenu)
		case 3:
			a.show(options)
		case 4:
			a.show(encyclopedia)
		case 5:
			a.quit = true
		}
		code(73, 686, 15, ivory, "ARROWS   Select     ENTER   Confirm")
		drawBuildInfo()
		return
	}
	if a.screen == pause {
		a.drawView(a.p.Keys, false)
		panel(-1500, -1200, 4400, 3200, ink, 205)
		code(466, 113, 18, gold, "TRACK ATTACK    /    PAUSE")
		txt(463, 150, 46, ivory, "Operation paused")
		actions := []string{"Resume", "Restart", "Training", "Main menu", "Settings"}
		if a.w.Battle != nil {
			actions[2] = "Save game"
		}
		switch a.buttons(466, 242, 371, 60, actions) {
		case 4:
			a.show(options)
		case 0:
			a.show(playing)
		case 1:
			a.requestRestart()
		case 2:
			if a.w.Battle != nil {
				a.saveBattle()
				a.show(playing)
				if a.preview || a.w.Lost {
					a.w.Notify("Save unavailable")
				} else if a.warning == "" {
					a.w.Notify("Game saved")
				}
			} else {
				a.show(training)
			}
		case 3:
			a.saveBattle()
			a.game.start(0, a.p.Difficulty)
			a.show(home)
		}
		if esc {
			a.show(playing)
		}
		return
	}
	rect(-1500, -1200, 4400, 3200, ink)
	code(73, 56, 18, gold, "TRACK ATTACK    /    TRAINING")
	txt(69, 92, 57, ivory, "Training")
	code(955, 107, 21, teal, fmtf("%02d / 03   COMPLETE", a.p.Completed))
	rect(73, 172, 1135, 2, 0x655f46)
	b := sim.Missions[a.mission]
	switch a.screen {
	case training:
		code(74, 216, 18, muted, "MISSION SELECT")
		items := []string{}
		for i, m := range sim.Missions {
			s := fmtf("%02d    %s", i+1, m.Title)
			if a.p.Training[i] {
				s += "   /   Complete"
			}
			items = append(items, s)
		}
		items = append(items, "Back")
		id := a.buttons(73, 266, 500, 67, items)
		if a.cursor < 3 {
			m := sim.Missions[a.cursor]
			code(644, 273, 20, gold, strings.ToUpper(m.Area))
			txt(642, 319, 31, ivory, m.Title)
			txt(644, 380, 19, muted, m.Goal)
		}
		if id >= 0 && id < len(sim.Missions) {
			a.mission = id
			a.show(briefing)
		}
		if esc || id == len(sim.Missions) {
			a.show(playMenu)
		}
	case briefing:
		code(73, 202, 18, gold, fmtf("ORDER %02d    /    %s", a.mission+1, strings.ToUpper(b.Area)))
		txt(71, 241, 42, ivory, b.Title)
		txt(73, 308, 25, ivory, b.Goal)
		txt(73, 348, 21, muted, b.Hint)
		k := a.p.Keys
		code(73, 403, 17, teal, "MOUSE      Move to aim    Left-click to fire    Scroll to zoom with periscope or binoculars")
		code(73, 437, 17, muted, "AIM        Place the center dot on your target. The gold circle shows gun direction and elevation.")
		code(73, 471, 17, teal, fmtf("PLATOON    1 to %d   Drive    %s   Map    %s   Station    %s   Binoculars    %s   Weapon", []int{3, 6, 6}[a.mission], k.name(openMap), k.name(changePost), k.name(binoculars), k.name(machineGun)))
		code(73, 505, 17, muted, fmtf("ORDERS     Hold %s, move the mouse toward an order and release the key to confirm.", k.name(openWheel)))
		switch a.buttons(73, 536, 414, 56, []string{"Deploy platoon", "Difficulty   /   " + difficulty[a.p.Difficulty], "Back"}) {
		case 0:
			a.launch()
		case 1:
			a.p.Difficulty = (a.p.Difficulty + 1) % 3
			a.save()
		case 2:
			a.show(training)
		}
		if esc {
			a.show(training)
		}
	case report:
		code(73, 217, 18, gold, strings.ToUpper(b.Area))
		title := "Mission complete"
		next := "Next mission"
		if a.mission == len(sim.Missions)-1 {
			next = "Back to training"
		}
		txt(71, 258, 58, ivory, title)
		survived, down := 0, 0
		for _, u := range a.w.Units {
			if u.Enemy && u.HP == 0 {
				down++
			}
			if !u.Enemy && u.HP > 0 {
				survived++
			}
		}
		txt(73, 348, 26, ivory, b.Title)
		code(73, 401, 21, teal, fmtf("TIME   %02d:%02d     ALLIED SURVIVORS   %d     TARGETS DESTROYED   %d", a.w.Tick/3600, a.w.Tick/60%60, survived, down))
		switch a.buttons(73, 494, 426, 60, []string{next, "Replay", "Main menu"}) {
		case 0:
			if a.mission == 2 {
				a.show(training)
			} else {
				a.mission++
				a.show(briefing)
			}
		case 1:
			a.launch()
		case 2:
			a.game.start(0, a.p.Difficulty)
			a.show(home)
		}
		if esc {
			a.show(training)
		}
	}
}

func (a *app) continueCampaign() {
	next := a.w.Advance()
	a.audio.stop()
	a.begin(next)
	next.Notify(next.Battle.Op().ID + " · " + next.Battle.Op().Title)
	a.saveBattle()
}

func (a *app) finishBattle() {
	a.tactical = false
	a.saveBattle()
	a.show(debrief)
}

// On the Normandy map, Ctrl+Enter still takes control of a selected crew
// after victory. Plain Enter matches the debrief prompt in both views.
func (a *app) victoryEnter(ctrl bool) bool {
	if !a.w.Won || a.tactical && (ctrl || a.w.Battle == nil) {
		return false
	}
	if a.w.Battle != nil {
		a.finishBattle()
	} else {
		a.show(report)
	}
	return true
}

// The final secondary objective may be reached well after Won first becomes true.
func (a *app) updateBattle(wasWon bool) {
	w := a.w
	b := w.Battle
	if w.Won && !wasWon && b.Mode == sim.Campaign && !a.preview {
		a.p.NormandyCompleted = max(a.p.NormandyCompleted, b.Number)
		a.save()
	}
	arrived := w.Arrived()
	if arrived && w.CanContinueCampaign() {
		a.continueCampaign()
		return
	}
	if w.ReadyForDebrief() || arrived {
		b.Liaison = false
		a.finishBattle()
		return
	}
	if w.Won != wasWon || w.Tick-a.lastSave >= 60*60 || w.Tick < a.lastSave {
		a.saveBattle()
	}
	if !wasWon && w.CanContinueCampaign() {
		a.show(travel)
	}
}

func (a *app) frame() {
	a.mouseMode()
	defer a.mouseMode()
	if a.screen == playing {
		if rl.IsKeyPressed(rl.KeyEscape) && !a.wheel.open {
			if a.tactical && a.drag.active {
				a.drag = mapDrag{}
			} else if a.tactical {
				a.tactical = false
			} else {
				a.saveBattle()
				a.show(pause)
			}
			return
		}
		if a.w.CanContinueCampaign() && a.p.Keys.shortcut(rl.KeyN) {
			a.show(travel)
			return
		}
		if rl.IsKeyPressed(rl.KeyEnter) && a.victoryEnter(rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)) {
			return
		}
		if a.p.Keys.shortcut(rl.KeyF5) && a.w.Battle != nil && !a.w.Lost && !a.preview {
			a.saveBattle()
			if a.warning == "" {
				a.w.Notify("Game saved")
			}
		}
		wasWon := a.w.Won
		a.play(a.audio, a.p.Keys, a.captured)
		if a.w.Battle != nil {
			a.updateBattle(wasWon)
			if a.warning != "" {
				code(16, 696, 15, red, a.warning)
			}
			return
		}
		if a.w.Won && !a.p.Training[a.mission] && !a.preview {
			a.p.Training[a.mission] = true
			a.p.Completed++
			a.save()
		}
	} else {
		a.menu()
	}
	if a.warning != "" {
		code(16, 696, 15, red, a.warning)
	}
}
