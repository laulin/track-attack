package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"image"
	"math"
	"slices"
	"strings"
	"trackattack/src/sim"
)

type chartView struct {
	center                    sim.Vec
	size, x, y, width, height float64
}

func (c *chartView) focus(w *sim.World) {
	a, b := w.Player().Pos, w.Flag
	*c = chartView{center: a.Add(b).Mul(.5), size: max(950, a.Sub(b).Len()*1.75), x: mapLeft, y: 72, width: mapSize, height: 544}
	if w.Battle.Mode == sim.Training || w.Battle.Winter != nil {
		c.includeGoals(w.Battle.Op())
	}
	if w.Battle.Plan != nil {
		c.fitSector(w)
	}
}

// Include every destination when the player can choose the order.
func (c *chartView) includeGoals(op *sim.Operation) {
	for _, goal := range op.Objectives {
		d := goal.XY.Pos().Sub(c.center)
		c.size = max(c.size, 2.25*math.Abs(d.X), 2.25*math.Abs(d.Z)*c.width/c.height)
	}
}

func (c chartView) project(v sim.Vec) (float64, float64) {
	d := v.Sub(c.center).Mul(c.width / c.size)
	return c.x + c.width/2 + d.X, c.y + c.height/2 + d.Z
}
func (c chartView) point(x, y float64) sim.Vec {
	return c.center.Add(sim.V(x-c.x-c.width/2, y-c.y-c.height/2).Mul(c.size / c.width))
}

// Keep the objective pin legible at theatre scale. Never enlarge a perimeter
// to make it fit around the pin, since that would misrepresent its reach.
func (c chartView) perimeter(area sim.ObjectiveArea, color int, width float64) {
	if area.Radius == 0 {
		return
	}
	x, y := c.project(area.Center)
	for _, radius := range []float64{area.Radius, area.Outer} {
		r := radius * c.width / c.size
		if r < 11 || x+r < c.x || x-r > c.x+c.width || y+r < c.y || y-r > c.y+c.height {
			continue
		}
		// Broken lines distinguish an objective from a tank's sight range.
		n := math.Max(10, math.Round(2*math.Pi*r/12))
		step := 2 * math.Pi / n
		for i := range int(n) {
			a, b := float64(i)*step, (float64(i)+.68)*step
			sa, ca := math.Sincos(a)
			sb, cb := math.Sincos(b)
			line(x+r*ca, y+r*sa, x+r*cb, y+r*sb, width, color)
		}
	}
}

func (c *chartView) focusObjective(target sim.Vec, area sim.ObjectiveArea) {
	c.center, c.size = target, 850
	if area.Radius > 0 {
		// A bypass or a bridge may have a different centre from the order.
		r := max(area.Radius, area.Outer)
		d := target.Sub(area.Center)
		c.center = area.Center.Add(d.Unit().Mul(max(0, d.Len()-r) / 2))
		c.size = max(c.size, 3.2*max(r, (r+d.Len())/2))
	}
}

