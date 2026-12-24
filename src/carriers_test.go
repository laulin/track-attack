package main

import (
	"bytes"
	"slices"
	"testing"
	"trackattack/src/sim"
)

func TestSupportVehicleModels(t *testing.T) {
	for _, role := range []string{"M8", "M3", "M21", "M16"} {
		i := slices.IndexFunc(catalogue[0], func(v vehicleCard) bool { return v.role == role })
		if i < 0 || vehicleNames[role] == "" || !catalogue[0][i].bothPaints() {
			t.Fatal("missing vehicle card or selector", role)
		}
		id := vehicleID{catalogue[0][i].kind, role}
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
