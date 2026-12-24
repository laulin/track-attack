package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (a *app) planSkirmish(c sim.SkirmishConfig, level int) {
	c.Seed = rand.Uint64()
	a.scenario = sim.NewSkirmish(c, level)
	if a.scenario == nil {
		a.warning = "No passable sector"
		return
	}
	a.warning = ""
	a.show(skirmishSetup)
}

var vehicleNames = map[string]string{
	"M8": "M8 Scott", "M3": "M3 Transport .50", "M21": "M21 Mortar 81 mm", "M16": "M16 Quad .50",
	"M24": "M24 Chaffee", "JUMBO": "M4A3E2 Jumbo", "M105": "M4 (105)", "M18": "M18 Hellcat", "M36": "M36 Jackson",
	"M4": "M4 Sherman", "M4A1": "M4A1 · 76 mm", "M5": "M5 Stuart", "M10": "M10 Wolverine", "FIREFLY": "Firefly",
	"CROMWELL": "Cromwell", "CHURCHILL": "Churchill", "ACHILLES": "Achilles", "AVRE": "Churchill AVRE",
	"M4A2": "M4A2 · 76 mm", "DD": "Sherman DD", "CRAB": "Sherman Crab", "RHINO": "Sherman Rhino",
	"DOZER": "Sherman Dozer", "CROC": "Churchill Crocodile", "AC": "Armored car", "JEEP": "Willys MB Jeep",
}

// A selector has the same two directions with the mouse, wheel and keyboard.
func (a *app) selector(id int, x, y, width float64, label string) int {
	hover := over(x, y, width, 34)
	if hover && (rl.GetMouseDelta() != (rl.Vector2{}) || rl.IsMouseButtonPressed(rl.MouseButtonLeft)) {
		a.cursor = id
	}
	bg, fg := 0x373c32, ivory
	if a.cursor == id {
		bg, fg = gold, ink
	}
	rect(x, y, width, 34, bg)
	mid(x+16, y+5, 22, fg, "‹")
	mid(x+width-16, y+5, 22, fg, "›")
	mid(x+width/2, y+7, 18, fg, label)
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
		if rl.IsKeyPressed(rl.KeyLeft) {
			return -1
		}
		if rl.IsKeyPressed(rl.KeyRight) {
			return 1
		}
	}
	return 0
}

