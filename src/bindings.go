package main

import (
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Saved profiles store actions in this order. Append new actions at the end.
const (
	forward = iota
	reverse
	left
	right
	centerGun
	fire
	passengers
	changePost
	binoculars
	openMap
	support
	reloadMG
	openWheel
	cycleAmmo
	turretLeft
	turretRight
	toggleFlail
	mapStop
	mapQueue
	groupKey
	attackMove
	areaKey
	formationKey
	mapCenter
	mapFull
	mapMarker
	markerClick
	clearMarker
	battleConfirm
	timeSpeed
	saveGame
	playerList
	travelOptions
	driveRoncey
	watchPrev
	watchNext
	slot1
	slot2
	slot3
	slot4
	slot5
	slot6
	slot7
	slot8
	slot9
	menuUp
	menuDown
	menuLeft
	menuRight
	menuConfirm
	menuResume
	menuSequence
	menuGenerate
	menuSlot1
	menuSlot2
	menuSlot3
	menuSlot4
	menuSlot5
	gallerySide
	galleryPrev
	galleryNext
	galleryReset
	gallerySpin
	galleryArmor
	textNext
	textDelete
	textPasteMod
	textPaste
	textConfirm
	winterOrder
	actions
)

type bindings [actions]int32

// A key can be reused on screens that never receive input at the same time.
const (
	inVehicle = 1 << iota
	onMap
	watching
	inMenu
	inGallery
	inText
	inBattle = inVehicle | onMap | watching
)

type keyAction struct {
	label   string
	key     int32
	screens int
}

var controls = [actions]keyAction{
	forward:       {"Forward", rl.KeyZ, inVehicle},
	reverse:       {"Reverse", rl.KeyS, inVehicle},
	left:          {"Turn left", rl.KeyQ, inVehicle},
	right:         {"Turn right", rl.KeyD, inVehicle},
	centerGun:     {"Center view", rl.KeyC, inVehicle},
	fire:          {"Fire", rl.KeyNull, inVehicle},
	passengers:    {"M3 rifle team", rl.KeyM, inVehicle},
	changePost:    {"Switch station", rl.KeyV, inVehicle},
	binoculars:    {"Binoculars", rl.KeyB, inVehicle},
	openMap:       {"Tactical map", rl.KeyTab, inBattle},
	support:       {"Support + click", rl.KeyT, onMap},
	reloadMG:      {"Reload belt", rl.KeyR, inVehicle},
	openWheel:     {"Command wheel", rl.KeyW, inVehicle},
	cycleAmmo:     {"Ammo / coax", rl.KeyF, inVehicle},
	turretLeft:    {"Turret left", rl.KeyA, inVehicle},
	turretRight:   {"Turret right", rl.KeyE, inVehicle},
	toggleFlail:   {"Mine flail", rl.KeyG, inBattle},
	mapStop:       {"Stop selection", rl.KeyS, onMap},
	mapQueue:      {"Toggle / queue", rl.KeyLeftShift, onMap},
	groupKey:      {"Group modifier", rl.KeyLeftControl, onMap},
	attackMove:    {"Attack-move / select all", rl.KeyA, onMap},
	areaKey:       {"Area fire + click", rl.KeyB, onMap},
	formationKey:  {"Formation / area ammo", rl.KeyF, onMap},
	mapCenter:     {"Center map", rl.KeyHome, onMap},
	mapFull:       {"Full map", rl.KeyEnd, onMap},
	mapMarker:     {"Set marker", rl.KeyP, onMap},
	markerClick:   {"Set marker + click", rl.KeyLeftAlt, onMap},
	clearMarker:   {"Clear marker", rl.KeyDelete, onMap},
	battleConfirm: {"Drive / report", rl.KeyEnter, inBattle},
	timeSpeed:     {"Game speed", rl.KeyY, inBattle},
	saveGame:      {"Save battle", rl.KeyF5, inBattle},
	playerList:    {"LAN players", rl.KeyF1, inBattle | inMenu},
	travelOptions: {"Travel options", rl.KeyN, inBattle},
	driveRoncey:   {"Drive to Roncey", rl.KeyL, inBattle},
	watchPrev:     {"Watch previous", rl.KeyLeft, watching},
	watchNext:     {"Watch next", rl.KeyRight, watching},
	slot1:         {"Vehicle / group 1", rl.KeyOne, inVehicle | onMap},
	slot2:         {"Vehicle / group 2", rl.KeyTwo, inVehicle | onMap},
	slot3:         {"Vehicle / group 3", rl.KeyThree, inVehicle | onMap},
	slot4:         {"Vehicle / group 4", rl.KeyFour, inVehicle | onMap},
	slot5:         {"Vehicle / group 5", rl.KeyFive, inVehicle | onMap},
	slot6:         {"Vehicle / group 6", rl.KeySix, inVehicle | onMap},
	slot7:         {"Vehicle / group 7", rl.KeySeven, inVehicle | onMap},
	slot8:         {"Vehicle / group 8", rl.KeyEight, inVehicle | onMap},
	slot9:         {"Vehicle / group 9", rl.KeyNine, inVehicle | onMap},
	menuUp:        {"Move up", rl.KeyUp, inMenu | inGallery},
	menuDown:      {"Move down", rl.KeyDown, inMenu | inGallery},
	menuLeft:      {"Previous option", rl.KeyLeft, inMenu | inGallery},
	menuRight:     {"Next option", rl.KeyRight, inMenu | inGallery},
	menuConfirm:   {"Confirm", rl.KeyEnter, inMenu},
	menuResume:    {"Resume battle", rl.KeyE, inMenu},
	menuSequence:  {"Mission sequence", rl.KeyTab, inMenu},
	menuGenerate:  {"Generate map", rl.KeyR, inMenu},
	menuSlot1:     {"Objective / filter 1", rl.KeyOne, inMenu | inGallery},
	menuSlot2:     {"Objective / filter 2", rl.KeyTwo, inMenu | inGallery},
	menuSlot3:     {"Objective / filter 3", rl.KeyThree, inMenu | inGallery},
	menuSlot4:     {"Objective 4", rl.KeyFour, inMenu},
	menuSlot5:     {"Objective 5", rl.KeyFive, inMenu},
	gallerySide:   {"Switch side", rl.KeyTab, inGallery},
	galleryPrev:   {"Previous page", rl.KeyPageUp, inGallery},
	galleryNext:   {"Next page", rl.KeyPageDown, inGallery},
	galleryReset:  {"Reset view", rl.KeyR, inGallery},
	gallerySpin:   {"Auto-rotate", rl.KeySpace, inGallery},
	galleryArmor:  {"Armor zones", rl.KeyA, inGallery},
	textNext:      {"Next field", rl.KeyTab, inText},
	textDelete:    {"Erase character", rl.KeyBackspace, inText},
	textPasteMod:  {"Paste modifier", rl.KeyLeftControl, inText},
	textPaste:     {"Paste invitation", rl.KeyV, inText},
	textConfirm:   {"Confirm text", rl.KeyEnter, inText},
	winterOrder:   {"Winter mission order", rl.KeyH, inVehicle | onMap},
}

var controlPages = []struct {
	title string
	items []int
}{
	{"Vehicle", []int{forward, reverse, left, right, centerGun, binoculars, changePost, openWheel, fire, cycleAmmo, reloadMG, turretLeft, turretRight, passengers}},
	{"Map", []int{mapStop, mapQueue, groupKey, attackMove, areaKey, formationKey, support, mapCenter, mapFull, mapMarker, markerClick, clearMarker}},
	{"Battle", []int{openMap, battleConfirm, timeSpeed, saveGame, playerList, travelOptions, driveRoncey, winterOrder, toggleFlail, watchPrev, watchNext}},
	{"Groups", []int{slot1, slot2, slot3, slot4, slot5, slot6, slot7, slot8, slot9}},
	{"Menus", []int{menuUp, menuDown, menuLeft, menuRight, menuConfirm, menuResume, menuSequence, menuGenerate, menuSlot1, menuSlot2, menuSlot3, menuSlot4, menuSlot5}},
	{"Extras", []int{gallerySide, galleryPrev, galleryNext, galleryReset, gallerySpin, galleryArmor, textConfirm, textNext, textDelete, textPasteMod, textPaste}},
}

var letterNames = map[int32]string{}
var defaults = defaultBindings(letterNames)

// Raylib reports physical key positions. Resolve printed letters only for
// defaults and labels. A saved binding always refers to one physical key.
func initKeyboard() {
	for k := int32(rl.KeyApostrophe); k <= rl.KeyGrave; k++ {
		if k >= rl.KeyZero && k <= rl.KeyNine {
			continue
		}
		name := strings.ToUpper(rl.GetKeyName(k))
		if len(name) == 1 && name[0] >= 32 && name[0] <= 126 {
			letterNames[k] = name
		}
	}
	defaults = defaultBindings(letterNames)
}

func defaultBindings(layout map[int32]string) bindings {
	var b bindings
	for i, a := range controls {
		b[i] = a.key
		if a.key >= rl.KeyA && a.key <= rl.KeyZ {
			for key := int32(rl.KeyApostrophe); key <= rl.KeyGrave; key++ {
				if layout[key] == string(rune(a.key)) {
					b[i] = key
					break
				}
			}
		}
	}
	return b
}

var specialKeys = map[int32]string{
	rl.KeySpace: "SPACE", rl.KeyEnter: "ENTER", rl.KeyTab: "TAB", rl.KeyBackspace: "BACKSPACE",
	rl.KeyInsert: "INSERT", rl.KeyDelete: "DELETE", rl.KeyLeft: "LEFT", rl.KeyRight: "RIGHT", rl.KeyUp: "UP", rl.KeyDown: "DOWN",
	rl.KeyPageUp: "PAGE UP", rl.KeyPageDown: "PAGE DOWN", rl.KeyHome: "HOME", rl.KeyEnd: "END",
	rl.KeyCapsLock: "CAPS LOCK", rl.KeyScrollLock: "SCROLL LOCK", rl.KeyNumLock: "NUM LOCK", rl.KeyPrintScreen: "PRINT SCR", rl.KeyPause: "PAUSE",
	rl.KeyLeftShift: "L SHIFT", rl.KeyRightShift: "R SHIFT", rl.KeyLeftControl: "L CTRL", rl.KeyRightControl: "R CTRL",
	rl.KeyLeftAlt: "L ALT", rl.KeyRightAlt: "R ALT", rl.KeyLeftSuper: "L SUPER", rl.KeyRightSuper: "R SUPER", rl.KeyKbMenu: "MENU",
	rl.KeyKpDecimal: "NUM .", rl.KeyKpDivide: "NUM /", rl.KeyKpMultiply: "NUM *", rl.KeyKpSubtract: "NUM -", rl.KeyKpAdd: "NUM +", rl.KeyKpEnter: "NUM ENTER", rl.KeyKpEqual: "NUM =",
}

func keyName(k int32) string {
	if k <= 0 || k >= 512 || k == rl.KeyEscape {
		return ""
	}
	if s := letterNames[k]; s != "" {
		return s
	}
	if s := specialKeys[k]; s != "" {
		return tr(s)
	}
	switch {
	case k >= rl.KeyF1 && k < rl.KeyKp0:
		return "F" + strconv.Itoa(int(k-rl.KeyF1+1))
	case k >= rl.KeyKp0 && k <= rl.KeyKp9:
		return "NUM " + strconv.Itoa(int(k-rl.KeyKp0))
	case k >= 33 && k <= 96:
		return string(rune(k))
	}
	return tr("KEY ") + strconv.Itoa(int(k))
}

func (b bindings) name(i int) string {
	if b[i] == rl.KeyNull {
		if i == fire {
			return tr("Left-click")
		}
		return tr("Unbound")
	}
	return keyName(b[i])
}

// Swap a pair only when both keys are free in the destination contexts.
// The settings screen previews any displaced bindings before committing.
func (b *bindings) set(i int, key int32) bool {
	if key != rl.KeyNull && keyName(key) == "" {
		return false
	}
	old := b[i]
	b[i] = key
	if key == rl.KeyNull {
		return true
	}
	for j, other := range b {
		if i == j || other != key || controls[i].screens&controls[j].screens == 0 {
			continue
		}
		b[j] = rl.KeyNull
		if !b.used(j, old) {
			b[j] = old
		}
	}
	return true
}

func (b *bindings) used(i int, key int32) bool {
	for j, other := range b {
		if j != i && key == other && controls[i].screens&controls[j].screens != 0 {
			return true
		}
	}
	return false
}

func (b bindings) menuHint(action string) string {
	return b.name(menuUp) + " / " + b.name(menuDown) + tr("   Select     ") + b.name(menuConfirm) + "   " + action
}

// Training and mission text is shared by players with different controls.
func (b bindings) prompt(text string) string {
	// Older simulations and LAN hosts send the original default key here.
	if text == "Selected ammunition empty · F to change" {
		text = "Selected ammunition empty · {ammo} to change"
	}
	text = report(text)
	if !strings.Contains(text, "{") {
		return text
	}
	return strings.NewReplacer(
		"{ammo}", b.name(cycleAmmo), "{fire}", b.name(fire),
		"{binoculars}", b.name(binoculars), "{winter}", b.name(winterOrder), "{passengers}", b.name(passengers), "{area}", b.name(areaKey), "{formation}", b.name(formationKey),
		"{travel}", b.name(travelOptions), "{roncey}", b.name(driveRoncey),
		"{confirm}", b.name(battleConfirm),
	).Replace(text)
}
