package lan

import (
	"compress/flate"
	"context"
	"encoding/json"
	"net"
	"strconv"
	"testing"
	"time"
	"trackattack/src/sim"
)

func TestSession(t *testing.T) {
	w := sim.NewSkirmish(sim.DefaultSkirmish(42), 1)
	h, err := listen(w, "Host", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	addr := net.JoinHostPort("localhost", strconv.Itoa(h.lastAd.Port))
	connect := func(code, wantError string) *Client {
		t.Helper()
		type result struct {
			c   *Client
			err error
		}
		ch := make(chan result, 1)
		go func() { c, e := Connect(context.Background(), addr, "Guest", code); ch <- result{c, e} }()
		deadline := time.After(5 * time.Second)
		for {
			h.Poll(w, "Host")
			select {
			case <-deadline:
				t.Fatal("join timed out")
			case r := <-ch:
				if (r.err == nil) != (wantError == "") || r.err != nil && r.err.Error() != wantError {
					t.Fatalf("join error %v, expected %q", r.err, wantError)
				}
				if r.c != nil {
					t.Cleanup(r.c.Close)
				}
				return r.c
			case <-time.After(time.Millisecond):
			}
		}
	}
	if !ValidCode(h.Code) {
		t.Fatal("code format")
	}
	wrong := "AAAAAA"
	if wrong == h.Code {
		wrong = "BBBBBB"
	}
	connect(wrong, "Join failed · Check the code or retry later")
	c := connect(h.Code, "")
	second := connect(h.Code, "")
	connect(h.Code, "")
	connect(h.Code, "Game full")
	state := c.conn.ConnectionState()
	if state.TLS.NegotiatedProtocol != protocol || !state.SupportsDatagrams.Remote || !state.SupportsDatagrams.Local {
		t.Fatal("QUIC datagrams not negotiated")
	}
	// Hold the first snapshot open. Subsequent snapshots must still be usable.
	stalled, err := h.peers[c.Slot].conn.OpenUniStream()
	if err != nil {
		t.Fatal(err)
	}
	stale, err := flate.NewWriter(stalled, flate.BestSpeed)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewEncoder(stale).Encode(frame{}); err != nil || stale.Flush() != nil {
		t.Fatal("cannot start stalled stream", err)
	}
	var replica *sim.World
	pump := func(check func() bool) {
		t.Helper()
		until := time.Now().Add(4 * time.Second)
		for time.Now().Before(until) {
			h.Poll(w, "Host")
			h.Inputs(w)
			w.Step(sim.Input{})
			h.Publish(w, w.Battle.Assembly != nil && w.Battle.Assembly.Editing)
			w.ClearEvents()
			next, _, err := c.Update(replica)
			if err != nil {
				t.Fatal(err)
			}
			if next != nil {
				replica = next
				if check() {
					return
				}
			}
			time.Sleep(2 * time.Millisecond)
		}
		t.Fatal("snapshot timed out")
	}
	pump(func() bool { return c.Players[3].Name != "" })
	// Finishing an older stream must not replace the current world.
	if err := stale.Close(); err != nil || stalled.Close() != nil {
		t.Fatal("cannot complete stalled stream", err)
	}
	if replica.Active != 1 || w.Active != 0 {
		t.Fatal("wrong seat")
	}
	// Each connection owns one marker. The host relays edits to the other guests.
	hostPoint, guestPoint := w.Player().Pos, w.Units[1].Pos
	w.Waypoint = &hostPoint
	c.SetWaypoint(&guestPoint)
	var other *sim.World
	updateSecond := func() {
		t.Helper()
		next, _, err := second.Update(other)
		if err != nil {
			t.Fatal(err)
		}
		if next != nil {
			other = next
		}
	}
	pump(func() bool {
		updateSecond()
		return second.Players[1].Waypoint != nil
	})
	if *second.Players[1].Waypoint != guestPoint || second.Players[0].Waypoint == nil || *second.Players[0].Waypoint != hostPoint || other.Waypoint != nil {
		t.Fatal("shared markers replaced the viewer's own waypoint")
	}
	// Competing requests use the same aircraft. Both clients must see
	// the same target, remaining rockets and resupply trip.
	air := func(client *Client, local *sim.World) {
		point := local.Player().Pos.Add(sim.V(0, -180))
		order := sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.RequestFire, Point: point}, Group: []int{local.Active}, Mode: sim.Rockets}
		client.Predict(local, sim.Control{Order: &order})
		order.Group[0] = 0
	}
	replica.Units[1].ControlGroups = 1 << 6
	air(c, replica)
	air(second, other)
	pump(func() bool {
		updateSecond()
		return replica.Fire.Active() && other.Fire.Active() && replica.Message == "Fire mission in progress"
	})
	for _, world := range []*sim.World{w, replica, other} {
		if world.Fire.Target != w.Fire.Target || world.Salvos(sim.Rockets) != 2 || world.AircraftReady() {
			t.Fatal("inconsistent shared air strike", world.Fire)
		}
	}
	if replica.Units[1].ControlGroups != 1<<6 || w.Units[1].ControlGroups != 0 || other.Units[1].ControlGroups != 0 {
		t.Fatal("control group lost or shared across players")
	}
	w.Tick = w.Fire.Start - 1
	pump(func() bool {
		updateSecond()
		return replica.ReloadLeft(sim.Strafe) > 0 && other.ReloadLeft(sim.Bomb) > 0
	})
	second.Predict(other, sim.Control{Order: &sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.RecallAir}}})
	pump(func() bool {
		updateSecond()
		return replica.RefuelUntil > 0 && other.RefuelUntil > 0
	})
	if w.RefuelUntil != replica.RefuelUntil || w.RefuelUntil != other.RefuelUntil || w.CanRecall() {
		t.Fatal("guests did not share the recall")
	}
	c.SetWaypoint(nil)
	pump(func() bool { return c.Players[1].Waypoint == nil && c.Players[0].Waypoint != nil })
	second.SetWaypoint(&guestPoint)
	pump(func() bool { return c.Players[2].Waypoint != nil })
	c.Rename("Radio")
	pump(func() bool { return c.Players[1].Name == "Radio" && c.Players[1].Millis > 0 })
	s := sim.Sight{Yaw: 1}
	for range 5 {
		c.Predict(replica, sim.Control{Input: sim.Input{Turn: 1, Sight: &s}})
	}
	s.Yaw = -1
	if c.pending[0].Control.Sight.Yaw != 1 {
		t.Fatal("sight aliased")
	}
	pump(func() bool { return len(c.pending) == 0 && replica.Tick >= w.Tick-h.peers[1].age+7 })
	if replica.Player().Yaw != w.Units[1].Yaw {
		t.Fatal("failed to reconcile")
	}
	// Switch via the reliable control stream while movement keeps arriving.
	h.Remove(w, 2, false)
	c.Predict(replica, sim.Control{Take: 3})
	c.Predict(replica, sim.Control{Input: sim.Input{Gas: 1}})
	pump(func() bool { return c.Players[1].Vehicle == 2 })
	c.Predict(replica, sim.Control{Take: 2})
	pump(func() bool { return c.Players[1].Vehicle == 1 })
	connect(h.Code, "")
	pump(func() bool { return c.Players[2].Vehicle == 2 })
	w.Units[1].HP = 0
	pump(func() bool { return c.Players[c.Slot].Vehicle < 0 })
	h.Remove(w, 2, false)
	pump(func() bool { return c.Players[c.Slot].Vehicle == 2 })
	connect(h.Code, "")
	pump(func() bool { return c.Players[2].Name != "" })
	if c.Players[2].Waypoint != nil {
		t.Fatal("new guest inherited the disconnected guest's marker")
	}
	c.SetWaypoint(&guestPoint)
	pump(func() bool { return c.Players[1].Waypoint != nil })
	w = sim.DeployArdennes(2, 1, nil)
	h.Reset(w)
	pump(func() bool { return replica.Winter() })
	if c.Players[1].Waypoint != nil || c.Players[0].Waypoint != nil {
		t.Fatal("previous mission's markers survived the reset")
	}
	// A winter order is sent once over the reliable action stream.
	w = sim.PrepareArdennes(10, 1, sim.Ardennes, nil)
	h.Reset(w)
	pump(func() bool { return c.Waiting && replica.Battle.WinterMission == 10 })
	w.Battle.Assembly.Resize(0, 3)
	pump(func() bool { return len(replica.Battle.Assembly.Roles) == 3 })
	w = w.DeployDraft()
	h.Reset(w)
	pump(func() bool { return !c.Waiting && replica.Pilots() == 3 })
	c.Predict(replica, sim.Control{WinterOrder: true})
	pump(func() bool { return replica.Battle.Winter.Recall })
	if !w.Battle.Winter.Recall || w.Battle.BridgeHP == 0 {
		t.Fatal("winter order lost or repeated")
	}
	// Waiting guests see a draft change even while the clock is stopped.
	w = sim.Prepare(11, 1, nil)
	h.Reset(w)
	pump(func() bool { return c.Waiting && replica.Battle.Number == 11 })
	w.Battle.Assembly.Roles = []string{"M3", "M4"}
	w.Battle.Assembly.Lead = 1
	pump(func() bool { return len(replica.Battle.Assembly.Roles) == 2 && replica.Battle.Assembly.Lead == 1 })
	if replica.Tick != 0 {
		t.Fatal("preparation advanced the clock")
	}
	w = w.DeployDraft()
	h.Reset(w)
	pump(func() bool { return !c.Waiting && replica.Pilots() == 2 })
	if c.Players[0].Vehicle != 1 || c.Players[1].Vehicle != 0 || c.Players[2].Vehicle >= 0 || c.Players[3].Vehicle >= 0 {
		t.Fatal("wrong assignments after downsizing")
	}
	w = sim.Deploy(1, 1, sim.Campaign, 0, nil)
	h.Reset(w)
	pump(func() bool { return replica.Battle.Number == 1 })
	c.Predict(replica, sim.Control{CallRecovery: true})
	pump(func() bool { return replica.Message == "Call from a vehicle on land" })
	if replica.Recovery.Phase != sim.Ready {
		t.Fatal("guest called recovery from a landing craft")
	}
	// Only the guest has landed. Dispatch must use that seat, even if a
	// movement datagram arrives before the reliable request.
	caller := w.Units[w.Vehicle(c.Slot)]
	caller.Pos, caller.Landing, caller.Speed = caller.Craft.Exit(), false, 0
	for _, u := range w.Units[w.Pilots():] {
		if u.Enemy {
			u.HP = 0
		}
	}
	c.Predict(replica, sim.Control{CallRecovery: true})
	c.Predict(replica, sim.Control{})
	pump(func() bool { return replica.Recovery.Phase == sim.Inbound })
	if r := replica.Recovery; r.Crew != replica.Active || r.Pos.Sub(caller.Pos).Len() > sim.RecoveryRadius ||
		w.Active != 0 || w.Recovery.Pos != r.Pos || w.Recovery.Phase != sim.Inbound {
		t.Fatal("guest and host disagree on the recovery dispatch", r, w.Recovery)
	}
	// An observer can replace losses at a teammate's camp. A second
	// request based on the old roster must not undo those replacements.
	w = sim.Deploy(1, 1, sim.Single, 0, nil)
	h.Reset(w)
	w.Won, w.Battle.Done[0] = true, true
	camp := &w.Camps().Sites[0]
	camp.Held = sim.CaptureTicks
	w.Player().Pos, w.Player().Landing, w.Player().Speed = camp.XY.Pos(), false, 0
	w.Units[1].HP = 0
	pump(func() bool { return c.Players[c.Slot].Vehicle < 0 && replica.CampOpen(0) })
	change := sim.SquadChange{Site: 0, Before: replica.SquadRoster(), Roles: []string{"M5", "FIREFLY", "DD", "DD"}}
	id := c.Rebuild(change)
	change.Roles[0] = "M4"
	pump(func() bool { return c.Players[c.Slot].Squad.ID == id })
	if c.Players[c.Slot].Squad.Error != "" || replica.Active != 1 || replica.Player().VehicleCode() != "FIREFLY" || w.Player().VehicleCode() != "M5" {
		t.Fatal("guest could not rebuild while observing", c.Players[c.Slot])
	}
	id = c.Rebuild(change)
	pump(func() bool { return c.Players[c.Slot].Squad.ID == id })
	if c.Players[c.Slot].Squad.Error == "" || w.Player().VehicleCode() != "M5" {
		t.Fatal("a stale camp request overwrote a newer selection")
	}
	config := sim.DefaultSkirmish(43)
	config.Vehicles[1] = "M21"
	w = sim.NewSkirmish(config, 1)
	h.Reset(w)
	pump(func() bool { return replica.Player().Role == "M21" })
	gun := replica.Player()
	ammo := gun.Ammo
	point := gun.Pos.Add(sim.Forward(gun.Yaw).Mul(225))
	order := sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.AreaFire, Point: point}}
	c.Predict(replica, sim.Control{Order: &order})
	order.Point = gun.Pos
	c.Predict(replica, sim.Control{})
	if gun.Ammo != ammo || gun.CurrentOrder != nil || c.pending[0].action() {
		t.Fatal("guest predicted or retained an area fire order")
	}
	pump(func() bool { return replica.Player().Ammo < ammo })
	if gun.Ammo != ammo-1 || w.Units[1].Ammo != gun.Ammo || gun.CurrentOrder != nil || len(replica.Shots) != 1 {
		t.Fatal("guest mortar order lost or repeated")
	}
	shot := replica.Shots[0]
	impact, _ := shot.At(shot.Limit)
	if !shot.Indirect || shot.PlayerCrew != 2 || impact.Sub(point).Len() > 5 {
		t.Fatal("wrong guest mortar trajectory", shot)
	}
	h.Remove(w, 1, true)
	connect(h.Code, "Banned for this session")
}

