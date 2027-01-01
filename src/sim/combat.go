package sim

import "math"

type Input struct {
	Gas, Turn, Turret float64
	Sight             *Sight
	Fire, MG, Iron    bool
	Periscope         bool `json:",omitempty"` // The driver observes without traversing the gun.
	View              int
}
type Event struct {
	Shooter                                    *Unit `json:"-"`
	Artillery, Water                           bool
	Phosphorus                                 bool `json:",omitempty"`
	Mode                                       FireMode
	From, To                                   Vec
	StartY, EndY                               float64
	Heavy, Blast, Impact, Soft, Metal, Mounted bool
	Debris                                     *Object
	Weapon                                     Weapon
}

// Direct fire interrupts at launch, even if the round hits in the same tick.
// Off-map batteries only produce events when their shells land.
func (w *World) gunfire(e Event) {
	if e.Artillery {
		e.Water = w.OpenWater(e.To)
	}
	w.resumeNormalSpeed()
	w.Events = append(w.Events, e)
}

func (w *World) Notify(s string) { w.Message = s; w.Until = w.Tick + 185 }
func (w *World) random() float64 {
	w.seed = w.seed*1664525 + 1013904223
	return float64(w.seed) / 4294967296
}

// A ruin keeps one standing wall. The hangar can be entered from the south and north.
func (o Object) Walls() (Rect, Rect) {
	if o.Kind == Bridge {
		return Rect{}, Rect{}
	}
	if o.HP <= 0 {
		if o.Kind == House || o.Kind == Church || o.Kind == Hangar {
			x := .24 - o.W/2
			if o.Kind == House && o.ID%3 == 1 {
				x = -x
			}
			return Rect{V(o.X+x, o.Z), .48, o.D}, Rect{}
		}
		return Rect{}, Rect{}
	}
	if o.Kind == Hangar {
		return Rect{V(o.X-o.W/2+.22, o.Z), .44, o.D}, Rect{V(o.X+o.W/2-.22, o.Z), .44, o.D}
	}
	return o.Rect, Rect{}
}

// Transform into the facade frame about the lot centre. Walls are expressed
// in that frame, including the single remaining wall of a ruin.
func (o Object) local(v Vec) Vec {
	return V(v.dot(o.Axis), cross(o.Axis, v))
}
func (o Object) localRay(from, dir Vec) (Vec, Vec) {
	if o.Axis == (Vec{}) {
		return from, dir
	}
	return o.Vec.Add(o.local(from.Sub(o.Vec))), o.local(dir)
}
func (o Object) Blocks(v Vec, pad float64) bool {
	if o.Kind == Crater {
		return v.Sub(o.Vec).Len() < o.W/2+pad
	}
	if o.Axis != (Vec{}) {
		v = o.Vec.Add(o.local(v.Sub(o.Vec)))
	}
	if !o.Contains(v, pad) {
		return false
	}
	a, b := o.Walls()
	return a.W > 0 && a.Contains(v, pad) || b.W > 0 && b.Contains(v, pad)
}

// rayBox returns the first intersection at gun height along a unit direction.
func rayBox(from, dir Vec, r Rect, limit float64) float64 {
	if r.W == 0 {
		return limit
	}
	lo, hi := 0., limit
	clip := func(v, d, half float64) bool {
		if math.Abs(d) < 1e-8 {
			return math.Abs(v) <= half
		}
		a, b := (-half-v)/d, (half-v)/d
		lo = max(lo, min(a, b))
		hi = min(hi, max(a, b))
		return hi >= lo
	}
	if clip(from.X-r.X, dir.X, r.W/2) && clip(from.Z-r.Z, dir.Z, r.D/2) {
		return lo
	}
	return limit
}
func (w *World) obstacle(from, dir Vec, dist float64) (float64, *Object) {
	var hit *Object
	for o := range w.Near(from, from.Add(dir.Mul(dist)), 0) {
		switch o.Kind {
		case Barricade, Crater, DragonTeeth, BarbedWire, Hedgehog:
			continue // Low cover stops rounds below the crew's sight line.
		}
		from, dir := o.localRay(from, dir)
		if rayBox(from, dir, o.Rect, dist) >= dist {
			continue
		}
		a, b := o.Walls()
		d := min(rayBox(from, dir, a, dist), rayBox(from, dir, b, dist))
		if d < dist {
			dist = d
			hit = o
		}
	}
	return dist, hit
}

