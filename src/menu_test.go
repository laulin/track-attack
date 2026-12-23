package main

import (
	"os"
	"path/filepath"
	"testing"
	"trackattack/src/sim"
)

func TestCampaignMenuOffersArdennes(t *testing.T) {
	var a app
	a.show(campaignMenu)
	if a.cursor != 0 || a.buttonDisabled(1) {
		t.Fatal("Normandy should be selected and Ardennes available")
	}
	a.moveButton(1, 3)
	if a.cursor != 1 {
		t.Fatal("Down from Normandy should select Ardennes")
	}
	a.moveButton(-1, 3)
	if a.cursor != 0 {
		t.Fatal("Up from Ardennes should select Normandy")
	}
}

func TestHomeSkipsMissingCampaign(t *testing.T) {
	a := app{path: filepath.Join(t.TempDir(), "progress.json")}
	a.show(home)
	if a.cursor != 1 {
		t.Fatal("New campaign should be selected without a save")
	}
	a.moveButton(-1, 6)
	if a.cursor != 5 {
		t.Fatal("Up from New campaign should wrap to Quit without a save")
	}
	a.moveButton(1, 6)
	if a.cursor != 1 {
		t.Fatal("Down from Quit should skip Resume campaign without a save")
	}
}

func TestCampaignSaveSlots(t *testing.T) {
	a := app{path: filepath.Join(t.TempDir(), "progress.json")}
	a.w = sim.Deploy(6, 1, sim.Campaign, 0, nil)
	a.saveBattle()
	a.w = sim.DeployArdennes(32, 1, nil)
	a.saveBattle()
	a.saveBattle()
	a.refreshSlots()
	if !a.hasArdennes || !a.hasCampaign || a.warning != "" {
		t.Fatal("missing campaign slot", a.warning)
	}
	if w, _ := a.readSlot(sim.Campaign); w == nil || w.Battle.Number != 6 {
		t.Fatal("Normandy save changed")
	}
	path, _ := a.slotPaths(sim.Ardennes)
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if w, backup := a.readSlot(sim.Ardennes); w == nil || !backup || w.Battle.WinterMission != 32 {
		t.Fatal("Ardennes backup unavailable")
	}
}
