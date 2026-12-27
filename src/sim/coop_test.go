package sim

import (
	"encoding/json"
	"math"
	"testing"
)

func TestCoopAssignments(t *testing.T) {
	if Mission(0, 1).Join(1) {
		t.Fatal("training must remain solo")
	}
	w := NewSkirmish(DefaultSkirmish(43), 1)
	w.Select(2)
	for slot, vehicle := range []int{0, 1} {
		if !w.Join(slot+1) || w.Vehicle(slot+1) != vehicle || w.Select(vehicle) {
			t.Fatal("incorrect or stolen seat", slot)
		}
	}
	w.Units[0].HP = 0
	w.Step(Input{})
	if w.Vehicle(1) != 3 || w.Vehicle(2) != 1 || w.Active != 2 {
		t.Fatal("destroyed guest did not get spare vehicle")
	}
	if !w.Join(3) || w.Vehicle(3) != -1 || w.Join(4) {
		t.Fatal("observer or player limit")
	}
	w.Units[2].HP = 0
	w.Step(Input{Gas: 1})
	if w.Vehicle(0) != -1 || w.Active != 3 || !w.Watch(1) || w.Active != 1 || w.Select(1) {
		t.Fatal("host stole a seat")
	}
	start := w.Player().Pos
	for range 20 {
		w.Step(Input{Gas: 1, Fire: true})
	}
	if w.Lost || w.Player().Pos != start {
		t.Fatal("spectator input reached simulation")
	}
	w.Leave(2)
	if w.Vehicle(0) != 1 || w.Vehicle(1) != 3 {
		t.Fatal("free seat did not go to host")
	}
	w.Leave(1)
	if w.Vehicle(3) != 3 {
		t.Fatal("observer not promoted")
	}
	data, err := w.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	next, err := Restore(data)
	if err != nil || next.team != nil || !next.Select(3) {
		t.Fatal("network state leaked into save", err)
	}
}

func TestCoopIndependentGunners(t *testing.T) {
	w := NewSkirmish(DefaultSkirmish(42), 1)
	w.Join(1)
	w.Join(2)
	guest := w.Units[1]
	guest.Aim += math.Pi / 2 // Clear the friendly tank directly ahead.
	w.RemoteControl(1, 2, Control{Input: Input{Gas: 1}})
	w.RemoteControl(2, 2, Control{Input: Input{Gas: 2}})
	w.RemoteControl(1, 1, Control{Round: smoke, Input: Input{Fire: true, Turn: 1}})
	start := guest.Yaw
	w.Step(Input{Fire: true})
	if guest.Yaw == start || guest.Speed != 0 || w.Units[2].Speed != 0 || w.Battle.Round != 0 || w.Active != 0 {
		t.Fatal("controls crossed seats")
	}
	seen := [2]bool{}
	for _, p := range w.Shots {
		if p.PlayerCrew == 1 && p.Round == armourPiercing {
			seen[0] = true
		}
		if p.PlayerCrew == 2 && p.Round == smoke {
			seen[1] = true
		}
	}
	if !seen[0] || !seen[1] {
		t.Fatalf("independent ammunition or shooter attribution failed: %+v", w.Shots)
	}
	if (Control{Input: Input{Turret: math.NaN()}}).Valid() {
		t.Fatal("nonfinite control")
	}
}

func TestReplicaAllModes(t *testing.T) {
	for _, w := range []*World{Deploy(1, 1, Campaign, 0, nil), Deploy(6, 1, Single, 1, nil), Deploy(10, 1, Sequence, 0, nil), DeployArdennes(2, 1, nil), ArdennesMission(32, 1), NewSkirmish(DefaultSkirmish(22), 1), NewSkirmish(DefaultWinterSkirmish(34), 1)} {
		w.Join(1)
		var prev *World
		for range 2 {
			w.Step(Input{})
			data, err := json.Marshal(w.Replica(w.Events, w.TracerEnds))
			if err != nil {
				t.Fatal(err)
			}
			var r Replica
			if err := json.Unmarshal(data, &r); err != nil {
				t.Fatal(err)
			}
			copy, err := r.Apply(prev, 1)
			if err != nil {
				t.Fatal(w.Battle.Mode, err)
			}
			if copy.Tick != w.Tick || copy.Winter() != w.Winter() || copy.Battle.Op().ID != w.Battle.Op().ID || len(copy.Units) != len(w.Units) || copy.Camps().Sites[0].XY != w.Camps().Sites[0].XY {
				t.Fatal(w.Battle.Mode, "diverged")
			}
			if prev != nil && (copy.Atlas() != prev.Atlas() || copy.Player() != prev.Player()) {
				t.Fatal("cache or unit identity lost")
			}
			prev = copy
			w.ClearEvents()
		}
	}
}

func TestCoopSeatRequests(t *testing.T) {
	w := NewSkirmish(DefaultSkirmish(43), 1)
	w.Join(1)
	w.Join(2)
	w.RemoteControl(1, 1, Control{Take: 1})
	w.RemoteControl(1, 1, Control{Take: 3})
	if w.Vehicle(1) != 1 {
		t.Fatal("took an occupied seat")
	}
	w.RemoteControl(1, 1, Control{Take: 4})
	w.RemoteControl(2, 2, Control{Take: 4})
	w.RemoteControl(1, 1, Control{Input: Input{Gas: 1}})
	w.Step(Input{})
	if w.Vehicle(1) != 3 || w.Vehicle(2) != 2 || w.Units[3].Speed != 0 {
		t.Fatal("stale or conflicting seat request")
	}
}