func (c chartView) clip() {
	a := xy(c.x, c.y)
	rl.BeginScissorMode(int32(a.X), int32(a.Y), int32(c.width*float64(scale)), int32(c.height*float64(scale)))
}
func (c chartView) paper(atlas *sim.Atlas, op sim.Operation, onFolio bool, pins ...sim.Vec) {
	c.controlPaper(atlas, op, nil, onFolio, pins...)
}
func (c chartView) controlPaper(atlas *sim.Atlas, op sim.Operation, battle *sim.Battle, onFolio bool, pins ...sim.Vec) {
	c.clip()
	defer rl.EndScissorMode()
	t := atlas.Territory(op, battle)
	lo, hi := atlas.Bounds()
	x, y := c.project(lo)
	s := c.width / c.size
	sea, opacity := 0x809aa1, uint8(255)
	if atlas.Generated || atlas.Winter {
		// The hatched area is outside the playable field, not a coastline.
		rect(c.x, c.y, c.width, c.height, 0x948c6f)
		for d := -c.height; d < c.width; d += 11 {
			line(c.x+d, c.y, c.x+d+c.height, c.y+c.height, 1, 0x857e61)
		}
		right, bottom := c.project(hi)
		cut := chartView{x: max(x, c.x), y: max(y, c.y)}
		cut.width = min(c.x+c.width, right) - cut.x
		cut.height = min(c.y+c.height, bottom) - cut.y
		if cut.width <= 0 || cut.height <= 0 {
			return
		}
		rl.EndScissorMode()
		cut.clip()
		rect(x, y, right-x, bottom-y, 0xccc6a1)
		if onFolio {
			mapWash(c.x, c.y, c.width, c.height)
		}
	} else if onFolio {
		sea, opacity = 0x477786, 180
		mapWash(c.x, c.y, c.width, c.height)
		// Tint only the margins outside the theatre, leaving the paper exposed.
		right, bottom := c.project(hi)
		for _, edge := range [][4]float64{
			{c.x, c.y, x - c.x, c.height}, {right, c.y, c.x + c.width - right, c.height},
			{x, c.y, right - x, y - c.y}, {x, bottom, right - x, c.y + c.height - bottom},
		} {
			if edge[2] > 0 && edge[3] > 0 {
				panel(edge[0], edge[1], edge[2], edge[3], sea, opacity)
			}
		}
	} else {
		rect(c.x, c.y, c.width, c.height, sea)
		rect(x, y, (hi.X-lo.X)*s, (hi.Z-lo.Z)*s, 0xccc6a1)
	}
	if atlas.Generated || atlas.Winter {
		// Draw patches in reverse order to match the first matching zone
		// used by the simulation. The polygons are radial around their centre.
		for i := len(atlas.Zones) - 1; i >= 0; i-- {
			z := atlas.Zones[i]
			color := 0xc2b887
			switch z.Type {
			case "forest":
				color = 0x637b48
			case "bocage":
				color = 0x94a166
			case "plain":
				color = 0xd4bf7d
			}
			var center sim.Vec
			for _, p := range z.Polygon {
				center = center.Add(p.Pos())
			}
			cx, cy := c.project(center.Mul(1 / float64(len(z.Polygon))))
			tint := rgb(color)
			tint.A = 95
			for j, p := range z.Polygon {
				ax, ay := c.project(p.Pos())
				bx, by := c.project(z.Polygon[(j+1)%len(z.Polygon)].Pos())
				rl.DrawTriangle(xy(cx, cy), xy(bx, by), xy(ax, ay), tint)
			}
		}
	}
	c.territory(t, atlas)
	for layer, list := range [][]sim.Strip{atlas.Water, atlas.Roads} {
		for _, r := range list {
			a, b := c.project(r.A)
			d, e := c.project(r.B)
			if max(a, d) < c.x || min(a, d) > c.x+c.width || max(b, e) < c.y || min(b, e) > c.y+c.height {
				continue
			}
			col, width := 0x477786, max(1, r.Width*s)
			if layer == 1 {
				switch {
				case r.Width >= 7:
					col, width = 0x954d31, max(1.8, width)
				case r.Width >= 6:
					col, width = 0xa2663d, max(1.4, width)
				case r.Width >= 5:
					col = 0x907049
				case c.size > 8500:
					continue // Hide town lanes at theatre scale.
				default:
					col = 0xa4885d
				}
			}
			line(a, b, d, e, width, col)
		}
	}
	// Draw the sea by scan line so the same shoreline works at every zoom.
	for j := 0.; !atlas.Generated && !atlas.Winter && j < c.height; j += 2 {
		p := c.point(c.x, c.y+j)
		if p.Z < 0 || p.Z > 30000 {
			continue
		}
		var cuts []float64
		for i := 1; i < len(sim.Shore); i++ {
			a, b := sim.Shore[i-1], sim.Shore[i]
			if (a.Z > p.Z) == (b.Z > p.Z) {
				continue
			}
			cuts = append(cuts, a.X+(p.Z-a.Z)*(b.X-a.X)/(b.Z-a.Z))
		}
		if len(cuts)%2 == 1 {
			cuts = append(cuts, 0)
		}
		for k := 1; k < len(cuts); k++ {
			for l := k; l > 0 && cuts[l-1] > cuts[l]; l-- {
				cuts[l], cuts[l-1] = cuts[l-1], cuts[l]
			}
		}
		for k := 0; k < len(cuts); k += 2 {
			panel(x+cuts[k]*s, c.y+j, (cuts[k+1]-cuts[k])*s, 2, sea, opacity)
		}
	}
	grid := 3000.
	if atlas.Winter {
		grid = 2000
	}
	if atlas.Generated {
		grid = 500
	}
	for d := 0.; d <= hi.X-lo.X; d += grid {
		line(x+d*s, y, x+d*s, y+(hi.Z-lo.Z)*s, .7, 0x817e64)
	}
	for d := 0.; d <= hi.Z-lo.Z; d += grid {
		line(x, y+d*s, x+(hi.X-lo.X)*s, y+d*s, .7, 0x817e64)
	}
	f := sim.FrontFor(op)
	if atlas.Winter && !atlas.Generated {
		f = &atlas.Fronts[[]int{0, 0, 1, 1, 2, 2}[op.Phase]]
	}
	if f != nil {
		for i := 1; i < len(f.Line); i++ {
			a, b := c.project(f.Line[i-1].Pos())
			d, e := c.project(f.Line[i].Pos())
			line(a, b, d, e, 2, 0xa54a3b)
		}
	}
	var occupied []image.Rectangle
	if t != nil && !hideControl && c.size >= 4500 {
		for _, label := range t.Labels {
			px, py := c.project(label.Pos)
			if t.At(label.Pos) != 'A' || px < c.x+35 || px > c.x+c.width-35 || py < c.y+52 || py > c.y+c.height-10 {
				continue
			}
			box := image.Rect(int(px)-34, int(py)-27, int(px)+34, int(py)-7)
			if slices.ContainsFunc(occupied, func(r image.Rectangle) bool { return r.Overlaps(box) }) {
				continue
			}
			occupied = append(occupied, box)
			panel(px-32, py-26, 64, 17, 0x214a73, 220)
			mid(px, py-25, 14, ivory, tr(label.Force))
		}
	}
	for _, pin := range pins {
		x, y := c.project(pin)
		occupied = append(occupied, image.Rect(int(x)-12, int(y)-12, int(x)+12, int(y)+12))
	}
	for _, l := range atlas.Locations {
		a, b := c.project(l.Pos())
		if a < c.x-80 || a > c.x+c.width || b < c.y || b > c.y+c.height {
			continue
		}
		city := l.Type == "GV" || l.Type == "VM"
		if !city && c.size > 11500 {
			continue
		}
		color := sepia
		side := atlas.Control(l, op.Phase)
		if t != nil && !atlas.Winter {
			side = t.At(l.Pos())
		}
		switch side {
		case 'A':
			color = 0x286382
		case 'D':
			color = carmin
		case 'C':
			color = 0xbf7a20
		}
		dot(a, b, 3, color)
		if op.ID == "SKM" && !onFolio {
			continue
		}
		if atlas.Generated {
			if c.size < 5200 && a > c.x && a < c.x+c.width {
				width := float64(rl.MeasureTextEx(title, tr(l.Name), 14, 0).X)
				x := a + 21
				if x+width > c.x+c.width {
					x = a - width - 21
				}
				panel(x-3, b-10, width+6, 17, 0xe5d6ab, 194)
				txt(x, b-9, 14, ink, tr(l.Name))
			}
		} else if c.size < 5200 || l.Type == "GV" || city && c.size < 22000 {
			if len(pins) > 0 {
				occupied = c.orderPlace(a, b, tr(l.Name), occupied)
				continue
			}
			left := a + 6
			for _, order := range op.Objectives {
				ox, oy := c.project(order.XY.Pos())
				if math.Hypot(ox-a, oy-b) < 18 {
					left = max(left, ox+19)
				}
			}
			txt(left, b-9, 14, ink, tr(l.Name))
		}
	}
}
func (g *game) specialControls(k bindings) {
	w := g.w
	b := w.Battle
	if w.WinterAction() && rl.IsKeyPressed(k[winterOrder]) {
		if g.guest != nil {
			g.extra.WinterOrder = true
		} else {
			w.IssueWinterOrder()
		}
	}
	if b.Number == 28 && w.CanTransfer() && rl.IsKeyPressed(k[driveRoncey]) {
		g.formation(sim.DriveToRoncey, w.Flag, false)
	}
	if g.guest == nil && (g.host == nil || !g.host.Shared()) && rl.IsKeyPressed(k[timeSpeed]) {
		b.Fast = w.TimeScale() * 2
		if b.Fast > 16 {
			b.Fast = 1
		}
	}
	if !g.tactical && rl.IsKeyPressed(k[cycleAmmo]) {
		g.cycleWeapon()
	}
	if rl.IsKeyPressed(k[toggleFlail]) && w.Player().Role == "CRAB" {
		if g.guest != nil {
			g.extra.Flail = true
		} else {
			b.Flail = !b.Flail
		}
	}
}

