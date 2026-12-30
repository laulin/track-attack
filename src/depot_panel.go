package main

import (
	"cmp"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

type depotPanel struct {
	open    bool
	roles   []string
	before  []string
	pending uint64
	problem string
	site    int
	order   []int
	page    int
}

const sitesPerPage = 3

func (g *game) showDepot(i int) {
	g.armed = false
	sites := g.w.Camps().Sites
	g.depot = depotPanel{open: true, site: i}
	for j := range sites {
		g.depot.order = append(g.depot.order, j)
	}
	if len(sites) > sitesPerPage {
		pos := g.w.Units[g.selected].Pos
		slices.SortStableFunc(g.depot.order, func(a, b int) int {
			return cmp.Compare(sites[a].XY.Pos().Sub(pos).Len(), sites[b].XY.Pos().Sub(pos).Len())
		})
		g.depot.page = slices.Index(g.depot.order, i) / sitesPerPage
	}
	g.chart.center = sites[i].XY.Pos()
	g.chart.size = 720
	if g.w.CampOpen(i) {
		g.editSquad()
	}
}

// Opening the map never changes a group selection or starts a service.
func (g *game) openChart() {
	w := g.w
	g.chart.focus(w)
	if w.DepotClosed() {
		return
	}
	for i, d := range w.Camps().Sites {
		if d.Captured() && w.Parked(w.Player(), d.XY.Pos(), sim.CaptureRadius) {
			g.showDepot(i)
			return
		}
	}
}

func (g *game) depotTab() {
	l := g.w.Camps()
	if g.depot.open && l.Sites[g.depot.site].Captured() {
		g.reviewedDepots[g.depot.site] = true
	}
	label := fmtf("Camps   %d / %d", l.Captures(), len(l.Sites))
	pos := g.w.Units[g.selected].Pos
	near := 0
	for i, d := range l.Sites {
		if !g.depot.open && d.Captured() && !g.reviewedDepots[i] {
			label = tr("New · ") + d.ID
			near = i
			break
		}
		if d.XY.Pos().Sub(pos).Len() < l.Sites[near].XY.Pos().Sub(pos).Len() {
			near = i
		}
	}
	if chip(sheetX, 47, 138, 33, tr("Orders and fire"), !g.depot.open) && g.depot.open {
		g.depot = depotPanel{}
		g.chart.focus(g.w)
	}
	if chip(sheetX+143, 47, 126, 33, label, g.depot.open) && len(l.Sites) > 0 {
		if g.depot.open {
			near = g.depot.site
		}
		g.showDepot(near)
	}
}

func (g *game) recoveryButton() {
	label := tr("Call recovery")
	r := g.w.Recovery
	if r.Phase != sim.Ready {
		label = []string{"", "Inbound", "On site", "Returning", "Cooldown"}[r.Phase]
		if r.Remaining > 0 {
			label += fmtf(" · %d s", (r.Remaining+59)/60)
		}
	}
	if chip(sheetX+274, 47, 135, 33, label, r.Phase != sim.Ready) {
		g.requestRecovery(g.selected)
	}
}

func (g *game) sendToDepot() {
	group := g.group(false)
	for i, id := range group {
		if id == g.selected {
			group[0], group[i] = group[i], group[0]
			break
		}
	}
	point := g.w.Camps().Sites[g.depot.site].XY.Pos()
	g.order(sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.MoveFormation, Point: point}, Group: group})
	g.armed = false
}

