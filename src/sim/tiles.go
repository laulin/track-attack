package sim

import (
	"iter"
	"math"
	"math/rand"
)

type Tile struct {
	Objects        []Object
	Signs          []Sign
	Plot           *Plot
	Revision, last int
	Terrain        string
	Sea            bool
}

// Orders refer to the stable terrain ID, never a pointer into the tile cache.
const slotsPerTile = 1000

func (w *World) bunker(id int) *Object {
	if w.Battle == nil || id < slotsPerTile {
		return nil
	}
	n := id/slotsPerTile - 1
	tile := TileID{n % (Width / TileSize), n / (Width / TileSize)}
	if !tile.Valid() {
		return nil
	}
	objects := w.Tile(tile).Objects
	for i := range objects {
		o := &objects[i]
		if o.ID == id && o.Kind == Bunker && o.HP > 0 {
			return o
		}
	}
	return nil
}

func (w *World) Tile(id TileID) *Tile {
	if w.cache == nil {
		w.cache = make(map[TileID]*Tile)
	}
	if t := w.cache[id]; t != nil {
		t.last = w.Tick
		return t
	}
	a := w.Atlas()
	t := &Tile{Terrain: a.terrain(id.Center()), Sea: a.sea(id.Center()), last: w.Tick}
	if len(w.cache) >= 512 {
		var oldest TileID
		age := math.MaxInt
		for k, v := range w.cache {
			if v.last < age {
				oldest, age = k, v.last
			}
		}
		delete(w.cache, oldest)
	}
	w.cache[id] = t
	if t.Sea && !a.Coastal(id) {
		return t
	}
	base := (1 + id.X + id.Z*(Width/TileSize)) * slotsPerTile
	seed := int64(base)
	if a.Generated && w.Battle.Skirmish != nil {
		seed ^= int64(w.Battle.Skirmish.Seed)
	}
	r := rand.New(rand.NewSource(seed))
	// The slot belongs to a position, independently of load order and mesh detail.
	place := func(slot int, o Object) {
		o.ID = base + slot
		if h, ok := w.Battle.Damage[o.ID]; ok {
			o.HP = min(o.HP, h)
			t.Revision += 1 + 150 - o.HP
		}
		t.Objects = append(t.Objects, o)
	}
	if f := a.index[id]; f != nil {
		t.Signs = f.signs
		for i, o := range f.lots {
			l, _ := a.Site(o.Vec)
			day := ruinedFrom[l.ID]
			// Neighbouring lots share the same bomb damage, with occasional
			// surviving houses. Undated skirmishes have their own severity.
			roll := (base/slotsPerTile*37 + i*73) % 100
			block := int(o.X/55)*13 + int(o.Z/55)*31
			severity := 9
			if w.Battle.Skirmish != nil {
				severity = 29
			} else if day > 0 && w.Battle.Day >= day {
				severity = 65
			}
			if block%5 == 0 {
				severity += 18
			}
			if !o.Protected && o.Kind == House && roll < severity {
				o.HP = 0
			}
			place(200+i, o)
		}
	}
	add := func(slot int, k Kind, p Vec, width, depth float64) {
		if !Inside(p) || a.sea(p) || a.road(p, math.Hypot(width, depth)/2+4) || a.river(p, 6) {
			return
		}
		for _, old := range t.Objects {
			if old.Contains(p, max(width, depth)/2+2) {
				return
			}
		}
		place(slot, Object{Kind: k, Rect: Rect{p, width, depth}, HP: []int{12, 24, 80, 120, 105, 100, 150}[k]})
	}
	for i := range 100 {
		p := id.Center().Add(V(float64(i%10)*25-112+r.Float64()*6-3, float64(i/10)*25-112+r.Float64()*6-3))
		l, local := a.Site(p)
		if local {
			if l.Settlement() || l.ID == "ARDENNE" || l.ID == "BRECOURT" {
				continue
			}
			switch l.Type {
			case "BT":
				// Keep a few concrete shelters among the open gun pits.
				// Old saves retain all slots, including assigned targets.
				if i%7 == 0 && (w.Battle.legacyBunkers || i/7%4 == 3) {
					add(i, Bunker, p, 8, 7)
				}
				continue
			case "AE":
				if i%10 == 2 {
					add(i, Hangar, p, 15, 16)
				}
				continue
			case "PT", "PL":
				continue
			}
		}
		chance := .09
		switch t.Terrain {
		case "forest":
			chance = .7
		case "plain", "marsh":
			chance = .025
		}
		if a.Winter {
			chance = .018
			if a.wooded(p) {
				chance = .91
			}
		}
		if r.Float64() < chance {
			add(i, Tree, p, 1.3, 1.3)
		}
	}
	if t.Terrain == "bocage" || t.Terrain == "field" {
		// Banks turn at field boundaries. Vary gates, field depth and the
		// direction of each enclosure without changing its damage slots.
		for j := range 2 {
			vertical := (id.X*11+id.Z*7+j)%5 < 2
			for i := range 39 {
				if (i+id.X*3+id.Z*5+j)%17 < 2 {
					continue
				}
				x, z := float64(i*6-114), float64(j*128-64)+12*math.Sin(float64(id.Z*5+id.X+j*7))+3*math.Sin(float64(i)*.19)
				w, d := 6., 2.
				if vertical {
					x, z, w, d = z, x, d, w
				}
				p := id.Center().Add(V(x, z))
				if _, near := a.Site(p); !near {
					add(100+40*j+i, Hedge, p, w, d)
				}
			}
		}
	}
	if a.Winter && t.Terrain == "plain" && (id.X*31+id.Z*17)%6 == 0 {
		p := id.Center()
		if _, near := a.Site(p); !near && !a.wooded(p) {
			add(180, House, p, 11, 15)
			add(181, House, p.Add(V(22, -6)), 8, 10)
		}
	}
	if !a.Generated && !a.Winter && !t.Sea && !a.Coastal(id) {
		t.countryside(a, id, base, place)
	}
	return t
}

