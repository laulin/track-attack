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
	lanMenu
	missionTheater
	skirmishTheater
	skirmishSetup
	training
	playing
	pause
	options
	encyclopedia
	assembly
	travel
	restart
	operations
	orders
	debrief
	newRun
)

type app struct {
	browser                                                      browser
	editingName, editingPort                                     bool
	settingsDraft                                                string
	opening                                                      sim.MissionOpening
	transferRoute                                                []sim.Vec
	scenario                                                     *sim.World
	preview                                                      bool
	lastSave, op, entry                                          int
	mode                                                         string
	linked                                                       bool
	hasCampaign, hasArdennes, hasQuick, hasSkirmish, hasTraining bool

	captured             bool
	cover                rl.Texture2D
	garage               showroom
	previous             page
	binding, controlPage int
	pendingKey           int32
	audio                *sounds
	game
	screen  page
	p       profile
	path    string
	cursor  int
	quit    bool
	warning string
}

var difficulty = []string{"Recruit", "Standard", "Veteran"}

func (a *app) save() {
	if err := a.p.save(a.path); err != nil {
		a.warning = "Save failed · " + err.Error()
	}
}
func (a *app) usesMenuMusic() bool {
	switch a.screen {
	case home, campaignMenu, resumeMenu, playMenu, lanMenu, missionTheater, skirmishTheater, skirmishSetup, training, encyclopedia, operations, orders, newRun:
		return true
	case options:
		return a.previous != pause
	}
	return false
}