func guestSnapshot(t *testing.T, w *sim.World, c *Client, prev *sim.World, ack uint64) *sim.World {
	t.Helper()
	f := frame{Epoch: 1, World: w.Replica(nil, nil)}
	f.Players[c.Slot] = Player{Name: "Scout", Vehicle: w.Vehicle(c.Slot), Ack: ack}
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var packet frame
	if err = json.Unmarshal(b, &packet); err != nil {
		t.Fatal(err)
	}
	next, _, err := c.reconcile(prev, &packet)
	if err != nil {
		t.Fatal(err)
	}
	return next
}

func TestReplayPendingAfterCorrection(t *testing.T) {
	w := sim.NewSkirmish(sim.DefaultSkirmish(42), 1)
	w.Join(1)
	c := Client{Slot: 1, output: make(chan command, 10)}
	local := guestSnapshot(t, w, &c, nil, 0)
	ctl := sim.Control{Input: sim.Input{Gas: 1, Turn: 1}}
	for range 6 {
		c.Predict(local, ctl)
	}
	if local.Player().Yaw == w.Units[1].Yaw {
		t.Fatal("input not predicted")
	}
	w.Units[1].Yaw += .2
	for range 2 {
		w.RemoteControl(1, 1, ctl)
		w.Step(sim.Input{})
	}
	local = guestSnapshot(t, w, &c, local, 2)
	if len(c.pending) != 4 {
		t.Fatal("wrong acknowledgement window")
	}
	for range 4 {
		w.RemoteControl(1, 1, ctl)
		w.Step(sim.Input{})
	}
	if local.Player().Yaw != w.Units[1].Yaw || local.Player().Pos != w.Units[1].Pos {
		t.Fatal("unacknowledged ticks not replayed")
	}
}