var ruinedFrom = map[string]int{"CAEN": 708, "STLO": 607, "VIRE": 607, "FALAISE": 814, "LISIEUX": 607, "VALOGNES": 609, "AUNAY": 612, "CONDE": 607, "LEHAVRE": 910, "ARGENTAN": 812}

// Near traverses only the tiles intersecting a swept segment, including straddling objects.
func (w *World) Near(a, b Vec, pad float64) iter.Seq[*Object] {
	return func(yield func(*Object) bool) {
		for i := range w.Objects {
			if !yield(&w.Objects[i]) {
				return
			}
		}
		if w.Battle == nil {
			return
		}
		s := Strip{a, b, 0}
		pad += 14
		lo := TileAt(V(min(a.X, b.X)-pad, min(a.Z, b.Z)-pad))
		hi := TileAt(V(max(a.X, b.X)+pad, max(a.Z, b.Z)+pad))
		for x := max(0, lo.X); x <= min(Width/TileSize-1, hi.X); x++ {
			for z := max(0, lo.Z); z <= min(Depth/TileSize-1, hi.Z); z++ {
				id := TileID{x, z}
				if s.Distance(id.Center()) > 177+pad {
					continue
				}
				t := w.Tile(id)
				for i := range t.Objects {
					if !yield(&t.Objects[i]) {
						return
					}
				}
			}
		}
	}
}
func (w *World) canCross(p Vec, u *Unit) bool {
	return w.canFit(p, u, Radius)
}
func (w *World) canFit(p Vec, u *Unit, radius float64) bool {
	a := w.Atlas()
	if !a.Inside(p) {
		return false
	}
	id := TileAt(p)
	if !id.Valid() {
		return false
	}
	t := w.Tile(id)
	sea := t.Sea
	if a.Coastal(id) {
		sea = a.sea(p)
	}
	if sea {
		return u.Landing
	}
	if w.roadClosed(p, radius, u) {
		return false
	}
	// A road over water is a bridge. A nearby landmark does not
	// make the rest of the river passable.
	if a.river(p, 0) {
		return a.road(p, 0) && !w.ClosedCrossing(p, 0)
	}
	if a.road(p, 0) {
		return true
	}
	if a.Winter && !u.Infantry() && a.deepWoods(p) {
		return false
	}
	for o := range w.Near(p, p, radius) {
		if o.Kind == Barricade && u.IsTank() || o.Kind == Hedge && u.Type != Jeep || o.Kind == Bridge || o.Kind == BarbedWire {
			continue
		}
		if (o.Kind == DragonTeeth || o.Kind == Hedgehog) && u.Infantry() {
			continue
		}
		if o.Blocks(p, radius) {
			return false
		}
	}
	return true
}

