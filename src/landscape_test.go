package main

import (
	"testing"
	"trackattack/src/sim"
)

func TestFieldRowsOnGround(t *testing.T) {
	normandy := &sim.World{Battle: &sim.Battle{}}
	for _, tc := range []struct {
		world  *sim.World
		x      int
		detail terrainDetail
		sea    bool
		alpha  byte
	}{
		{normandy, 80, foreground, false, 32},
		{normandy, 81, foreground, false, 16},
		{normandy, 80, facades, false, 255},
		{normandy, 80, foreground, true, 0},
		{sim.NewSkirmish(sim.DefaultSkirmish(10), 1), 80, foreground, false, 16},
		{sim.NewSkirmish(sim.DefaultWinterSkirmish(10), 1), 80, foreground, false, 255},
	} {
		var m mesh
		id := sim.TileID{X: tc.x, Z: 80}
		m.landscape(tc.world, id, &sim.Tile{Terrain: "plain", Sea: tc.sea}, tc.detail)
		vertices := 0
		for i := 0; i < len(m.xyz); i += 9 {
			y := m.xyz[i+1]
			if y != m.xyz[i+4] || y != m.xyz[i+7] {
				continue // Skip grass blades.
			}
			if y == -.08 {
				t.Fatal("field rows still rendered as separate strips above the ground")
			}
			if y != -.1 {
				continue
			}
			for j := i / 3; j < i/3+3; j++ {
				if got := m.rgba[j*4+3]; got != tc.alpha {
					t.Fatalf("tile %v detail %d: ground alpha %d, want %d", id, tc.detail, got, tc.alpha)
				}
				vertices++
			}
		}
		if vertices != 5*5*6 {
			t.Fatalf("tile %v: got %d ground vertices, want a single quad per cell", id, vertices)
		}
	}
}
