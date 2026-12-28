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
		want[0]["RECOVERY"], want[0]["FIGHTER"] = true, true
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
				if u.Infantry() || u.Fortification() {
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

func TestArmorView(t *testing.T) {
	for side, cards := range catalogue {
		for _, card := range cards {
			u := sim.Unit{Type: card.kind, Role: card.role, Enemy: side == 1}
			paint := armorPaint{u.Armour()}
			unarmored := card.kind == sim.Jeep || card.kind == sim.Truck || card.kind == sim.Pillbox || card.kind == barge || card.kind == fighter || card.role == "DECOY"
			if (paint == originalPaint) != unarmored {
				t.Errorf("wrong armor status for %s", card.name)
			}
			if unarmored {
				continue
			}
			if paint.color(paint.Front) != armorColor(1) || paint.color(paint.Roof) != armorColor(0) {
				t.Errorf("check thickness scale for %s", card.name)
			}
		}
	}
}

func TestArmorPaintOrientation(t *testing.T) {
	var m mesh
	m.box(0, 0, 0, 2, 1, 4, 0x88816a)
	m.cannon(1, 2, 4, .1, true, 0x88816a)
	m = studioMesh(m, armorPaint{(&sim.Unit{Type: sim.PanzerIV}).Armour()})
	for i := 0; i < len(m.xyz); i += 9 {
		j := i / 3 * 4
		r, g, b := m.rgba[j], m.rgba[j+1], m.rgba[j+2]
		switch {
		case i >= m.barrel[0] || m.xyz[i+1] == 0 && m.xyz[i+4] == 0 && m.xyz[i+7] == 0:
			if max(r, g, b)-min(r, g, b) > 20 {
				t.Fatal("barrel or underside assigned an armor zone")
			}
		case m.xyz[i+2] == -2 && m.xyz[i+5] == -2 && m.xyz[i+8] == -2:
			if r <= g {
				t.Fatal("front plate should be red")
			}
		default:
			if g <= r {
				t.Fatal("side, rear and roof plates should be green")
			}
		}
	}
}
