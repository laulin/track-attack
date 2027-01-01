package main

import (
	"strconv"
	"strings"
	"trackattack/src/lan"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var sizes = [][2]int{{1280, 720}, {1600, 900}, {1920, 1080}, {960, 540}}

// Stable profile and shader IDs. Only the complete menu labels are translated.
type colorFilter int

const (
	filterOriginal colorFilter = iota
	filterAsh
	filterIron
	filterFront
	filterCount
)

func (f colorFilter) label() string {
	switch f {
	case filterOriginal:
		return tr("Color filter    Original")
	case filterAsh:
		return tr("Color filter    Ash")
	case filterIron:
		return tr("Color filter    Iron")
	default:
		return tr("Color filter    Front")
	}
}

func (a *app) applyDisplay() {
	if rl.IsWindowState(rl.FlagBorderlessWindowedMode) != a.p.Full {
		rl.ToggleBorderlessWindowed()
	}
	if !a.p.Full {
		size := sizes[a.p.Size]
		m := rl.GetCurrentMonitor()
		width, height := rl.GetMonitorWidth(m), rl.GetMonitorHeight(m)
		if size[0] > width || size[1] > height {
			size = sizes[3]
		}
		rl.SetWindowSize(size[0], size[1])
	}
}
func (a *app) settings() {
	rect(-1500, -1200, 4400, 3200, ink)
	code(72, 46, 17, gold, tr("TRACK ATTACK    /    SETTINGS"))
	txt(70, 80, 49, ivory, tr("Settings"))
	if a.editingPort {
		a.p.Keys.textInput(&a.settingsDraft, 5, false)
		port, _ := strconv.Atoi(a.settingsDraft)
		valid := lan.ValidPort(port) && strconv.Itoa(port) == a.settingsDraft
		txt(73, 171, 24, teal, tr("Game port (UDP)"))
		rect(73, 222, 394, 55, 0x414232)
		code(89, 239, 21, gold, a.settingsDraft+"_")
		code(73, 301, 17, muted, tr("1024–65535 except 39741   /   Esc to cancel"))
		if rl.IsKeyPressed(rl.KeyEscape) {
			a.editingPort = false
		} else if (chip(73, 350, 194, 44, a.p.Keys.name(textConfirm)+tr("   Save"), valid) || rl.IsKeyPressed(a.p.Keys[textConfirm])) && valid {
			a.p.GamePort = port
			a.editingPort = false
			a.save()
		} else if chip(275, 350, 192, 44, tr("Use default"), false) {
			a.settingsDraft = strconv.Itoa(lan.DefaultPort)
		}
		return
	}
	if a.editingName {
		a.p.Keys.textInput(&a.settingsDraft, 16, false)
		txt(73, 171, 24, teal, tr("LAN nickname"))
		rect(73, 222, 394, 55, 0x414232)
		code(89, 239, 21, gold, a.settingsDraft+"_")
		code(73, 301, 17, muted, tr("1–16 characters   /   Esc to cancel"))
		if rl.IsKeyPressed(rl.KeyEscape) {
			a.editingName = false
		}
		if (chip(73, 350, 194, 44, a.p.Keys.name(textConfirm)+tr("   Save"), true) || rl.IsKeyPressed(a.p.Keys[textConfirm])) && lan.ValidName(strings.TrimSpace(a.settingsDraft)) {
			a.p.Nickname = strings.TrimSpace(a.settingsDraft)
			if a.guest != nil {
				a.guest.Rename(a.p.Nickname)
			}
			a.editingName = false
			a.save()
		}
		return
	}
	code(73, 151, 18, teal, tr("LAN"))
	if chip(73, 178, 394, 36, tr("Name    ")+a.p.Nickname, false) && a.binding == 0 {
		a.editingName = true
		a.settingsDraft = ""
	}
	if a.previous != pause {
		label := tr("Host LAN games    ON")
		if a.p.Offline {
			label = tr("Host LAN games    OFF")
		}
		if chip(73, 641, 202, 40, label, !a.p.Offline) && a.binding == 0 {
			a.p.Offline = !a.p.Offline
			a.save()
		}
		if chip(283, 641, 184, 40, fmtf("UDP port    %d", a.p.GamePort), false) && a.binding == 0 {
			a.editingPort = true
			a.settingsDraft = strconv.Itoa(a.p.GamePort)
		}
	}
	editing := a.editControls()
	s := sizes[a.p.Size]
	mode := tr("Windowed")
	if a.p.Full {
		mode = tr("Fullscreen")
	}
	list := []string{
		tr("Language    English"),
		mode, fmtf("Size    %d x %d", s[0], s[1]),
		a.p.ColorFilter.label(),
		fmtf("Master volume    %d %%", a.p.Volume*10),
		fmtf("Music    %d %%", a.p.MusicVolume*10),
		tr("Reset controls"), tr("Back"),
	}
	const gap = 48
	if editing {
		for i, v := range list {
			txt(90, 232+gap*float64(i), 23, muted, v)
		}
		return
	}

	const selectors = 6
	id, delta := a.buttonList(73, 222, 394, gap, list, selectors)
	if a.cursor < selectors {
		fit(73, 604, 394, 16, muted, a.p.Keys.name(menuLeft)+" / "+a.p.Keys.name(menuRight)+tr("    Adjust setting"))
	}
	switch id {
	case 0:
		a.switchLanguage()
	case 1:
		a.p.Full = !a.p.Full
		a.applyDisplay()
	case 2:
		a.p.Size = (a.p.Size + delta + len(sizes)) % len(sizes)
		a.p.Full = false
		a.applyDisplay()
	case 3:
		a.p.ColorFilter = (a.p.ColorFilter + colorFilter(delta) + filterCount) % filterCount
	case 4, 5:
		level := &a.p.Volume
		if id == 5 {
			level = &a.p.MusicVolume
		}
		*level = max(0, min(10, *level+delta))
		a.volume()
	case 6:
		a.p.Keys = defaults
	}
	if id >= 0 {
		a.save()
	}
	if id == len(list)-1 || rl.IsKeyPressed(rl.KeyEscape) {
		a.show(a.previous)
	}
}
func (a *app) volume() {
	if a.audio != nil {
		rl.SetMasterVolume(float32(a.p.Volume) / 10)
		if rl.IsMusicValid(a.audio.music) {
			rl.SetMusicVolume(a.audio.music, float32(a.p.MusicVolume)/10)
		}
	}
}

// Consume the entire capture frame, including the key that ends editing.
// Otherwise binding a menu key can also activate the button under the cursor.
func (a *app) editControls() bool {
	keys := &a.p.Keys
	editing := a.binding != 0
	code(550, 58, 18, teal, tr("KEYBOARD CONTROLS"))
	for i, page := range controlPages {
		if chip(550+float64(i)*113, 95, 107, 39, tr(page.title), i == a.controlPage) && !editing {
			a.controlPage = i
		}
	}
	page := controlPages[a.controlPage]
	rows := (len(page.items) + 1) / 2
	for n, i := range page.items {
		x, y := 550.+float64(n/rows)*342, 151.+float64(n%rows)*53
		color := 0x393c30
		if !editing && over(x, y, 330, 46) {
			color = 0x555943
			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				a.binding = i + 1
			}
			if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
				keys[i] = rl.KeyNull
				a.save()
			}
		}
		label := keys.name(i)
		if a.binding == i+1 {
			color = 0x71592b
			label = "..."
		}
		rect(x, y, 330, 46, color)
		fit(x+13, y+13, 200, 18, ivory, tr(controls[i].label))
		rect(x+217, y+6, 107, 34, ink)
		fitCenter(x+270, y+14, 101, 16, gold, label)
	}
	rule(550, 540, 672, 0x655f46)
	if !editing {
		hint := []string{
			tr("Right-click to switch tank sights or aim a mounted gun. Scroll to zoom."),
			tr("Hold the group modifier with attack-move to select all, or with a group key to assign."),
			tr("Battle shortcuts apply in both the vehicle and the tactical map."),
			tr("Choose a vehicle in the field or recall a group on the tactical map."),
			tr("Objective keys also select campaign filters in the encyclopedia."),
			tr("Encyclopedia controls and text entry. Use the paste modifier with the invitation key."),
		}
		fit(550, 560, 670, 18, teal, hint[a.controlPage])
		fit(550, 608, 670, 17, ivory, tr("Click an action, then press a key. Right-click a binding to clear it."))
		fit(550, 637, 670, 17, muted, tr("Esc cancels. Clearing Fire restores left-click."))
		return a.binding != 0
	}
	i := a.binding - 1
	if rl.IsKeyPressed(rl.KeyEscape) {
		a.binding, a.pendingKey = 0, 0
		return true
	}
	if a.pendingKey == 0 {
		key := rl.GetKeyPressed()
		if keyName(key) == "" {
			fit(550, 563, 670, 19, gold, tr("Press a key for ")+tr(controls[i].label)+tr("   /   Esc to cancel"))
			return true
		}
		a.pendingKey = key
	}
	next := *keys
	next.set(i, a.pendingKey)
	var changes []string
	for j, old := range keys {
		if j != i && old != next[j] {
			changes = append(changes, tr(controls[j].label)+" → "+next.name(j))
		}
	}
	if len(changes) > 0 {
		fit(550, 557, 670, 19, gold, tr(controls[i].label)+" → "+next.name(i))
		fit(550, 588, 670, 17, ivory, strings.Join(changes, "     ·     "))
		if !chip(550, 628, 180, 40, tr("Apply changes"), true) {
			if chip(740, 628, 180, 40, tr("Esc   Cancel"), false) {
				a.binding, a.pendingKey = 0, 0
			}
			return true
		}
	}
	*keys = next
	a.binding, a.pendingKey = 0, 0
	a.save()
	return true
}