func (a *app) show(screen page) {
	if a.screen == home && a.warning == "Disconnected from host" {
		a.warning = ""
	}
	if screen != options {
		a.editingName, a.editingPort = false, false
		a.binding, a.pendingKey = 0, 0
	}
	if a.online() && a.screen != playing && a.liveScreen() && screen != playing && screen != pause && screen != options {
		a.audio.stop()
	}
	switch screen {
	case playing, pause, assembly, travel, debrief, restart, orders:
	case options:
		if a.screen != pause {
			a.session.close()
		}
	default:
		a.session.close()
	}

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
	if screen == pause && a.host != nil {
		a.endpoints = a.host.Endpoints()
		a.endpoint, a.copied = 0, false
	}
	a.screen = screen
	if screen == training || screen == home || screen == operations || screen == skirmishSetup {
		a.refreshSlots()
	}
	if screen == travel && a.w != nil && a.w.CanContinueCampaign() {
		a.transferRoute = a.w.TransferRoute()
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

// A selector has the same two directions with the mouse, wheel and keyboard.
func (a *app) selector(id int, x, y, width float64, label string) int {
	height, size, inset := 34., 18., 16.
	prev, next := "‹", "›"
	if a.screen == options {
		height, size, inset = 46, 22, 26
		prev, next = "←", "→"
	}
	hover := over(x, y, width, height)
	if hover && (rl.GetMouseDelta() != (rl.Vector2{}) || rl.IsMouseButtonPressed(rl.MouseButtonLeft)) {
		a.cursor = id
	}
	bg, fg := 0x373c32, ivory
	if a.cursor == id {
		bg, fg = gold, ink
	}
	rect(x, y, width, height, bg)
	center := y + height/2 - 1
	arrow := size + 4
	mid(x+inset, center-arrow/2, arrow, fg, prev)
	mid(x+width-inset, center-arrow/2, arrow, fg, next)
	fitCenter(x+width/2, center-size/2, width-2*inset-30, size, fg, label)
	if hover {
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			mx, _ := mouse()
			if mx < x+width/2 {
				return -1
			}
			return 1
		}
		if r := rl.GetMouseWheelMove(); r != 0 {
			a.cursor = id
			if r > 0 {
				return 1
			}
			return -1
		}
	}
	if a.cursor == id {
		if rl.IsKeyPressed(a.p.Keys[menuLeft]) {
			return -1
		}
		if rl.IsKeyPressed(a.p.Keys[menuRight]) {
			return 1
		}
	}
	return 0
}

func (a *app) buttons(x, y, width, gap float64, items []string) int {
	hit, _ := a.buttonList(x, y, width, gap, items, 0)
	return hit
}

// Leading selectors can be adjusted in either direction. The remaining rows are actions.
func (a *app) buttonList(x, y, width, gap float64, items []string, selectors int) (int, int) {
	if rl.IsKeyPressed(a.p.Keys[menuDown]) {
		a.moveButton(1, len(items))
	}
	if rl.IsKeyPressed(a.p.Keys[menuUp]) {
		a.moveButton(-1, len(items))
	}
	hit, step := -1, 0
	for i, s := range items {
		top := y + gap*float64(i)
		if i < selectors {
			if delta := a.selector(i, x, top, width, s); delta != 0 {
				hit, step = i, delta
			}
			continue
		}
		if a.buttonDisabled(i) {
			center := top + (gap-8)/2
			panel(x, top, width, gap-8, ink, 130)
			fit(x+18, center-12, width-106, 23, 0x999582, strings.ToUpper(s))
			code(x+width-80, center-8, 16, muted, tr("NO SAVE"))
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
				fit(x+48, center-12, width-60, 23, ink, strings.ToUpper(s))
			} else {
				panel(x, top, width, gap-8, ink, 178)
				fit(x+18, center-12, width-30, 23, ivory, strings.ToUpper(s))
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
		fit(x+18, top+10, width-65, 23, c, s)
	}
	if hit < 0 && rl.IsKeyPressed(a.p.Keys[menuConfirm]) && !a.buttonDisabled(a.cursor) {
		hit, step = a.cursor, 1
	}
	return hit, step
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
	a.hasTraining = saved(sim.Training)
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
	if a.screen == lanMenu {
		a.joinMenu()
		return
	}
	if a.screen == restart {
		a.restartMenu()
		return
	}
	if a.screen == assembly {
		a.assemblyMenu(false)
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
			campaignMenu:    tr("CHOOSE A CAMPAIGN"),
			resumeMenu:      tr("RESUME CAMPAIGN"),
			missionTheater:  tr("MISSIONS"),
			skirmishTheater: tr("SKIRMISH    /    CHOOSE A THEATER"),
		}
		code(74, 357, 18, gold, heading[a.screen])
		id := a.buttons(72, 390, 412, 60, []string{tr("Normandy"), "Ardennes", tr("Back")})
		if esc || id == 2 {
			a.leaveTheaterMenu()
		} else if id >= 0 {
			a.selectTheater(id == 1)
		}
		code(73, 686, 15, ivory, a.p.Keys.menuHint(tr("Confirm"))+tr("     ESC   Back"))
		return
	}
	if a.screen == playMenu {
		a.backdrop()
		code(74, 357, 18, gold, tr("PLAY"))
		switch a.buttons(72, 390, 412, 55, []string{tr("Missions"), tr("Training"), tr("Skirmish"), tr("Join LAN game"), tr("Back")}) {
		case 0:
			a.show(missionTheater)
		case 1:
			a.show(training)
		case 2:
			a.show(skirmishTheater)
		case 3:
			a.browse()
		case 4:
			a.show(home)
		}
		if esc {
			a.show(home)
		}
		code(73, 686, 15, ivory, a.p.Keys.menuHint(tr("Confirm")))
		return
	}
	if a.screen == home {
		a.backdrop()
		items := []string{tr("Resume campaign"), tr("New campaign"), tr("Play"), tr("Settings"), tr("Encyclopedia"), tr("Quit")}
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
		code(73, 686, 15, ivory, a.p.Keys.menuHint(tr("Confirm")))
		drawBuildInfo()
		return
	}
	if a.screen == pause {
		a.drawView(a.p.Keys)
		panel(-1500, -1200, 4400, 3200, ink, 205)
		code(466, 113, 18, gold, tr("TRACK ATTACK    /    PAUSE"))
		txt(463, 150, 46, ivory, tr("Operation paused"))
		actions := []string{tr("Resume"), tr("Restart"), tr("Save game"), tr("Main menu"), tr("Settings")}
		switch a.buttons(466, 242, 371, 60, actions) {
		case 4:
			a.show(options)
		case 0:
			a.show(playing)
		case 1:
			a.requestRestart()
		case 2:
			a.saveBattle()
			a.show(playing)
			if a.preview || a.w.Lost {
				a.w.Notify("Save unavailable")
			} else if a.warning == "" {
				a.w.Notify("Game saved")
			}
		case 3:
			a.saveBattle()
			a.show(home)
		}
		if esc {
			a.show(playing)
		}
		return
	}
	rect(-1500, -1200, 4400, 3200, ink)
	code(73, 37, 18, gold, tr("TRACK ATTACK    /    TRAINING"))
	txt(69, 67, 52, ivory, tr("Training"))
	code(955, 85, 21, teal, fmtf("%02d / %02d   COMPLETE", a.p.Completed, len(sim.Missions)))
	rule(73, 143, 1135, muted)
	items := []string{}
	for i, m := range sim.Missions {
		s := fmtf("%02d    %s", i+1, tr(m.Title))
		if a.p.Training[i] {
			s += tr("   /   Complete")
		}
		items = append(items, s)
	}
	if a.hasTraining {
		items = append(items, tr("Resume training"))
	}
	items = append(items, tr("Back"))
	id := a.buttons(73, 171, 515, 48, items)
	if a.cursor < len(sim.Missions) {
		m := sim.Missions[a.cursor]
		code(645, 181, 18, gold, strings.ToUpper(tr(m.Area)))
		fit(643, 218, 565, 34, ivory, tr(m.Title))
		y := paragraph(645, 279, 563, 22, ivory, tr(m.Goal))
		rule(645, y+21, 563, muted)
		code(645, y+48, 17, gold, tr("FIELD NOTES"))
		paragraph(645, y+80, 563, 20, teal, a.p.Keys.prompt(m.Hint))
		if a.hasTraining {
			txt(645, 638, 17, muted, tr("Deploying replaces the saved exercise."))
		}
	}
	if id >= 0 && id < len(sim.Missions) {
		a.plan(id+1, sim.Training)
	} else if esc || id == len(items)-1 {
		a.show(playMenu)
	} else if id == len(sim.Missions) {
		a.resume(sim.Training)
	}
}

func (a *app) continueCampaign() {
	next := a.w.Muster()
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

// On the tactical map, Ctrl+Enter still takes control of a selected crew
// after victory. Plain Enter matches the debrief prompt in both views.
func (a *app) victoryEnter(ctrl bool) bool {
	if !a.w.Won || a.tactical && ctrl {
		return false
	}
	a.finishBattle()
	return true
}

// The final secondary objective may be reached well after Won first becomes true.
func (a *app) updateBattle(wasWon bool) {
	w := a.w
	b := w.Battle
	if w.Won && b.Mode == sim.Training && !a.preview && !a.p.Training[w.Mission] {
		a.p.Training[w.Mission] = true
		a.p.Completed++
		a.save()
	}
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
	if !a.networkFrame() {
		return
	}
	if a.online() && a.liveScreen() {
		a.liveFrame()
	} else if a.screen == playing {
		if a.fieldShortcut() {
			return
		}
		wasWon := a.w.Won
		a.play(a.audio, a.p.Keys, a.captured, false)
		a.updateBattle(wasWon)
	} else {
		a.menu()
	}
	if a.warning != "" {
		code(16, 696, 15, red, report(a.warning))
	}
}
