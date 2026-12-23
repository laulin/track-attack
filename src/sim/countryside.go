package sim

import (
	"math"
	"math/rand/v2"
)

// Rural models share collision, shell damage and map symbols with the
// existing building, tree and soft cover kinds.
type RuralModel uint8

const (
	Farmhouse RuralModel = iota + 1
	Barn
	Byre
	AppleTree
	Haystack
)

// Shorter farmhouses have a full upper storey. A long farmhouse
// has a loft under the roof instead.
func (o Object) Eaves() float64 {
	switch o.Rural {
	case Farmhouse:
		if o.D <= 15 {
			return 5.65
		}
		return 3.1
	case Byre:
		return 2.7
	default:
		return 3.7
	}
}

func (o Object) RoofHeight() float64 { return o.Eaves() + o.W*.39 }

type PlotUse uint8

const (
	Farm PlotUse = iota
	Orchard
	Hayfield
)

type Plot struct {
	Vec
	Axis  Vec // local -X looks down the drive
	Drive float64
	Use   PlotUse
}

// Keep grass out of the earthen yard and its wheel tracks.
func (p *Plot) InYard(v Vec) bool {
	if p == nil || p.Use != Farm {
		return false
	}
	d := v.Sub(p.Vec)
	x, z := p.Axis.dot(d), math.Abs(cross(p.Axis, d))
	return math.Abs(x) < 15.5 && z < 14.5 || x < 0 && x > -p.Drive && z < 2.2
}

// Reserve all operations at once so the landscape stays put across missions.
func (a *Atlas) reserveApproaches() {
	reserve := func(p Vec) {
		for _, id := range tiles(p, p, 100) {
			f := a.features(id)
			f.approaches = append(f.approaches, p)
		}
	}
	for j, op := range a.Missions {
		reserve(op.Start.Pos())
		for _, g := range op.Objectives {
			reserve(g.XY.Pos())
		}
		for _, g := range op.Enemies {
			reserve(g.XY.Pos())
		}
		for _, d := range depotSites[j+1] {
			reserve(d.XY.Pos())
		}
	}
}

// Choose a clearing that belongs entirely to one tile. Even a demolished
// obstacle reserves its original footprint when the tile is paged back in.
func (t *Tile) clearing(f *features, p Vec, radiusM float64) bool {
	if f != nil {
		for _, v := range f.approaches {
			if v.Sub(p).Len() < 100 {
				return false
			}
		}
		for _, l := range f.sites {
			if l.Pos().Sub(p).Len() < radius(l.Type)+radiusM+10 {
				return false
			}
		}
		for _, strips := range [][]Strip{f.roads, f.water} {
			for _, s := range strips {
				if s.Distance(p) < radiusM+s.Width/2+6 {
					return false
				}
			}
		}
	}
	for _, o := range t.Objects {
		if o.Vec.Sub(p).Len() < radiusM+math.Hypot(o.W, o.D)/2 {
			return false
		}
	}
	return true
}

func (t *Tile) countryside(a *Atlas, id TileID, base int, place func(int, Object)) {
	switch t.Terrain {
	case "field", "bocage", "plain", "relief":
	default:
		return
	}
	r := rand.New(rand.NewPCG(uint64(base), 1944))
	roads, _ := a.Strips(id)
	plain := t.Terrain == "plain"
	farmChance := .09
	if len(roads) > 0 {
		farmChance = .54
	}
	if plain {
		farmChance *= .65
	}
	roll := r.Float64()
	use, clearance := Farm, 31.
	switch {
	case roll >= farmChance+.39:
		return
	case roll >= farmChance+.20 || plain && roll >= farmChance:
		use, clearance = Hayfield, 20
	case roll >= farmChance:
		use, clearance = Orchard, 29
	}
	for range 10 {
		p := id.Center().Add(V(r.Float64()*164-82, r.Float64()*164-82))
		if !t.clearing(a.index[id], p, clearance) {
			continue
		}
		plot := &Plot{Vec: p, Use: use, Axis: Forward(r.Float64() * math.Pi * 2)}
		if use == Farm && len(roads) > 0 {
			var road Vec
			distance := math.Inf(1)
			for _, s := range roads {
				q := s.Closest(p)
				if d := q.Sub(p).Len(); d < distance {
					distance, road = d, q
				}
			}
			if distance > 120 || TileAt(road) != id || !t.openDrive(a, p, road) {
				continue
			}
			plot.Axis, plot.Drive = p.Sub(road).Unit(), distance
		}
		t.Plot = plot
		plot.populate(plain, r, place)
		return
	}
}

func (t *Tile) openDrive(a *Atlas, p, q Vec) bool {
	lane := Strip{p, q, 4}
	for _, o := range t.Objects {
		if lane.Distance(o.Vec) < math.Hypot(o.W, o.D)/2+lane.Width/2 {
			return false
		}
	}
	axis, length := p.Sub(q).Unit(), p.Sub(q).Len()
	for d := 0.; d < length; d += 4 {
		v := q.Add(axis.Mul(d))
		if _, ok := a.Site(v); ok || a.river(v, 4) {
			return false
		}
	}
	return true
}

func (p Plot) populate(plain bool, r *rand.Rand, place func(int, Object)) {
	side := V(-p.Axis.Z, p.Axis.X)
	at := func(x, z float64) Vec { return p.Vec.Add(p.Axis.Mul(x)).Add(side.Mul(z)) }
	// Keep the original vegetation and street frontage slots untouched.
	building := func(i int, model RuralModel, v, axis Vec, w, d float64) {
		place(800+i, Object{Rect: Rect{v, w, d}, Kind: House, Rural: model, Axis: axis, HP: 80})
	}
	apple := func(i int, x, z float64) {
		v := at(x+r.Float64()-.5, z+r.Float64()-.5)
		place(810+i, Object{Rect: Rect{v, .85, .85}, Kind: Tree, Rural: AppleTree, HP: 24})
	}
	switch p.Use {
	case Farm:
		sign := float64(2*r.IntN(2) - 1)
		bank := side.Mul(sign)
		building(0, Farmhouse, at(14, r.Float64()*6-3), p.Axis, 7, 14+float64(r.IntN(4))*2)
		building(1, Barn, at(-3, 0).Add(bank.Mul(17)), bank, 8, 16+float64(r.IntN(5)))
		if plain || r.IntN(3) == 0 {
			building(2, Byre, at(-4, 0).Sub(bank.Mul(17)), bank.Mul(-1), 6, 16)
		} else {
			for i := range 4 {
				apple(i, float64(i*8-14), -17*sign)
			}
		}
	case Orchard:
		for i := range 16 {
			apple(i, float64(i%4)*9-13.5, float64(i/4)*9-13.5)
		}
	case Hayfield:
		for i := range 3 + r.IntN(4) {
			v := at(float64(i%3)*10-10+r.Float64()*3-1.5, float64(i/3)*11-6+r.Float64()*3-1.5)
			place(830+i, Object{Rect: Rect{v, 3.8, 3.8}, Kind: Hedge, Rural: Haystack, HP: 12})
		}
	}
}