// Debris can cross smoke and low obstacles but not a standing wall.
// Allow for an impact on the near face of the obstacle itself.
func (w *World) DebrisBlocked(from, to Vec) bool {
	delta := to.Sub(from)
	_, wall := w.obstacle(from, delta.Unit(), max(0, delta.Len()-.1))
	return wall != nil
}

func (w *World) obscured(from, to Vec) bool {
	b := w.Battle
	return b != nil && b.SmokeUntil > w.Tick && (Strip{from, to, 0}).Distance(b.Smoke) < 48
}

func (w *World) present(u *Unit) bool {
	return u.HP > 0 && !u.Escaped && u.Arrival <= w.Tick
}

// Close contact can supply a position even through cover, never a firing line.
func (w *World) detectsNearby(u, t *Unit) bool {
	if u.Uncertain() || t.Uncertain() || u.Enemy == t.Enemy || u.Landing || t.Landing || !w.present(u) || !w.present(t) {
		return false
	}
	// Reject distant pairs before looking up local visibility.
	maxRange := u.CampaignDetection()
	if maxRange == 0 {
		return false
	}
	delta := t.Pos.Sub(u.Pos)
	d2 := delta.dot(delta)
	if d2 > maxRange*maxRange {
		return false
	}
	r := w.Detection(u)
	return d2 <= r*r
}

func (w *World) Visible(u, t *Unit) bool {
	return w.VisibleFrom(u, t, u.gunView())
}
func (w *World) VisibleFrom(u, t *Unit, view int) bool {
	from := u.SightPosition(view)
	delta := t.Pos.Sub(from)
	d := delta.Len()
	if t.Uncertain() || t.Landing || !w.present(u) || !w.present(t) || d > w.sightAgainst(u, t) {
		return false
	}
	if w.obscured(from, t.Pos) {
		return false
	}
	dir := Forward(delta.Heading())
	if w.Battle != nil {
		// A silenced casemate still screens the troops behind its concrete walls.
		for _, v := range w.Units {
			if v != u && v != t && v.Fortification() && !v.Escaped && v.Arrival <= w.Tick && rayBox(from, dir, Rect{v.Pos, v.width(), v.width()}, d) < d {
				return false
			}
		}
	}
	if w.Winter() && w.atlas.forestLimit(from, dir, d) < d {
		return false
	}
	_, o := w.obstacle(from, dir, d)
	return o == nil
}

type Weapon struct {
	Name          string
	Damage        int
	Delay, Spread float64
}

var Guns = []Weapon{
	{"75 mm", 68, 2.65, .003}, {"37 mm", 35, 1.55, .004}, {".30", 4, .107, .018},
	{"20 mm", 12, 2.45, .028}, {"75 mm", 26, 3.8, .021}, {"88 mm", 44, 4.35, .016}, {"MG", 6, .96, .034}, {"", 0, 3, 0}, Heavy,
}
var Petard = Weapon{"Petard", 155, 6, .007}
var mortar = Weapon{"Mortar", 30, 6, .035}
var rocket = Weapon{"Panzerschreck", 32, 4, .02}
var seventeenPounder = Weapon{"17-pdr", 118, 3.2, .0018}
var pantherGun = Weapon{"75 mm", 42, 4.35, .016}
var Light = Weapon{".30", 4, .115, .019}
var Heavy = Weapon{".50", 8, .15, .014}

func enemyTankDamage(gun Weapon, difficulty int) int {
	return int(float64(gun.Damage) * [...]float64{1, 1.2, 2}[difficulty])
}

const periscopeHitChance = .002 // per machine-gun hit on armour

