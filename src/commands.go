package main

import (
	"slices"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Keep a valid observer index for the support and logistics panels even
// when the map selection is empty.
func (g *game) chosen(i int) bool {
	return !g.empty && (i == g.selected || g.others&(1<<i) != 0)
}
func (g *game) clearSelection() {
	g.empty, g.others = true, 0
	g.armed = false
}

func (g *game) selectCrew(i int, add bool) {
	if !add || g.empty {
		g.selected, g.others, g.empty = i, 0, false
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
	} else {
		g.clearSelection()
	}
}

func (g *game) available(i int) bool {
	if g.guest != nil {
		for slot, player := range g.guest.Players {
			if slot != g.guest.Slot && player.Name != "" && player.Vehicle == i {
				return false
			}
		}
	} else if g.host != nil {
		for slot := 1; slot < sim.MaxPlayers; slot++ {
			if g.w.Vehicle(slot) == i {
				return false
			}
		}
	}
	u := g.w.Units[i]
	return !u.Enemy && !u.Escaped && u.HP > 0 && u.Arrival <= g.w.Tick
}

// Only the simulation commits orders. A guest sends the same selection
// and parameters through the reliable action stream.
func (g *game) order(o sim.VehicleOrder) bool {
	if g.guest != nil {
		g.extra.Order = &o
		return true
	}
	return g.w.IssueOrder(0, o)
}

func (g *game) formation(kind sim.OrderKind, point sim.Vec, queue bool) {
	var group []int
	for i := range g.w.Pilots() {
		if g.available(i) {
			group = append(group, i)
		}
	}
	g.order(sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: kind, Point: point}, Group: group, Queue: queue})
}

// A lone pilot can command the rest of the platoon from the hatch.
func (g *game) group(excludePilot bool) []int {
	var group []int
	all := excludePilot && g.chosen(g.w.Active) && g.others == 0
	for i := range g.w.Pilots() {
		if g.available(i) && (all || g.chosen(i)) && (!excludePilot || i != g.w.Active) {
			group = append(group, i)
		}
	}
	return group
}

func (g *game) updateSelection() {
	for i := range g.w.Pilots() {
		if !g.available(i) && g.chosen(i) {
			g.selectCrew(i, true)
		}
	}
	if g.empty && !g.available(g.selected) {
		g.selected = g.w.Active
	}
}

type repeatPress struct {
	id    int
	until float64
}

func (r *repeatPress) double(id int, now float64) bool {
	if r.id == id && r.until > now {
		*r = repeatPress{}
		return true
	}
	*r = repeatPress{id, now + .35}
	return false
}

func (g *game) controlGroup(number int, assign bool, now float64) {
	bit := uint16(1 << (number - 1))
	if assign {
		for i, u := range g.w.Units[:g.w.Pilots()] {
			if g.chosen(i) && g.available(i) {
				u.ControlGroups = bit
			} else if u.ControlGroups == bit {
				u.ControlGroups = 0
			}
		}
		g.lastGroup = repeatPress{}
		g.w.Notify(fmtf("Group %d · %d vehicles", number, len(g.group(false))))
		return
	}
	g.clearSelection()
	center := sim.Vec{}
	count := 0
	for i, u := range g.w.Units[:g.w.Pilots()] {
		if g.available(i) && u.ControlGroups == bit {
			g.selectCrew(i, true)
			center = center.Add(u.Pos)
			count++
		}
	}
	if g.lastGroup.double(number, now) && count > 0 {
		g.chart.center = center.Mul(1 / float64(count))
	}
	if count == 0 {
		g.w.Notify(fmtf("Group %d is empty · Ctrl + %d to assign", number, number))
	}
}

func (g *game) selectionHints() {
	hint := "Click or drag to select   ·   Ctrl + A  Select all"
	if !g.empty {
		hint = fmtf("Selected  %d   ·   Observer  %d  %s", len(g.group(false)), g.selected+1, g.w.Units[g.selected].Label())
		for _, i := range g.group(false) {
			if g.w.Units[i].CanFireArea() {
				hint += "   ·   B + click  Area fire"
				break
			}
		}
	}
	fit(sheetX, 588, sheetW, 17, pencil, hint)
	fit(sheetX, 608, sheetW, 15, pencil, "SHIFT  Toggle / queue     CTRL + 1–9  Assign group")
	fit(sheetX, 626, sheetW, 15, pencil, "Right-drag  Face     A + click  Attack-move     S  Stop")
}

// GLFW reports physical keys. The A key occupies the Q position on AZERTY.
func letterA() int32 {
	if letterNames[rl.KeyQ] == "A" {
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
