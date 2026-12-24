package main

import (
	"slices"
	"testing"
	"trackattack/src/sim"
)

func TestEncyclopediaCampaignVehicles(t *testing.T) {
	// Include both selectable vehicles and mission-specific units on either side.
	for campaign, count := range []int{len(sim.Normandy.Missions), len(sim.ArdennesAtlas().Missions)} {
		winter := campaign == guideArdennes
		want := [2]map[string]bool{{}, {}}
		for _, code := range (sim.SkirmishConfig{Winter: winter}).VehicleChoices() {
			want[0][code] = true
		}
		if !winter {
			want[0]["LCT"] = true
		}
		for n := 1; n <= count; n++ {
			var w *sim.World
			if winter {
				w = sim.ArdennesMission(n, 1)
			} else {
				w = sim.Deploy(n, 1, sim.Single, 0, nil)
			}
			for _, u := range w.Units {
				if u.Infantry() || u.Role == "FUEL" || u.Type == sim.Pillbox && u.Role != "NEB" {
					continue
				}
				if u.Enemy {
					want[1][u.Role] = true
				} else {
					want[0][u.VehicleCode()] = true
				}
			}
		}
		for side, cards := range guideLists[campaign] {
			for _, v := range cards {
				if !want[side][v.code()] {
					t.Errorf("campaign %d side %d has unexpected or duplicate card %s", campaign, side, v.name)
				}
				delete(want[side], v.code())
			}
			if len(want[side]) != 0 {
				t.Errorf("campaign %d side %d missing cards %v", campaign, side, want[side])
			}
		}
	}
}

func TestEncyclopediaCampaignSwitch(t *testing.T) {
	for side, cards := range catalogue {
		for i, v := range cards {
			for _, campaign := range []int{guideNormandy, guideArdennes} {
				s := showroom{campaign: guideAll, side: side, zoom: 1.5, yaw: .7}
				cursor := s.switchCampaign(campaign, i)
				if s.campaign != campaign || s.side != side || s.zoom != 1.5 || s.yaw != .7 {
					t.Fatalf("lost view settings switching from %s", v.name)
				}
				selected := s.cards()[cursor]
				if slices.Contains(s.cards(), v) {
					if selected != v {
						t.Errorf("selected %s instead of %s", selected.name, v.name)
					}
				} else if cursor != 0 {
					t.Errorf("expected first card when %s is unavailable", v.name)
				}
				if s.winterPaint(selected) != (campaign == guideArdennes) {
					t.Errorf("wrong paint for %s in campaign %d", selected.name, campaign)
				}
			}
		}
	}
}