// The rendezvous gets its own pin so optional objectives stay at their real sites.
func mapObjective(w *sim.World, i int) sim.Vec {
	b := w.Battle
	if !b.Done[i] && (b.Number == 12 && i == 3 || b.Number == 11 && (i == 0 || i == 2 && b.Done[0])) && b.Field != nil {
		return w.Perimeter(i).Center
	}
	if !b.Liaison && i == b.Next() {
		return w.Target()
	}
	return b.Op().Objectives[i].XY.Pos()
}

func (c chartView) drawWrecks(w *sim.World) string {
	radius := max(3., min(9., 6500/c.size))
	mx, my := mouse()
	nearest := math.Inf(1)
	label := ""
	draw := func(v sim.Wreck) {
		r := radius
		if v.MapOnly {
			r = max(3, r*.65)
		}
		x, y := c.project(v.Vec)
		if x < c.x-r || x > c.x+c.width+r || y < c.y-r || y > c.y+c.height+r {
			return
		}
		color := ivory
		if v.Label == "" {
			color = muted // Earlier saves have no record of the side.
		} else if v.Enemy {
			color = red
		}
		dot(x, y, r, ink)
		d := r * .55
		line(x-d, y-d, x+d, y+d, max(1.3, r*.3), color)
		line(x-d, y+d, x+d, y-d, max(1.3, r*.3), color)
		if distance := math.Hypot(mx-x, my-y); distance <= r+2 && distance <= nearest {
			nearest = distance
			label = tr("Wreck")
			if v.Label != "" {
				label = tr(v.Label) + tr("  ·  KNOCKED OUT")
			}
		}
	}
	for _, past := range w.Battle.History {
		if past.Day <= w.Battle.Day {
			for _, v := range past.Wrecks {
				draw(v)
			}
		}
	}
	for v := range w.BattleWrecks {
		draw(v)
	}
	return label
}

func (c chartView) drawBridges(w *sim.World, id sim.TileID) {
	s := c.width / c.size
	roads, water := w.Atlas().Strips(id)
	if len(water) == 0 {
		return
	}
	for _, road := range roads {
		for span := range road.Sections(id) {
			if !span.SpansWater(water) {
				continue
			}
			ax, ay := c.project(span.A)
			bx, by := c.project(span.B)
			width := max(1.5, span.Width*s)
			if w.ClosedCrossing(span.A.Add(span.B).Mul(.5), 0) {
				line(ax, ay, bx, by, width+2, carmin)
				continue
			}
			line(ax, ay, bx, by, width+2, ink)
			line(ax, ay, bx, by, width, 0xe7d3a9)
		}
	}
}

