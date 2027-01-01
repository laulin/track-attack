package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"math/rand"
	"trackattack/src/sim"
)

type terrainDetail int

const (
	horizon terrainDetail = iota
	facades
	foreground
)

// Measure from the nearest edge of a 250 m tile. Keep foreground detail
// a little longer when backing away. Once the optics reveal a facade,
// retain its lightweight mesh until eviction to avoid reuploads on zoom.
func (f *frustum) detailAt(delta sim.Vec, previous terrainDetail) terrainDetail {
	const half = sim.TileSize / 2
	d := math.Hypot(max(0, math.Abs(delta.X)-half), max(0, math.Abs(delta.Z)-half))
	switch {
	case d < 210 || previous == foreground && d < 265:
		return foreground
	case d < f.facadeRange || previous >= facades:
		return facades
	default:
		return horizon
	}
}

type terrainModel struct {
	model          rl.Model
	revision       int
	detail         terrainDetail
	closedCrossing bool
	signLanguage   string
}

func (m *mesh) ribbon(a, b sim.Vec, y, width float64, c int) {
	along := b.Sub(a).Unit()
	right := sim.V(-along.Z, along.X).Mul(width / 2)
	v := func(a sim.Vec) point { return p(a.X, y, a.Z) }
	m.quad(v(a.Sub(right)), v(a.Add(right)), v(b.Add(right)), v(b.Sub(right)), c)
}
func (m *mesh) landscape(w *sim.World, id sim.TileID, t *sim.Tile, detail terrainDetail) {
	atlas := w.Atlas()
	center := id.Center()
	m.base = center
	r := rand.New(rand.NewSource(int64(id.X*293 + id.Z)))
	coastal := atlas.Coastal(id)
	base := 0x95a557
	switch t.Terrain {
	case "forest":
		base = 0x5e793d
	case "marsh":
		base = 0x698875
	case "plain":
		base = 0xc4b068
	case "bocage":
		base = 0x819555
	}
	if coastal {
		base = 0xd4c292
	} else if atlas.Winter {
		base = 0xe3e7e1
		if t.Terrain == "forest" {
			base = 0xcedbd9
		}
	} else if !atlas.Generated {
		// Adjacent pastures, cereal and stubble vary independently of mesh detail.
		field := r.Intn(7)
		switch t.Terrain {
		case "field", "bocage":
			base = [...]int{0x92a354, 0x86964d, 0xb4a958, 0x819555, 0x92a359, 0x829849, 0x9ca85a}[field]
		case "plain":
			base = [...]int{0xd3b466, 0xb8a85e, 0xc3ac59, 0x9bad59, 0xc4b068, 0xc7ab61, 0xaf9e58}[field]
		}
	}
	n := 5
	if coastal {
		n = 25
	}
	summerDetail := detail == foreground && !atlas.Winter
	rows := fieldRowsX
	if !atlas.Generated && (id.X+id.Z)%2 == 0 {
		rows = fieldRowsZ
	}
	step := float64(sim.TileSize) / float64(n)
	for i := range n {
		for j := range n {
			x, z := center.X-125+(float64(i)+.5)*step, center.Z-125+(float64(j)+.5)*step
			sea := t.Sea
			if coastal {
				sea = sim.Sea(sim.V(x, z))
			}
			c := base
			urban := false
			if l, ok := atlas.Site(sim.V(x, z)); ok && l.Settlement() {
				urban = true
				c = 0x958972
				if l.Type == "VL" || l.Type == "BG" {
					c = 0x8c9155
				}
			}
			if sea {
				c = 0x477f91
			}
			cBase := shade(c, .93+r.Float64()*.12)
			if atlas.Winter {
				if urban {
					c = 0xd4d8d6
				}
				cBase = shade(c, .984+r.Float64()*.028)
			}
			field := summerDetail && !sea && !coastal && !urban
			if sea {
				cBase |= waterSurface
			} else if field {
				cBase |= rows
			}
			m.ground(x, fieldHeight, z, step+.02, step+.02, cBase)
			if summerDetail && sea {
				for range 4 {
					m.ground(x+r.Float64()*step-step/2, -.07, z+r.Float64()*step-step/2, 1+r.Float64()*6, .23, waterSurface|0x719aa5)
				}
			} else if field {
				for range 45 {
					a, b := x+r.Float64()*step-step/2, z+r.Float64()*step-step/2
					if !atlas.ClearVerge(sim.V(a, b)) || t.Plot.InYard(sim.V(a, b)) {
						continue
					}
					m.tri(p(a, -.08, b), p(a+.2, r.Float64()*.33, b), p(a+.4, -.08, b), shade(c, .7+r.Float64()*.45))
				}
			}
		}
	}
	roads, water := atlas.Strips(id)
	for layer, list := range [][]sim.Strip{water, roads} {
		for _, s := range list {
			for section := range s.Sections(id) {
				a, b := section.A, section.B
				mid := a.Add(b).Mul(.5)
				if t.Sea && !coastal || coastal && sim.Sea(mid) {
					continue
				}
				start, end := a == s.A, b == s.B
				if layer == 0 {
					m.ribbon(a, b, -.05, s.Width+3, 0x536d48)
					m.ribbon(a, b, -.032, s.Width, waterSurface|0x497e89)
					m.ribbonEnds(a, b, s.Width+3, -.05, 0x536d48, start, end)
					m.ribbonEnds(a, b, s.Width, -.032, waterSurface|0x497e89, start, end)
				} else if section.SpansWater(water) {
					if !w.ClosedCrossing(mid, 0) {
						m.bridge(atlas, a, b, s.Width, start, end, detail)
					}
				} else {
					l, ok := atlas.Site(mid)
					m.road(a, b, s.Width, roadHeight, start, end, ok && l.Settlement(), detail, atlas.Winter)
					if !atlas.Winter && !ok && !coastal && start && s.B.Sub(s.A).Len() > 38 && detail != horizon {
						dir := s.B.Sub(s.A).Unit()
						verge := mid.Add(sim.V(-dir.Z, dir.X).Mul(s.Width/2 + 1.8))
						if atlas.ClearVerge(verge) {
							m.verge(verge, dir, int(s.A.X*13+s.A.Z*17), detail)
						}
					}
				}
			}
		}
	}
	if detail != horizon {
		for _, sign := range t.Signs {
			m.sign(sign, detail)
		}
	}
	if t.Plot != nil {
		m.farmPlot(*t.Plot, detail)
	}
	for _, o := range t.Objects {
		if atlas.Winter && o.HP > 0 {
			switch o.Kind {
			case sim.Tree:
				m.fir(o, detail)
				continue
			case sim.House, sim.Church, sim.Hangar:
				m.winterHouse(o, detail)
				continue
			}
		}
		if o.Rural != 0 {
			m.rural(o, t.Terrain == "plain", detail)
			continue
		}
		if o.Kind == sim.House || o.Kind == sim.Church {
			m.house(o, o.ID, detail)
			continue
		}
		if detail == foreground || o.Kind == sim.Bunker || o.Kind == sim.Hangar {
			m.object(o, o.ID)
			continue
		}
		m.origin = p(o.X, 0, o.Z)
		if o.HP == 0 {
			continue
		}
		switch o.Kind {
		case sim.Tree:
			// Leave the firing lane under the crown open at gun height.
			first := len(m.rgba)
			h, c := treeStyle(o.ID)
			m.box(0, 0, 0, .7, h*.46, .65, 0x644a34)
			if detail == horizon {
				m.frustum(0, h*.36, 0, h*.35, h*.09, h*.69, 4, c)
			} else {
				m.frustum(0, h*.32, 0, h*.21, h*.36, h*.33, 5, shade(c, .8))
				m.frustum(0, h*.65, 0, h*.36, h*.09, h*.4, 5, c)
			}
			m.treePhase(first, o.ID)
		case sim.Hedge:
			m.box(0, 0, 0, o.W, 2.6, o.D, 0x5b742e)
		}
	}
	m.origin = point{}
}

