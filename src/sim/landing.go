package sim

import "strings"

// The craft travels independently of the tank's controls. Its position stops
// changing as soon as the bow reaches the sand. The ramp and hull stay there.
type LandingCraft struct {
	Pos, Ramp, Dir Vec
	Beached, Sunk  bool
}

const SailingSpeed = 5.4 // metres per second

func (b *Battle) crossing() float64 {
	if b.Start > 0 {
		return 55
	}
	return 120
}

func (c *LandingCraft) Exit() Vec { return c.Ramp.Add(c.Dir.Mul(4)) }

// Find the waterline in each lane. The original start coordinates specify the
// approach bearing, but the playable crossing starts close to the surf.
func (w *World) landingLane(start, dir Vec) Vec {
	return waterline(start, dir, w.goal(0).Sub(start).Len()+350)
}

func waterline(start, dir Vec, hi float64) Vec {
	lo := 0.
	for range 17 {
		mid := (lo + hi) * .5
		if Sea(start.Add(dir.Mul(mid))) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return start.Add(dir.Mul(hi))
}

func (w *World) launchCraft(resuming bool) {
	b := w.Battle
	if b.Number > 5 {
		return
	}
	start := b.Op().Start.Pos()
	dir := w.goal(0).Sub(start).Unit()
	right := V(-dir.Z, dir.X)
	b.Landfall = w.landingLane(start, dir)
	tanks := len(strings.Fields(formations[b.Number]))
	if b.Assembly != nil {
		tanks = len(b.Assembly.Roles)
	}
	// Later armoured reinforcements arrive on land.
	for i, u := range w.Units[:min(tanks, b.Count)] {
		if u.Craft != nil {
			continue
		}
		// Leave the infantry craft at ±53 m a clear approach to the beach.
		offset := [...]float64{0, -13, 13, -26, 26, -39, 39, -63, 63}[i]
		lane := start.Add(right.Mul(offset))
		if resuming && u.Landing {
			lane = u.Pos
		}
		craft := &LandingCraft{Ramp: w.landingLane(lane, dir), Dir: dir}
		u.Craft = craft
		if resuming && !u.Landing {
			craft.Beached = true
			craft.Pos = craft.Ramp.Sub(dir.Mul(6))
			continue
		}
		// Keep the wings slightly ahead of the command tank.
		approach := b.crossing() - float64(i%5)*7
		if resuming {
			approach = min(approach, max(6, craft.Ramp.Sub(u.Pos).dot(dir)))
		}
		craft.Pos = craft.Ramp.Sub(dir.Mul(approach))
		u.Landing = true
		u.Pos, u.Yaw, u.Speed = craft.Pos, dir.Heading(), SailingSpeed
		if !resuming {
			u.Aim, u.Mount.Yaw = u.Yaw, u.Yaw
		} else if len(u.Path) > 0 {
			// A legacy route might include turns at sea. Keep the land order.
			u.Path = nil
			w.Order(i, u.Goal)
		}
	}
}

func (c *LandingCraft) advance() {
	remaining := c.Ramp.Sub(c.Pos).dot(c.Dir) - 6
	step := SailingSpeed * DT
	if remaining <= step {
		c.Pos = c.Ramp.Sub(c.Dir.Mul(6))
		c.Beached = true
	} else {
		c.Pos = c.Pos.Add(c.Dir.Mul(step))
	}
}

func (w *World) sail(u *Unit) {
	c := u.Craft
	if !c.Beached {
		c.advance()
		u.Pos = c.Pos
		u.Speed = SailingSpeed
		return
	}
	u.Speed = 4
	next := u.Pos.Add(c.Dir.Mul(u.Speed * DT))
	if b := w.blocker(u, u.Pos, next); b != nil && b.armoured() {
		u.Speed = 0
		return
	}
	if c.Exit().Sub(u.Pos).dot(c.Dir) > u.Speed*DT {
		u.Pos = next
		return
	}
	u.Landing = false
	u.Speed = 0
	u.Pos = c.Exit()
	if !w.Passable(u.Pos, u) {
		w.place(u, u.Pos)
	}
}

func (w *World) sinkCraft(p Vec) {
	var nearest *LandingCraft
	for _, u := range w.Units {
		c := u.Craft
		if c != nil && !c.Sunk && (nearest == nil || c.Pos.Sub(p).Len() < nearest.Pos.Sub(p).Len()) {
			nearest = c
		}
	}
	if nearest != nil {
		nearest.Sunk = true
		w.Battle.LCT++
		w.Events = append(w.Events, Event{From: nearest.Pos, To: nearest.Pos, Blast: true, Heavy: true})
	}
}
