package main

import (
	"slices"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (a *app) assemblyMenu(readonly bool) {
	b := a.w.Battle
	d := b.Assembly
	e := sim.Issue(b.Number)
	rect(-1500, -1200, 4400, 3200, ink)
	code(54, 34, 17, gold, tr("ASSEMBLY POINT")+"    /    "+tr(sim.AssemblySite(b.Number).Name))
	fit(52, 65, 1170, 35, ivory, b.Op().ID+"   "+tr(b.Op().Title))
	rule(54, 120, 1175, muted)
	n := len(d.Roles)
	fit(54, 139, 620, 19, teal, fmtf("Platoon %d / %d    ·    Minimum %d    ·    Recommended %d", n, e.Maximum, e.Minimum, len(e.Standard)))
	dirty := false
	if !readonly {
		if rl.IsKeyPressed(a.p.Keys[menuDown]) {
			a.moveButton(1, 2*n+2)
		}
		if rl.IsKeyPressed(a.p.Keys[menuUp]) {
			a.moveButton(-1, 2*n+2)
		}
	}
	for i, role := range d.Roles {
		y := 177 + float64(i)*41
		c := d.Crews[i]
		rank := []string{"", "Recruit", "Trained", "Veteran"}[d.Experience[c]]
		crew := fmtf("Crew %d · %s", c+1, tr(rank))
		name := report(sim.VehicleName(role))
		if readonly {
			fit(54, y, 330, 19, ivory, fmtf("#%d", i+1)+"   "+name)
			fit(401, y, 210, 18, teal, crew)
			continue
		}
		if chip(54, y, 55, 34, fmtf("#%d", i+1), d.Lead == i) {
			d.Lead = i
			dirty = true
		}
		if step := a.selector(1+i*2, 117, y, 292, name); step != 0 {
			k := slices.Index(e.Choices, role)
			d.Roles[i] = e.Choices[(k+step+len(e.Choices))%len(e.Choices)]
			dirty = true
		}
		if step := a.selector(2+i*2, 417, y, 215, crew); step != 0 {
			next := (c + step + 9) % 9
			j := slices.Index(d.Crews[:], next)
			d.Crews[i], d.Crews[j] = d.Crews[j], d.Crews[i]
			dirty = true
		}
		if i > 0 && chip(640, y, 39, 34, tr("Up"), false) {
			d.Roles[i-1], d.Roles[i] = d.Roles[i], d.Roles[i-1]
			d.Crews[i-1], d.Crews[i] = d.Crews[i], d.Crews[i-1]
			if d.Lead == i {
				d.Lead--
			} else if d.Lead == i-1 {
				d.Lead++
			}
			dirty = true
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
	if hint == "" {
		hint = missionNote(b.Op().ID, 0)
	}
	fit(715, 404, 505, 17, gold, a.p.Keys.prompt(hint))
	if !readonly {
		fit(715, 440, 510, 17, ivory, tr("Select a number to drive that vehicle. Arrows swap models and crews."))
	} else {
		fit(715, 440, 510, 17, ivory, fmtf("Host vehicle #%d", d.Lead+1))
	}
	present := 0
	for _, p := range a.players() {
		if p.Name == "" {
			continue
		}
		i := present
		present++
		if i >= n {
			fit(715, 468+float64(i)*18, 490, 16, gold, tr("Observer")+" · "+p.Name)
		}
	}
	if readonly {
		mid(640, 610, 23, gold, tr("Waiting for the host"))
		return
	}
	if step := a.selector(2*n+1, 54, 553, 225, fmtf("%d vehicles", n)); step != 0 {
		if step < 0 && n > e.Minimum {
			d.Roles = d.Roles[:n-1]
			d.Lead = min(n-2, d.Lead)
		} else if step > 0 && n < e.Maximum {
			role := e.Standard[n%len(e.Standard)]
			if b.Number == 11 && role == "M3" && countRole(d.Roles, "M3") >= 3 {
				role = "M4"
			}
			d.Roles = append(d.Roles, role)
		}
		a.cursor = 2*len(d.Roles) + 1
		dirty = true
	}
	if chip(288, 553, 175, 34, tr("Recommended"), false) {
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
	} else if b.Number == 11 {
		fit(54, 602, 620, 18, teal, tr("1–3 M3 transports and an armored escort"))
	} else if b.Number == 12 && !slices.Contains(d.Roles, "M3") {
		fit(54, 602, 620, 18, gold, tr("Optional rescue needs an M3"))
	} else if b.Number == 16 && countRole(d.Roles, "AVRE") < 4 {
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
func countRole(roles []string, r string) int {
	count := 0
	for _, s := range roles {
		if s == r {
			count++
		}
	}
	return count
}
