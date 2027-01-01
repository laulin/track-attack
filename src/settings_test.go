package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestColorFilterProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	if got := readProfile(path).ColorFilter; got != filterFront {
		t.Fatalf("new profile uses filter %d, want Front", got)
	}
	for _, data := range []string{
		`{"Completed":2}`,
		`{"Completed":2,"ColorFilter":-1}`,
		`{"Completed":2,"ColorFilter":99}`,
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if p := readProfile(path); p.ColorFilter != filterFront || p.Completed != 2 {
			t.Fatalf("expected Front and existing progress for %s", data)
		}
	}
	p := readProfile(path)
	for _, filter := range []colorFilter{filterOriginal, filterAsh, filterIron, filterFront} {
		p.ColorFilter = filter
		if err := p.save(path); err != nil {
			t.Fatal(err)
		}
		if got := readProfile(path); got.ColorFilter != filter || got.Completed != 2 {
			t.Fatalf("filter %d or progress changed on reload", filter)
		}
	}
}

func TestColorFilterLabels(t *testing.T) {
	useLanguage(t, english)
	for _, test := range []struct {
		filter colorFilter
		en, fr string
	}{
		{filterOriginal, "Original", "Original"},
		{filterAsh, "Ash", "Cendre"},
		{filterIron, "Iron", "Fer"},
		{filterFront, "Front", "Front"},
	} {
		language = english
		if got := test.filter.label(); got != "Color filter    "+test.en {
			t.Errorf("unexpected English label %q", got)
		}
		language = french
		if got := test.filter.label(); got != "Filtre couleur    "+test.fr {
			t.Errorf("unexpected French label %q", got)
		}
	}
}

func TestDriveDefaults(t *testing.T) {
	for _, layout := range []map[int32]string{
		{}, {rl.KeyW: "Z", rl.KeyZ: "W", rl.KeyQ: "A", rl.KeyA: "Q", rl.KeySemicolon: "M", rl.KeyM: ","},
	} {
		old := letterNames
		letterNames = layout
		keys := defaultBindings(layout)
		for action, label := range map[int]string{forward: "Z", left: "Q", reverse: "S", right: "D", turretLeft: "A", openWheel: "W", passengers: "M", fire: "Left-click"} {
			if keys.name(action) != label {
				t.Errorf("%s on %v: got %s", controls[action].label, layout, keys.name(action))
			}
		}
		letterNames = old
		checkBindings(t, keys)
	}
}

func checkBindings(t *testing.T, keys bindings) {
	t.Helper()
	for i, key := range keys {
		if key != rl.KeyNull && (keyName(key) == "" || keys.used(i, key)) {
			t.Fatalf("duplicate or invalid %s binding for %s", keyName(key), controls[i].label)
		}
	}
}

func TestAllControlsEditable(t *testing.T) {
	var seen [actions]int
	for _, page := range controlPages {
		for _, i := range page.items {
			seen[i]++
		}
	}
	for i, c := range controls {
		if seen[i] != 1 || c.label == "" || c.screens == 0 {
			t.Fatal("missing or duplicate control", i)
		}
		keys := defaults
		if keys.set(i, rl.KeyEscape) || keys != defaults {
			t.Fatal("Escape should cancel capture")
		}
		for _, key := range []int32{rl.KeyF, rl.KeyF1, rl.KeyOne, rl.KeyNine, rl.KeyEnter, rl.KeyTab, rl.KeySpace, rl.KeyLeftShift, rl.KeyRightControl, rl.KeyRightAlt, rl.KeyKpEnter, rl.KeyBackspace, rl.KeyHome, rl.KeyPageDown, rl.KeyUp} {
			keys = defaults
			if !keys.set(i, key) || keys[i] != key {
				t.Fatalf("cannot assign %s to %s", keyName(key), c.label)
			}
			checkBindings(t, keys)
		}
	}
}

func TestDriveInputUsesOnlyConfiguredKeys(t *testing.T) {
	// Raylib keyboard automation events bypass the OS keyboard layout.
	g := game{w: sim.Mission(0, 1), sc: &scene{}}
	g.reset(g.w.Player())
	keys := defaultBindings(map[int32]string{rl.KeyW: "Z", rl.KeyZ: "W", rl.KeyQ: "A", rl.KeyA: "Q"})
	check := func(key int32, gas, turn float64) {
		t.Helper()
		rl.PlayAutomationEvent(rl.AutomationEvent{Type: 2, Params: [4]int32{key}})
		in := g.controls(keys, true, nil)
		rl.PlayAutomationEvent(rl.AutomationEvent{Type: 1, Params: [4]int32{key}})
		if in.Gas != gas || in.Turn != turn || g.wheel.open || in.Fire || in.MG {
			t.Fatalf("input for physical key %d: %+v", key, in)
		}
	}
	for _, key := range []int32{rl.KeyUp, rl.KeyDown, rl.KeyLeft, rl.KeyRight, rl.KeySpace} {
		check(key, 0, 0)
	}
	check(rl.KeyW, 1, 0)
	check(rl.KeyA, 0, -1)
	check(rl.KeyS, -1, 0)
	check(rl.KeyD, 0, 1)
	keys.set(forward, rl.KeyUp)
	keys.set(left, rl.KeyLeft)
	check(rl.KeyW, 0, 0)
	check(rl.KeyA, 0, 0)
	check(rl.KeyUp, 1, 0)
	check(rl.KeyLeft, 0, -1)
	g.gunner = true
	check(rl.KeySpace, 0, 0)
	keys.set(cycleAmmo, rl.KeyF3)
	check(rl.KeyF, 0, 0)
	if g.w.SelectedRound() != 0 {
		t.Fatal("old ammo key still active")
	}
	check(rl.KeyF3, 0, 0)
	if g.w.SelectedRound() != 1 {
		t.Fatal("new ammo key did not select HE")
	}
}

