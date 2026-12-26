package main

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"trackattack/src/sim"
)

func TestSupportVehicleModels(t *testing.T) {
	for _, role := range []string{"M8", "M3", "M21", "M16"} {
		i := slices.IndexFunc(catalogue[0], func(v vehicleCard) bool { return v.role == role })
		if i < 0 || vehicleNames[role] == "" {
			t.Fatal("missing vehicle card or selector", role)
		}
		card := catalogue[0][i]
		if !slices.Contains(guideLists[guideNormandy][0], card) || !slices.Contains(guideLists[guideArdennes][0], card) {
			t.Fatal("expected support vehicle in both campaigns", role)
		}
		id := vehicleID{card.kind, role}
		summer, winter := id.finish(false, false), id.finish(false, true)
		if len(summer.turret.xyz) == 0 || summer.muzzle.z >= 0 || !slices.Equal(summer.hull.xyz, winter.hull.xyz) ||
			bytes.Equal(summer.hull.rgba, winter.hull.rgba) || bytes.Equal(summer.turret.rgba, winter.turret.rgba) {
			t.Fatal("missing gun or seasonal paint", role)
		}
		u := &sim.Unit{Type: id.kind, Role: role, Pos: sim.V(15, 30), Yaw: 1.4, Aim: .32}
		var o optics
		o.reset(u)
		if o.station(currentPose(u)).pos != u.SightPosition(sim.Main) {
			t.Fatal("camera and firing line disagree", role)
		}
		if gain, _ := engineMix(u, 0, false); gain <= 0 {
			t.Fatal("no engine", role)
		}
	}
}

func TestHalfTrackOptics(t *testing.T) {
	for _, role := range []string{"M3", "M21", "M16"} {
		u := &sim.Unit{Type: sim.HalfTrack, Role: role, Yaw: 1.2, Aim: .37, Pitch: -.018}
		var o optics
		o.reset(u)
		o.moveHead(115, 40)
		bearing := o.direction(u)
		if bearing.Yaw <= u.Yaw || u.Aim != .37 {
			t.Fatal("looking around turned the gun")
		}
		o.post(u, sim.Glasses)
		o.post(u, sim.Main)
		if o.direction(u) != bearing {
			t.Fatal("lost driver's heading")
		}
		o.center(u)
		if o.direction(u).Yaw != u.Yaw {
			t.Fatal("view not centered")
		}
		o.post(u, sim.Mounted)
		v := o.station(currentPose(u))
		if v.pos != u.SightPosition(sim.Mounted) || v.height != u.EyeHeight(sim.Mounted) || o.direction(u) != u.Bore(sim.Mounted) {
			t.Fatal("sight and weapon out of alignment")
		}
		o.move(0, 0, 1)
		o.advance(.3)
		if (role == "M21") != (o.magnification() > 2) {
			t.Fatal("wrong sight zoom", role)
		}
	}
}

func TestHalfTrackRearView(t *testing.T) {
	for _, role := range []string{"M3", "M21", "M16"} {
		u := &sim.Unit{Type: sim.HalfTrack, Role: role, Yaw: 1.2, Aim: .37}
		var o optics
		o.reset(u)
		for _, side := range sides {
			o.center(u)
			o.moveHead(side*2000, 0)
			camera := o.station(currentPose(u))
			if math.Abs(sim.Delta(camera.yaw, u.Yaw+math.Pi)) > 1e-8 || u.Aim != .37 {
				t.Fatal("cannot look straight back independently of the weapon", role)
			}
			right := sim.Forward(u.Yaw + math.Pi/2)
			x := camera.pos.X*right.X + camera.pos.Z*right.Z
			if side < 0 && x > -1.1 || side > 0 && math.Abs(x) > .2 {
				t.Fatal("rear view blocked", role, side, x)
			}
			o.post(u, sim.Glasses)
			o.post(u, sim.Main)
			if o.station(currentPose(u)).pos.Sub(camera.pos).Len() > .001 {
				t.Fatal("changed shoulders when lowering binoculars")
			}
		}
		o.center(u)
		if o.station(currentPose(u)).pos != u.SightPosition(sim.Main) {
			t.Fatal("driver did not return to seat")
		}
		// The driver sees the same variant-specific rear as other crews.
		id := modelID(u)
		inside, outside := id.finish(true, false), id.finish(false, false)
		behind := func(m mesh) int {
			n := 0
			for i := 2; i < len(m.xyz); i += 3 {
				if m.xyz[i] > 2.89 {
					n++
				}
			}
			return n
		}
		if n := behind(inside.hull); n == 0 || n != behind(outside.hull) || !slices.Equal(inside.turret.xyz, outside.turret.xyz) {
			t.Fatal("missing rear door or weapon", role)
		}
	}
}

func TestQuadMount(t *testing.T) {
	v := vehicleID{sim.HalfTrack, "M16"}.build(false)
	u := &sim.Unit{Type: sim.HalfTrack, Role: "M16"}
	eye := u.EyeHeight(sim.Mounted)
	if eye != sim.ChassisLift+quadEye {
		t.Fatal("mount built around the wrong sight line")
	}
	for i := range 4 {
		x, y := sim.QuadBarrel(i)
		// Search the turret around each bore for its muzzle, and outboard
		// of it for the ammunition chest.
		muzzle, chest := 0., false
		for j := 0; j < len(v.turret.xyz); j += 3 {
			a, b, c := float64(v.turret.xyz[j]), float64(v.turret.xyz[j+1]), float64(v.turret.xyz[j+2])
			if math.Hypot(a-x, b-quadEye-y) < .05 {
				muzzle = min(muzzle, c)
			}
			if a*math.Copysign(1, x) > .9 && math.Abs(b-quadEye-y) < .15 {
				chest = true
			}
			// The mount must clear the sides of the bed in every direction.
			if b < 2.3 && math.Hypot(a, c) > .96 {
				t.Fatal("turret strikes the hull", a, b, c)
			}
		}
		if !chest {
			t.Fatal("missing ammunition chest", i)
		}
		from := u.SightPosition(sim.Mounted).Add(sim.V(x, 0))
		f := newFlash(sim.Event{Shooter: u, Weapon: sim.QuadHeavy, From: from, StartY: eye + y}, 0, point{})
		reach := math.Hypot(f.at.x-from.X, f.at.z-from.Z)
		if math.Abs(reach+muzzle) > .002 || math.Abs(f.at.y-eye-y) > 1e-6 {
			t.Fatal("flash away from the muzzle", i, reach, muzzle)
		}
	}
}

func TestJeepGun(t *testing.T) {
	id := vehicleID{sim.Jeep, ""}
	v := id.build(false)
	front, post := 0., math.Inf(-1)
	for i := 0; i < len(v.turret.xyz); i += 3 {
		y, z := float64(v.turret.xyz[i+1]), float64(v.turret.xyz[i+2])
		front = min(front, z)
		// The windshield frame ends at 2.085 m.
		if z < -.55 && y < 2.1 {
			t.Fatal("barrel strikes the windshield", y, z)
		}
		if math.Abs(z-jeepGunZ) < .03 {
			post = max(post, y)
		}
	}
	if math.Abs(v.muzzle.z-front) > .002 || v.muzzle.y != jeepGunY || v.fixedGun() {
		t.Fatal("flash away from the muzzle", v.muzzle, front)
	}
	if math.Abs(post-jeepGunY-lightSight) > 1e-6 || math.Abs(lightBore+lightSight-mountSight) > 1e-9 {
		t.Fatal("front sight off the sight line", post)
	}
}
