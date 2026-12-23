package main

import (
	"path/filepath"
	"testing"
)

func TestCampaignMenuSkipsArdennes(t *testing.T) {
	var a app
	a.show(campaignMenu)
	if a.cursor != 0 || !a.buttonDisabled(1) {
		t.Fatal("Normandy should be selected and Ardennes locked")
	}
	a.moveButton(1, 3)
	if a.cursor != 2 {
		t.Fatal("Down from Normandy should select Back")
	}
	a.moveButton(-1, 3)
	if a.cursor != 0 {
		t.Fatal("Up from Back should select Normandy")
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