func (g *game) drawDepotPanel(crewY float64, k bindings) {
	w := g.w
	sites := w.Camps().Sites
	if g.depot.roles != nil {
		if w.CampOpen(g.depot.site) && len(g.depot.roles) == w.Pilots() {
			g.drawSquad()
			return
		}
		g.depot.roles = nil
	}
	if len(sites) > sitesPerPage {
		g.depotPages()
	}
	start := g.depot.page * sitesPerPage
	for row, i := range g.depot.order[start:min(start+sitesPerPage, len(sites))] {
		d := sites[i]
		y := 154 + float64(row)*32
		col := pencil
		if i == g.depot.site {
			panel(sheetX, y, sheetW, 29, rangeInk, 225)
			col = ivory
		} else if over(sheetX, y, sheetW, 29) {
			panel(sheetX, y, sheetW, 29, rangeInk, 70)
		} else {
			panel(sheetX, y, sheetW, 29, sepia, 32)
		}
		bg, fg := ivory, rangeInk
		if d.Captured() {
			bg, fg = fg, bg
		}
		depotSymbol(sheetX+15, y+14, bg, fg, d.Kind)
		fit(sheetX+31, y+6, 169, 16, col, tr(d.Name))
		fit(sheetX+205, y+6, 100, 15, col, string(d.Kind))
		fit(sheetX+310, y+6, 114, 15, col, depotStatus(w, d))
		if over(sheetX, y, sheetW, 29) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			g.showDepot(i)
		}
	}
	d := sites[g.depot.site]
	if w.DepotClosed() {
		fit(sheetX, 255, sheetW, 19, carmin, depotAction(w, d, w.Units[g.selected], ""))
		return
	}
	u := w.Units[g.selected]
	pos := d.XY.Pos()
	fit(sheetX, 254, sheetW, 18, pencil, depotAction(w, d, u, ""))
	progress := float64(d.Held) / sim.CaptureTicks
	if progress > 0 && progress < 1 {
		rect(sheetX, 276, sheetW, 3, sepia)
		rect(sheetX, 276, sheetW*progress, 3, rangeInk)
	}
	fit(sheetX, 283, sheetW, 16, rangeInk, tr(campEffect))
	dist := distanceLabel(u.Pos.Sub(pos))
	arrived := !g.empty
	for _, i := range g.group(false) {
		if !w.Parked(w.Units[i], pos, sim.CaptureRadius) {
			arrived = false
			break
		}
	}
	if arrived {
		fit(sheetX, 315, 249, 17, rangeInk, tr("Selection on site · ")+dist)
	} else if !g.empty && paperButton(sheetX, 307, 249, 34, tr("Send selection · ")+dist, false) {
		g.sendToDepot()
	}
	if paperButton(sheetX+255, 307, 175, 34, tr("Set marker"), false) {
		g.setWaypoint(pos)
	}
	hint := fmtf("%s + click to group · %s + %s to select all vehicles", k.name(mapQueue), k.name(groupKey), k.name(attackMove))
	if w.Until > w.Tick {
		hint = k.prompt(w.Message)
	}
	fit(sheetX, 342, sheetW, 15, sepia, hint)
	g.crewButtons(crewY)
	ammo := ammoReadout(u)
	fit(sheetX, 470, sheetW, 16, pencil, fmtf("No. %d   %s    %d/%d HP    %s    %.0f %% fuel", g.selected+1, tr(u.Label()), u.HP, u.Spec().MaxHP, ammo, u.Fuel))
	rule(sheetX, 500, sheetW, sepia)
	if w.CampOpen(g.depot.site) {
		fit(sheetX, 516, sheetW, 17, pencil, tr("Replacement vehicles deploy from this camp."))
		if paperButton(sheetX, 544, sheetW, 31, tr("Manage squad"), true) {
			g.editSquad()
		}
	} else {
		fit(sheetX, 516, sheetW, 17, pencil, tr("After capture, keep a vehicle parked to manage the squad."))
		fit(sheetX, 547, sheetW, 16, sepia, tr("Enemies within 70 m interrupt capture."))
	}
	fit(sheetX, 616, sheetW, 16, sepia, tr("Call recovery for repairs, fuel and ammunition."))
}

func (g *game) depotPages() {
	p := &g.depot
	pages := (len(p.order) + sitesPerPage - 1) / sitesPerPage
	if over(sheetX, 154, sheetW, 96) {
		p.page = min(pages-1, max(0, p.page-int(rl.GetMouseWheelMove())))
	}
	if paperButton(sheetX, 579, 66, 29, tr("Prev"), false) {
		p.page = (p.page + pages - 1) % pages
	}
	if paperButton(sheetX+198, 579, 66, 29, tr("Next"), false) {
		p.page = (p.page + 1) % pages
	}
	fit(sheetX+76, 585, 118, 16, pencil, fmtf("Nearest   %d / %d", p.page+1, pages))
	if paperButton(sheetX+274, 579, 156, 29, tr("All camps · End"), false) {
		g.chart.normandy()
	}
	depotSymbol(sheetX+11, 657, rangeInk, ivory, sim.VehiclePark)
	txt(sheetX+29, 648, 16, pencil, tr("Captured"))
	depotSymbol(sheetX+137, 657, ivory, rangeInk, sim.VehiclePark)
	txt(sheetX+155, 648, 16, pencil, tr("Uncaptured"))
}

func (g *game) editSquad() {
	g.depot.before = g.w.SquadRoster()
	g.depot.pending = 0
	g.depot.roles = make([]string, g.w.Pilots())
	for i := range g.depot.roles {
		g.depot.roles[i] = g.w.Units[i].VehicleCode()
	}
	g.depot.problem = ""
}

