package sim

import "strings"

// Strategic estimates are deliberately independent of unreported units.
type Territory struct {
	boundary []Vec
	front    *Front
	areas    []controlArea
	Labels   []SectorLabel
	day      int
	winter   bool
}
type SectorLabel struct {
	Pos   Vec
	Force string
}
type controlArea struct {
	center Vec
	radius float64
	side   byte
}

func (a *Atlas) Territory(op Operation, b *Battle) *Territory {
	if a.Generated || !a.Winter && (len(op.ID) != 3 || op.ID[0] != 'M') {
		return nil
	}
	t := &Territory{winter: a.Winter}
	if a.Winter {
		for _, l := range a.Locations {
			if side := a.Control(l, op.Phase); side != 0 {
				t.areas = append(t.areas, controlArea{l.Pos(), 2400, side})
			}
		}
		return t
	}
	n := operationNumber(op.ID)
	if n < 1 || n > len(Normandy.Missions) {
		return nil
	}
	t.day = days[n]
	t.front = FrontFor(op)
	if t.front != nil {
		for _, p := range t.front.Line {
			t.boundary = append(t.boundary, p.Pos())
		}
		// Close the dated front through the Allied rear. June's first
		// lodgement does not yet include the Cotentin peninsula.
		switch {
		case t.day < 630:
			t.boundary = append(t.boundary, V(30000, 0), V(9000, 0))
		case t.day < 808:
			t.boundary = append(t.boundary, V(31500, 0), V(0, 0), V(0, t.boundary[0].Z))
		default:
			t.boundary = append(t.boundary, V(35000, 0), V(0, 0), V(0, Depth), V(t.boundary[0].X, Depth))
		}
	} else {
		for _, beach := range Normandy.Missions[:LastLanding] {
			p := beach.Objectives[0].XY.Pos()
			radius := 350. + float64(t.day-606)*680
			t.areas = append(t.areas, controlArea{p, radius + 320, 'C'}, controlArea{p, radius, 'A'})
		}
	}
	// Label only known landing sectors and the local staging area. There
	// are no reliable boundaries between adjacent Allied armies in the atlas.
	if t.day < 630 {
		for i, beach := range a.Missions[:LastLanding] {
			p := beach.Objectives[0].XY.Pos()
			t.Labels = append(t.Labels, SectorLabel{p, []string{"US", "US", "UK", "CAN", "UK"}[i]})
		}
	}
	if n > LastLanding {
		p := AssemblySite(n).XY.Pos()
		force := "Allies"
		if strings.Contains(op.Unit, "(US)") && !strings.Contains(op.Unit, "Canadian") {
			force = "US"
		} else if strings.Contains(op.Unit, "Canadian") && !strings.Contains(op.Unit, "(US)") {
			force = "CAN"
		}
		// The initial friendly perimeter is independent of camp ownership.
		t.areas = append(t.areas, controlArea{p, 520, 'A'})
		t.Labels = append(t.Labels, SectorLabel{p, force})
	}
	if t.front == nil {
		// Mark known enemy strongpoints inland without disclosing garrisons.
		for _, name := range []string{"CAEN", "CHERBOURG", "SAINT-LO", "FALAISE", "ROUEN"} {
			if p, ok := a.Places[name]; ok && t.At(p) == 0 {
				t.areas = append(t.areas, controlArea{p, 1250, 'D'})
			}
		}
	}
	if b != nil && b.Number == n {
		for _, r := range b.History {
			if r.Day <= t.day && r.Day > 0 && dayGap(r.Day, t.day) <= 7 && r.Number > 0 && r.Number <= len(Normandy.Missions) {
				t.secured(r.Number, r.Achieved)
			}
		}
		t.secured(n, b.Done)
		if b.Occupation > 0 {
			if d, ok := defended[n]; ok {
				side := byte('C')
				if b.Occupation >= OccupationTicks {
					side = 'D'
				}
				t.areas = append(t.areas, controlArea{op.Objectives[d.objective].XY.Pos(), 420, side})
			}
		}
	}
	return t
}
func (t *Territory) secured(n int, done []bool) {
	for i, g := range Normandy.Missions[n-1].Objectives {
		if i >= len(done) || !done[i] || g.Type != "P" || destructionTargets[n*10+i] != nil {
			continue
		}
		switch n*10 + i {
		case 70, 72, 91, 120, 121, 141, 160, 262, 320, 321, 322, 351, 361, 450:
			continue
		}
		t.areas = append(t.areas, controlArea{g.XY.Pos(), 360, 'A'})
	}
}
func (t *Territory) At(p Vec) byte {
	if t == nil || !t.winter && (!Inside(p) || Sea(p)) {
		return 0
	}
	var side byte
	best := 2400. * 2400
	for i := len(t.areas) - 1; i >= 0; i-- {
		a := t.areas[i]
		d := a.center.Sub(p)
		if ds := d.dot(d); ds <= a.radius*a.radius {
			if !t.winter {
				return a.side
			}
			if ds < best {
				best, side = ds, a.side
			}
		}
	}
	if t.winter {
		return side
	}
	if t.front == nil {
		return 0
	}
	for i := 1; i < len(t.front.Line); i++ {
		if (Strip{t.boundary[i-1], t.boundary[i], 0}).Distance(p) < 360 {
			return 'C'
		}
	}
	if inPoly(p, t.boundary, func(p Vec) Vec { return p }) {
		return 'A'
	}
	return 'D'
}
