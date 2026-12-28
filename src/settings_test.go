package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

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
	legacy := slices.Insert(want[:], openWheel, rl.KeyF6)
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

func TestReservedAmmoKey(t *testing.T) {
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
	if p.Keys != want || p.Keys[passengers] != rl.KeyM {
		t.Fatalf("migrated controls %v, want %v", p.Keys, want)
	}
	for i := range p.Keys {
		if p.Keys.set(i, rl.KeyF) || p.Keys != want {
			t.Fatalf("action %q took the ammunition shortcut", names[i])
		}
	}
}

func TestReservedShortcutsKeepOccupiedDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	p := readProfile(path)
	p.Keys[passengers], p.Keys[fire] = rl.KeyF, rl.KeyF1
	p.Keys[forward], p.Keys[reverse] = rl.KeyM, rl.KeySpace
	if err := p.save(path); err != nil {
		t.Fatal(err)
	}
	got := readProfile(path).Keys
	for i, k := range got {
		if reservedShortcut(k) || keyName(k) == "" || slices.Contains(got[:i], k) {
			t.Fatalf("invalid replacement for reserved keys: %v", got)
		}
		if i != passengers && i != fire && k != p.Keys[i] {
			t.Fatalf("migration changed %q to %s", names[i], keyName(k))
		}
	}
}