func (s *scene) drawTerrain(w *sim.World, view *frustum) {
	const tileRadius = 190
	pos := s.origin
	if s.land == nil {
		s.land = map[sim.TileID]terrainModel{}
	}
	if !s.shadows.casting {
		for id, v := range s.land {
			d := id.Center().Sub(pos)
			// Retain off-screen tiles that just cast into the far map.
			dist := d.Len()
			if dist <= s.shadows.casterRange+tileRadius {
				continue
			}
			if dist > view.limit+400 || len(s.land) > 180 && !view.visible(d, 230, 28) {
				rl.UnloadModel(v.model)
				delete(s.land, id)
			}
		}
	}
	here := sim.TileAt(pos)
	radius := int(math.Ceil((view.limit + tileRadius) / sim.TileSize))
	for x := here.X - radius; x <= here.X+radius; x++ {
		for z := here.Z - radius; z <= here.Z+radius; z++ {
			id := sim.TileID{X: x, Z: z}
			d := id.Center().Sub(pos)
			if !id.Valid() || !view.visible(d, tileRadius, 28) {
				continue
			}
			tile := w.Tile(id)
			if !s.shadows.casting {
				s.fires(tile.Objects, pos, view, (float64(w.Tick)+s.fraction)*sim.DT)
			}
			v, ok := s.land[id]
			detail := view.detailAt(d, v.detail)
			closed := w.ClosedCrossing(id.Center(), tileRadius)
			// Lettering is part of the mesh on tiles with road signs.
			signsChanged := len(tile.Signs) > 0 && v.signLanguage != language
			if !ok || signsChanged || tile.Revision != v.revision || detail != v.detail || closed != v.closedCrossing {
				if ok {
					rl.UnloadModel(v.model)
				}
				// Upload copies the vertex data to the GPU. Reuse the CPU
				// buffers when turning or zooming reveals multiple tiles.
				m := &s.terrainScratch
				m.xyz, m.rgba = m.xyz[:0], m.rgba[:0]
				m.landscape(w, id, tile, detail)
				v = terrainModel{m.upload(), tile.Revision, detail, closed, language}
				s.land[id] = v
			}
			center := id.Center()
			s.draw(v.model, p(center.X, 0, center.Z), 0)
		}
	}
	b := w.Battle
	s.beginWorldBatch()
	for _, p0 := range b.Mines {
		if view.visible(p0.Sub(pos), 4, 2) {
			p0 = p0.Sub(s.origin)
			rl.DrawCylinder(p(p0.X, .015, p0.Z).vec(), .42, .5, .18, 8, rgb(0x463d32))
			rl.DrawCube(p(p0.X, .64, p0.Z).vec(), .1, 1.3, .1, rgb(0xa3673b))
			rl.DrawCube(p(p0.X, 1.27, p0.Z).vec(), 1.1, .4, .14, rgb(0xc03f2f))
		}
	}
	rl.EndShaderMode()
	for _, r := range b.History {
		if r.Day <= b.Day {
			for _, v := range r.Wrecks {
				if !v.MapOnly && view.visible(v.Sub(pos), 9, 5) {
					m := s.vehicle(wreckID(v))
					yaw := m.heading(v.Yaw, v.Aim)
					h := m.contacts.height(w, v.Vec, yaw)
					s.draw(m.wreck.hull, p(v.X, h, v.Z), yaw)
					if !v.TurretLost && m.wreck.turret.Meshes != nil {
						s.draw(m.wreck.turret, p(v.X, h-.15, v.Z), v.Aim)
					}
				}
			}
		}
	}
	if !s.shadows.casting && b.SmokeUntil > w.Tick && view.visible(b.Smoke.Sub(pos), 52, 28) {
		s.fx.smokeScreen(b.Smoke, float64(b.SmokeUntil-w.Tick)-s.fraction)
	}
}