func (w *World) damage(u *Unit, n int) { w.applyDamage(u, n, true) }
func (w *World) applyDamage(u *Unit, n int, canDisable bool) {
	if n <= 0 || u.HP <= 0 {
		return
	}
	if u.Uncertain() {
		w.identify(u)
	}
	u.HP = max(0, u.HP-n)
	if u.HP > 0 && u.Detail != nil && u.Detail.Name == "salm" && !u.Detail.Cleared {
		u.Detail.Disabled = true
	}
	if u.HP == 0 {
		u.Destroyed = w.Tick
		u.CurrentOrder, u.Queue = nil, nil
		u.Moving = false
		u.Seen, u.ProximityOnly = false, false
		u.Speed = 0
		u.Path = nil
		u.Gunner, u.Tactics = gunner{}, tactics{}
		if u.Infantry() {
			return
		}
		if u.armoured() {
			u.Wreck = WreckKind((w.Tick + int(u.Type) + int(math.Abs(u.Pos.X))) % 3)
		}
		w.Events = append(w.Events, Event{From: u.Pos, To: u.Pos, Blast: true, Heavy: true, EndY: 1.55})
		if !u.Enemy {
			w.Notify(u.Label() + " lost")
		}
	} else if canDisable && u.hasEquipment() && w.random() < .36 {
		w.breakPart(u, false)
	}
}
func (w *World) damageObject(o *Object, n int) {
	if o.Protected || o.HP <= 0 || (o.Kind == Bridge && o.X == 0) {
		return
	}
	o.HP = max(0, o.HP-n)
	if b := w.Battle; b != nil && o.ID != 0 {
		b.Damage[o.ID] = o.HP
		w.Tile(TileAt(o.Vec)).Revision += 1 + n
		if o.HP == 0 && o.Kind == House {
			b.Penalty += 5
		}
	}
	if o.HP == 0 {
		if o.Kind == House && o.ID != 0 {
			for _, u := range w.Units {
				if u.Garrison == o.ID {
					w.damage(u, u.HP)
				}
			}
		}
		if o.Kind == Bunker {
			delete(w.seenBunkers, o.Vec)
		}
		w.Revision++
		o.Destroyed = w.Tick
		if o.Kind == Bridge {
			for _, u := range w.Units {
				if u.HP > 0 && o.Contains(u.Pos, 0) {
					w.damage(u, u.HP)
				}
			}
		}
		w.Events = append(w.Events, Event{From: o.Vec, To: o.Vec, Blast: true, Heavy: true, Debris: o})
	}
}
func (w *World) Shoot(u *Unit, gun Weapon) {
	w.shoot(u, gun, Sight{Yaw: u.Aim}, 1.5, false)
}
func (gun Weapon) machineGun() bool {
	return gun == rifle || gun == Light || gun == Heavy || gun == QuadHeavy || gun == Guns[Jeep] || gun == Guns[Pillbox]
}

func (w *World) shoot(u *Unit, gun Weapon, s Sight, height float64, iron bool) {
	w.fireWithSpread(u, gun, s, height, iron, 1)
}

func (w *World) fireWithSpread(u *Unit, gun Weapon, s Sight, height float64, iron bool, spreadScale float64) {
	w.fireRound(u, gun, s, height, iron, spreadScale, armourPiercing, nil)
}

// Crossing motion is harder to judge than a straight approach. Widen
// the launch dispersion, leaving actual impacts and damage unchanged.
func trackingError(target *Unit, bearing float64) float64 {
	if target == nil || target.Infantry() || target.Landing {
		return 1
	}
	across := math.Abs(math.Sin(target.Yaw - bearing))
	return 1 + target.Speed*target.Speed*(.0015+.002*across)
}

