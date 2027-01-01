package sim

import "math"

const (
	Main    = iota // tank gun sight or driver's seat
	Mounted        // secondary tank gun or dedicated gunner
	Glasses
)

type Sight struct{ Yaw, Pitch float64 }

// Turret-local coordinates in the full-size mesh, before vehicle scaling.
// Positive X points right and positive Z points aft.
const (
	HatchX           = .39
	HatchZ           = .16
	MountHeight      = 3.66
	ChassisLift      = .09
	CarrierEyeHeight = 2.035
	// StuG trunnions, measured forward and up from the chassis origin.
	StuGPivot  = 1.49
	StuGHeight = 1.53
)

func (k Vehicle) ModelScale() float64 {
	if k == Stuart || k == PanzerII {
		return .83
	}
	return 1
}

// The cupola follows the turret. Traversing the Browning turns the gun
// about that point independently of the tank's hull and main gun.
func (k Vehicle) SightOffset(view int, turretYaw float64) Vec {
	if view != Mounted || (k != Sherman && k != Stuart) {
		return Vec{}
	}
	f := Forward(turretYaw)
	right := V(-f.Z, f.X)
	return right.Mul(HatchX).Sub(f.Mul(HatchZ)).Mul(k.ModelScale())
}

// The M16 and M21 carry their main weapon in the rear compartment.
func (u *Unit) GunOffset(yaw float64) Vec {
	if u.Role == "M16" || u.Role == "M21" {
		return Forward(yaw).Mul(-1.45)
	}
	return Vec{}
}

func (u *Unit) HasDriver() bool { return u.Type == Jeep || u.Type == HalfTrack }

func (u *Unit) gunView() int {
	if u.Type == HalfTrack {
		return Mounted
	}
	return Main
}

// The driver sits to the left, just behind the armored windshield.
func DriverOffset(yaw float64) Vec {
	f := Forward(yaw)
	return f.Mul(.31).Add(V(-f.Z, f.X).Mul(-.46))
}

func (u *Unit) CarrierOffset(view int, yaw float64) Vec {
	if view == Main {
		return DriverOffset(yaw)
	}
	if view == Mounted {
		return u.GunOffset(yaw)
	}
	return Vec{}
}

func (u *Unit) SightPosition(view int) Vec {
	if u.Type == HalfTrack {
		return u.Pos.Add(u.CarrierOffset(view, u.Yaw))
	}
	if u.CasemateGun() && view == Main {
		return u.Pos.Add(Forward(u.Yaw).Mul(StuGPivot))
	}
	return u.Pos.Add(u.Type.SightOffset(view, u.Aim))
}

func (u *Unit) EyeHeight(view int) float64 {
	if u.CasemateGun() && view == Main {
		return ChassisLift + StuGHeight
	}
	if u.Type == HalfTrack && view != Glasses {
		if view == Main {
			return ChassisLift + CarrierEyeHeight
		}
		if u.Role == "M16" {
			return ChassisLift + 2.89
		}
		return ChassisLift + 2.87
	}
	if view == Glasses {
		return 3.08
	}
	if u.Type == Jeep {
		if view == Mounted {
			return 1.97
		}
		return 1.55
	}
	if view == Mounted {
		return ChassisLift + MountHeight*u.Type.ModelScale()
	}
	return 2.35 * u.Type.ModelScale()
}
func (u *Unit) Bore(view int) Sight {
	if view == Mounted && u.Type != HalfTrack {
		return u.Mount
	}
	if u.HasDriver() && view == Main {
		return Sight{u.Yaw, -.035}
	}
	return Sight{u.Aim, u.Pitch}
}
func (u *Unit) traverse(view int, goal Sight) {
	if view == Glasses || u.HasDriver() && view == Main {
		return
	}
	s := u.Bore(view)
	rate := .97
	if u.PrimaryMG() {
		rate = 3.2
	} else if u.Type == Stuart {
		rate = 1.38
	}
	if u.Traverse {
		rate *= .2
	}
	if view == Mounted && u.Type != HalfTrack {
		rate = 4.4
	}
	s.Yaw += max(-rate*DT, min(rate*DT, Delta(goal.Yaw, s.Yaw)))
	s.Pitch += max(-rate*DT, min(rate*DT, goal.Pitch-s.Pitch))
	if view == Mounted && u.Type != HalfTrack {
		u.Mount = s
	} else {
		u.Aim = s.Yaw
		u.Pitch = s.Pitch
	}
}

