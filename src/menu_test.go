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

func TestPlayTheaterSlots(t *testing.T) {
	a := app{path: filepath.Join(t.TempDir(), "progress.json")}
	worlds := []*sim.World{
		sim.Mission(1, 1),
		sim.Deploy(6, 1, sim.Campaign, 0, nil), sim.DeployArdennes(4, 1, nil),
		sim.Deploy(8, 1, sim.Single, 0, nil), sim.ArdennesMission(32, 1),
		sim.NewSkirmish(sim.DefaultSkirmish(42), 1), sim.NewSkirmish(sim.DefaultWinterSkirmish(43), 1),
	}
	for _, w := range worlds {
		a.w = w
		a.saveBattle()
		if a.warning != "" {
			t.Fatal(a.warning)
		}
	}
	for _, w := range worlds {
		slot := battleSlot(w.Battle)
		restored, backup := a.readSlot(slot)
		if restored == nil || backup || w.Winter() != restored.Winter() || w.Battle.Op().ID != restored.Battle.Op().ID || w.Battle.Mode != restored.Battle.Mode {
			t.Fatal("incorrect save", slot)
		}
		if slot == sim.ArdennesSingle {
			for _, m := range []*sim.World{restored, restored.Restart()} {
				m.Won = true
				if m.Battle.Mode != slot || m.Battle.NextMission() != 0 || m.Advance() != nil {
					t.Fatal("single mission continued campaign")
				}
			}
		}
	}
}

func TestPlayTheaterSelection(t *testing.T) {
	a := app{path: filepath.Join(t.TempDir(), "progress.json")}
	for _, winter := range []bool{true, false} {
		mode := sim.Single
		if winter {
			mode = sim.ArdennesSingle
		}
		a.show(missionTheater)
		a.selectTheater(winter)
		if a.screen != operations || a.mode != mode || a.op != 1 {
			t.Fatal("mission picker", mode)
		}
		a.show(skirmishTheater)
		a.selectTheater(winter)
		if a.screen != skirmishSetup || a.scenario == nil || a.scenario.Winter() != winter {
			t.Fatal("skirmish setup", mode)
		}
	}
	for screen, control := range map[page]int{missionTheater: 0, skirmishTheater: 2} {
		a.show(screen)
		a.leaveTheaterMenu()
		if a.screen != playMenu || a.cursor != control {
			t.Fatal("back from theater selection", screen)
		}
	}
}

func TestTrainingProgressAndSave(t *testing.T) {
	a := app{path: filepath.Join(t.TempDir(), "progress.json")}
	if err := os.WriteFile(a.path, []byte(`{"Completed":1,"NormandyCompleted":6}`), 0600); err != nil {
		t.Fatal(err)
	}
	a.p = readProfile(a.path)
	a.show(training)
	if a.cursor != 1 || a.hasTraining {
		t.Fatal("incorrect legacy training progress")
	}
	a.plan(3, sim.Training)
	if a.screen != orders || a.scenario.Battle.Mode != sim.Training || a.opening.Operation != a.scenario.Battle.Op() || a.opening.Target != a.scenario.Flag {
		t.Fatal("missing mission orders")
	}
	a.w = a.scenario
	for range 2 {
		a.w.Won = true
		a.w.Battle.Done = []bool{true, true}
		a.updateBattle(false)
		if a.screen != debrief {
			t.Fatal("missing mission report")
		}
	}
	p := readProfile(a.path)
	if p.Completed != 2 || p.Training != [len(sim.Missions)]bool{true, false, true} || p.NormandyCompleted != 6 {
		t.Fatal("training progress", p)
	}
	a.show(training)
	saved, _ := a.readSlot(sim.Training)
	if !a.hasTraining || saved == nil || saved.Mission != 2 || !saved.ReadyForDebrief() || a.hasCampaign {
		t.Fatal("training save missing or wrong slot", a.warning)
	}
}

func TestTrainingListAndBriefings(t *testing.T) {
	a := app{path: filepath.Join(t.TempDir(), "progress.json")}
	if err := os.WriteFile(a.path, []byte(`{"Training":[true,true,true],"Completed":3}`), 0600); err != nil {
		t.Fatal(err)
	}
	a.p = readProfile(a.path)
	a.show(training)
	if a.cursor != 3 || a.p.Completed != 3 {
		t.Fatal("expected the first new lesson after the original three")
	}
	for i, lesson := range sim.Missions {
		a.plan(i+1, sim.Training)
		m := a.opening
		if lesson.Hint == "" || missionNote(m.Operation.ID, 0) != lesson.Hint || a.scenario.Dispatch() == "" {
			t.Fatal("missing instruction", lesson.Title)
		}
		var chart chartView
		chart.focus(a.scenario)
		for _, c := range []chartView{chart, ordersChart(m)} {
			for _, goal := range m.Operation.Objectives {
				x, y := c.project(goal.XY.Pos())
				if x < c.x+18 || x > c.x+c.width-18 || y < c.y+18 || y > c.y+c.height-18 {
					t.Fatal("target outside training map", lesson.Title, goal.Text)
				}
			}
		}
	}
	a.p.Training[len(sim.Missions)-1] = true
	a.save()
	if p := readProfile(a.path); p.Completed != 4 || p.Training != a.p.Training {
		t.Fatal("new and legacy progress did not survive reload", p)
	}
}
