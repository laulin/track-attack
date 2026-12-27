package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

// Do not report enemy presence at an unvisited site across the map.
func depotBlocked(w *sim.World, d sim.Depot) bool {
	if !d.Captured() {
		near := false
		for _, u := range w.Units[:w.Pilots()] {
			if u.HP > 0 && !u.Landing && u.Pos.Sub(d.XY.Pos()).Len() <= sim.BlockRadius {
				near = true
				break
			}
		}
		if !near {
			return false
		}
	}
	return w.DepotContested(d)
}

func depotStatus(w *sim.World, d sim.Depot) string {
	switch {
	case w.DepotClosed():
		return "Closed"
	case !w.Battle.Unlocked(d):
		return fmtf("M%02d · Obj. %d", d.Operation, d.After)
	case depotBlocked(w, d):
		return "Contested"
	case d.Captured():
		return "Captured"
	case d.Held > 0:
		return fmtf("Taking %d/%d s", d.Held/60, sim.CaptureTicks/60)
	}
	return "Available"
}

const campEffect = "Swap vehicles and replace losses"

// The driver and the map may refer to different vehicles. Always use
// the position of the crew being addressed, even during a group order.
func depotAction(w *sim.World, d sim.Depot, u *sim.Unit, key string) string {
	pos := d.XY.Pos()
	dist := u.Pos.Sub(pos).Len()
	switch {
	case w.Lost || w.Won && w.DepotClosed():
		return "Mission over · Camp closed"
	case w.SupplyCutOff():
		return "Camp closed · Mont-Ormel cut off"
	case !w.Battle.Unlocked(d):
		return fmtf("Locked · Complete M%02d objective %d first", d.Operation, d.After)
	case depotBlocked(w, d):
		if d.Captured() {
			return "Camp held · Contested, squad changes suspended"
		}
		return "Capture reset · Drive enemies beyond 70 m"
	case !d.Captured():
		if d.Held > 0 {
			return fmtf("Capturing %d/%d s · Keep one vehicle parked", d.Held/60, sim.CaptureTicks/60)
		}
		if u.Landing {
			return "Wait for the vehicle to land"
		}
		return fmtf("Capture · Park within 50 m for %d s", sim.CaptureTicks/60)
	case dist >= sim.CaptureRadius:
		return "Captured · Move within 50 m"
	case !w.Parked(u, pos, sim.CaptureRadius):
		return "Stop the vehicle to enter camp"
	case w.Guest():
		return "Vehicle parked · Host can change your vehicle"
	}
	if key != "" {
		return key + " to rebuild the squad"
	}
	return "Vehicle parked · Manage squad available"
}

func depotHint(w *sim.World, key string) string {
	if w.DepotClosed() {
		return ""
	}
	u := w.Player()
	for _, d := range w.Camps().Sites {
		if u.Pos.Sub(d.XY.Pos()).Len() <= sim.BlockRadius {
			return d.Name + " · " + depotAction(w, d, u, key)
		}
	}
	return ""
}

func (c chartView) depotScale() float64 {
	return min(1, max(.65, 12000/c.size))
}

func (c chartView) depotAt(pins []marker, x, y float64) int {
	return nearestMarker(pins, x, y, (pinRadius+2)*c.depotScale())
}

// Reserve the objective and crew positions first. Baron shares its
// coordinates with a secondary objective, even at maximum zoom.
func (c chartView) depotPins(w *sim.World, crew []marker) []marker {
	used := append([]marker(nil), crew...)
	if w.Battle.Liaison {
		x, y := c.project(w.Flag)
		used = append(used, marker{-1, x, y})
	}
	for i := range w.Battle.Op().Objectives {
		x, y := c.project(mapObjective(w, i))
		used = append(used, marker{-1, x, y})
	}
	start := len(used)
	for i, d := range w.Camps().Sites {
		used = c.placePin(used, i, d.XY.Pos(), start, c.depotScale())
	}
	return used[start:]
}

func (g *game) drawDepots(crew []marker) {
	w, c := g.w, g.chart
	pins := c.depotPins(w, crew)
	mx, my := mouse()
	hover := c.depotAt(pins, mx, my)

	// Draw leaders underneath the symbols, including at theatre scale.
	for _, m := range pins {
		x, y := c.project(w.Camps().Sites[m.index].XY.Pos())
		if m.x != x || m.y != y {
			line(x, y, m.x, m.y, 1, sepia)
		}
	}
	for _, m := range pins {
		d := w.Camps().Sites[m.index]
		x, y := m.x, m.y
		if !w.DepotClosed() && (hover == m.index || g.depot.open && g.depot.site == m.index) {
			c.perimeter(sim.ObjectiveArea{Center: d.XY.Pos(), Radius: sim.CaptureRadius}, rangeInk, 2.4)
			ring(x, y, 15*c.depotScale(), 2, pencil)
		}
		bg, fg := ivory, rangeInk
		if d.Captured() {
			fg, bg = ivory, rangeInk
		}
		beginScaledIcon(x, y, c.depotScale())
		depotSymbol(x, y, bg, fg, d.Kind)
		if w.DepotClosed() || !w.Battle.Unlocked(d) || depotBlocked(w, d) {
			line(x-10, y+10, x+10, y-10, 3, carmin)
		}
		rl.PopMatrix()
	}
	if !c.contains(mx, my) {
		return
	}
	if hover >= 0 {
		d := w.Camps().Sites[hover]
		help, extra := "50 m radius · Click to open", campEffect
		if w.DepotClosed() {
			help, extra = "Camp unavailable", ""
		}
		action := depotAction(w, d, w.Units[g.selected], "")
		c.depotTooltip(mx, my, d.ID+" · "+d.Name+" · "+string(d.Kind), action, help, extra)
		return
	}
}

func (c chartView) depotTooltip(mx, my float64, title, status, help, extra string) {
	const width = 365.
	x, y := min(mx+16, c.x+c.width-width), my+18
	if y+96 > c.y+c.height {
		y = my - 114
	}
	panel(x, y, width, 96, ink, 245)
	fit(x+10, y+6, width-20, 17, gold, title)
	fit(x+10, y+28, width-20, 16, ivory, status)
	fit(x+10, y+49, width-20, 15, ivory, help)
	fit(x+10, y+70, width-20, 15, teal, extra)
}

func depotSymbol(x, y float64, bg, fg int, kind sim.DepotKind) {
	rect(x-10, y-10, 20, 20, pencil)
	rect(x-8, y-8, 16, 16, bg)
	switch kind {
	case sim.FuelDepot:
		rect(x-5, y-6, 8, 11, fg)
		rect(x-3.5, y-4.5, 5, 3.5, bg)
		rect(x-6, y+5, 10, 1.5, fg)
		line(x+2, y+1, x+5, y+3, 1.8, fg)
		line(x+5, y+3, x+5, y-3, 1.8, fg)
		line(x+5, y-3, x+3.5, y-5.5, 1.8, fg)
	case sim.Workshop:
		rect(x-6, y-2, 12, 4, fg)
		rect(x-2, y-6, 4, 12, fg)
	case sim.AmmoDepot:
		for _, dx := range []float64{-4, 0, 4} {
			rect(x+dx-1.5, y-3, 3, 8, fg)
			rect(x+dx-.5, y-5, 1, 2, fg)
		}
	case sim.VehiclePark:
		line(x-6, y+5, x, y-5, 2.5, fg)
		line(x, y-5, x+6, y+5, 2.5, fg)
		rect(x-1, y, 2, 6, fg)
	}
}