func TestCoopRecoveryAtUtah(t *testing.T) {
	w := Deploy(1, 1, Campaign, 0, nil)
	w.Join(1)
	w.Join(2)
	i := w.Vehicle(1)
	u := w.Units[i]
	u.Pos, u.Landing, u.Speed = u.Craft.Exit(), false, 0
	call := Control{CallRecovery: true}
	w.RemoteControl(1, i, call)
	if w.Recovery.Phase != Ready || w.Message != "Recovery denied · Enemy in firing range" {
		t.Fatal("guest bypassed beach defenses", w.Message)
	}
	for _, enemy := range w.Units[w.Pilots():] {
		if enemy.Enemy {
			enemy.HP = 0
		}
	}
	w.RemoteControl(2, i, call)
	if w.Recovery.Phase != Ready {
		t.Fatal("guest dispatched to another player's vehicle")
	}
	u.HP = 12
	w.RemoteControl(1, i, call)
	r := w.Recovery
	if r.Phase != Inbound || r.Crew != i || w.Active != 0 || !w.team[1].cues.Radio {
		t.Fatal("guest dispatch failed", r, w.Message)
	}
	if w.CallRecovery(w.Active) || w.Recovery != r {
		t.Fatal("host replaced a pending recovery")
	}
	for range RecoveryLeg + ServiceTicks {
		w.tickRecovery()
	}
	if u.HP != u.Spec().MaxHP {
		t.Fatal("guest did not receive repairs")
	}
}

func TestGuestAreaFire(t *testing.T) {
	for _, role := range []string{"M21", "M8", "M105"} {
		t.Run(role, func(t *testing.T) {
			config := DefaultWinterSkirmish(43)
			config.Vehicles[0] = "M8"
			config.Vehicles[1] = role
			w := NewSkirmish(config, 1)
			w.Join(1)
			w.Battle.Round = smoke
			u := w.Units[1]
			ammo := u.Ammo
			point := u.Pos.Add(Forward(u.Yaw).Mul(225))
			fire := func(p Vec, queue, useSmoke bool) Control {
				return Control{Order: &VehicleOrder{MapOrder: MapOrder{Kind: AreaFire, Point: p, Smoke: useSmoke}, Queue: queue}}
			}
			w.RemoteControl(1, 0, fire(point, false, false))
			w.RemoteControl(1, 1, fire(u.Pos, false, false))
			w.RemoteControl(1, 1, fire(u.Pos.Add(V(1300, 0)), false, false))
			if u.busy() || w.Player().busy() {
				t.Fatal("accepted out-of-range fire or used another crew")
			}
			u.Reload = .1
			w.RemoteControl(1, 1, fire(point, false, false))
			w.RemoteControl(1, 1, fire(point, true, true))
			w.RemoteControl(1, 1, Control{Input: Input{View: Mounted}})
			for range 10 {
				w.Step(Input{})
			}
			if len(w.Shots) != 1 || !w.Shots[0].Indirect || w.Shots[0].PlayerCrew != 2 || w.Shots[0].Round != highExplosive {
				t.Fatal("missing or misattributed guest HE round", w.Shots)
			}
			u.Reload = 0
			w.Step(Input{})
			if len(w.Shots) != 2 || w.Shots[1].Round != smoke || w.Shots[1].PlayerCrew != 2 ||
				u.Ammo != ammo-2 || w.Battle.Round != smoke || w.Active != 0 {
				t.Fatal("queued smoke lost or host controls changed", w.Shots)
			}
			w.RemoteControl(1, 1, fire(point, false, false))
			w.RemoteControl(1, 1, Control{Order: &VehicleOrder{MapOrder: MapOrder{Kind: Halt}}})
			if u.busy() || len(u.Queue) != 0 {
				t.Fatal("guest could not cancel a salvo")
			}
		})
	}
}

func TestGuestMapOrders(t *testing.T) {
	w := NewSkirmish(DefaultSkirmish(43), 1)
	w.Join(1)
	u := w.Units[1]
	order := func(o MapOrder, queue bool) {
		w.RemoteControl(1, 1, Control{Order: &VehicleOrder{MapOrder: o, Queue: queue}})
	}
	target := u.Pos.Add(Forward(u.Yaw).Mul(40))
	order(MapOrder{Kind: AreaFire, Point: u.Pos.Add(V(150, 0))}, false)
	order(MapOrder{Kind: Move, Point: V(-1, -1)}, false)
	enemy := w.Units[w.Pilots()]
	enemy.Seen = false
	order(MapOrder{Kind: Engage, Enemy: 1}, false)
	if u.busy() {
		t.Fatal("accepted an incompatible gun, off-map destination or unseen enemy")
	}
	order(MapOrder{Kind: AttackMove, Point: target, Facing: V(1, 0)}, false)
	if !u.Advancing() || u.CurrentOrder.Facing != V(1, 0) || w.Player().busy() {
		t.Fatal("guest attack-move did not stay with its driver")
	}
	enemy.Seen, enemy.Last = true, enemy.Pos
	order(MapOrder{Kind: Engage, Enemy: 1}, true)
	if len(u.Queue) != 1 || u.Queue[0].Enemy != 1 {
		t.Fatal("guest could not queue a spotted target")
	}
	order(MapOrder{Kind: Halt}, false)
	if u.busy() || len(u.Queue) > 0 {
		t.Fatal("guest could not stop")
	}
}