// A wide briefing map only needs the scenery along the marked roads.
// Keep its tiles in the same bounded cache as the tactical map.
func (c chartView) drawTerrain(w *sim.World, corridor []sim.Strip) {
	s := c.width / c.size
	a := sim.TileAt(c.point(c.x, c.y))
	d := sim.TileAt(c.point(c.x+c.width, c.y+c.height))
	for x := max(0, a.X); x <= min(167, d.X); x++ {
		for z := max(0, a.Z); z <= min(119, d.Z); z++ {
			id := sim.TileID{X: x, Z: z}
			if !w.Atlas().Inside(id.Center()) {
				continue
			}
			if len(corridor) > 0 && !slices.ContainsFunc(corridor, func(lane sim.Strip) bool { return lane.Distance(id.Center()) < 550 }) {
				continue
			}
			c.drawBridges(w, id)
			t := w.Tile(id)
			for _, o := range t.Objects {
				x, y := c.project(o.Vec)
				col := 0x845d49
				if o.Kind == sim.Tree || o.Kind == sim.Hedge {
					if o.HP == 0 {
						continue
					}
					col = 0x5d713d
				} else if o.HP == 0 {
					col = 0xafa582
				}
				dx, dy := max(.5, o.W*s/2), max(.5, o.D*s/2)
				axis := o.Axis
				if axis == (sim.Vec{}) {
					axis = sim.V(1, 0)
				}
				if axis.X == 1 {
					rect(x-dx, y-dy, 2*dx, 2*dy, col)
				} else {
					center := xy(x, y)
					w, h := float32(dx)*scale, float32(dy)*scale
					rl.DrawRectanglePro(rl.NewRectangle(center.X, center.Y, 2*w, 2*h), rl.NewVector2(w, h), float32(math.Atan2(axis.Z, axis.X)*180/math.Pi), rgb(col))
				}
				if o.HP == 0 {
					for _, side := range sides {
						u, v := axis.X*dx-side*axis.Z*dy, axis.Z*dx+side*axis.X*dy
						line(x-u, y-v, x+u, y+v, 1, sepia)
					}
				}
			}
		}
	}
}