func (s *scene) drawCamps(w *sim.World, pos sim.Vec, view *frustum) {
	for _, d := range w.Camps().Sites {
		for i, tent := range d.Tents {
			model := "tent"
			if i != 1 && w.Battle != nil && w.Battle.Winter != nil {
				model = campModels[1+(w.Battle.WinterMission+i)%(len(campModels)-1)]
			} else if i != 1 && d.Operation > 0 {
				model = campModels[1+d.Operation%(len(campModels)-1)]
			}
			if view.visible(tent.Sub(pos), 7, 7) {
				s.draw(s.gear[model], p(tent.X, 0, tent.Z), d.XY.Pos().Sub(tent).Heading())
				if w.Battle != nil && w.Battle.Winter != nil && tent.Sub(pos).Len() < 150 {
					face := d.XY.Pos().Sub(tent).Unit()
					t := float64(w.Tick)*sim.DT + float64(i)
					crouch := 0.
					if model == "workshop" || model == "aid" {
						crouch = .73 + .15*math.Sin(t)
					}
					s.soldier(tent.Add(face.Mul(4)), 0, face.Heading(), .34*math.Sin(.7*t), t, 0, crouch, math.Sin(t*2), 0, "rifle")
				}
			}
		}
	}
	s.beginWorldBatch()
	if w.Battle != nil && w.Battle.Winter != nil && w.Daylight() < .6 && !s.shadows.casting {
		for _, u := range w.Units {
			if u.Enemy || u.Uncertain() || u.Type != sim.Truck || u.HP <= 0 || !u.Moving || u.Escaped || u.Arrival > w.Tick || !view.visible(u.Pos.Sub(pos), 4, 3) {
				continue
			}
			dir := sim.Forward(u.Yaw)
			for _, side := range sides {
				lamp := u.Pos.Sub(s.origin).Sub(dir.Mul(3.2)).Add(sim.V(-dir.Z, dir.X).Mul(.84 * side))
				rl.DrawCube(p(lamp.X, .92, lamp.Z).vec(), .18, .16, .18, rgb(0xe65e35))
			}
		}
	}
	if w.Battle != nil && w.Battle.Liaison && w.Battle.Assembly != nil && view.visible(w.Flag.Sub(pos), 10, 10) {
		// Paired blue rally flags mark the approach without adding collision
		// geometry or creating a second capture point.
		for _, side := range sides {
			v := w.Flag.Sub(s.origin).Add(sim.V(9*side, 0))
			rl.DrawCube(p(v.X, 2.7, v.Z).vec(), .12, 5.4, .12, rgb(0x584936))
			rl.DrawCube(p(v.X+side, 4.7, v.Z).vec(), 2, 1.4, .06, rgb(0x28588c))
			rl.DrawCube(p(v.X+side, 4.7, v.Z).vec(), 1.1, .22, .08, rgb(0xfff8d7))
			rl.DrawCube(p(v.X+side, 4.7, v.Z).vec(), .22, 1.1, .08, rgb(0xfff8d7))
		}
	}
	for _, d := range w.Camps().Sites {
		v := d.XY.Pos()
		if !view.visible(v.Sub(pos), 10, 10) {
			continue
		}
		v = v.Sub(s.origin)
		flag := 0xb98030
		if d.Captured() {
			flag = 0x37785d
		}
		if !w.CampUnlocked(d) || w.DepotClosed() {
			flag = 0x797065
		}
		rl.DrawCube(p(v.X, 3.8, v.Z).vec(), .14, 7.6, .14, rgb(0x584936))
		rl.DrawCube(p(v.X+1.5, 6.6, v.Z).vec(), 3, 1.9, .05, rgb(flag))
		trim := rgb(0xf2e5c4)

		for _, side := range sides {
			rl.DrawCylinderEx(p(v.X+1.5, 7.22, v.Z).vec(), p(v.X+1.5+side*.8, 6, v.Z).vec(), .13, .13, 6, trim)
		}
		rl.DrawCube(p(v.X+1.5, 6.27, v.Z).vec(), .28, .62, .08, trim)
		for i := range 3 {
			x := v.X + float64(i%2)*1.46 - 1.6
			y := .4 + float64(i/2)*.8
			rl.DrawCube(p(x, y, v.Z+1).vec(), 1.4, .8, 1, rgb(0x89724a))
			for _, dx := range []float64{-.45, .45} {
				rl.DrawCube(p(x+dx, y, v.Z+1).vec(), .08, .82, 1.02, rgb(0x494b36))
			}
		}
	}
	rl.EndShaderMode()
}
