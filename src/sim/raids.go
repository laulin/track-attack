package sim

import (
	"fmt"
	"math"
)

// The raid flies the same trajectory used for rendering and projectile hits.
// Hits before release force an abort. A released bomb keeps falling.
func (w *World) airDefense() {
	b := w.Battle
	f := b.Field
	if !b.Done[0] || b.Raids == 4 {
		return
	}
	if f.Raid == nil {
		if w.Tick < b.NextRaid {
			return
		}
		axis := Forward([]float64{0, math.Pi / 2, -math.Pi / 2, math.Pi}[b.Raids])
		p := w.goal(1)
		f.Raid = &AirRun{Mode: Bomb, Target: p, Axis: axis, Start: w.Tick + 16*60, Points: []Vec{p}}
		f.Hits = 0
		w.resumeNormalSpeed()
		w.Cues.Radio = true
		w.Notify(fmt.Sprintf("Air raid %d/4 · ", b.Raids+1) + []string{"Aircraft from the south", "Aircraft from the west", "Aircraft from the east", "Aircraft from the north"}[b.Raids])
		return
	}
	r := f.Raid
	tick := w.Tick - r.Start
	if tick == 0 && len(r.Points) > 0 {
		b.BridgeHP -= 100
		w.strike(r.Target, 22, 48)
		w.Notify(fmt.Sprintf("Bridge %d HP", max(b.BridgeHP, 0)))
	}
	if tick >= 6*60 {
		b.Raids++
		f.Raid = nil
		b.NextRaid = w.Tick + 8*60
		if b.Raids == 4 {
			w.Notify("Bridge open · Cover the convoy")
		}
	}
}

func (w *World) intercept(p *Projectile, from Vec, height float64, hit Hit) bool {
	if p.Enemy || !p.MG || w.Battle == nil || w.Battle.Field == nil {
		return false
	}
	f := w.Battle.Field
	r := f.Raid
	if r == nil || f.Hits >= 3 {
		return false
	}
	t := r.Time(w.Tick, 0)
	plane := r.Pose(t)
	d := hit.Pos.Sub(from)
	a := plane.Pos.Sub(from)
	h := hit.Height - height
	y := plane.Height - height
	fraction := max(0., min(1., (a.dot(d)+h*y)/max(.001, d.dot(d)+h*h)))
	if math.Hypot(a.Sub(d.Mul(fraction)).Len(), y-h*fraction) > 6 {
		return false
	}
	f.Hits++
	w.Events = append(w.Events, Event{From: plane.Pos, To: plane.Pos, EndY: plane.Height, StartY: plane.Height, Impact: true, Blast: f.Hits == 3})
	if f.Hits == 3 {
		if t < r.Release(0) {
			r.Points = nil
			f.Repulsed++
			w.Notify("Aircraft down before release")
		} else {
			w.Notify("Aircraft down")
		}
	}
	return true
}

func (w *World) enemyAirFire(u *Unit) bool {
	if u.Role != "M16" || w.Battle == nil || w.Battle.Field == nil {
		return false
	}
	f := w.Battle.Field
	r := f.Raid
	if r == nil || f.Hits >= 3 || u.Speed != 0 || len(u.Path) > 0 {
		return false
	}
	t := r.Time(w.Tick, 0)
	d := r.Pose(t).Pos.Sub(u.Pos).Len()
	if d > 820 {
		return false
	}
	pose := r.Pose(t + d/870)
	offset := pose.Pos.Sub(u.Pos)
	angle := Delta(offset.Heading(), u.Aim)
	u.Aim += max(-.22, min(.22, angle))
	u.Pitch = math.Atan2(pose.Height-u.EyeHeight(Mounted), offset.Len())
	if math.Abs(angle) < .03 && d < 490 {
		w.shoot(u, QuadHeavy, Sight{u.Aim, u.Pitch}, u.EyeHeight(Mounted), false)
	}
	return true
}