// Rain slows traffic immediately. Saturated ground stays soft after
// the shower ends, especially away from surfaced roads.
func (w *World) surfaceSpeeds(u *Unit) Spec {
	s := u.Spec()
	a := w.weather()
	s.Road *= 1 - .12*a.Rain - .06*a.Wetness
	s.Field *= 1 - .12*a.Rain - .30*a.Wetness
	return s
}

// Route planning and driving use the same surface speeds in metres per second.
func (w *World) groundSpeed(p Vec, s Spec) float64 {
	b := w.Battle
	if w.Winter() {
		return w.winterSpeed(p, s)
	}
	if w.Road(p) {
		return s.Road
	}
	if b == nil {
		return s.Field
	}
	if b.Number >= 1 && b.Number <= 5 && p.Sub(b.Landfall).Len() < 200 {
		return min(s.Road, s.Field*8.6/7)
	}
	switch w.Tile(TileAt(p)).Terrain {
	case "forest", "relief":
		return s.Field * 2.3 / 7
	case "bocage":
		return s.Field * 3.35 / 7
	case "marsh":
		return s.Field / 2
	}
	return s.Field
}

func (w *World) terrainSpeed(u *Unit) float64 {
	if u.Landing {
		return SailingSpeed
	}
	limit := w.groundSpeed(u.Pos, w.surfaceSpeeds(u))
	b := w.Battle
	if b == nil {
		return limit
	}
	if b.Number == 28 && !b.Done[0] {
		limit *= .5
	}
	if b.Flail && u.Role == "CRAB" && len(b.Mines) > 0 && u.Pos.Sub(w.goal(0)).Len() < 100 {
		limit = .56
	}
	return limit
}

// ClosedCrossing includes a margin so cached terrain tiles can track
// construction and destruction even when their centre is on dry ground.
func (w *World) ClosedCrossing(p Vec, margin float64) bool {
	b := w.Battle
	if b.Winter != nil && b.BridgeHP <= 0 {
		return p.Sub(winterDeck(b.WinterMission)).Len() < deckRadius+margin
	}
	if (b.WinterMission == 5 || b.WinterMission == 10) && b.BridgeHP <= 0 {
		return p.Sub(w.goal(len(b.Done)-1)).Len() < 180+margin
	}
	switch b.Number {
	case 41:
		return (!b.Done[1] && (b.Field == nil || b.Raids < 4) || b.BridgeHP <= 0) && p.Sub(w.goal(1)).Len() < 500+margin
	case 43:
		return (!b.Done[0] || b.BridgeHP <= 0) && p.Sub(w.goal(2)).Len() < 500+margin
	case 30:
		return b.BridgeHP <= 0 && p.Sub(w.goal(2)).Len() < 150+margin
	case 15:
		return b.BridgeHP <= 0 && p.Sub(w.goal(0)).Len() < 60+margin
	}
	return false
}
