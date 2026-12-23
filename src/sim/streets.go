package sim

import (
	"math"
	"sort"
	"strings"
)

// Keep the long axes for scenario selection. The strips themselves follow
// the bends, so wheels, sight lines, route orders and the map agree.
type roadAxis struct {
	Strip
	points []Vec
}

func (r roadAxis) at(from Vec, metres float64) Vec {
	if len(r.points) == 0 {
		end := r.B
		if from == r.B {
			end = r.A
		}
		return from.Add(end.Sub(from).Unit().Mul(metres))
	}
	t := metres / r.B.Sub(r.A).Len()
	if from == r.B {
		t = 1 - t
	}
	u := t * float64(len(r.points)-1)
	i := min(int(u), len(r.points)-2)
	return r.points[i].Add(r.points[i+1].Sub(r.points[i]).Mul(u - float64(i)))
}

func (a *Atlas) highway(s Strip) {
	for i, r := range a.axes {
		if r.A == s.A && r.B == s.B || r.A == s.B && r.B == s.A {
			if a.Generated && r.Width < s.Width {
				a.axes[i].Width = s.Width
				for j, p := range r.points[1:] {
					a.add(Strip{r.points[j], p, s.Width}, "road")
				}
			}
			return
		}
	}
	d := s.B.Sub(s.A)
	length := d.Len()
	side := V(-d.Z, d.X).Unit()
	// Hold the approaches to towns, causeways, bridges and services fixed.
	n := max(1, int(math.Round(length/54)))
	r := roadAxis{Strip: s, points: []Vec{s.A}}
	phase := math.Sin((s.A.X+s.B.X)*.013+(s.A.Z+s.B.Z)*.023) * math.Pi
	for i := 1; i < n; i++ {
		t := float64(i) / float64(n)
		p := s.A.Add(d.Mul(t))
		clearance := min(t, 1-t)*length - 125
		for j := 1; j <= len(a.Missions); j++ {
			for _, depot := range depotSites[j] {
				if depot.Kind == FuelDepot {
					continue
				} // Preserve legacy skirmish geometry.
				clearance = min(clearance, depot.XY.Pos().Sub(p).Len()-48)
			}
		}
		if clearance > 0 && !a.river(p, 55) && !a.Coastal(TileAt(p)) && a.terrain(p) != "marsh" {
			sway := 19*math.Sin(t*length/146+phase) + 9*math.Sin(t*length/79-phase)
			p = p.Add(side.Mul(sway * min(1, clearance/190)))
		}
		r.points = append(r.points, p)
	}
	r.points = append(r.points, s.B)
	a.axes = append(a.axes, r)
	if !a.Generated {
		return
	}
	for i, p := range r.points[1:] {
		a.add(Strip{r.points[i], p, s.Width}, "road")
	}
}

func (l Place) Settlement() bool {
	switch l.Type {
	case "GV", "VM", "VL", "BG", "PO":
		return true
	}
	return false
}

// A short high street through the centre, with side streets that stop
// at the banks. Larger towns get successive blocks and connecting lanes.
func (a *Atlas) streets(l Place) {
	center := l.Pos()
	var axis Vec
	for _, s := range a.features(TileAt(center)).roads {
		if s.Distance(center) < .1 {
			axis = s.B.Sub(s.A).Unit()
			break
		}
	}
	if axis == (Vec{}) {
		return
	}
	cross := V(-axis.Z, axis.X)
	extent := radius(l.Type) * .86
	dry := func(p Vec) bool { return Inside(p) && !a.sea(p) && !a.river(p, 5) }
	lane := func(from, to Vec) Vec {
		if !dry(from) {
			return from
		}
		d := to.Sub(from)
		last := from
		for k := 8.; k < d.Len()+8; k += 8 {
			p := from.Add(d.Unit().Mul(min(k, d.Len())))
			if !dry(p) {
				break
			}
			last = p
		}
		if last.Sub(from).Len() > 14 {
			a.add(Strip{from, last, 4.6}, "road")
			return last
		}
		return from
	}
	// Follow the actual centreline where a through road already exists.
	// Otherwise extend the high street block by block across dry ground.
	for _, side := range []float64{-1, 1} {
		dir := axis.Mul(side)
		var rows [2][]Vec
		p := center
		for x := 0.; x < extent-24; x += 72 + 12*math.Sin(x+center.X) {
			if x > 0 {
				target := center.Add(dir.Mul(x))
				q, found := a.parallelRoad(target, dir)
				if found {
					p = q
				} else {
					p = lane(p, target)
					if p.Sub(target).Len() > 1 {
						break
					}
				}
			}
			for k, bank := range []float64{-1, 1} {
				span := math.Sqrt(extent*extent-x*x) * (.76 + .16*math.Cos(center.Z+x*bank))
				branch := cross.Mul(bank).Add(axis.Mul(.12 * math.Sin(x+center.X))).Unit()
				end := lane(p, p.Add(branch.Mul(span)))
				var row []Vec
				for y := 64.; y < end.Sub(p).Len()-4; y += 76 {
					q := p.Add(branch.Mul(y))
					if len(row) < len(rows[k]) {
						lane(q, rows[k][len(row)])
					}
					row = append(row, q)
				}
				rows[k] = row
			}
		}
	}
}