func (a *app) configureSkirmish() {
	w := a.scenario
	c := *w.Battle.Skirmish
	c.Vehicles = slices.Clone(c.Vehicles)
	level := w.Difficulty
	rect(-1500, -1200, 4400, 3200, ink)
	code(56, 30, 16, gold, "TRACK ATTACK    /    PLAY")
	title := "Normandy skirmish"
	if c.Winter {
		title = "Ardennes skirmish"
	}
	txt(53, 53, 43, ivory, title)
	if a.hasSkirmish && (chip(942, 46, 282, 41, "E    Resume skirmish", false) || rl.IsKeyPressed(rl.KeyE)) {
		a.resume(battleSlot(w.Battle))
		return
	}
	rule(56, 111, 1168, 0x655f46)
	controls := 10 + len(c.Vehicles)
	if c.Winter {
		controls--
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		a.cursor = (a.cursor + controls - 1) % controls
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		a.cursor = (a.cursor + 1) % controls
	}
	id := 0
	changed := false
	choose := func(x, y, width float64, label string, index, n int) int {
		step := a.selector(id, x, y, width, label)
		id++
		changed = changed || step != 0
		return (index + step + n) % n
	}
	column := func(x, y float64, name, label string, index, n int) int {
		code(x, y, 15, teal, name)
		return choose(x, y+21, 258, label, index, n)
	}
	pick := func(x, y float64, name, current string, items []string) string {
		return items[column(x, y, name, current, slices.Index(items, current), len(items))]
	}
	c.Kind = pick(56, 129, "MISSION", c.Kind, sim.SkirmishKinds)
	level = column(330, 129, "DIFFICULTY", difficulty[level], level, len(difficulty))
	c.Weather = pick(56, 195, "WEATHER", c.Weather, c.WeatherChoices())
	c.Hour = column(330, 195, "START TIME", fmtf("%02d:00", c.Hour), c.Hour, 24)
	c.Objectives = 3 + column(56, 261, "OBJECTIVES", fmtf("%d positions", c.Objectives), c.Objectives-3, 3)
	duration := "No limit"
	if c.Minutes > 0 {
		duration = fmtf("%d minutes", c.Minutes)
	}
	c.Minutes = 15 * column(330, 261, "TIME LIMIT", duration, c.Minutes/15, 7)
	rule(56, 332, 532, 0x655f46)
	code(56, 354, 16, gold, "PLATOON")
	count := choose(330, 345, 258, fmtf("%d / 6", len(c.Vehicles)), len(c.Vehicles)-1, 6) + 1
	for len(c.Vehicles) < count {
		c.Vehicles = append(c.Vehicles, "M4")
	}
	c.Vehicles = c.Vehicles[:count]
	choices := c.VehicleChoices()
	for i := range 6 {
		x, y := 56+274*float64(i%2), 389+40*float64(i/2)
		if i >= count {
			panel(x, y, 258, 34, 0x373c32, 84)
			mid(x+129, y+7, 17, muted, "—")
			continue
		}
		v := c.Vehicles[i]
		c.Vehicles[i] = choices[choose(x, y, 258, fmtf("%d   %s", i+1, vehicleNames[v]), slices.Index(choices, v), len(choices))]
	}
	rule(56, 519, 532, 0x655f46)
	code(56, 535, 16, gold, "SUPPORT")
	code(382, 535, 15, muted, "75 and 105 mm always available")
	enable := func(x float64, name string, value int) int {
		on := min(1, value)
		return choose(x, 562, 170, name+[]string{"  ·  No", "  ·  Yes"}[on], on, 2)
	}
	c.Heavy = enable(56, "155 mm", c.Heavy)
	c.Air = enable(237, "Aircraft", c.Air)
	if !c.Winter {
		c.Naval = enable(418, "380 mm", c.Naval)
	}
	if c.Air > 0 && (w.Night() || w.Visibility() < 300) {
		code(57, 603, 14, gold, "No air support at start · Night or fog")
	}
	if chip(648, 641, 237, 45, "R    Generate new map", false) || rl.IsKeyPressed(rl.KeyR) {
		c.Seed = rand.Uint64()
		changed = true
	}
	if changed {
		if next := sim.NewSkirmish(c, level); next != nil {
			if c.Seed == w.Battle.Skirmish.Seed {
				next.Prioritize(w.Battle.Next())
			}
			w = next
			a.scenario = w
			a.warning = ""
		} else {
			a.warning = "No passable sector"
		}
	}
	skirmishMap(w, a.p.Keys)
	rule(56, 625, 1168, 0x655f46)
	code(211, 656, 15, muted, "ARROWS   Adjust    ENTER   Deploy")
	if chip(56, 641, 129, 45, "Back", false) || rl.IsKeyPressed(rl.KeyEscape) {
		a.scenario = nil
		a.show(skirmishTheater)
		if c.Winter {
			a.cursor = 1
		}
		return
	}
	if chip(900, 641, 324, 45, "Deploy platoon", true) || rl.IsKeyPressed(rl.KeyEnter) {
		a.begin(w)
		a.scenario = nil
		a.saveBattle()
	}
}

func (c *chartView) fitSector(w *sim.World) {
	op := w.Battle.Op()
	low, high := op.Start.Pos(), op.Start.Pos()
	include := func(p sim.Vec) {
		low = sim.V(min(low.X, p.X), min(low.Z, p.Z))
		high = sim.V(max(high.X, p.X), max(high.Z, p.Z))
	}
	include(w.Player().Pos)
	for _, o := range op.Objectives {
		include(o.XY.Pos())
	}
	for _, site := range w.Battle.Logistics.Sites {
		include(site.XY.Pos())
	}
	c.center = low.Add(high).Mul(.5)
	c.size = max((high.X-low.X)/(c.width-68), (high.Z-low.Z)/(c.height-68)) * c.width
}

