package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// A field owns its index and routing graph. Only the seed is persisted.
// Use the same metric coordinate system as the other large maps.
func (w *World) Atlas() *Atlas {
	if w.atlas != nil {
		return w.atlas
	}
	return Normandy
}

func (a *Atlas) Bounds() (Vec, Vec) {
	if a.Winter && !a.Generated {
		return V(0, winterNorth), V(28000, Depth)
	}
	if a.Generated {
		return V(18500, 12500), V(23500, 17500)
	}
	return Vec{}, V(Width, Depth)
}

func (a *Atlas) Inside(p Vec) bool {
	lo, hi := a.Bounds()
	return p.X >= lo.X && p.Z >= lo.Z && p.X <= hi.X && p.Z <= hi.Z
}

func (a *Atlas) sea(p Vec) bool { return !a.Generated && !a.Winter && Sea(p) }

func (a *Atlas) Sector(p Vec) string {
	if a.Winter && !a.Generated {
		return fmt.Sprintf("%c%d", 'A'+min(13, max(0, int(p.X/2000))), min(13, max(1, 1+int((p.Z-winterNorth)/2000))))
	}
	if !a.Generated {
		return Sector(p)
	}
	lo, hi := a.Bounds()
	return fmt.Sprintf("%c%d", 'A'+min(9, max(0, int((p.X-lo.X)/500))), 1+min(9, max(0, int((hi.Z-p.Z)/500))))
}

// Generate all five potential sites even on a shorter mission. Changing
// the number of objectives, time or loadout leaves the geography intact.
func (w *World) generateField(seed uint64, n int) *skirmishRoad {
	r := rand.New(rand.NewPCG(seed, 0xF1E1D))
	a := &Atlas{Generated: true, Winter: w.Battle.Skirmish.Winter, index: map[TileID]*features{}, Places: map[string]Vec{}}
	w.atlas = a
	lo, hi := a.Bounds()
	center := lo.Add(hi).Mul(.5)
	origin := center.Add(V(r.Float64()*410-205, r.Float64()*410-205))
	yaw := r.Float64() * 2 * math.Pi
	dir := Forward(yaw)
	start := &skirmishRoad{points: []Vec{origin}}
	for i := range start.column {
		start.column[i] = origin.Sub(dir.Mul(10 * float64(i)))
	}

	// Scatter the objectives around the assembly area. Require multiple
	// approaches even with only three objectives and leave room for reserves.
	var sites []Vec
	for len(sites) < 5 {
		p := origin.Add(Forward(r.Float64() * 2 * math.Pi).Mul(770 + 730*r.Float64()))
		if !separateSite(sites, p) {
			continue
		}
		if len(sites) == 2 && math.Abs(cross(sites[1].Sub(sites[0]).Unit(), p.Sub(sites[0]))) < 380 {
			continue
		}
		sites = append(sites, p)
	}
	start.points = append(start.points, sites[:n]...)

	// The column forms up on a straight stretch. One or two lateral
	// junctions link the outer villages to the main road.
	front, rear := origin.Add(dir.Mul(320)), origin.Sub(dir.Mul(230))
	hubs := []Vec{front, rear}
	for i := range 1 + r.IntN(2) {
		hubs = append(hubs, origin.Add(Forward(yaw+float64(1-i*2)*(1.2+r.Float64()*.72)).Mul(330+180*r.Float64())))
	}
	depots := []Vec{hubs[2], rear, origin.Add(dir.Mul(210))}
	if len(hubs) > 3 && r.IntN(2) == 0 {
		depots[1] = hubs[3]
	}
	r.Shuffle(2, func(i, j int) { depots[i], depots[j] = depots[j], depots[i] })
	start.sites = []DepotSite{
		{"Forward workshop", atlasXY(depots[0]), Workshop, 0},
		{"Ammunition depot", atlasXY(depots[1]), AmmoDepot, 0},
		{"Army camp", atlasXY(depots[2]), VehiclePark, 0},
	}

	a.scatterTerrain(r, origin)
	// Some sectors have a river. Roads over it are traversable crossings.
	if r.IntN(4) != 0 {
		vertical := r.IntN(2) == 0
		offset := float64(1-2*r.IntN(2)) * (730 + 480*r.Float64())
		var prev Vec
		var river []Strip
		clear := true
		positions := append(sites, depots...)
		for i := range 21 {
			d := V(float64(i*250-2500), offset+150*math.Sin(float64(i)*.56)+r.Float64()*75)
			if vertical {
				d.X, d.Z = d.Z, d.X
			}
			p := center.Add(d)
			if i > 0 {
				section := Strip{prev, p, 16}
				for _, site := range positions {
					if section.Distance(site) < 65 {
						clear = false
					}
				}
				river = append(river, section)
			}
			prev = p
		}
		if clear {
			for _, section := range river {
				a.add(section, "river")
			}
		}
	}

	// Leave the first 300 m straight, with no buildings in the firing lane.
	width := 7.
	if a.Winter {
		width = 8
	}
	a.add(Strip{rear, front, width}, "road")
	for _, hub := range hubs[2:] {
		a.highway(Strip{hub, hubs[r.IntN(2)], 6})
	}
	nearest := func(p Vec, points []Vec) Vec {
		best := points[0]
		for _, q := range points[1:] {
			if q.Sub(p).Len() < best.Sub(p).Len() {
				best = q
			}
		}
		return best
	}
	names := []string{"La Verrière", "Bellecombe", "Le Pré Haut", "Valbrun", "Les Ormes", "La Croix Blanche", "Les Forges", "Rochefort", "La Grange", "Pontclair", "Le Moulin", "Le Tilleul", "La Basse Cour", "Les Saules", "Montbray"}
	if a.Winter {
		names = []string{"Noville", "Foy", "Bizory", "Longvilly", "Magéret", "Neffe", "Wardin", "Marvie", "Lutrebois", "Sibret", "Champs", "Longchamps", "Flamierge", "Bertogne", "Chenogne"}
	}
	r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	for i, p := range sites {
		hub := nearest(p, hubs)
		a.highway(Strip{hub, p, 6})
		// Side roads offer a choice of approaches between objectives.
		if i > 0 && (i == 1 || r.IntN(4) != 0) {
			a.highway(Strip{p, nearest(p, sites[:i]), 5})
		}
		out := p.Sub(origin).Unit()
		a.highway(Strip{p, p.Add(out.Mul(410 + 200*r.Float64())), 5})
		if i > 1 && r.IntN(3) == 0 {
			continue
		}
		kind := "VL"
		if r.IntN(4) == 0 {
			kind = "BG"
		}
		a.addSettlement(fmt.Sprintf("V%d", i), names[i], kind, p)
	}
	a.finishRoads()
	return start
}

