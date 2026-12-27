package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	"trackattack/src/lan"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestLANProfileAndSaves(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	p := readProfile(path)
	if !lan.ValidName(p.Nickname) || p.GamePort != lan.DefaultPort || p.Offline || p.Keys.set(fire, rl.KeyF1) {
		t.Fatal("LAN defaults or F1 reservation")
	}
	p.Keys[fire] = rl.KeyF1
	p.Nickname = "Baker"
	p.GamePort = 40400
	p.NormandyCompleted = 12
	p.Offline = true
	if err := p.save(path); err != nil {
		t.Fatal(err)
	}
	got := readProfile(path)
	if got.Nickname != "Baker" || got.GamePort != 40400 || got.Keys[fire] == rl.KeyF1 || got.NormandyCompleted != 12 || !got.Offline {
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
	for _, order := range []command{designate, call75, halt, follow} {
		if order.guestAllowed() {
			t.Fatalf("guest can issue host command %d", order)
		}
	}
	g.issueCommand(callRecovery)
	if !g.extra.CallRecovery || w.Recovery.Phase != sim.Ready {
		t.Fatal("guest should request recovery from the host")
	}
}