type Hit struct {
	Slope  float64 // vertical travel per horizontal metre
	Pos    Vec
	Height float64
	Unit   *Unit
	Object *Object
}

const bunkerHeight = 3.4

// WallHeight keeps the sight's roof line in step with the village models.
func (o Object) WallHeight(variant int, winter bool) float64 {
	if o.Kind == Church {
		return 8
	}
	if winter {
		if o.Kind == House && o.Axis == (Vec{}) && o.W > 10 {
			return 4.4
		}
		return 4.85 + float64(variant%4)*.49
	}
	h := 5.3
	if variant%2 == 1 {
		h = 3.7
	}
	if o.Axis != (Vec{}) && variant%5 < 2 {
		h += 2.45
	}
	return h
}

func (o Object) height(winter bool) float64 {
	if o.HP == 0 {
		return 3.8
	}
	if o.Rural != 0 && o.Kind == House {
		return o.RoofHeight()
	}
	if o.Rural == AppleTree {
		return 4.8
	}
	switch o.Kind {
	case Hedgehog, DragonTeeth, Barricade:
		return 1.35
	case Crater:
		return .55
	case Bunker:
		return bunkerHeight
	case Hedge:
		return 2.6
	case House:
		if winter {
			return o.WallHeight(o.ID, true) + 4
		}
		return o.WallHeight(o.ID, false) + 3
	case Church:
		return 13
	case Hangar:
		return 5
	default:
		return 6.5
	}
}

func (u *Unit) hitHeight(tick int) float64 {
	switch u.Role {
	case "MORT":
		return 1.61 // top of the tube, above the kneeling crew
	case "MG":
		return 1.85
	case "PAK", "AT3", "AT57", "AT6":
		return 1.89
	case "ART":
		return 2.96
	case "NEB":
		return 3.17
	case "FLAK20":
		return 3.19
	}
	// Crew-served weapons keep their own silhouette when the crew ducks.
	if u.Suppressed(tick) && u.Infantry() {
		return 2.03 - 1.08*u.Cover(tick)
	}
	return [...]float64{3, 2.52, 2.03, 2.52, 3.04, 3.04, bunkerHeight, 2.8, 3.04}[u.Type]
}

// Projectile range is independent of the commander's spotting range.
func (w *World) gunRange(from Vec) float64 {
	if w.Battle != nil {
		return w.visibilityAt(from)
	}
	return 235
}

func (w *World) trace(u *Unit, from Vec, s Sight, height float64) Hit {
	return w.castRay(u, from, s, height, w.gunRange(from))
}

// Stop at the first piece of terrain or vehicle intersecting the 3D ray.
func (w *World) castRay(u *Unit, from Vec, s Sight, height, far float64) Hit {
	dir := Forward(s.Yaw)
	if w.Winter() {
		far = w.atlas.forestLimit(from, dir, far)
	}
	return w.sweepSegment(u, from, dir, height, math.Tan(s.Pitch), far)
}

