package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
	"trackattack/src/lan"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestLANProfileAndSaves(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	p := readProfile(path)
	if !lan.ValidName(p.Nickname) || p.GamePort != lan.DefaultPort || p.Offline || p.Keys[playerList] != rl.KeyF1 {
		t.Fatal("LAN defaults or player list shortcut")
	}
	p.Keys.set(playerList, rl.KeyF3)
	p.Keys.set(fire, rl.KeyF1)
	p.Nickname = "Baker"
	p.GamePort = 40400
	p.NormandyCompleted = 12
	p.Offline = true
	if err := p.save(path); err != nil {
		t.Fatal(err)
	}
	got := readProfile(path)
	if got.Nickname != "Baker" || got.GamePort != 40400 || got.Keys[fire] != rl.KeyF1 || got.Keys[playerList] != rl.KeyF3 || got.NormandyCompleted != 12 || !got.Offline {
		t.Fatal("profile migration", got)
	}
	a := app{path: path}
	a.w = sim.Deploy(6, 1, sim.Campaign, 0, nil)
	a.guest = &lan.Client{}
	a.saveBattle()
	file, _ := a.slotPaths(sim.Campaign)
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("guest wrote a campaign save")
	}
}

func TestBrowserDeduplicatesAndExpires(t *testing.T) {
	ch := make(chan lan.Listing, 2)
	ad := lan.Listing{Session: "session", Address: "127.0.0.1:12345", Seen: time.Now()}
	ch <- ad
	ad.Address = "192.168.1.1:12345"
	ch <- ad
	b := browser{found: ch}
	b.refresh()
	if len(b.list) != 1 {
		t.Fatal("duplicate LAN entries")
	}
	b.list[0].Seen = time.Now().Add(-5 * time.Second)
	b.refresh()
	if len(b.list) != 0 {
		t.Fatal("stale LAN entries")
	}
}

func TestLegacyLANProfile(t *testing.T) {
	for _, data := range []string{
		`{"Nickname":"Scout","NormandyCompleted":11}`,
		`{"Nickname":"Scout","NormandyCompleted":11,"GamePort":39741}`,
	} {
		path := filepath.Join(t.TempDir(), "progress.json")
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		got := readProfile(path)
		if got.GamePort != lan.DefaultPort || got.Nickname != "Scout" || got.NormandyCompleted != 11 {
			t.Fatal("legacy profile lost settings", got)
		}
	}
}

func TestGuestRecoveryCommand(t *testing.T) {
	w := sim.Deploy(1, 1, sim.Campaign, 0, nil)
	w.Active = 1
	g := game{w: w, session: session{guest: &lan.Client{Slot: 1}}}
	g.issueCommand(callRecovery)
	if !g.extra.CallRecovery || w.Recovery.Phase != sim.Ready {
		t.Fatal("guest should request recovery from the host")
	}
}

func TestObserverHostRebuildsAtGuestCamp(t *testing.T) {
	w := sim.Deploy(1, 1, sim.Single, 0, nil)
	w.Join(1)
	w.Won, w.Battle.Done[0] = true, true
	for i, u := range w.Units[:w.Pilots()] {
		if i != w.Vehicle(1) {
			u.HP = 0
		}
	}
	guest := w.Units[1]
	camp := &w.Camps().Sites[0]
	guest.Pos, guest.Landing, guest.Speed = camp.XY.Pos(), false, 0
	for range sim.CaptureTicks {
		w.Step(sim.Input{})
		w.ClearEvents()
	}
	g := game{w: w, session: session{host: &lan.Host{}}, selected: w.Active, tactical: true}
	if !g.spectator() || !w.CampOpen(0) {
		t.Fatal("guest could not hold the camp for the observing host", w.Message)
	}
	g.openChart()
	if !g.depot.open || len(g.depot.roles) != w.Pilots() {
		t.Fatal("host cannot manage the squad")
	}
	g.depot.roles[1] = "FIREFLY"
	g.applySquad()
	if g.depot.problem != "" || g.chosen(1) || guest.VehicleCode() != "FIREFLY" {
		t.Fatal("rebuild failed or added a guest to the host's selection", g.depot.problem)
	}
	w.Step(sim.Input{})
	if g.spectator() || w.Vehicle(1) != 1 || w.Vehicle(0) != 0 || w.Player().HP <= 0 {
		t.Fatal("rebuilding did not return the host to a free vehicle")
	}
}