func (g *game) drawChart(k bindings) {
	w, c := g.w, &g.chart
	g.sc.marks = markPlayers(w, g.players())
	b := w.Battle
	op := b.Op()
	drawFolio()
	date := dateLabel(op.Date)
	fit(c.x, 44, 265, 16, pencil, fmtf("%s   /   %s   /   %s", op.ID, w.Atlas().Sector(w.Player().Pos), date))
	code(512, 44, 15, sepia, fmtf("TIME %02d:%02d  ×%d", w.Tick/3600, w.Tick/60%60, w.TimeScale()))
	c.controlPaper(w.Atlas(), *op, b, true)
	if !w.Atlas().Generated && b.Mode != sim.Training {
		if chip(347, 37, 148, 30, tr("Territory"), !hideControl) {
			hideControl = !hideControl
		}
	}
	c.clip()
	s := c.width / c.size
	if c.size < 2600 {
		c.drawTerrain(w, nil)
	}
	if b.Skirmish != nil && b.Plan == nil {
		c.skirmishTrace(*op)
	}
	compassRose(c.x+c.width-40, c.y+52)
	if c.size < 2200 {
		for _, o := range w.Objects {
			if o.HP == 0 {
				continue
			}
			col, thickness := sepia, 1.4
			switch o.Kind {
			case sim.BarbedWire:
			case sim.DragonTeeth, sim.Hedgehog:
				col, thickness = ink, 3
			default:
				continue
			}
			half := o.Axis.Mul(o.W / 2)
			x, y := c.project(o.Vec.Sub(half))
			a, d := c.project(o.Vec.Add(half))
			line(x, y, a, d, thickness, col)
		}
	}
	for _, p := range b.Mines {
		x, y := c.project(p)
		dot(x, y, 4, carmin)
	}
	for _, r := range b.History {
		if r.Day > b.Day {
			continue
		}
		for i, done := range r.Achieved {
			if done {
				x, y := c.project(w.Atlas().Missions[r.Number-1].Objectives[i].XY.Pos())
				dot(x, y, 3, rangeInk)
			}
		}
	}
	// The same rows serve for drawing, highlighting and centring an order.
	crewY := 464 - 32*float64((b.Count+2)/3)
	defense, defending := w.Defense()
	orderBottom := crewY - 12
	if defending {
		orderBottom = crewY - 48
	}
	rowHeight := min(43., (orderBottom-154)/float64(len(op.Objectives)))
	rowY := func(i int) float64 { return 154 + float64(i)*rowHeight }
	hovered := func(i int) bool { return !g.depot.open && over(sheetX, rowY(i), sheetW, rowHeight-1) }
	perimeterHint := ""
	next := b.Next()
	for i := range op.Objectives {
		x, y := c.project(mapObjective(w, i))
		col := objectiveColor(b, i)
		hover := hovered(i)
		area := w.Perimeter(i)
		width := 1.4
		if i == next && !b.Done[i] {
			width = 2.3
		}
		if hover {
			width = 3
			ring(x, y, 15, 2, ink)
			if area.Radius > 0 {
				perimeterHint = fmtf("%s  %.0f m", tr(area.Label), area.Radius)
				if area.Outer > 0 {
					perimeterHint += fmtf("   ·   %s  %.0f m", tr(area.OuterLabel), area.Outer)
				}
			}
		}
		c.perimeter(area, col, width)
		if defending && defense.Objective == i {
			if defense.State != sim.SecurePosition {
				if area.Radius != sim.DefenseRadius {
					c.perimeter(sim.ObjectiveArea{Center: defense.Center, Radius: sim.DefenseRadius}, rangeInk, 1.8)
				}
				c.perimeter(sim.ObjectiveArea{Center: defense.Center, Radius: sim.OccupationRadius}, carmin, 1.6)
				if hover || over(x-16, y-16, 32, 32) {
					perimeterHint = fmtf("Defense %d m  ·  Enemy capture %d m for %d s", sim.DefenseRadius, sim.OccupationRadius, sim.OccupationTicks/60)
				}
			}
		} else if b.Plan != nil && c.size < 9000 {
			sectorPin(b, i, x, y)
		} else if b.Mode != sim.Training {
			objectiveIcon(x, y, col)
			if b.Skirmish != nil {
				code(x+10, y-17, 15, col, fmtf("%d", i+1))
			}
		}
	}
	if b.Liaison {
		x, y := c.project(w.Flag)
		c.perimeter(sim.ObjectiveArea{Center: w.Flag, Radius: sim.RendezvousRadius}, carmin, 2)
		dot(x, y, 11, ivory)
		objectiveIcon(x, y, carmin)
		rect(x-21, y-35, 42, 20, carmin)
		mid(x, y-34, 17, ivory, w.Atlas().Missions[b.NextMission()-1].ID)
	}
	for _, o := range w.Objects {
		if o.HP <= 0 || o.Kind != sim.Crater && o.Kind != sim.Barricade {
			continue
		}
		x, y := c.project(o.Vec)
		dot(x, y, 8, ivory)
		for _, sign := range sides {
			line(x-5, y-5*sign, x+5, y+5*sign, 3, carmin)
		}
		if c.size < 2600 {
			label := tr("ROADBLOCK")
			if o.Kind == sim.Crater {
				label = tr("CRATER")
			}
			code(x+10, y-8, 14, carmin, label)
		}
	}
	c.winterTraffic(w)
	wreck := c.drawWrecks(w)
	var labels []image.Rectangle
	for i, u := range w.Units {
		if u.HP <= 0 || u.Arrival > w.Tick || u.Escaped {
			continue
		}
		v := u.Pos
		if u.Enemy {
			if u.SeenAt == 0 || w.Tick-u.SeenAt > 900 {
				continue
			}
			v = u.Last
		}
		x, y := c.project(v)
		if w.AtCheckpoint() && u.Detail != nil && u.Detail.Name == "check" && !u.Detail.Finished && w.CheckpointSight(u) {
			checkpointBadge(w, u, x, y)
			continue
		}
		if u.Enemy {
			if u.ProximityOnly {
				ring(x, y, 6, 2.5, carmin)
			} else {
				dot(x, y, 6, carmin)
			}
			if !u.Seen {
				mid(x, y-7, 13, ivory, "?")
			}
			continue
		}
		if u.Uncertain() {
			continue
		}
		if label := u.FieldLabel(); label != "" {
			dot(x, y, 5, rangeInk)
			if c.size < 2800 && c.contains(x, y) {
				offsets := [][2]float64{{7, 0}}
				// A pickup has its own identity. Keep both sides of the pin
				// available so the group between two others remains readable.
				if u.Detail.Team > 0 {
					offsets = append(offsets, [2]float64{-97, 0}, [2]float64{-45, -21}, [2]float64{-45, 21})
				}
				for _, offset := range offsets {
					left, center := x+offset[0], y+offset[1]
					box := image.Rect(int(left)-2, int(center)-11, int(left)+92, int(center)+11)
					if center < c.y+33 || center > c.y+c.height-11 || left < c.x || left+90 > c.x+c.width || slices.ContainsFunc(labels, func(r image.Rectangle) bool { return box.Overlaps(r) }) {
						continue
					}
					labels = append(labels, box)
					if offset[1] != 0 {
						line(x, y, x, center, 1, rangeInk)
					}
					panel(left, center-10, 90, 20, ink, 205)
					fit(left+4, center-7, 82, 14, ivory, tr(label))
					break
				}
			}
			if !u.Detail.Finished && u.Detail.Destination != (sim.Vec{}) && c.size < 2600 {
				if u.Detail.Blocked {
					ring(x, y, 8, 2, carmin)
				}
				px, py := x, y
				for _, p := range u.Detail.Route {
					q, r := c.project(p)
					line(px, py, q, r, 1, rangeInk)
					px, py = q, r
				}
				if len(u.Detail.Route) == 0 {
					q, r := c.project(u.Detail.Destination)
					line(x, y, q, r, 1, rangeInk)
				}
			}
			continue
		}
		if u.Role == "RIFLES" {
			dot(x, y, 5, rangeInk)
			if c.size < 2200 {
				code(x+9, y-7, 14, rangeInk, fmtf("Rifles %d", u.Group))
			}
			continue
		}
		if u.Infantry() || i >= w.Pilots() {
			if c.size < 2200 {
				dot(x, y, 2.5, rangeInk)
			}
			continue
		}
		g.drawRoute(u)
		if !g.empty && i == g.selected {
			ring(x, y, w.Sight(u)*s, 1.8, rangeInk)
			detectionZone(x, y, w.Detection(u)*s)
			if u.IsJeep() && sim.JeepRepairRadius*s > 12 {
				ring(x, y, sim.JeepRepairRadius*s, 1.8, sepia)
			}
			continue
		}

	}
	// Center the number on the actual aim point, above enemy contacts.
	if b.Mode == sim.Training {
		for i := range op.Objectives {
			x, y := c.project(mapObjective(w, i))
			sectorPin(b, i, x, y)
		}
	}
	u := w.Units[g.selected]
	x, y := c.project(u.Pos)
	pins := c.pins(w)
	g.recoveryMap(pins)
	for _, m := range pins {
		a, b := c.project(w.Units[m.index].Pos)
		line(a, b, m.x, m.y, 1.3, ink)
		dot(a, b, 2, ink)
	}
	if defending {
		dx, dy := c.project(defense.Center)
		defenseBadge(dx, dy, defense)
	}
	for _, m := range pins {
		color, fg := ink, ivory
		if g.chosen(m.index) {
			color, fg = gold, ink
		} else if driver := g.sc.marks.lookup(w.Units[m.index]); driver.name != "" && !g.available(m.index) {
			fg = driver.color
		}
		dot(m.x, m.y, 12, ink)
		dot(m.x, m.y, 10, color)
		mid(m.x, m.y-9, 16, fg, fmtf("%d", m.index+1))
	}
	if !g.empty && g.aiming(k) || w.Fire.Active() {
		v, m := c.point(mouse()), g.mode
		if w.Fire.Active() {
			v, m = w.Fire.Target, w.Fire.Mode
		}
		x, y = c.project(v)
		axis := sim.AttackAxis(u.Pos, v)
		if w.Fire.Active() && m.Aircraft() && w.Flight != nil {
			axis = w.Flight.Axis
		}
		area := m.Footprint(v, axis)
		col := rangeInk
		if w.Fire.Active() || w.FireError(g.selected, v, m) != "" || friendlyFire(w, area) != "" {
			col = carmin
		}
		r := area.Width * s / 2
		if area.A == area.B {
			discs(x, y, r, col, 100)
			ring(x, y, r, 2, col)
		} else {
			ax, ay := c.project(area.A)
			bx, by := c.project(area.B)
			rl.DrawLineEx(xy(ax, ay), xy(bx, by), float32(2*r)*scale, rl.Fade(rgb(col), .39))
			discs(ax, ay, r, col, 100)
			discs(bx, by, r, col, 100)
			for _, offset := range []float64{-r, r} {
				dx, dz := -axis.Z*offset, axis.X*offset
				line(ax+dx, ay+dz, bx+dx, by+dz, 1.5, col)
			}
		}
		if m.Aircraft() {
			d := max(28., m.Profile().Radius()*s)
			line(x-axis.X*d, y-axis.Z*d, x+axis.X*d, y+axis.Z*d, 2, col)
			for _, side := range []float64{-1, 1} {
				line(x+axis.X*d, y+axis.Z*d, x+axis.X*(d-8)+axis.Z*side*5, y+axis.Z*(d-8)-axis.X*side*5, 2, col)
			}
		}
	}
	if f := b.Field; f != nil && f.Raid != nil && f.Hits < 3 {
		r := f.Raid
		plane := r.Pose(r.Time(w.Tick, 0))
		px, py := c.project(plane.Pos)
		tx, ty := c.project(r.Target)
		line(px, py, tx, ty, 1, carmin)
		ring(px, py, 8, 2, carmin)
		line(px-11, py, px+11, py, 3, carmin)
	}
	if r := w.Flight; r != nil {
		plane := r.Pose(r.Time(w.Tick, 0))
		px, py := c.project(plane.Pos)
		d := sim.Forward(plane.Yaw)
		line(px-10*d.X, py-10*d.Z, px+9*d.X, py+9*d.Z, 4, rangeInk)
		line(px-12*d.Z, py+12*d.X, px+12*d.Z, py-12*d.X, 4, rangeInk)
		line(px-9*d.X-5*d.Z, py-9*d.Z+5*d.X, px-9*d.X+5*d.Z, py-9*d.Z-5*d.X, 3, rangeInk)
	}
	if wreck != "" && over(c.x, c.y, c.width, c.height) {
		mx, my := mouse()
		a, d := min(mx+12, c.x+c.width-195), max(c.y, my-32)
		panel(a, d, 192, 24, ink, 235)
		fit(a+7, d+4, 178, 15, ivory, wreck)
	}
	g.drawDepots(pins)
	g.drawOrders(k, pins)
	g.drawWaypoints()
	if f := b.Field; f != nil && f.Drop != (sim.Vec{}) {
		x, y := c.project(f.Drop)
		ring(x, y, 12, 2, rangeInk)
		left := x + 16
		if left+112 > c.x+c.width-60 {
			left = x - 128
		}
		if c.contains(x, y) {
			panel(left, y-8, 112, 19, ink, 205)
			fit(left+4, y-6, 104, 15, ivory, tr("Drop-off"))
		}
	}
	rl.EndScissorMode()
	if !w.Atlas().Generated && b.Mode != sim.Training {
		controlLegend(c.x, c.y, c.width-76, *op)
	}
	distance := math.Pow(10, math.Floor(math.Log10(125/s)))
	if distance*s < 44 {
		distance *= 2
	}
	for _, dx := range []float64{0, c.width} {
		line(c.x+dx, c.y, c.x+dx, c.y+c.height, 1.3, sepia)
	}
	for _, dy := range []float64{0, c.height} {
		rule(c.x, c.y+dy, c.width, sepia)
	}
	if g.depot.open && !w.DepotClosed() {
		ring(c.x+9, 633, 7, 2, rangeInk)
		code(c.x+23, 625, 15, pencil, fmtf("Park within 50 m for %d s", sim.CaptureTicks/60))
		code(c.x+300, 625, 15, sepia, tr("Wheel  Zoom"))
	} else if b.Plan != nil {
		code(c.x, 625, 15, pencil, tr("Click an order to focus and prioritize"))
	} else {
		code(c.x, 625, 15, pencil, tr("WHEEL  Zoom    MIDDLE-DRAG  Pan"))
	}
	theatre := tr("Normandy")
	if w.Winter() {
		theatre = "Ardennes"
	}
	if w.Atlas().Generated {
		theatre = tr("Full map")
	}
	fit(c.x, 648, 385, 15, pencil, k.name(mapCenter)+tr("  Center    ")+k.name(mapFull)+"  "+theatre+"    "+k.name(openMap)+tr("  Back"))
	scaleX := c.x + c.width - 180
	rect(scaleX, 632, distance*s, 6, pencil)
	rect(scaleX+1, 633, distance*s/2, 4, ivory)
	code(scaleX+distance*s+6, 626, 14, pencil, distanceLabel(sim.V(distance, 0)))

	heading := report(op.Title)
	if g.depot.open {
		d := b.Logistics.Sites[g.depot.site]
		heading = d.ID + " · " + tr(d.Name)
	}
	fit(sheetX, 94, 340, 23, pencil, heading)
	code(sheetX, 122, 15, carmin, localTime(w)+"  "+weatherLabel(w))
	hint := k.name(mapMarker) + tr("   Set marker")
	if w.Waypoint != nil {
		hint = tr("Marker   ") + distanceLabel(w.Waypoint.Sub(w.Player().Pos))
		fit(c.x+396, 648, c.width-396, 14, rangeInk, k.name(mapMarker)+tr(" Move  ")+k.name(clearMarker)+tr(" Clear"))
	}
	code(sheetX+159, 122, 15, rangeInk, hint)
	watch(1144, 112, 26, w.Hour())
	rule(sheetX, 146, sheetW, pencil)
	g.depotTab()
	if !g.spectator() {
		g.recoveryButton()
	}
	if g.depot.open {
		g.drawDepotPanel(crewY, k)
		if defending && defense.State == sim.LosingPosition {
			defenseStatus(c.x+6, c.y+6, defense)
		}
		return
	}
	if b.Skirmish == nil {
		code(sheetX, 661, 15, pencil, tr(objectiveLegend))
	}
	for i, o := range op.Objectives {
		y := rowY(i)
		color, mark := pencil, objectiveColor(b, i)
		if b.Done[i] || !b.Required(i) || b.Plan != nil && !b.Available(i) {
			color = mark
		}
		if b.Plan != nil && i == next && b.Available(i) {
			panel(sheetX, y-1, sheetW, rowHeight-1, gold, 92)
		}
		if hovered(i) {
			panel(sheetX, y-1, sheetW, rowHeight-1, sepia, 34)
			color = carmin
		}
		ring(sheetX+8, y+10, 6, 2, mark)
		if b.Done[i] {
			dot(sheetX+8, y+10, 4, mark)
		}
		if b.Plan != nil {
			task := tr(o.Text)
			if b.Available(i) {
				task = report(w.SkirmishProgress(i))
			}
			fit(sheetX+22, y, sheetW-23, 17, color, fmtf("%d. %s   ·   %s", i+1, siteName(w, i), task))
			if !b.Done[i] {
				fit(sheetX+22, y+19, sheetW-23, 15, sepia, tr(b.FieldNote(i)))
			}
		} else {
			task := fmtf("%d. %s", i+1, tr(o.Text))
			if b.Skirmish == nil {
				task = objectiveLabel(b, i)
			}
			paragraph(sheetX+22, y+1, sheetW-22, min(16, rowHeight/2-3), color, task)
		}
		if hovered(i) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			if b.Plan != nil && !g.spectator() {
				g.order(sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.SetPriority}, Objective: i})
			}
			c.focusObjective(mapObjective(w, i), w.Perimeter(i))
		}
	}
	if defending {
		width := defenseStatus(sheetX, crewY-47, defense)
		if over(sheetX, crewY-47, width, 36) {
			perimeterHint = tr("Click to center the map on ") + tr(defense.Name)
			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				c.focusObjective(defense.Center, w.Perimeter(defense.Objective))
			}
		}
	} else if rowY(len(op.Objectives)) <= crewY-60 {
		y := crewY - 48
		line(sheetX+3, y+8, sheetX+25, y+8, 2, rangeInk)
		code(sheetX+32, y, 15, pencil, tr("Observation"))
		ring(sheetX+158, y+8, 7, 2, detectionInk)
		code(sheetX+172, y, 15, pencil, tr("Detection"))
		for i := range 3 {
			x := sheetX + 278 + float64(i)*10
			line(x, y+8, x+6, y+8, 2, carmin)
		}
		code(sheetX+313, y, 15, pencil, tr("Objective"))
	}
	g.crewButtons(crewY)
	if g.spectator() {
		fit(sheetX, 477, sheetW, 17, pencil, tr("Observer · Use Camps to replace lost vehicles."))
		return
	}
	if b.Mode == sim.Training && w.Salvos(sim.LightArtillery) == 0 {
		code(sheetX, 465, 15, sepia, tr("VEHICLE DRILL    /    NO OFF-MAP SUPPORT"))
		paragraph(sheetX, 487, sheetW, 16, pencil, tr(op.Victory))
	} else if !w.HasAircraft() {
		observer := strings.ToUpper(tr(u.Label()))
		if g.empty {
			observer = tr("SELECT AN OBSERVER")
		}
		code(sheetX, 465, 15, sepia, tr("SUPPORT    /    ")+observer)
	}
	hoverBattery := g.batteries(w, k, g.selected)
	info := sensorRanges(w, u) + fmtf("  ·  Map %.1f km", c.size/1000)
	if status := w.RepairStatus(g.selected); status != "" {
		info = report(status)
	} else if u.IsJeep() {
		info = sensorRanges(w, u) + fmtf("  ·  Repair %d m", sim.JeepRepairRadius)
	}
	if status := w.RecoveryStatus(); status != "" {
		info = report(status)
	}
	if w.Tick < w.Until {
		info = k.prompt(w.Message)
	}
	if perimeterHint != "" {
		info = perimeterHint
	}
	if hoverBattery != "" {
		info = hoverBattery
	} else if !g.empty && g.aiming(k) {
		v := c.point(mouse())
		info = tr(w.FireError(g.selected, v, g.mode))
		if info == "" {
			info = fmtf("Click to fire   ·   First impact in %d s", w.FireDelay(g.mode))
			if danger := friendlyFire(w, g.mode.Footprint(v, sim.AttackAxis(u.Pos, v))); danger != "" {
				info = danger
			}
		}
	} else if g.mode.Aircraft() && (!w.AircraftReady() || w.Salvos(g.mode) == 0) {
		info = tr(w.FireError(g.selected, u.Pos, g.mode))
	}
	if a := w.Fire; a.Active() {
		info = fmtf("%s   ·   Fire ends in %.1f s", report(w.FireName(a.Mode)), float64(a.End()-w.Tick)*sim.DT)
		if w.Tick < a.Start {
			info = fmtf("%s   ·   First impact in %.1f s", report(w.FireName(a.Mode)), float64(a.Start-w.Tick)*sim.DT)
		}
	}
	fit(sheetX, 534, sheetW, 17, carmin, info)
	status := k.prompt(w.Dispatch())
	if status == "" {
		status = tr(op.Victory)
	}
	fit(sheetX, 556, sheetW, 16, pencil, status)
	rule(sheetX, 579, sheetW, pencil)
	g.selectionHints(k)
	if rl.IsKeyDown(k[areaKey]) {
		fit(sheetX, 646, sheetW, 15, pencil, k.name(formationKey)+tr("   HE / Smoke     Click   Area fire"))
	} else if w.Won && g.guest == nil {
		fit(sheetX, 646, sheetW, 15, pencil, k.name(battleConfirm)+tr("   Report     ")+k.name(groupKey)+" + "+k.name(battleConfirm)+tr("   Drive"))
	} else {
		fit(sheetX, 646, sheetW, 15, pencil, k.name(battleConfirm)+tr("   Drive     ")+k.name(formationKey)+tr("   Full formation"))
	}
}