func (a *Atlas) parallelRoad(target, dir Vec) (Vec, bool) {
	var p Vec
	best := 22.
	roads, _ := a.Strips(TileAt(target))
	for _, s := range roads {
		if s.Width < 5 || math.Abs(s.B.Sub(s.A).Unit().dot(dir)) < .9 {
			continue
		}
		q := s.Closest(target)
		if d := q.Sub(target).Len(); d < best {
			best, p = d, q
		}
	}
	return p, best < 22
}

func cross(a, b Vec) float64 { return a.X*b.Z - a.Z*b.X }

// Split both roads at precisely the same point, including T junctions.
// The graph is immutable and shared across all vehicles and operations.
func (a *Atlas) junctions() {
	cuts := map[Strip][]Vec{}
	for _, f := range a.index {
		for i, s := range f.roads {
			for _, t := range f.roads[:i] {
				d, e := s.B.Sub(s.A), t.B.Sub(t.A)
				den := cross(d, e)
				if math.Abs(den) < 1e-8 {
					for _, p := range []Vec{t.A, t.B} {
						if s.Distance(p) < .001 {
							cuts[s] = append(cuts[s], p)
						}
					}
					for _, p := range []Vec{s.A, s.B} {
						if t.Distance(p) < .001 {
							cuts[t] = append(cuts[t], p)
						}
					}
					continue
				}
				u, v := cross(t.A.Sub(s.A), e)/den, cross(t.A.Sub(s.A), d)/den
				if u < -1e-8 || u > 1+1e-8 || v < -1e-8 || v > 1+1e-8 {
					continue
				}
				p := s.A.Add(d.Mul(u))
				for _, q := range []Vec{s.A, s.B, t.A, t.B} {
					if q.Sub(p).Len() < .001 {
						p = q
						break
					}
				}
				cuts[s] = append(cuts[s], p)
				cuts[t] = append(cuts[t], p)
			}
		}
		f.roads = nil
	}
	roads := a.Roads
	a.Roads = nil
	a.links = map[Vec][]Vec{}
	// Mission approaches can overlap a mapped road. Keep the wider strip.
	var unique []Strip
	byEnds := map[[2]Vec]int{}
	for _, s := range roads {
		points := append(cuts[s], s.B)
		sort.Slice(points, func(i, j int) bool { return points[i].Sub(s.A).Len() < points[j].Sub(s.A).Len() })
		last := s.A
		for _, p := range points {
			if p.Sub(last).Len() < .001 {
				continue
			}
			if i, ok := byEnds[[2]Vec{last, p}]; ok {
				unique[i].Width = max(unique[i].Width, s.Width)
			} else {
				byEnds[[2]Vec{last, p}] = len(unique)
				byEnds[[2]Vec{p, last}] = len(unique)
				unique = append(unique, Strip{last, p, s.Width})
			}
			last = p
		}
	}
	for _, s := range unique {
		a.add(s, "road")
		a.links[s.A] = append(a.links[s.A], s.B)
		a.links[s.B] = append(a.links[s.B], s.A)
	}
}

type Sign struct {
	Pos, Approach Vec
	Name          string
	Direction     bool
}

func (a *Atlas) sign(l Place, s Strip, at, approach Vec, direction bool) {
	name, _, _ := strings.Cut(l.Name, " (")
	name, _, _ = strings.Cut(name, " /")
	p := at.Add(V(-approach.Z, approach.X).Mul(s.Width/2 + 1.6))
	if !Inside(p) || a.sea(p) || a.road(p, 1) || a.river(p, 2) {
		return
	}
	f := a.features(TileAt(p))
	for _, sign := range f.signs {
		if sign.Pos.Sub(p).Len() < 14 {
			return
		}
	}
	f.signs = append(f.signs, Sign{p, approach, name, direction})
}