func (w *World) fireRound(u *Unit, gun Weapon, s Sight, height float64, iron bool, spreadScale float64, round int, target *Unit) {
	if u.Type == HalfTrack && gun != u.Gun() {
		return
	}
	if gun == carrierMortar {
		w.aimMortar(u, s)
		return
	}
	mg := gun.machineGun()
	station := Main
	if gun == Heavy || gun == QuadHeavy || mg && u.Type == Jeep {
		station = Mounted
	}
	belt := &u.Belts[u.BeltStation(station)]
	wait := u.Reload
	if mg {
		wait = belt.Wait
	}
	if u.Suppressed(w.Tick) || wait > 0 || u.HP <= 0 || gun.Damage == 0 || u.Landing && !mg {
		return
	}
	if u.GunFault(station, mg) {
		return
	}
	round = gun.round(round)
	if !u.Enemy && !mg {
		if w.Battle != nil && u == w.Player() {
			round = w.SelectedRound()
		}
		if u.ShellStock()[round] == 0 {
			if u == w.Player() {
				if u.Ammo > 0 && !gun.HEOnly() {
					w.Notify("Selected ammunition empty · F to change")
				} else {
					w.Notify("Gun empty · Resupply at a depot")
				}
			}
			return
		}
	}
	if w.Battle != nil && u.Role == "CRAB" && w.Battle.Flail && len(w.Battle.Mines) > 0 && !mg {
		return
	}
	spread := gun.Spread * spreadScale * (1 + math.Abs(u.Speed)*.14)
	if mg && !u.Enemy {
		spread *= .30
		if iron {
			spread *= .12
		}
	}
	damage := gun.Damage
	if !mg && u.ambusher() {
		// Prepared positions have pre-ranged the approach.
		spread = [...]float64{.004, .0022, .0014}[w.Difficulty] * (1 + math.Abs(u.Speed)*.14)
		damage = int(float64(damage) * [...]float64{.7, 1.2, 1.8}[w.Difficulty])
	} else if u.Enemy && u.IsTank() && !mg && w.Difficulty > 0 {
		// Tank guns keep their stopping power on both map scales. At
		// 500 m a trained Tiger's stationary half-spread is 2.85 / 1.57 m.
		spread *= [...]float64{1, .40, .22}[w.Difficulty]
		damage = enemyTankDamage(gun, w.Difficulty)
	} else {
		if w.Battle != nil {
			spread *= .45
			if u.Enemy {
				damage = max(1, damage/3)
				spread *= 3
			}
			if u.Role == "RIFLES" || u.Role == "INF" || u.Role == "PZG" {
				damage = 4
			}
		}
		if u.Enemy {
			spread *= []float64{1.55, 1, .65}[w.Difficulty]
			damage = int(float64(damage) * []float64{.68, 1, 1.35}[w.Difficulty])
		}
	}
	if u.Enemy {
		spread *= trackingError(target, s.Yaw)
	}
	bearing := s.Yaw
	s.Yaw += (w.random()*2 - 1) * spread
	from := u.SightPosition(station)
	hit := w.trace(u, from, s, height)
	if hit.Unit != nil && hit.Unit.Enemy == u.Enemy {
		return
	}
	w.reportDirectFire(u, target)
	if mg {
		belt.fire(gun.Delay, u.BeltCapacity(), w.cuesFor(u))
		if gun == QuadHeavy {
			belt.Shots[(belt.Used-1)%4] = w.Tick
		} else {
			copy(belt.Shots[1:], belt.Shots[:])
			belt.Shots[0] = w.Tick
		}
	} else {
		u.Reload = gun.Delay
		if !u.Enemy {
			u.spendRound(round)
		}
		if u == w.Player() {
			w.Cues.Eject = true
		}
	}
	p := Projectile{Gun: gun, From: from, Height: height, Limit: w.gunRange(from), Damage: damage,
		Enemy: u.Enemy, MG: mg, Tracer: mg && belt.TracerPhase == 0, Round: round}
	if u == w.Player() {
		p.PlayerCrew = w.Active + 1
	}
	p.aim(s, hit)
	if t := hit.Unit; u.ambusher() && !mg && t != nil && t.Speed != 0 {
		// Estimate lead from the target's current velocity once at launch.
		// A turn or sudden stop during flight can still defeat the shot.
		d := t.Pos.Sub(from)
		lead := Forward(t.Yaw).Mul(t.Speed * d.Len() / p.Speed)
		aim := d.Add(lead)
		p.Dir = Forward(s.Yaw + Delta(aim.Heading(), d.Heading()))
		p.Slope += halfGravity * (aim.Len() - d.Len()) / (p.Speed * p.Speed)
	}
	if gun == QuadHeavy {
		// Each shot leaves one barrel. Zero that barrel on the sighted
		// surface so all four can hit a small target at close range.
		x, y := QuadBarrel(belt.Used - 1)
		p.From = from.Add(Forward(bearing + math.Pi/2).Mul(x))
		p.Height += y
		if hit.Unit != nil || hit.Object != nil || hit.Height <= .001 {
			d := hit.Pos.Sub(p.From)
			p.Dir = Forward(d.Heading())
			distance := d.Len()
			p.Slope = (hit.Height-p.Height)/distance + halfGravity*distance/(p.Speed*p.Speed)
		}
	}
	w.gunfire(Event{Shooter: u, Weapon: gun, From: p.From, To: hit.Pos, StartY: p.Height, EndY: hit.Height, Heavy: !mg, Mounted: station == Mounted})
	if w.Winter() {
		p.Limit = w.atlas.forestLimit(p.From, p.Dir, p.Limit)
	}
	if w.fly(&p, u) {
		w.Shots = append(w.Shots, p)
	}
}
func (w *World) autoFire(u *Unit) {
	if u.Role == "WESPE" && w.Battle != nil && w.Battle.Winter != nil && w.Battle.WinterMission == 15 && w.Battle.Done[0] {
		return
	}
	// The M10s have orders to pass through the checkpoint.
	if u.Uncertain() || u.Detail != nil && u.Detail.Name == "check" && !u.Enemy {
		return
	}
	if u.Detail != nil && u.Detail.Name == "post" && w.Battle.WinterMission == 20 && !u.Detail.Finished {
		return
	}
	if u.HP <= 0 || u.Landing || u.Suppressed(w.Tick) {
		return
	}
	if w.enemyAirFire(u) {
		return
	}
	if u.Role == "MORT" || w.Winter() && u.indirectBattery() {
		w.fireMortar(u)
		return
	}
	if u.Role == "M21" {
		if u.Reload > 0 || !u.hasCombatRounds() || !w.stationary(u) {
			return
		}
		if c := w.assigned(u); c != (Contact{}) {
			if _, clear, _ := w.assignedLine(u, c); clear {
				w.fireCarrierMortar(u, c.Position())
			}
		} else if t, visible := w.nearestContact(u); visible {
			w.fireCarrierMortar(u, t.Pos)
		}
		return
	}
	if u.IsTank() {
		w.tankFire(u)
		return
	}
	rate, tolerance := .03, .035
	if w.Battle != nil {
		rate, tolerance = .22, .07
	}
	if u.Traverse {
		rate *= .2
	}
	view := u.gunView()
	c := w.assigned(u)
	if aim, clear, _ := w.assignedLine(u, c); clear {
		angle := Delta(aim.Yaw, u.Aim)
		u.Aim += max(-rate, min(rate, angle))
		if math.Abs(angle) <= rate {
			u.Pitch = aim.Pitch
			w.fireAtContact(u, u.Gun(), aim, u.EyeHeight(view), 1, c)
		}
		return
	}
	target, visible := w.nearestContact(u)
	if target == nil || c.fortified() && target == c.Unit {
		return
	}
	offset := target.Pos.Sub(u.SightPosition(view))
	angle := Delta(offset.Heading(), u.Aim)
	u.Aim += max(-rate, min(rate, angle))
	if visible && math.Abs(angle) < tolerance {
		if u.Enemy && (u.Role == "INF" || u.Role == "PZG") && w.squadAttack(u, target) {
			return
		}
		if u.PrimaryMG() {
			d := offset.Len()
			u.Pitch = math.Atan2(min(1.5, target.hitHeight(w.Tick)-.2)-u.EyeHeight(view), d)
			w.fireAtContact(u, u.Gun(), u.Bore(view), u.EyeHeight(view), 1, Contact{Unit: target})
			return
		}
		if !target.Enemy && target.Infantry() {
			// A dispersed team presents a smaller target than a vehicle.
			w.fireWithSpread(u, u.Gun(), Sight{Yaw: u.Aim}, 1.5, false, 2.4)
			return
		}
		w.fireAtContact(u, u.Gun(), Sight{Yaw: u.Aim}, 1.5, 1, Contact{Unit: target})
	}
}