// Use the same layout for drawing and hit tests, even at theatre scale.
func (c chartView) pins(w *sim.World) []marker {
	pins := make([]marker, 0, w.Pilots()+1)
	// Reserve the shield in both the drawing and order hit tests.
	if d, ok := w.Defense(); ok {
		x, y := c.project(d.Center)
		pins = append(pins, marker{-1, x, y})
	}
	start := len(pins)
	for i, u := range w.Units[:w.Pilots()] {
		if u.HP > 0 && !u.Enemy && !u.Escaped && u.Arrival <= w.Tick {
			pins = c.addPin(pins, i, u.Pos)
		}
	}
	return pins[start:]
}
func (c chartView) addPin(pins []marker, i int, pos sim.Vec) []marker {
	return c.placePin(pins, i, pos, 0, 1)
}

func (c chartView) placePin(pins []marker, i int, pos sim.Vec, reserved int, size float64) []marker {
	x, y := c.project(pos)
	if x < c.x || x > c.x+c.width || y < c.y || y > c.y+c.height {
		return pins
	}
	for j := 0; j < 180; j++ {
		r := math.Sqrt(float64(j)) * 16 * size
		angle := float64(j) * 2.39996
		m := marker{i, x + math.Cos(angle)*r, y + math.Sin(angle)*r}
		if m.x < c.x+12 || m.x > c.x+c.width-12 || m.y < c.y+12 || m.y > c.y+c.height-12 {
			continue
		}
		free := true
		for k, p := range pins {
			spacing := 25 * size
			if k < reserved {
				spacing = 25
			}
			if math.Hypot(p.x-m.x, p.y-m.y) < spacing {
				free = false
				break
			}
		}
		if free {
			pins = append(pins, m)
			break
		}
	}
	return pins
}