func (w *World) sweepSegment(u *Unit, from, dir Vec, height, slope, far float64) Hit {
	if slope < 0 {
		far = min(far, -height/slope)
	}
	var hit Hit
	intersect := func(from, dir Vec, r Rect, bottom, top float64) bool {
		d := rayBox(from, dir, r, far)
		if d >= far {
			return false
		}
		y := height + slope*d
		if y > top || y < bottom {
			if y > top && slope >= 0 || y < bottom && slope <= 0 {
				return false
			}
			if y < bottom {
				d = (bottom - height) / slope
			} else {
				d = (top - height) / slope
			}
			if d >= far || !r.Contains(from.Add(dir.Mul(d)), .0001) {
				return false
			}
		}
		far = d
		return true
	}
	for o := range w.Near(from, from.Add(dir.Mul(far)), 0) {
		if o.Kind == BarbedWire {
			continue
		}
		from, dir := o.localRay(from, dir)
		if rayBox(from, dir, o.Rect, far) >= far {
			continue
		}
		a, b := o.Walls()
		top := o.height(w.Winter())
		first := intersect(from, dir, a, 0, top)
		if intersect(from, dir, b, 0, top) || first {
			hit.Object = o
		}
		// The hangar is open at both ends, but descending shells and
		// sights raised above the doorway still meet the roof.
		if o.Kind == Hangar && o.HP > 0 {
			roof := 6.7
			if w.Winter() {
				roof = o.WallHeight(o.ID, true) + 4
			}
			if intersect(from, dir, o.Rect, 4, roof) {
				hit.Object = o
			}
		}
	}
	for _, b := range w.Units {
		if u == b || b.Escaped || b.Landing || b.HP <= 0 && !b.Fortification() || b.Arrival > w.Tick {
			continue
		}
		r := Rect{b.Pos, b.width(), b.width()}
		top := b.hitHeight(w.Tick)
		// Sandbags cover the lower window even when the gunner ducks.
		const sill = 1.25
		if b.Garrison != 0 && (top < sill || height+slope*rayBox(from, dir, r, far) < sill) {
			continue
		}
		if intersect(from, dir, r, 0, top) {
			hit.Unit = b
			hit.Object = nil
		}
	}
	hit.Pos = from.Add(dir.Mul(far))
	hit.Height = height + slope*far
	hit.Slope = slope
	return hit
}
func (w *World) Inspect(s Sight, view int) Hit {
	u := w.Player()
	from := u.SightPosition(view)
	return w.castRay(u, from, s, u.EyeHeight(view), w.sightLimit(u, from))
}

func (u *Unit) weaponAt(view int, coax bool) Weapon {
	if view == Mounted && u.Type != HalfTrack {
		if u.Type == Jeep {
			return Light
		}
		return Heavy
	}
	if coax && u.HasCoax() {
		return Light
	}
	return u.Gun()
}

// SightReadout returns the contact under the crosshair and the initial
// firing direction before random dispersion. Reuse the sight ray unless
// the gun is still traversing or the training range cuts the ray short.
func (w *World) SightReadout(s Sight, view int, coax bool) (Contact, Sight) {
	u := w.Player()
	hit := w.Inspect(s, view)
	contact := w.sightContact(s, view, hit)
	bore := u.Bore(view)
	if view == Glasses || view == Main && u.HasDriver() || u.Role == "M21" {
		return contact, bore
	}
	from := u.SightPosition(view)
	if bore.Pitch != s.Pitch || math.Abs(Delta(bore.Yaw, s.Yaw)) > 1e-9 ||
		w.Battle == nil && hit.Pos.Sub(from).Len() >= w.gunRange(from) {
		hit = w.trace(u, from, bore, u.EyeHeight(view))
	}
	gun := u.weaponAt(view, coax)
	p := Projectile{Gun: gun, From: from, MG: gun.machineGun()}
	p.aim(bore, hit)
	return contact, Sight{Yaw: bore.Yaw, Pitch: math.Atan(p.Slope)}
}

func (w *World) operate(u *Unit, in Input) {
	if in.Periscope && in.View == Main {
		return
	}
	if in.View == Mounted && u.armoured() && !u.HasDriver() && in.Turret != 0 {
		u.traverse(Main, Sight{Yaw: u.Aim + in.Turret, Pitch: u.Pitch})
	}
	if in.Sight != nil {
		u.traverse(in.View, *in.Sight)
	}
	if in.View == Glasses || u.HasDriver() && in.View == Main {
		return
	}
	if in.Fire {
		w.shoot(u, u.weaponAt(in.View, false), u.Bore(in.View), u.EyeHeight(in.View), in.Iron)
	}
	if in.MG && in.View == Main && u.HasCoax() {
		w.shoot(u, Light, u.Bore(Main), u.EyeHeight(Main), false)
	}
}
