package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

type flash struct {
	sim.Event
	at         point
	age, angle float64
}

func newFlash(e sim.Event, angle float64, muzzle point) flash {
	t := flash{Event: e, at: p(e.To.X, e.EndY+.06, e.To.Z), angle: angle}
	if !e.Impact && e.Weapon == sim.QuadHeavy {
		pos := e.From.Add(sim.Forward(e.Shooter.Aim).Mul(quadReach(e.StartY - e.Shooter.EyeHeight(sim.Mounted))))
		t.at = p(pos.X, e.StartY, pos.Z)
	} else if !e.Impact && e.Shooter != nil && e.Shooter.Role == "MORT" {
		t.at = p(e.From.X, e.StartY, e.From.Z)
	} else if !e.Impact && e.Shooter != nil && e.Shooter.Infantry() && e.Shooter.Role != "MG" {
		f := sim.Forward(e.Shooter.Aim)
		at := e.From.Add(f.Mul(1.25)).Add(sim.V(-f.Z, f.X).Mul(.124))
		t.at = p(at.X, 1.32, at.Z)
		if e.Shooter.Garrison != 0 {
			t.at.y = e.StartY
		}
	} else if !e.Impact && muzzle.z != 0 {
		f := sim.Forward(e.Shooter.Aim)
		if e.Shooter.Role == "STUG" {
			// The firing event already originates at the trunnions.
			length := -muzzle.z - sim.StuGPivot
			muzzle.z = -length * math.Cos(e.Shooter.Pitch)
			muzzle.y += length * math.Sin(e.Shooter.Pitch)
		}
		pos := e.From.Add(f.Mul(-muzzle.z)).Add(sim.V(-f.Z, f.X).Mul(muzzle.x))
		t.at = p(pos.X, sim.ChassisLift+muzzle.y, pos.Z)
	} else if !e.Impact {
		// The sight is above the barrel. Keep the flash in front of the
		// hull even when the reticle is aimed at a nearby obstacle.
		d := e.To.Sub(e.From)
		offset := 4.3
		if e.Mounted {
			offset = 1.8
		}
		k := offset / max(.001, d.Len())
		t.at = p(e.From.X+d.X*k, e.StartY+(e.EndY-e.StartY)*k-.18, e.From.Z+d.Z*k)
	}
	return t
}

func (t flash) intensity() float64 {
	duration := .065
	if t.Heavy {
		duration = .115
	}
	if t.Impact {
		duration *= .68
	}
	return math.Pow(max(0, 1-t.age/duration), 1.6)
}

// The hot core and the jets share the barrel's local frame. Add their
// light over the scene while still testing against the scene depth.
func (f *effects) flame(cam rl.Camera3D, at, axis rl.Vector3, radius, angle, energy float64) {
	if energy < .01 {
		return
	}
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(axis, rl.NewVector3(0, 1, 0)))
	up := rl.Vector3CrossProduct(right, axis)
	r := float32(radius * (1.38 - .38*energy))
	lobe := func(pos rl.Vector3, kind, color int, size, alpha float32) {
		rl.DrawBillboardRec(cam, f.atlas, atlasRect(kind), pos, rl.NewVector2(size*r, size*r), rl.Fade(rgb(color), alpha*float32(energy)))
	}
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	lobe(at, glow, 0xff8424, 8, .93)
	for i := range 7 {
		a := angle + float64(i)*2.39996
		side := rl.Vector3Add(rl.Vector3Scale(right, float32(math.Cos(a))), rl.Vector3Scale(up, float32(math.Sin(a))))
		d := r * float32(.45+.39*math.Sin(3*a))
		pos := rl.Vector3Add(at, rl.Vector3Add(rl.Vector3Scale(side, d), rl.Vector3Scale(axis, r*float32(.15+.3*float64(i%4)))))
		lobe(pos, fireball, 0xff7116, 1.04, .63)
		lobe(pos, glow, 0xffdb58, 1.55, .8)
		// Irregular tongues of gas taper outwards from the core.
		for j := 1; j <= 3; j++ {
			jet := rl.Vector3Add(pos, rl.Vector3Scale(side, d*float32(j)*.34))
			lobe(jet, fireball, 0xff8821, .73-.16*float32(j), .62-.13*float32(j))
		}
	}
	lobe(at, fireball, 0xffed96, 1.36, 1)
	lobe(at, glow, 0xfffbe6, 2.4, 1)
	rl.EndBlendMode()
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

func (s *scene) gunfire(cam rl.Camera3D, w *sim.World, view int) {
	f := &s.fx
	for _, t := range f.flashes {
		if t.Shooter == w.Player() && t.Mounted && view == sim.Mounted {
			continue
		}
		if t.Impact && t.Heavy {
			// Explosive hits have their own fireball. A solid shot gives
			// a short white flash at the surface, followed by fragments.
			size := float32(2.4)
			if t.Metal {
				size = 4.5
			}
			rl.BeginBlendMode(rl.BlendAdditive)
			rl.DisableDepthMask()
			rl.DrawBillboardRec(cam, f.atlas, atlasRect(glow), t.at.relative(f.origin).vec(),
				rl.NewVector2(size*1.6, size), rl.Fade(rgb(0xfff5dc), float32(t.intensity())))
			rl.EndBlendMode()
			rl.EnableDepthMask()
			continue
		}
		radius := .23
		if t.Heavy {
			radius = .89
		}
		if t.Impact {
			radius *= .68
		}
		dir := t.To.Sub(t.From)
		axis := rl.Vector3Normalize(p(dir.X, t.EndY-t.StartY, dir.Z).vec())
		if !t.Impact && t.Shooter != nil {
			t.at.y += s.chassisBase(t.Shooter) - sim.ChassisLift
		}
		f.flame(cam, t.at.relative(f.origin).vec(), axis, radius, t.angle, t.intensity())
	}
}