func TestInvitationProof(t *testing.T) {
	code := randomCode()
	nonce := []byte("first connection")
	response := proof(code, "guest", "Able", nonce)
	for _, other := range [][]byte{
		proof(code, "guest", "Able", []byte("second connection")),
		proof(code, "host", "Able", nonce),
		proof(code, "guest", "Baker", nonce),
	} {
		if string(response) == string(other) {
			t.Fatal("proof was not bound to the connection, role and player")
		}
	}
}

func TestInputBacklog(t *testing.T) {
	w := sim.NewSkirmish(sim.DefaultSkirmish(10), 1)
	w.Join(1)
	c := Client{Slot: 1, epoch: 1, output: make(chan command, 2), reliable: make(chan command, 2)}
	c.Players[1] = Player{Name: "Scout", Vehicle: 1}
	c.Predict(w, sim.Control{Take: 3})
	for range 4 {
		c.Predict(w, sim.Control{Input: sim.Input{Gas: 1}})
	}
	if len(c.output) != 2 || len(c.reliable) != 1 {
		t.Fatal("wrong number of queued inputs or actions")
	}
	if a := <-c.reliable; a.Control.Take != 3 || a.Seq != 1 {
		t.Fatal("lost seat change during congestion")
	}
	for _, want := range []uint64{4, 5} {
		if m := <-c.output; m.Seq != want || m.action() {
			t.Fatal("stale or repeated input", m)
		}
	}
}

