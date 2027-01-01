package main

import (
	"slices"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (a *app) assemblyMenu(readonly bool) {
	b := a.w.Battle
	d := b.Assembly
	e := d.Issue(b.Number)
	rect(-1500, -1200, 4400, 3200, ink)
	code(54, 34, 17, gold, tr("ASSEMBLY POINT")+"    /    "+tr(b.AssemblyName(max(b.Number, b.WinterMission))))
	fit(52, 65, 1170, 35, ivory, b.Op().ID+"   "+tr(b.Op().Title))
	rule(54, 120, 1175, muted)
	n := len(d.Roles)
	fit(54, 139, 620, 19, teal, fmtf("Platoon %d / %d    ·    Minimum %d    ·    Default %d", n, e.Maximum, e.Minimum, len(e.Standard)))
	// Include reserves so an experienced crew can be assigned even when
	// all the crews currently in the platoon have the same training.
	showCrews := slices.ContainsFunc(d.Experience[:], func(xp int) bool { return xp != d.Experience[0] })
	columns, modelWidth := 1, 531.
	if showCrews {
		columns, modelWidth = 2, 274
	}
	countID := 1 + columns*n
	dirty := false
	if !readonly {
		if rl.IsKeyPressed(a.p.Keys[menuDown]) {
			a.moveButton(1, countID+1)
		}
		if rl.IsKeyPressed(a.p.Keys[menuUp]) {
			a.moveButton(-1, countID+1)
		}
	}
	for i, role := range d.Roles {
		y := 177 + float64(i)*41
		name := tr(vehicleNames[role])
		crew := ""
		if showCrews {
			c := d.Crews[i]
			rank := [...]string{"", "Recruit", "Trained", "Veteran"}[d.Experience[c]]
			crew = fmtf("Crew %d · %s", c+1, tr(rank))
		}
		if readonly {
			if d.Lead == i {
				txt(54, y, 18, gold, tr("Host"))
			}
			fit(148, y, modelWidth, 19, ivory, name)
			if showCrews {
				fit(430, y, 249, 18, teal, crew)
			}
			continue
		}
		drive := tr("Drive")
		if d.Lead == i {
			drive = tr("You")
		}
		if chip(54, y, 86, 34, drive, d.Lead == i) && d.Lead != i {
			d.Lead = i
			dirty = true
		}
		id := 1 + columns*i
		if step := a.selector(id, 148, y, modelWidth, name); step != 0 {
			k := slices.Index(e.Choices, role)
			d.Roles[i] = e.Choices[(k+step+len(e.Choices))%len(e.Choices)]
			dirty = true
		}
		if showCrews {
			if step := a.selector(id+1, 430, y, 249, crew); step != 0 {
				next := (d.Crews[i] + step + len(d.Crews)) % len(d.Crews)
				j := slices.Index(d.Crews[:], next)
				d.Crews[i], d.Crews[j] = d.Crews[j], d.Crews[i]
				dirty = true
			}
		}
	}
	txt(715, 139, 21, gold, tr("Victory"))
	y := 175.
	for i, g := range b.Op().Objectives {
		text, color := tr(g.Text), ivory
		if !b.Required(i) {
			text = tr("Optional") + " · " + text
			color = muted
		}
		fit(715, y, 510, 18, color, text)
		y += 24
	}

	paragraph(715, y+8, 508, 16, muted, tr("Defeat")+" · "+report(b.Op().Defeat))
	if b.Field != nil && b.Field.SpareBonus {
		fit(715, 373, 505, 17, teal, tr("Supply convoy delivered · One extra spare per vehicle"))
	}
	hint := sim.FieldHint(b.Number)
	if b.Winter != nil {
		hint = sim.WinterHint(b.WinterMission)
	}
	if hint == "" {
		hint = missionNote(b.Op().ID, 0)
	}
	fit(715, 404, 505, 17, gold, a.p.Keys.prompt(hint))
	if !readonly {
		fit(715, 440, 510, 17, ivory, tr("Choose Drive to start in that vehicle."))
	}
	if showCrews {
		fit(715, 464, 510, 17, teal, tr("Experienced AI crews react faster to threats."))
	}
	present := 0
	for _, p := range a.players() {
		if p.Name == "" {
			continue
		}
		i := present
		present++
		if i >= n {
			fit(715, 493+float64(i-n)*18, 490, 16, gold, tr("Observer")+" · "+p.Name)
		}
	}
	if readonly {
		mid(640, 610, 23, gold, tr("Waiting for the host"))
		return
	}
	if step := a.selector(countID, 54, 553, 225, fmtf("%d vehicles", n)); step != 0 {
		d.Resize(b.Number, n+step)
		a.cursor = 1 + columns*len(d.Roles)
		dirty = dirty || n != len(d.Roles)
	}
	if chip(288, 553, 175, 34, tr("Default"), false) {
		d.Reset(b.Number)
		dirty = true
		a.cursor = 0
	}
	if len(b.History) > 0 && chip(472, 553, 207, 34, tr("Previous layout"), false) {
		a.w.ReuseLayout()
		dirty = true
		a.cursor = 0
	}
	if dirty {
		a.saveBattle()
	}
	err := d.Check(b.Number)
	if err != "" {
		fit(54, 602, 620, 18, red, tr(err))
	} else if b.Number == 2 || b.Number == 7 || b.Number == 36 || b.Number == 40 {
		fit(54, 602, 620, 18, teal, tr("Reinforcements can only join if you leave room in the platoon."))
	} else if b.Number == 11 {
		fit(54, 602, 620, 18, teal, tr("1–3 M3 transports and an armored escort"))
	} else if b.Number == 12 && !slices.Contains(d.Roles, "M3") {
		fit(54, 602, 620, 18, gold, tr("Optional rescue needs an M3"))
	} else if b.Number == 16 && d.CountRole("AVRE") < 4 {
		fit(54, 602, 620, 18, gold, tr("Optional gun objective needs four AVREs"))
	}
	fit(54, 651, 625, 17, muted, a.p.Keys.menuHint(tr("Deploy platoon")))
	if chip(715, 553, 510, 53, tr("Deploy platoon"), a.cursor == 0 && err == "") || rl.IsKeyPressed(a.p.Keys[menuConfirm]) {
		if next := a.w.DeployDraft(); next != nil {
			a.begin(next)
			a.saveBattle()
			return
		}
	}
	if chip(715, 620, 510, 44, tr("Main menu"), false) || rl.IsKeyPressed(rl.KeyEscape) {
		a.saveBattle()
		a.show(home)
	}
}