// Draw only the moving incandescent tail, at the same elevation as the
// collision sweep. Short segments preserve the arc of slow shells.
func (f *effects) shell(shot sim.Projectile, fraction float64) {
	head := shot.Distance - (1-fraction)*shot.Speed*sim.DT
	if shot.Gun == sim.Grenade {
		v, y := shot.At(head)
		at := p(v.X, y, v.Z).relative(f.origin)
		angle := head * 1.25
		handle := p(.29*shot.Dir.X*math.Cos(angle), .29*math.Sin(angle), .29*shot.Dir.Z*math.Cos(angle))
		rl.DrawCylinderEx(at.vec(), at.add(handle).vec(), .028, .028, 6, rgb(0xb28955))
		rl.DrawCylinderEx(at.vec(), rl.Vector3Lerp(at.vec(), at.add(handle).vec(), .38), .064, .064, 8, rgb(0x494e36))
		return
	}
	if head <= 3 {
		return
	}
	radius := float32(.045)
	length := shot.Speed * .042
	start := max(3., head-length)
	at := func(d float64) rl.Vector3 {
		v, y := shot.At(d)
		return p(v.X, y, v.Z).relative(f.origin).vec()
	}
	prev := at(start)
	for j := 1; j <= 4; j++ {
		end := at(start + (head-start)*float64(j)/4)
		rl.DrawCylinderEx(prev, end, radius*float32(j-1)/4, radius*float32(j)/4, 5, rgb([]int{0xda5820, 0xff8a19, 0xffcd48, 0xfff6b6}[j-1]))
		prev = end
	}
	v, y := shot.At(head)
	f.cloud(p(v.X, y, v.Z), float64(radius)*17, float64(radius)*17, glow, 0xffb025, .78)
}

// Tracer light adds to the scene but still respects its depth buffer.
func (f *effects) drawRounds(cam rl.Camera3D, w *sim.World, fraction float64) {
	active := len(w.TracerEnds) > 0 || w.Flight != nil && w.Flight.Mode == sim.Strafe
	for _, shot := range w.Shots {
		if !shot.MG {
			f.shell(shot, fraction)
		}
		active = active || shot.Tracer
	}
	if !active {
		return
	}
	night := float32(1 - w.Daylight())
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	draw := func(shot sim.Projectile, distance float64) {
		if distance <= 3 {
			return
		}
		at := func(d float64) rl.Vector3 {
			v, y := shot.At(d)
			return p(v.X, y, v.Z).relative(f.origin).vec()
		}
		f.tracer(cam, at(max(3., distance-14)), at(distance), night)
	}
	for _, shot := range w.Shots {
		if shot.Tracer {
			draw(shot, shot.Distance-(1-fraction)*shot.Speed*sim.DT)
		}
	}
	for _, shot := range w.TracerEnds {
		draw(shot, shot.Distance)
	}
	if run := w.Flight; run != nil && run.Mode == sim.Strafe {
		t := run.Time(w.Tick, fraction)
		for i := sim.TracerInterval - 1; i < len(run.Points); i += sim.TracerInterval {
			pos, y, live := run.Round(i, t)
			if !live || t <= run.Release(i) {
				continue
			}
			tail, h, _ := run.Round(i, max(run.Release(i), t-.021))
			f.tracer(cam, p(tail.X, h, tail.Z).relative(f.origin).vec(), p(pos.X, y, pos.Z).relative(f.origin).vec(), night)
		}
	}
	rl.EndBlendMode()
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

func (f *effects) tracer(cam rl.Camera3D, tail, head rl.Vector3, night float32) {
	// Keep the core visible at range without filling the sight at the muzzle.
	span := rl.Vector3Distance(cam.Position, head) * float32(math.Tan(float64(cam.Fovy)*math.Pi/360))
	r := min(.005*span, max(.035, .00165*span))
	rl.DrawCylinderEx(tail, head, 0, r*(2.5+night), 6, rl.Fade(rgb(0xff4a08), .27+.23*night))
	rl.DrawCylinderEx(tail, head, 0, r, 6, rgb(0xffb636))
	lobe := func(size float32, color int, strength float32) {
		rl.DrawBillboardRec(cam, f.atlas, atlasRect(glow), head, rl.NewVector2(size*r, size*r), rl.Fade(rgb(color), strength))
	}
	// Looking down the barrel foreshortens the whole streak to a point.
	axis := rl.Vector3Normalize(rl.Vector3Subtract(head, tail))
	sight := rl.Vector3Normalize(rl.Vector3Subtract(head, cam.Position))
	along := rl.Vector3DotProduct(axis, sight)
	bloom := 1 + .68*along*along*along*along
	lobe((22+22*night)*bloom, 0xff560c, .62+.36*night)
	lobe((10+6*night)*bloom, 0xffb13b, 1)
	lobe(5*bloom, 0xfffee4, 1)
}