func paperButton(x, y, w, h float64, text string, active bool) bool {
	hover := over(x, y, w, h)
	bg, fg, alpha := sepia, pencil, uint8(32)
	if active {
		bg, fg, alpha = rangeInk, ivory, 224
	} else if hover {
		bg, alpha = rangeInk, 78
	}
	panel(x, y, w, h, bg, alpha)
	fit(x+7, y+(h-17)/2, w-14, 17, fg, text)
	return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

func (g *game) crewButtons(crewY float64) {
	rule(sheetX, crewY-7, sheetW, pencil)
	for i, v := range g.w.Units[:g.w.Pilots()] {
		x, y := sheetX+float64(i%3)*145, crewY+float64(i/3)*32
		label := fmtf("%d  %s  %d", i+1, tr(v.Label()), v.HP)
		if g.depot.open {
			d := g.w.Camps().Sites[g.depot.site]
			if g.w.Parked(v, d.XY.Pos(), sim.CaptureRadius) {
				label = fmtf("%d  On site", i+1)
			}
			if g.selected == i {
				label = "→ " + label
			}
		}
		if driver := g.sc.marks.lookup(v); driver.name != "" && !g.available(i) {
			label = fmtf("%d  %s  %d", i+1, driver.name, v.HP)
		}
		if paperButton(x, y, 140, 28, label, g.chosen(i)) && g.available(i) {
			g.selectCrew(i, g.multi)
			if !g.multi && !g.depot.open {
				g.chart.center = v.Pos
			}
		}
	}
}
