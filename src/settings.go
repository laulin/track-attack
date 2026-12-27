package main

import (
	"strconv"
	"strings"
	"trackattack/src/lan"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	forward = iota
	reverse
	left
	right
	centerGun
	fire
	machineGun
	changePost
	binoculars
	openMap
	support
	reloadMG
	openWheel
	actions
)

type bindings [actions]int32

var defaults = bindings{rl.KeyUp, rl.KeyDown, rl.KeyLeft, rl.KeyRight, rl.KeyC, rl.KeySpace, rl.KeyM, rl.KeyV, rl.KeyB, rl.KeyTab, rl.KeyT, rl.KeyR, rl.KeyW}
var names = [actions]string{"Forward", "Reverse", "Turn left", "Turn right", "Center view", "Fire", "Coaxial / M3 troops", "Switch station", "Binoculars", "Tactical map", "Map support + click", "Reload belt", "Command wheel"}
var sizes = [][2]int{{1280, 720}, {1600, 900}, {1920, 1080}, {960, 540}}

// GLFW stores physical positions. Match the printed W on layouts such as AZERTY.
var letterNames = map[int32]string{}

func initKeyboard() {
	for k := int32(rl.KeyA); k <= rl.KeyZ; k++ {
		name := strings.ToUpper(rl.GetKeyName(k))
		if len(name) == 1 && name[0] >= 'A' && name[0] <= 'Z' {
			letterNames[k] = name
			if name == "W" {
				defaults.set(openWheel, k)
			}
		}
	}
}

func keyName(k int32) string {
	if name := letterNames[k]; name != "" {
		return name
	}
	switch k {
	case rl.KeySpace:
		return "SPACE"
	case rl.KeyUp:
		return "UP"
	case rl.KeyDown:
		return "DOWN"
	case rl.KeyLeft:
		return "LEFT"
	case rl.KeyRight:
		return "RIGHT"
	case rl.KeyLeftShift:
		return "L SHIFT"
	case rl.KeyRightShift:
		return "R SHIFT"
	case rl.KeyLeftControl:
		return "L CTRL"
	case rl.KeyRightControl:
		return "R CTRL"
	case rl.KeyTab:
		return "TAB"
	}
	if k >= rl.KeyF1 && k <= rl.KeyF12 {
		return fmtf("F%d", k-rl.KeyF1+1)
	}
	if k >= 33 && k <= 96 && (k < rl.KeyOne || k > rl.KeySix) {
		return string(rune(k))
	}
	return ""
}
func (b bindings) name(i int) string { return keyName(b[i]) }

// Reserve the tactical modifiers even when a rebind swaps two keys.
func conflictsWithOrders(key int32) bool {
	switch key {
	case rl.KeyLeftShift, rl.KeyRightShift, rl.KeyLeftControl, rl.KeyRightControl, rl.KeyB, rl.KeyS:
		return true
	}
	return key == letterA() || key >= rl.KeyOne && key <= rl.KeyNine
}

