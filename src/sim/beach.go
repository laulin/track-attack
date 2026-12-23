package sim

const codDepth = 155

// Keep the original routes and skirmish seeds intact. Move each opening
// strongpoint to the end of the optional orders so Oak, radar, depots and
// the scripted reserve waves retain their objective numbers.
func (a *Atlas) beachExits() {
	for i := range LastLanding {
		op := &a.Missions[i]
		start := op.Start.Pos()
		axis := op.Objectives[0].XY.Pos().Sub(start)
		dir := axis.Unit()
		shore := waterline(start, dir, axis.Len()+350)
		depth := [...]float64{220, 205, 340, 307, 245}[i]
		exit := shore.Add(dir.Mul(depth))
		strongpoint := op.Objectives[0]
		// Keep the gun marker on the actual emplacement, clear of the exit.
		point := op.Enemies[0].XY.Pos()
		if i == 4 {
			point = shore.Add(dir.Mul(codDepth))
		}
		strongpoint.XY = XY{point.X, Depth - point.Z}
		op.Objectives = append(op.Objectives, strongpoint)
		for j := range op.Objectives {
			op.Objectives[j].Type = "S"
		}
		op.Objectives[0] = Goal{Type: "P", XY: XY{exit.X, Depth - exit.Z}, Text: "Get one tank through to the marked beach exit"}
	}
}

// Follow the surf instead of drawing a straight obstacle belt into the sea
// on oblique approaches such as Dog Green. Leave wide, staggered passages.
func (w *World) fortifyBeach() {
	b := w.Battle
	dir := w.Player().Craft.Dir
	right := V(-dir.Z, dir.X)
	lane := func(x float64) Vec {
		return w.landingLane(b.Op().Start.Pos().Add(right.Mul(x)), dir)
	}
	for i := -12; i <= 12; i++ {
		x := float64(i) * 14
		shore := lane(x)
		place := func(kind Kind, depth, width float64, hp int) {
			p := shore.Add(dir.Mul(depth))
			if !offRoad(p) || Sea(p) {
				return
			}
			for _, u := range w.Units {
				if u.Pos.Sub(p).Len() < 11 {
					return
				}
			}
			w.Objects = append(w.Objects, Object{Kind: kind, Axis: right, Rect: Rect{p, 14, width}, HP: hp})
		}
		// Gold needs a wider central passage for the six tank ramps.
		if (i%4 != 0 && i != -1 && i != 1) || i == 0 && b.Number != 3 {
			place(Hedgehog, 19, 2, 68)
		}
		if (i+13)%6 != 0 {
			place(BarbedWire, 37, 1, 16)
		}
		if (i+12+b.Number)%5 != 0 && i != -3 && i != 3 {
			place(DragonTeeth, 65, 4, 125)
		}
		if (i+15)%5 != 0 {
			place(BarbedWire, 89, 1, 16)
		}
	}

	// Overlapping flanking positions cover the gaps, independent of the
	// named guns in the atlas. Keep the centre available for a breakthrough.
	post := func(role string, x, z float64) {
		p := lane(x).Add(dir.Mul(z))
		u := w.spawn(enemyType(role), p.X, p.Z, true)
		u.Role = role
		u.Yaw = b.Landfall.Sub(p).Heading()
		u.Aim = u.Yaw
		w.placeIf(u, p, offRoad)
	}
	for _, s := range []float64{-1, 1} {
		post("CAS", s*82, 142)
		post("BUNK", s*151, 124)
		for j := range 3 + w.Difficulty {
			x := s * float64(22+j*34)
			post("MG", x, 107+float64(j%2)*12)
			post("INF", x+s*11, 102)
		}
	}
	if b.Number != 2 {
		post("MORT", -120, 173)
	}
}

// Each boat carries four three-man teams. Group is the one-based boat
// number, independent of the player's vehicle slots and Omaha relief.
func (w *World) launchInfantry() {
	b := w.Battle
	dir := w.Player().Craft.Dir
	right := V(-dir.Z, dir.X)
	// First wave runs ahead of the tanks. The inner lanes unload
	// alongside the armour, with reserves coming up on both flanks.
	for _, wave := range []struct{ offset, lead float64 }{
		{53, 55}, {19.5, 43}, {97, 34}, {6.5, 24}, {73, 8}, {32.5, -25},
	} {
		for _, s := range []float64{-1, 1} {
			ramp := w.landingLane(b.Op().Start.Pos().Add(right.Mul(s*wave.offset)), dir)
			distance := b.crossing() - wave.lead*b.crossing()/120 + s*4
			c := LandingCraft{Ramp: ramp, Dir: dir, Pos: ramp.Sub(dir.Mul(distance))}
			b.TroopCraft = append(b.TroopCraft, c)
			for j := range 4 {
				at := c.Pos.Add(dir.Mul(4.5 - 2*float64(j)))
				u := w.spawn(Jeep, at.X, at.Z, false)
				u.Role, u.HP, u.Group = "INF", 32, len(b.TroopCraft)
				u.Yaw, u.Aim = dir.Heading(), dir.Heading()
				u.Landing, u.Moving = true, true
				u.Assault = ramp.Add(dir.Mul(136 + float64(j%2)*22)).Add(right.Mul(s * (float64(j)*12 - 14)))
			}
		}
	}
}

func (w *World) disembark(u *Unit) {
	c := &w.Battle.TroopCraft[u.Group-1]
	if !c.Beached {
		u.Pos = u.Pos.Add(c.Dir.Mul(SailingSpeed * DT))
		return
	}
	u.March = c.Dir.Mul(3.28)
	u.Pos = u.Pos.Add(u.March.Mul(DT))
	u.Stride += u.March.Len() * DT / 2
	if u.Pos.Sub(c.Ramp).dot(c.Dir) >= 2 {
		u.Landing = false
		u.March = Vec{}
		if !w.Passable(u.Pos, u) {
			w.place(u, u.Pos)
		}
	}
}

// Teams can thread between individual concrete blocks. Getting through
// intact wire under fire takes longer until the tanks flatten it.
func (w *World) inWire(p Vec) bool {
	for _, o := range w.Objects {
		if o.Kind == BarbedWire && o.Blocks(p, 1) {
			return true
		}
	}
	return false
}