// Spotting alone can guide indirect fire. For direct fire against a
// playable crew, the shooter must also be in view through that crew's
// optics, regardless of recognition range, difficulty or turret bearing.
func (w *World) directContact(u, t *Unit) bool {
	if !w.Visible(u, t) {
		return false
	}
	return !u.Enemy || !w.platoonMember(t) || w.exposed(t, u, t.spottingView())
}

// Prioritise a clear target. A masked contact only gives the gunner a bearing.
func (w *World) nearestContact(u *Unit) (*Unit, bool) {
	var target, nearby *Unit
	closest := math.Inf(1)
	best := math.Inf(1)
	// Keep scouts from opening fire as soon as they report distant contacts.
	// The player can still explicitly designate a target for them.
	if u.IsJeep() {
		best = 300
		if w.Battle == nil {
			best = 55
		}
	} else if u.Role == "AC" && !u.Enemy {
		best = 820
	}
	for _, b := range w.Units {
		if b.Uncertain() || b.Enemy == u.Enemy || b.Landing || !w.present(b) {
			continue
		}
		d := b.Pos.Sub(u.Pos).Len()
		if u.PrimaryMG() && b.IsTank() || u.Role == "M21" && d < mortarMinRange {
			continue
		}
		if d < best && w.directContact(u, b) {
			target, best = b, d
		} else if target == nil && d < closest && w.detectsNearby(u, b) {
			nearby, closest = b, d
		}
	}
	if target != nil {
		return target, true
	}
	return nearby, false
}
func (w *World) Step(in Input) {
	if w.Lost || w.Battle != nil && w.Battle.Assembly != nil && w.Battle.Assembly.Editing {
		return
	}
	w.Tick++
	if w.Battle != nil {
		for i := range w.Battle.TroopCraft {
			c := &w.Battle.TroopCraft[i]
			if !c.Beached {
				c.advance()
			}
		}
	}
	w.advanceShots()
	if w.Tick%10 == 1 {
		w.observe(in.View)
		w.observeSight(in)
		if w.Battle != nil && w.Battle.Winter != nil && w.Battle.WinterMission == 8 {
			w.inspectColumn(in)
		}
	}
	w.bombard()
	if w.inLesson(convoyLesson) {
		w.convoy()
	}
	if w.team == nil {
		w.manual(w.Player(), in)
	} else {
		w.team[0].input = in
		for _, c := range w.team {
			if c.connected && c.vehicle >= 0 {
				w.manual(w.Units[c.vehicle], c.input)
			}
		}
	}
	for i, u := range w.Units {
		if u.Arrival > w.Tick || u.Escaped {
			continue
		}
		if u.HP <= 0 && u.Wreck == CookOff && w.Tick-u.Destroyed == 42 {
			w.Events = append(w.Events, Event{From: u.Pos, To: u.Pos, EndY: 2.9, Blast: true, Heavy: true})
		}
		if u.HP <= 0 {
			continue
		}
		if u.Type == Truck && u.Encounter != vehicleColumn {
			if u.Enemy && u.Tank {
				u.maintain(w.Tick)
			}
			continue
		}
		slot := w.driver(i)
		control := in
		var cues *Cues
		if slot == 0 {
			cues = &w.Cues
		} else if slot > 0 {
			control = w.team[slot].input
			cues = &w.team[slot].cues
		}
		u.cycle(DT, cues)
		if u.Landing {
			if u.Infantry() {
				w.disembark(u)
				continue
			}
			w.sail(u)
			if slot >= 0 {
				w.playerWeapon(i, slot, control, false)
			}
			continue
		}
		if len(u.Queue) > 0 {
			w.nextOrder(i)
		}
		if u.Directive != (Directive{}) && ((w.Tick+i)%60 == 0 || u.Attacking() && w.assigned(u) == (Contact{})) {
			w.direct(i)
		}
		if u.IsTank() && u.Detail == nil {
			w.tankDriver(u)
		}
		yaw := u.Yaw
		if len(u.Path) > 0 {
			if w.holdForContact(u) {
				u.Speed = 0
			} else {
				w.follow(u)
			}
		}
		area := u.CurrentOrder != nil && u.CurrentOrder.Kind == AreaFire
		w.completeMapOrder(u)
		if slot >= 0 {
			w.drivePlayer(u, control, yaw)
			w.playerWeapon(i, slot, control, true)
		} else if !area && (u.IsTank() || w.Battle == nil || (w.Tick+i)%8 == 0) {
			w.autoFire(u)
		}
		if u.hasEquipment() {
			u.maintain(w.Tick)
			if !u.Enemy && w.Battle == nil && u.Pos.Sub(w.Flag).Len() < 4 {
				w.Captured = true
			}
		}
	}
	w.jeepRepairs()
	if w.Battle != nil {
		w.battleStep()
		if w.Winter() && w.Tick%4 == 0 {
			w.recordTracks()
		}
	} else {
		w.resolve()
	}
	w.tickDepots()
	w.tickRecovery()
}

// Resolve the shot in the firing crew's context. Restore the host's
// viewpoint and ammunition selection before any mission scripts run.
func (w *World) playerWeapon(i, slot int, in Input, onLand bool) {
	u := w.Units[i]
	if slot > 0 {
		c := &w.team[slot]
		old, round, cues := w.Active, w.Battle.Round, w.Cues
		w.Active, w.Battle.Round, w.Cues = i, c.round, c.cues
		defer func() { c.cues = w.Cues; w.Active, w.Battle.Round, w.Cues = old, round, cues }()
	}
	if onLand && (u.Attacking() || u.Advancing()) && !in.Fire && !in.MG && in.View == Main {
		if u.IsTank() || w.Battle == nil || (w.Tick+i)%8 == 0 {
			w.autoFire(u)
		}
		return
	}
	if onLand {
		u.Gunner = gunner{}
	}
	w.operate(u, in)
}