func TestCampReplacementControls(t *testing.T) {
	w := sim.Deploy(1, 1, sim.Single, 0, nil)
	w.Join(1)
	w.Won, w.Battle.Done[0] = true, true
	camp := &w.Camps().Sites[0]
	camp.Held = sim.CaptureTicks
	u := w.Units[1]
	u.Pos, u.Landing, u.Speed = camp.XY.Pos(), false, 0
	c := Client{Slot: 1, output: make(chan command, 2), reliable: make(chan command, 1)}
	h := Host{epoch: 1}
	h.peers[1] = &peer{input: c.output, actions: c.reliable}
	local := guestSnapshot(t, w, &c, nil, 0)
	roles := []string{"DD", "M5", "DD", "DD"}
	if local.ReformSquad(0, roles) == nil {
		t.Fatal("guest changed its own replica")
	}
	local.Battle.Round = 1
	drive := sim.Control{Input: sim.Input{Gas: 1}}
	c.Predict(local, drive)
	c.Predict(local, sim.Control{Take: 3})
	if err := w.ReformSquad(0, roles); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		h.Inputs(w)
		w.Step(sim.Input{})
	}
	local = guestSnapshot(t, w, &c, local, 0)
	if w.Vehicle(1) != 1 || local.Active != 1 || local.Player().VehicleCode() != "M5" ||
		u.Speed != 0 || local.Player().Speed != 0 || len(c.pending) != 0 || local.Battle.Round != 0 {
		t.Fatal("old vehicle controls carried over to a replacement")
	}
	c.Predict(local, drive)
	h.Inputs(w)
	w.Step(sim.Input{})
	if u.Speed <= 0 {
		t.Fatal("guest lost control of the replacement")
	}
}