func (g *game) applySquad() {
	w := g.w
	change := sim.SquadChange{Site: g.depot.site, Before: g.depot.before, Roles: g.depot.roles}
	if g.guest != nil {
		if g.depot.pending == 0 {
			g.depot.pending = g.guest.Rebuild(change)
		}
		return
	}
	before := w.Player().VehicleCode()
	if err := w.ApplySquadChange(0, change); err != nil {
		g.depot.problem = err.Error()
		return
	}
	if before != w.Player().VehicleCode() {
		g.reset(w.Player())
	}
	g.selectRebuiltSquad()
}

func (g *game) squadResult() {
	if g.depot.pending == 0 {
		return
	}
	result := g.guest.Players[g.guest.Slot].Squad
	if result.ID != g.depot.pending {
		return
	}
	g.depot.pending = 0
	g.depot.problem = result.Error
	if result.Error == "" {
		g.selectRebuiltSquad()
	}
}

func (g *game) selectRebuiltSquad() {
	w := g.w
	// Select the reformed group so one map order moves it out of camp.
	pos := w.Camps().Sites[g.depot.site].XY.Pos()
	g.others = 0
	leader := -1
	for i, u := range w.Units[:w.Pilots()] {
		if g.available(i) && w.Parked(u, pos, sim.CaptureRadius) {
			g.others |= 1 << i
			if leader == -1 || i == w.Active {
				leader = i
			}
		}
	}
	if leader < 0 {
		g.clearSelection()
	} else {
		g.selected, g.empty = leader, false
		g.others &^= 1 << leader
	}
	g.depot.roles = nil
}

func (g *game) drawSquad() {
	w := g.w
	site := w.Camps().Sites[g.depot.site]
	fit(sheetX, 158, sheetW, 22, rangeInk, tr("Manage squad · ")+tr(site.Name))
	fit(sheetX, 190, sheetW, 16, pencil, tr("Choose vehicles at camp and replace losses."))
	choices := w.CampVehicles()
	for i, role := range g.depot.roles {
		u := w.Units[i]
		y := 222 + 39*float64(i)
		away := u.HP > 0 && !w.Parked(u, site.XY.Pos(), sim.CaptureRadius)
		status, col := tr("At camp"), pencil
		driver := g.sc.marks.lookup(u)
		switch {
		case u.HP <= 0:
			status, col = tr("Lost"), carmin
		case away:
			status, col = tr("Deployed"), sepia
			g.depot.roles[i] = u.VehicleCode()
			role = g.depot.roles[i]
		case role != u.VehicleCode():
			status, col = tr("Swap"), rangeInk
		case driver.name != "" && !g.available(i):
			status = driver.name
		}
		fit(sheetX, y+8, 114, 16, col, fmtf("%d   %s", i+1, status))
		x := sheetX + 117
		if away || g.depot.pending != 0 {
			fit(x+40, y+8, 230, 17, sepia, tr(vehicleNames[role]))
			continue
		}
		delta := 0
		for _, side := range []int{-1, 1} {
			left, symbol := x, "‹"
			if side > 0 {
				left, symbol = x+281, "›"
			}
			bg, fg := sepia, pencil
			if over(left, y, 32, 33) {
				bg, fg = rangeInk, ivory
				if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
					delta = side
				}
			}
			panel(left, y, 32, 33, bg, 130)
			mid(left+16, y+2, 26, fg, symbol)
		}
		if over(x, y, 313, 33) {
			if wheel := rl.GetMouseWheelMove(); wheel > 0 {
				delta = 1
			} else if wheel < 0 {
				delta = -1
			}
		}
		if delta != 0 {
			role = choices[(slices.Index(choices, role)+delta+len(choices))%len(choices)]
			g.depot.roles[i] = role
			g.depot.problem = ""
		}
		panel(x+34, y, 245, 33, rangeInk, 34)
		fit(x+42, y+7, 228, 18, pencil, tr(vehicleNames[role]))
	}
	if g.depot.pending != 0 {
		fit(sheetX, 578, sheetW, 16, sepia, tr("Waiting for squad update"))
		return
	}
	if g.depot.problem != "" {
		fit(sheetX, 578, sheetW, 16, carmin, report(g.depot.problem))
	} else {
		fit(sheetX, 578, sheetW, 16, sepia, tr("Arrows or wheel · Deployed vehicles stay in place."))
	}
	if paperButton(sheetX, 611, 266, 42, tr("Rebuild squad"), true) {
		g.applySquad()
	}
	if paperButton(sheetX+274, 611, 156, 42, tr("Cancel"), false) {
		g.depot.roles = nil
	}
}