func TestGuestMapCommands(t *testing.T) {
	config := sim.DefaultSkirmish(43)
	config.Vehicles[1] = "M21"
	w := sim.NewSkirmish(config, 1)
	w.Active = 1
	g := game{w: w, selected: 1, session: session{guest: &lan.Client{Slot: 1}}, tactical: true}
	g.chart.focus(w)
	u := w.Player()
	point := u.Pos.Add(sim.Forward(u.Yaw).Mul(200))
	g.multi = true
	w.Battle.Round = 2
	g.areaFire(point)
	w.Battle.Round = 0
	if o := g.extra.Order; o == nil || o.Kind != sim.AreaFire || !o.Queue || !o.Smoke || o.Point != point || u.CurrentOrder != nil {
		t.Fatal("guest map lost its target, queue or smoke selection", o)
	}
	g.multi = false
	x, y := g.chart.project(point)
	g.beginOrder(x, y, true)
	g.finishDrag(x, y)
	if o := g.extra.Order; o == nil || o.Kind != sim.AttackMove || o.Queue || o.Point.Sub(point).Len() > .001 || u.CurrentOrder != nil {
		t.Fatal("guest movement should go through the host", o)
	}
}

func TestGuestPlatoonControls(t *testing.T) {
	w := sim.NewSkirmish(sim.DefaultSkirmish(43), 1)
	w.Active = 1
	client := &lan.Client{Slot: 1, Players: lan.Roster{
		{Name: "Host", Vehicle: 0}, {Name: "Driver", Vehicle: 1}, {Name: "Baker", Vehicle: 2},
	}}
	g := game{w: w, selected: 1, session: session{guest: client}}
	g.reset(w.Player())
	for key, kind := range map[command]sim.OrderKind{
		follow: sim.Follow, designate: sim.DesignateTarget, halt: sim.Halt, call75: sim.FireAtSight,
	} {
		g.extra = sim.Control{}
		g.issueCommand(key)
		o := g.extra.Order
		if o == nil || o.Kind != kind {
			t.Fatalf("wheel command %d missing", key)
		}
		if key != call75 && !slices.Equal(o.Group, []int{3}) {
			t.Fatal("wheel selection includes another driver", o.Group)
		}
		if (key == call75 || key == designate) && (o.Sight != g.direction(w.Player()) || o.View != g.view) {
			t.Fatal("wheel did not capture the sight at release")
		}
	}
	g.formation(sim.MoveFormation, w.Flag, true)
	if o := g.extra.Order; !slices.Equal(o.Group, []int{1, 3}) || !o.Queue {
		t.Fatal("wrong formation", o)
	}
	g.selectCrew(3, false)
	g.mode = sim.Rockets
	point := w.Units[3].Pos.Add(sim.V(0, -100))
	if !g.requestFire(point) || w.Fire.Active() {
		t.Fatal("guest should send support to the host without predicting impacts")
	}
	if o := g.extra.Order; o.Kind != sim.RequestFire || o.Mode != sim.Rockets || o.Point != point || !slices.Equal(o.Group, []int{3}) {
		t.Fatal("wrong observer or support request", o)
	}
	g.requestRecovery(3)
	if o := g.extra.Order; o.Kind != sim.RequestRecovery || !slices.Equal(o.Group, []int{3}) {
		t.Fatal("wrong recovery caller", o)
	}
	if g.takeControl(0) || g.takeControl(2) || !g.takeControl(3) || g.extra.Take != 4 || w.Active != 1 {
		t.Fatal("guest failed to request a free seat")
	}
}