func (b *bindings) set(i int, k int32) bool {
	if k == rl.KeyF1 || keyName(k) == "" {
		return false
	}
	next := b[support]
	if i == support {
		next = k
	} else if next == k {
		next = b[i]
	}
	if conflictsWithOrders(next) {
		return false
	}
	for j, old := range b {
		if old == k {
			b[j] = b[i]
			break
		}
	}
	b[i] = k
	return true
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
	code(72, 46, 17, gold, "TRACK ATTACK    /    SETTINGS")
	txt(70, 80, 49, ivory, "Settings")
	if a.editingPort {
		textInput(&a.settingsDraft, 5, false)
		port, _ := strconv.Atoi(a.settingsDraft)
		valid := lan.ValidPort(port) && strconv.Itoa(port) == a.settingsDraft
		txt(73, 171, 24, teal, "Game port (UDP)")
		rect(73, 222, 394, 55, 0x414232)
		code(89, 239, 21, gold, a.settingsDraft+"_")
		code(73, 301, 17, muted, "1024–65535 except 39741   /   Esc to cancel")
		if rl.IsKeyPressed(rl.KeyEscape) {
			a.editingPort = false
		} else if (chip(73, 350, 194, 44, "Enter   Save", valid) || rl.IsKeyPressed(rl.KeyEnter)) && valid {
			a.p.GamePort = port
			a.editingPort = false
			a.save()
		} else if chip(275, 350, 192, 44, "Use default", false) {
			a.settingsDraft = strconv.Itoa(lan.DefaultPort)
		}
		return
	}
	if a.editingName {
		textInput(&a.settingsDraft, 16, false)
		txt(73, 171, 24, teal, "LAN nickname")
		rect(73, 222, 394, 55, 0x414232)
		code(89, 239, 21, gold, a.settingsDraft+"_")
		code(73, 301, 17, muted, "1–16 characters   /   Esc to cancel")
		if rl.IsKeyPressed(rl.KeyEscape) {
			a.editingName = false
		}
		if (chip(73, 350, 194, 44, "Enter   Save", true) || rl.IsKeyPressed(rl.KeyEnter)) && lan.ValidName(strings.TrimSpace(a.settingsDraft)) {
			a.p.Nickname = strings.TrimSpace(a.settingsDraft)
			if a.guest != nil {
				a.guest.Rename(a.p.Nickname)
			}
			a.editingName = false
			a.save()
		}
		return
	}
	code(73, 151, 18, teal, "LAN")
	if chip(73, 178, 394, 36, "Name    "+a.p.Nickname, false) && a.binding == 0 {
		a.editingName = true
		a.settingsDraft = ""
	}
	if a.previous != pause {
		label := "Host LAN games    ON"
		if a.p.Offline {
			label = "Host LAN games    OFF"
		}
		if chip(73, 641, 202, 40, label, !a.p.Offline) {
			a.p.Offline = !a.p.Offline
			a.save()
		}
		if chip(283, 641, 184, 40, fmtf("UDP port    %d", a.p.GamePort), false) && a.binding == 0 {
			a.editingPort = true
			a.settingsDraft = strconv.Itoa(a.p.GamePort)
		}
	}
	code(550, 96, 18, teal, "CONTROLS    /    CLICK TO REBIND")
	keys := &a.p.Keys
	editing := a.binding > 0
	if editing {
		if rl.IsKeyPressed(rl.KeyEscape) {
			a.binding = 0
		} else if k := rl.GetKeyPressed(); k != 0 && keys.set(a.binding-1, k) {
			a.binding = 0
			a.save()
		}
	}
	for i, name := range names {
		x, y := 550.+float64(i/8)*344, 147.+float64(i%8)*58
		c := 0x393c30
		if over(x, y, 325, 50) {
			c = 0x555943
			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				a.binding = i + 1
			}
		}
		label := keys.name(i)
		if a.binding == i+1 {
			c = 0x71592b
			label = "..."
		}
		rect(x, y, 325, 50, c)
		txt(x+14, y+14, 19, ivory, name)
		code(x+228, y+16, 16, gold, label)
	}
	code(896, 467, 16, gold, "MOUSE")
	code(896, 496, 17, muted, "Move         Look around / aim")
	code(896, 524, 17, muted, "Left-click   Fire")
	code(896, 552, 17, muted, "Right-click  Aim MG / coax")
	code(896, 580, 17, muted, "Wheel        Zoom optics")
	s := sizes[a.p.Size]
	mode := "Windowed"
	if a.p.Full {
		mode = "Fullscreen"
	}
	list := []string{
		mode, fmtf("Size    %d x %d", s[0], s[1]),
		fmtf("Master volume    %d %%", a.p.Volume*10),
		fmtf("Music    %d %%", a.p.MusicVolume*10),
		"Reset controls", "Back",
	}
	if editing || a.binding != 0 {
		for i, v := range list {
			txt(90, 233+60*float64(i), 23, muted, v)
		}
		code(550, 641, 17, gold, "Press a key   /   Esc to cancel")
		return
	}
	code(550, 641, 16, muted, "F1, 1–6, Enter and Esc are reserved. Duplicate keys swap actions.")
	id := a.buttons(73, 222, 394, 60, list)
	delta := 0
	if a.cursor == 2 || a.cursor == 3 {
		code(73, 604, 16, muted, "Left / Right    Adjust volume")
		if rl.IsKeyPressed(rl.KeyLeft) {
			delta = -1
		} else if rl.IsKeyPressed(rl.KeyRight) {
			delta = 1
		}
		if delta != 0 {
			id = a.cursor
		}
	}
	switch id {
	case 0:
		a.p.Full = !a.p.Full
		a.applyDisplay()
	case 1:
		a.p.Size = (a.p.Size + 1) % len(sizes)
		a.p.Full = false
		a.applyDisplay()
	case 2, 3:
		level := &a.p.Volume
		if id == 3 {
			level = &a.p.MusicVolume
		}
		if delta == 0 {
			*level = (*level + 1) % 11
		} else {
			*level = max(0, min(10, *level+delta))
		}
		a.volume()
	case 4:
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