func (a *Atlas) addSettlement(id, name, kind string, p Vec) {
	l := Place{ID: id, Name: name, Type: kind, X: p.X, Y: Depth - p.Z}
	a.Locations = append(a.Locations, l)
	a.Places[l.ID] = p
	for _, t := range tiles(p, p, radius(l.Type)) {
		a.features(t).sites = append(a.features(t).sites, l)
	}
}

func (a *Atlas) finishRoads() {
	for _, l := range a.Locations {
		a.streets(l)
	}
	a.junctions()
	a.signposts(a.axes)
	a.frontages()
}

func (a *Atlas) scatterTerrain(r *rand.Rand, origin Vec) {
	lo, _ := a.Bounds()
	// Irregular woods, hedgerows and open fields. Tile contents use the
	// same seed, including outside these larger patches.
	for range 24 {
		p := lo.Add(V(5000*r.Float64(), 5000*r.Float64()))
		z := Zone{Type: []string{"forest", "bocage", "plain", "field"}[r.IntN(4)]}
		size := 220 + 540*r.Float64()
		for j := range 12 {
			z.Polygon = append(z.Polygon, atlasXY(p.Add(Forward(float64(j)*math.Pi/6).Mul(size*(.6+.5*r.Float64())))))
		}
		if a.Winter {
			// Keep the staging area open and leave broad gaps between stands.
			if p.Sub(origin).Len() > size+100 && z.Type != "plain" {
				a.addWoods(z)
			}
		} else {
			a.Zones = append(a.Zones, z)
		}
	}
}