func TestLegacyDrivingConflict(t *testing.T) {
	var keys bindings
	if err := json.Unmarshal([]byte(`[265,264,263,262,90,32,77,86,66,258,84,82,0,87]`), &keys); err != nil {
		t.Fatal(err)
	}
	if keys[centerGun] != rl.KeyZ || keys[forward] != rl.KeyUp {
		t.Fatal("existing use of Z was displaced", keys)
	}
	checkBindings(t, keys)
}

func TestLegacyArrowsAndSpace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	if err := os.WriteFile(path, []byte(`{"Keys":[265,264,263,262,67,32,77,86,66,258,84,82,0,87],"NormandyCompleted":9}`), 0600); err != nil {
		t.Fatal(err)
	}
	p := readProfile(path)
	if p.Keys != defaults || p.NormandyCompleted != 9 {
		t.Fatal("legacy defaults did not migrate", p.Keys)
	}
	for i, key := range []int32{rl.KeyUp, rl.KeyDown, rl.KeyLeft, rl.KeyRight} {
		p.Keys.set(i, key)
	}
	p.Keys.set(centerGun, rl.KeyNull)
	p.Keys.set(mapQueue, rl.KeyRightShift)
	if err := p.save(path); err != nil {
		t.Fatal(err)
	}
	if got := readProfile(path).Keys; got != p.Keys {
		t.Fatal("explicit assignments lost on reload", got)
	}
}

func TestCommandWheelBinding(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	p := readProfile(path)
	if p.Keys[openWheel] != rl.KeyW || p.Keys.name(openWheel) != "W" {
		t.Fatal("new profiles should use W for the command wheel")
	}
	if !p.Keys.set(openWheel, rl.KeyB) || p.Keys[binoculars] != rl.KeyW {
		t.Fatal("rebinding the wheel to B should swap with binoculars")
	}
	if err := p.save(path); err != nil {
		t.Fatal(err)
	}
	if got := readProfile(path).Keys; got != p.Keys || got[openWheel] != rl.KeyB {
		t.Fatalf("rebound controls did not survive reload: %v", got)
	}
}

func TestCommandWheelLegacyProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	// A custom fire key can occupy the last available default binding.
	legacyFire := slices.Clone(defaults[:openWheel])
	legacyFire[fire] = rl.KeyW
	data, err := json.Marshal(legacyFire)
	if err != nil {
		t.Fatal(err)
	}
	var migrated bindings
	if err := json.Unmarshal(data, &migrated); err != nil || migrated[fire] != rl.KeyW || migrated[openWheel] != rl.KeyF2 {
		t.Fatal("wheel displaced a custom fire key", migrated, err)
	}
	for _, driveKey := range []int32{rl.KeyI, rl.KeyW} {
		want := slices.Clone(defaults[:openWheel])
		want[forward] = driveKey
		legacy := append(slices.Clone(want), rl.KeyF6)
		withTraverse := slices.Insert(slices.Clone(legacy), centerGun, rl.KeyA, rl.KeyE)
		for _, keys := range [][]int32{legacy, withTraverse} {
			data, err := json.Marshal(struct{ Keys []int32 }{keys})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			got := readProfile(path).Keys
			if !slices.Equal(got[:openWheel], want) || slices.Contains(want, got[openWheel]) || got.name(openWheel) == "" {
				t.Fatalf("migrating %v lost a binding or assigned a duplicate: %v", keys, got)
			}
			if driveKey != rl.KeyW && got[openWheel] != rl.KeyW {
				t.Fatal("wheel should use W when available")
			}
		}
	}
}

func TestRetiredKeyPreservesWheel(t *testing.T) {
	want := defaults
	want[openWheel] = rl.KeyK
	want[reloadMG] = rl.KeyI
	legacy := slices.Insert(slices.Clone(want[:openWheel+1]), openWheel, rl.KeyF6)
	data, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	var got bindings
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("migrating %v gave %v, want %v", legacy, got, want)
	}
}

func TestLegacyCoaxShortcut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	// Custom movement, the former coax action on F, and the wheel on Z.
	data := []byte(`{"Keys":[87,83,65,68,67,32,70,86,66,258,84,82,0,90]}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	p := readProfile(path)
	want := defaults
	want[forward], want[reverse], want[left], want[right] = rl.KeyW, rl.KeyS, rl.KeyA, rl.KeyD
	want[openWheel] = rl.KeyZ
	want[turretLeft] = rl.KeyQ
	if p.Keys != want {
		t.Fatalf("migrated controls %v, want %v", p.Keys, want)
	}
	checkBindings(t, p.Keys)
}

func TestScopedRebinding(t *testing.T) {
	keys := defaults
	keys.set(forward, rl.KeyF)
	if keys[cycleAmmo] != rl.KeyZ || keys[formationKey] != rl.KeyF {
		t.Fatal("vehicle swap changed tactical bindings", keys)
	}
	keys.set(openMap, rl.KeyS)
	if keys[reverse] != rl.KeyTab || keys[mapStop] != rl.KeyTab {
		t.Fatal("global shortcut did not resolve both conflicts", keys)
	}
	keys.set(fire, rl.KeyK)
	if got := keys.prompt("{ammo} selects ammo, {fire} fires, {formation} moves"); got != "Z selects ammo, K fires, F moves" {
		t.Fatal(got)
	}
	checkBindings(t, keys)
}
