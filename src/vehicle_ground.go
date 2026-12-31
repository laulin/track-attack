package main

import (
	"math"
	"trackattack/src/sim"
)

// These are the surfaces drawn by landscape, road and bridge, in metres.
const (
	fieldHeight    = -.1
	roadHeight     = 0.
	shoulderHeight = -.018
	shoulderWidth  = .95
	bridgeHeight   = .08
	deckHeight     = .48
)

// Ease onto the raised road layers from inside their edges. At a junction
// the topmost strip wins. Bridge sections can extend beyond the riverbank.
func surfaceHeight(w *sim.World, pos sim.Vec) float64 {
	id := sim.TileAt(pos)
	roads, water := w.Atlas().Strips(id)
	height := fieldHeight
	for _, road := range roads {
		margin := road.Width/2 - road.Distance(pos)
		if margin < -sim.BridgeShoulder {
			continue
		}
		if len(water) > 0 {
			for span := range road.Sections(id) {
				if span.Distance(pos) > road.Width/2+sim.BridgeShoulder || !span.SpansWater(water) {
					continue
				}
				// Interior cuts have square ends, unlike road endpoints.
				along := span.B.Sub(span.A)
				from := pos.Sub(span.A)
				d := from.X*along.X + from.Z*along.Z
				if d < 0 && span.A != road.A || d > along.X*along.X+along.Z*along.Z && span.B != road.B {
					continue
				}
				if !w.ClosedCrossing(span.A.Add(span.B).Mul(.5), 0) {
					return bridgeHeight
				}
			}
		}
		verge := smooth((margin + shoulderWidth) / .45)
		paving := smooth(margin / .25)
		height = max(height, fieldHeight+(shoulderHeight-fieldHeight)*verge+(roadHeight-shoulderHeight)*paving)
	}
	return height
}

// Sample the actual tire positions and the ends of each track's ground
// run. A single raised shoulder must not lift the opposite side into air.
type footprint []sim.Vec

func (m *mesh) contact(x, z float64) {
	m.contacts = append(m.contacts, sim.V(x+m.origin.x, z+m.origin.z))
}

func (f footprint) height(w *sim.World, pos sim.Vec, yaw float64) float64 {
	if len(f) == 0 {
		return surfaceHeight(w, pos)
	}
	sn, cs := math.Sincos(yaw)
	h := bridgeHeight
	for _, v := range f {
		q := pos.Add(sim.V(cs*v.X-sn*v.Z, sn*v.X+cs*v.Z))
		h = min(h, surfaceHeight(w, q))
		if h == fieldHeight {
			break
		}
	}
	return h
}

func (s *scene) chassisHeight(w *sim.World, v pose, yaw float64) float64 {
	u := v.unit
	if u.Landing && u.Craft != nil {
		c := u.Craft
		if c.Sunk {
			return deckHeight - 1.85
		}
		if c.Beached {
			// Descend with the bow ramp on the way out of the landing craft.
			return fieldHeight + (deckHeight-fieldHeight)*smooth(c.Exit().Sub(v.pos).Len()/3)
		}
		if u != w.Player() {
			return deckHeight + craftHeave(w.Tick, v.pos)
		}
		return deckHeight
	}
	if m := s.vehicles[modelID(u)]; m != nil {
		return m.contacts.height(w, v.pos, yaw)
	}
	return surfaceHeight(w, v.pos)
}

// Keep the exterior, the onboard hull and the crew on the same datum.
// Fixed emplacements and infantry retain their original placement.
func (s *scene) chassisBase(u *sim.Unit) float64 {
	if t := s.travel[u]; t.ready {
		return t.height
	}
	return sim.ChassisLift
}
