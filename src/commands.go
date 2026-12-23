package main

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The last selected crew remains the observer for artillery and Enter.
func (g *game) chosen(i int) bool {
	return i == g.selected || g.others&(1<<i) != 0
}
func (g *game) selectCrew(i int, add bool) {
	if !add {
		g.selected, g.others = i, 0
	} else if !g.chosen(i) {
		g.others |= 1 << g.selected
		g.selected = i
	} else if i != g.selected {
		g.others &^= 1 << i
	} else if g.others != 0 {
		for j := range g.w.Pilots() {
			if g.others&(1<<j) != 0 {
				g.selected = j
				g.others &^= 1 << j
				break
			}
		}
	}
}

// A lone pilot can command the rest of the platoon from the hatch.
func (g *game) group(excludePilot bool) []int {
	var group []int
	all := excludePilot && g.selected == g.w.Active && g.others == 0
	for i, u := range g.w.Units[:g.w.Pilots()] {
		if u.HP > 0 && (all || g.chosen(i)) && (!excludePilot || i != g.w.Active) {
			group = append(group, i)
		}
	}
	return group
}

func (g *game) updateSelection() {
	w := g.w
	for i, u := range w.Units[:w.Pilots()] {
		if u.HP <= 0 && g.chosen(i) {
			g.selectCrew(i, true)
		}
	}
	if w.Units[g.selected].HP <= 0 {
		g.selectCrew(w.Active, false)
	}
	if g.tactical && g.multi && rl.IsKeyPressed(letterA()) {
		for i, u := range w.Units[:w.Pilots()] {
			if u.HP > 0 && i != g.selected {
				g.others |= 1 << i
			}
		}
	}
}

func (g *game) selectionHints() {
	fit(sheetX, 591, sheetW, 18, pencil, fmtf("Selected   %d     ·     Observer   %d   %s", len(g.group(false)), g.selected+1, g.w.Units[g.selected].Label()))
	code(sheetX, 620, 15, pencil, "CTRL + CLICK   Toggle     CTRL + A   Select all")
}

// GLFW reports physical keys. The A key occupies the Q position on AZERTY.
func letterA() int32 {
	if name := rl.GetKeyName(rl.KeyQ); name == "a" || name == "A" {
		return rl.KeyQ
	}
	return rl.KeyA
}

func (k bindings) turretAxis() float64 {
	var turn float64
	if a := letterA(); !slices.Contains(k[:], a) && rl.IsKeyDown(a) {
		turn--
	}
	if !slices.Contains(k[:], rl.KeyE) && rl.IsKeyDown(rl.KeyE) {
		turn++
	}
	return turn
}