func siteName(w *sim.World, i int) string {
	p := w.Battle.Op().Objectives[i].XY.Pos()
	if place, ok := w.Atlas().Site(p); ok {
		return place.Name
	}
	return "Sector " + w.Atlas().Sector(p)
}

func skirmishMap(w *sim.World, k bindings) {
	b := w.Battle
	op := b.Op()
	start := op.Start.Pos()
	height := 212 + float64(5-len(op.Objectives))*42
	c := chartView{x: 648, y: 157, width: 576, height: height}
	c.fitSector(w)
	region := "Start   /   " + w.Atlas().Sector(start)
	fit(648, 126, 270, 19, gold, region)
	fit(935, 127, 289, 17, teal, "Any order  ·  Click or press a number")
	c.paper(w.Atlas(), *op, false)
	c.clip()
	var legs []sim.Strip
	for _, o := range op.Objectives {
		legs = append(legs, sim.Strip{A: start, B: o.XY.Pos()})
	}
	c.drawTerrain(w, legs)
	rl.EndScissorMode()
	for _, cx := range []float64{c.x + c.width - 40, c.x + 40} {
		cy := c.y + 54
		if !slices.ContainsFunc(legs, func(leg sim.Strip) bool { return leg.Distance(c.point(cx, cy))*c.width/c.size < 58 }) {
			compassRose(cx, cy)
			break
		}
	}
	x, y := c.project(start)
	dot(x, y, 13, rangeInk)
	mid(x, y-9, 17, ivory, "S")
	used := []marker{{-1, x, y}}
	mx, my := mouse()
	for i, o := range op.Objectives {
		x, y = c.project(o.XY.Pos())
		used = append(used, marker{-1, x, y})
		row := c.y + height + 40 + float64(i)*42
		hover := b.Available(i) && (over(648, row, 576, 41) || math.Hypot(mx-x, my-y) < 16)
		if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) || rl.IsKeyPressed(rl.KeyOne+int32(i)) {
			w.Prioritize(i)
		}
		fg, detail := ivory, teal
		if !b.Available(i) {
			fg, detail = muted, muted
		} else if b.Next() == i {
			panel(648, row, 576, 41, gold, 42)
			fg = gold
		} else if hover {
			panel(648, row, 576, 41, ivory, 25)
		}
		sectorPin(b, i, x, y)
		code(656, row+12, 16, fg, fmtf("%d", i+1))
		fit(680, row+2, 456, 17, fg, siteName(w, i)+"   ·   "+o.Text)
		fit(680, row+21, 462, 15, detail, b.FieldNote(i))
		code(1156, row+12, 14, muted, fmtf("%4.0f m", o.XY.Pos().Sub(start).Len()))
	}
	for i, d := range b.Logistics.Sites {
		site := d.XY.Pos()
		if pins := c.addPin(used, i, site); len(pins) > len(used) {
			used = pins
			m := pins[len(pins)-1]
			x, y = c.project(site)
			line(x, y, m.x, m.y, 2, pencil)
			depotSymbol(m.x, m.y, ivory, rangeInk, d.Kind)
		}
	}
	legend := c.y + height + 11
	depotSymbol(661, legend+9, ivory, rangeInk, sim.VehiclePark)
	txt(682, legend, 16, teal, "Army camp · Manage squad")
	code(930, legend, 15, gold, fmtf("Hold %s for orders", k.name(openWheel)))
	code(1143, legend+1, 14, muted, "FROM S")
}

func sectorPin(b *sim.Battle, i int, x, y float64) {
	if b.Next() == i && b.Available(i) {
		dot(x, y, 18, ink)
		dot(x, y, 17, gold)
	}
	dot(x, y, 14, ivory)
	dot(x, y, 12, objectiveColor(b, i))
	mid(x, y-9, 17, ivory, fmtf("%d", i+1))
}

func (c chartView) skirmishTrace(op sim.Operation) {
	x, y := c.project(op.Start.Pos())
	for _, o := range op.Objectives {
		a, b := c.project(o.XY.Pos())
		line(x, y, a, b, 4, ivory)
		line(x, y, a, b, 2, carmin)
		x, y = a, b
	}
}