func (a *Atlas) signposts(routes []roadAxis) {
	for _, s := range a.Roads {
		if s.Width < 5 {
			continue
		}
		for _, l := range a.features(TileAt(s.A)).sites {
			if !l.Settlement() {
				continue
			}
			r := radius(l.Type) * .96
			in, out := s.A, s.B
			if in.Sub(l.Pos()).Len() > r {
				in, out = out, in
			}
			if in.Sub(l.Pos()).Len() > r || out.Sub(l.Pos()).Len() <= r {
				continue
			}
			dir := in.Sub(out).Unit()
			toCenter := l.Pos().Sub(out)
			offset := toCenter.dot(dir) - math.Sqrt(max(0, r*r-math.Pow(cross(toCenter, dir), 2)))
			a.sign(l, s, out.Add(dir.Mul(offset)), dir, false)
		}
	}
	for _, r := range routes {
		for _, from := range []Vec{r.A, r.B} {
			if r.B.Sub(r.A).Len() < 250 {
				continue
			}
			dest := r.B
			if from == r.B {
				dest = r.A
			}
			if l, ok := a.Site(dest); ok && l.Pos() == dest && l.Settlement() && len(a.links[from]) >= 3 {
				next := r.points[1]
				if from == r.B {
					next = r.points[len(r.points)-2]
				}
				approach := next.Sub(from)
				at := from.Add(approach.Unit().Mul(min(20, approach.Len())))
				a.sign(l, r.Strip, at, approach.Unit(), true)
			}
		}
	}
}

// Reserve plots on both verges before paging in any tiles. In particular,
// two streets on opposite sides of a tile boundary cannot sell the same lot.
func (a *Atlas) frontages() {
	churches := map[string]bool{}
	// Leave the service yards, minefields and fort aprons open.
	type yard struct {
		center Vec
		radius float64
	}
	yards := map[TileID][]yard{}
	reserve := func(p Vec, radius float64) {
		for _, t := range tiles(p, p, radius) {
			yards[t] = append(yards[t], yard{p, radius})
		}
	}
	for j, op := range a.Missions {
		for _, d := range depotSites[j+1] {
			reserve(d.XY.Pos(), 24)
		}
		for _, g := range op.Enemies {
			if strings.Contains(g.Composition, "MINE") {
				reserve(g.XY.Pos(), 62)
			} else if strings.Contains(g.Composition, "BUNK") {
				reserve(g.XY.Pos(), 24)
			}
		}
	}
	for _, s := range a.Roads {
		dir := s.B.Sub(s.A).Unit()
		n := int(s.B.Sub(s.A).Len() / 16)
		for i := range n {
			mid := s.A.Add(s.B.Sub(s.A).Mul((float64(i) + .5) / float64(n)))
			for _, side := range []float64{-1, 1} {
				normal := V(dir.Z, -dir.X).Mul(side)
				p := mid.Add(normal.Mul(s.Width/2 + 8.1 + math.Sin(mid.X+side*mid.Z)))
				l, ok := a.Site(p)
				if !ok || !l.Settlement() && l.ID != "ARDENNE" && l.ID != "BRECOURT" {
					continue
				}
				dist := p.Sub(l.Pos()).Len()
				if !Inside(p) || dist < 16 || a.sea(p) || a.river(p, 9) || a.road(p, 6.8) {
					continue
				}
				clear := true
				for _, yard := range yards[TileAt(p)] {
					if yard.center.Sub(p).Len() < yard.radius {
						clear = false
					}
				}
				for _, t := range tiles(p, p, 17) {
					f := a.index[t]
					if f == nil {
						continue
					}
					for _, o := range f.lots {
						if p.Sub(o.Vec).Len() < 15.5 {
							clear = false
							break
						}
					}
					for _, sign := range f.signs {
						if p.Sub(sign.Pos).Len() < 9 {
							clear = false
						}
					}
				}
				if !clear {
					continue
				}
				if a.Coastal(TileAt(p)) {
					for _, x := range []float64{-6, 6} {
						for _, z := range []float64{-7, 7} {
							if a.sea(p.Add(normal.Mul(x)).Add(dir.Mul(z))) {
								clear = false
							}
						}
					}
				}
				if !clear {
					continue
				}
				f := a.features(TileAt(p))
				o := Object{Rect: Rect{p, 9, 10.8}, Axis: normal, Kind: House, HP: 80}
				if !churches[l.ID] && dist < 65 {
					churches[l.ID] = true
					o.Kind, o.HP = Church, 120
				}
				o.Protected = l.ID == "ARDENNE" || l.ID == "LISIEUX" && o.Kind == Church
				f.lots = append(f.lots, o)
			}
		}
	}
}
