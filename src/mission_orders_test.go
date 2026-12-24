package main

import (
	"strings"
	"testing"
	"trackattack/src/sim"
)

func TestMissionOrdersMatchDeployment(t *testing.T) {
	var a app
	for _, atlas := range []*sim.Atlas{sim.Normandy, sim.ArdennesAtlas()} {
		for i, op := range atlas.Missions {
			n := i + 1
			count := 1
			if !atlas.Winter {
				count = len(sim.Entries(n))
			}
			for entry := range count {
				m := a.missionOpening(atlas, n, entry)
				if m.Defeat == "" || op.Allies == "" || missionNote(op.ID, entry) == "" {
					t.Errorf("%s is missing orders", op.ID)
				}
				var w *sim.World
				if atlas.Winter {
					w = sim.ArdennesMission(n, 1)
				} else {
					w = sim.Deploy(n, 1, sim.Single, entry, nil)
				}
				// Deployment is planned against the center of the minefield.
				// Once mines are placed, Target tracks individual mines instead.
				w.Battle.Mines = nil
				if m.Weather != w.Weather() || m.Hour != w.Hour() || m.Start != w.DeployPoint() || m.Target != w.Target() || m.First != w.Battle.Next() {
					t.Errorf("%s entry %d opening differs from deployment", op.ID, entry)
				}
				if strings.Contains(op.Allies, "Air support") != w.HasAircraft() {
					t.Errorf("%s air support differs from deployment", op.ID)
				}
				for j := range op.Objectives {
					if m.Required[j] != w.Battle.Required(j) || (j < m.First) != w.Battle.Done[j] {
						t.Errorf("%s entry %d objective %d", op.ID, entry, j+1)
					}
				}
				c := ordersChart(m)
				for _, point := range []sim.Vec{m.Start, m.Target} {
					x, y := c.project(point)
					if x < c.x+12 || x > c.x+c.width-12 || y < c.y+12 || y > c.y+c.height-12 {
						t.Errorf("%s entry %d pin outside map", op.ID, entry)
					}
				}
			}
		}
	}
}

func TestOpeningLine(t *testing.T) {
	for _, test := range []struct {
		atlas          *sim.Atlas
		mission, entry int
		clock, weather string
	}{
		{sim.Normandy, 1, 1, "06:30", "Clear"},
		{sim.Normandy, 18, 1, "08:00", "Fog"},
		{sim.Normandy, 19, 1, "07:00", "Rain"},
		{sim.Normandy, 42, 2, "12:30", "Rain"},
		{sim.ArdennesAtlas(), 1, 0, "06:00", "Snow"},
		{sim.ArdennesAtlas(), 11, 0, "11:00", "Clear"},
		{sim.ArdennesAtlas(), 34, 0, "10:00", "Blizzard"},
	} {
		m := test.atlas.Opening(test.mission, test.entry)
		line := openingLine(m)
		if strings.Count(line, test.clock) != 1 || !strings.HasSuffix(line, test.weather) {
			t.Errorf("%s opening reported %q", m.Operation.ID, line)
		}
	}
}

func TestPontaubaultDeadline(t *testing.T) {
	for entry, want := range []string{"20 min", "20 min", "8 min", "4 min"} {
		m := sim.Normandy.Opening(30, entry)
		if !strings.Contains(m.Defeat, want) {
			t.Errorf("entry %d, expected %s in %q", entry, want, m.Defeat)
		}
	}
}
