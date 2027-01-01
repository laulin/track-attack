package main

import (
	"image"
	"math"
	"strings"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Checkpoints can be half an hour into a weather front. Reconstruct the
// opening once per selection rather than integrating the wind each frame.
func (a *app) missionOpening(atlas *sim.Atlas, n, entry int) sim.MissionOpening {
	if a.opening.Operation != &atlas.Missions[n-1] || a.opening.Entry != entry {
		a.opening = atlas.Opening(n, entry)
	}
	return a.opening
}

func openingWeather(m sim.MissionOpening) string {
	w := m.Weather
	switch {
	case w.Blizzard >= .5:
		return sim.Blizzard
	case w.Snow > 0:
		return sim.Snow
	case w.Storm >= .5:
		return sim.Storm
	case w.Rain > .05:
		return sim.Rain
	// Tractable opens under a smoke screen, even on a clear day.
	case w.Fog >= .4 || m.Visibility <= 150 && m.Operation.ID != "M38":
		return sim.Fog
	case w.Cloud >= .7:
		return "Overcast"
	case w.Cloud >= .35:
		return "Cloudy"
	}
	return sim.Clear
}

func openingLine(m sim.MissionOpening) string {
	date := dateLabel(m.Operation.Date)
	minutes := int(m.Hour*60+1e-8) % 1440
	return fmtf("%s    /    %02d:%02d    /    %s", date, minutes/60, minutes%60, tr(openingWeather(m)))
}

func showWinterGoals(m sim.MissionOpening) bool {
	return strings.HasPrefix(m.Operation.ID, "A") && len(m.Operation.Objectives) > 1
}
func ordersChart(m sim.MissionOpening) chartView {
	const width, height = 490., 355.
	d := m.Target.Sub(m.Start)
	span := max(math.Abs(d.X), math.Abs(d.Z)*width/height)
	c := chartView{center: m.Start.Add(m.Target).Mul(.5), size: max(1600, span*1.55), x: 720, y: 180, width: width, height: height}
	if strings.HasPrefix(m.Operation.ID, "T") || showWinterGoals(m) {
		c.size = max(950, span*1.55)
		c.includeGoals(m.Operation)
	}
	return c
}

// Keep names inside the briefing map and clear of both deployment pins.
func (c chartView) orderPlace(x, y float64, name string, occupied []image.Rectangle) []image.Rectangle {
	if x < c.x || x > c.x+c.width {
		return occupied
	}
	width := float64(rl.MeasureTextEx(title, name, 14, 0).X)
	for _, pos := range [][2]float64{{x + 16, y - 8}, {x - 16 - width, y - 8}, {x - width/2, y - 31}, {x - width/2, y + 16}} {
		left, top := pos[0], pos[1]
		if left < c.x+3 || left+width > c.x+c.width-3 || top < c.y+2 || top+16 > c.y+c.height {
			continue
		}
		box := image.Rect(int(left)-3, int(top)-1, int(left+width)+3, int(top)+17)
		clear := true
		for _, other := range occupied {
			if box.Overlaps(other) {
				clear = false
				break
			}
		}
		if clear {
			panel(left-2, top, width+4, 16, 0xe5d6ab, 194)
			txt(left, top, 14, ink, name)
			return append(occupied, box)
		}
	}
	return occupied
}

func drawOrdersMap(atlas *sim.Atlas, m sim.MissionOpening) {
	c := ordersChart(m)
	c.paper(atlas, *m.Operation, false, m.Start, m.Target)
	if !atlas.Generated && m.Operation.ID[0] != 'T' {
		controlLegend(c.x, c.y, c.width, *m.Operation)
	}
	const blue = 0x286382
	x, y := c.project(m.Start)
	tx, ty := c.project(m.Target)
	dot(x, y, 9, ivory)
	dot(x, y, 7, blue)
	if strings.HasPrefix(m.Operation.ID, "T") || showWinterGoals(m) {
		for i, goal := range m.Operation.Objectives {
			if i == m.First || goal.XY.Pos() == m.Target || goal.XY.Pos() == m.Start {
				continue
			}
			gx, gy := c.project(goal.XY.Pos())
			color := carmin
			if !m.Required[i] {
				color = sepia
			}
			dot(gx, gy, 11, ivory)
			dot(gx, gy, 9, color)
			mid(gx, gy-8, 16, ivory, fmtf("%d", i+1))
		}
	}
	dot(tx, ty, 12, ivory)
	dot(tx, ty, 10, carmin)
	mid(tx, ty-8, 16, ivory, fmtf("%d", m.First+1))
	y = c.y + c.height + 23
	dot(c.x+7, y, 7, blue)
	txt(c.x+23, y-10, 18, muted, tr("Start"))
	dot(c.x+125, y, 7, carmin)
	txt(c.x+141, y-10, 18, muted, fmtf("Objective %d", m.First+1))
	code(c.x+399, y-10, 18, ivory, distanceLabel(m.Target.Sub(m.Start)))
}

func drawOrdersText(m sim.MissionOpening, k bindings, hint string) float64 {
	op := m.Operation
	y := 180.
	for _, required := range []bool{true, false} {
		heading, size, gap, color := tr("Victory"), 22., 32., ivory
		if !required {
			heading, size, gap, color = tr("Optional"), 18, 24, muted
		}
		if required && len(op.Objectives)-m.First <= 3 {
			size, gap = 23, 42
		}
		first := true
		for i, goal := range op.Objectives {
			if i < m.First || m.Required[i] != required {
				continue
			}
			if first {
				txt(58, y, 20, gold, heading)
				y += 28
				first = false
			}
			code(59, y+1, size-1, color, fmtf("%d.", i+1))
			fit(93, y, 595, size, color, tr(goal.Text))
			y += gap
		}
		if !first {
			y += 9
		}
	}
	if y < 365 {
		y += 14
	}
	y = paragraph(59, y+4, 630, 19, teal, k.prompt(hint))
	txt(59, y+14, 19, gold, tr("Defeat"))
	return paragraph(141, y+14, 548, 18, ivory, report(m.Defeat))
}

func (a *app) missionOrders(esc bool) {
	atlas := a.missionAtlas()
	m := a.opening
	if a.mode == sim.Training {
		atlas = a.scenario.Atlas()
	} else {
		if a.mode == sim.Campaign || atlas.Winter {
			if a.opening.Operation == nil || a.opening.Operation.ID != atlas.Missions[a.op-1].ID || a.opening.Operation == &atlas.Missions[a.op-1] {
				a.opening = atlas.FieldOpening(a.op)
			}
			m = a.opening
		} else {
			m = a.missionOpening(atlas, a.op, a.entry)
		}
	}
	op := m.Operation
	fit(56, 31, 1154, 41, ivory, op.ID+"   "+tr(op.Title))
	code(59, 88, 19, gold, openingLine(m))
	allies := op.Allies
	if a.linked && a.mode == sim.Campaign {
		allies = a.w.NextDeployment()
	}
	fit(59, 123, 1150, 21, teal, report(allies))
	rule(59, 158, 1150, muted)
	hint := missionNote(op.ID, m.Entry)
	if a.mode == sim.Campaign && sim.FieldHint(a.op) != "" {
		hint = sim.FieldHint(a.op)
	}
	if atlas.Winter && a.mode != sim.Training {
		hint = sim.WinterHint(a.op)
	}
	drawOrdersText(m, a.p.Keys, hint)
	drawOrdersMap(atlas, m)
	if a.linked && atlas.Winter {
		fit(720, 630, 490, 18, gold, report(a.w.Battle.WinterHandover()))
	}
	if a.mode == sim.Training {
		k := a.p.Keys
		u := a.scenario.Player()
		fit(720, 608, 490, 18, teal, fmtf("%s / %s   Drive     %s / %s   Steer     %s   Map", k.name(forward), k.name(reverse), k.name(left), k.name(right), k.name(openMap)))
		controls := fmtf("Right-click   Tank sight     %s   Ammo / Coax     %s   Fire", k.name(cycleAmmo), k.name(fire))
		switch {
		case u.PrimaryMG():
			controls = fmtf("%s   Switch station     %s   Fire     %s   Reload belt", k.name(changePost), k.name(fire), k.name(reloadMG))
		case u.Role == "M21":
			controls = fmtf("Map    %s + left-click   Area fire     %s + %s   HE / Smoke", k.name(areaKey), k.name(areaKey), k.name(formationKey))
		case u.IsJeep():
			controls = fmtf("%s   Binoculars     Wheel   Zoom     %s   Switch station", k.name(binoculars), k.name(changePost))
		}
		fit(720, 641, 490, 18, teal, controls)
	}

	chooseTravel := a.linked && a.w.CanContinueCampaign() && !a.w.ReadyForDebrief()
	standalone := !a.linked && (a.mode == sim.Single || a.mode == sim.Sequence)
	items := []string{tr("Deploy platoon")}
	if a.mode == sim.Campaign || a.mode == sim.Ardennes || a.mode == sim.ArdennesSingle {
		items[0] = tr("Prepare platoon")
	}
	if chooseTravel {
		items[0] = tr("Choose how to travel")
	}
	if standalone {
		items = append(items, tr("Start  /  ")+tr(sim.Entries(a.op)[a.entry].Name))
		// Offer a sequence only where another mission in this phase exists.
		end := a.op
		for end < len(atlas.Missions) && atlas.Missions[end].Phase == op.Phase {
			end++
		}
		if end > a.op {
			on := a.mode == sim.Sequence
			label := tr("Off")
			if on {
				label = tr("On")
			}
			if chip(720, 659, 490, 39, fmtf("Continue through M%02d    /    %s", end, label), on) || rl.IsKeyPressed(a.p.Keys[menuSequence]) {
				a.mode = sim.Sequence
				if on {
					a.mode = sim.Single
				}
			}
		}
	} else if !a.linked && (a.mode == sim.Ardennes && a.hasArdennes || a.mode == sim.Campaign && a.hasCampaign) {
		warning := "Opening preparation replaces the Ardennes campaign save."
		if a.mode == sim.Campaign {
			warning = "Opening preparation replaces the Normandy campaign save."
		}
		fit(720, 630, 490, 18, gold, tr(warning))
	}
	items = append(items, tr("Difficulty  /  ")+tr(difficulty[a.p.Difficulty]), tr("Back"))
	gap := 55.
	if standalone {
		gap = 47
	}
	id := a.buttons(59, 518, 547, gap, items)
	switch {
	case esc || id == len(items)-1:
		if a.mode == sim.Training {
			a.scenario = nil
			a.show(training)
			a.cursor = a.op - 1
		} else if a.linked {
			a.show(debrief)
		} else if a.mode == sim.Campaign {
			a.show(newRun)
			a.cursor = a.op - 1
		} else {
			a.show(operations)
		}
	case id == 0:
		if chooseTravel {
			a.show(travel)
			return
		}
		switch {
		case a.mode == sim.Campaign:
			if a.linked {
				a.w.Difficulty = a.p.Difficulty
				a.continueCampaign()
				return
			}
			a.begin(sim.Prepare(a.op, a.p.Difficulty, nil))
		case a.linked:
			a.w.Difficulty = a.p.Difficulty
			a.begin(a.w.Advance())
		case a.mode == sim.Training:
			a.scenario.Difficulty = a.p.Difficulty
			a.begin(a.scenario)
			a.scenario = nil
		case a.mode == sim.ArdennesSingle || a.mode == sim.Ardennes:
			a.begin(sim.PrepareArdennes(a.op, a.p.Difficulty, a.mode, nil))
		default:
			a.begin(sim.Deploy(a.op, a.p.Difficulty, a.mode, a.entry, nil))
		}
		a.saveBattle()
	case id == len(items)-2:
		a.p.Difficulty = (a.p.Difficulty + 1) % len(difficulty)
		a.save()
		if a.linked {
			a.w.Difficulty = a.p.Difficulty
		}
	case id == 1:
		a.entry = (a.entry + 1) % len(sim.Entries(a.op))
	}
}
