package main

import (
	"testing"
	"trackattack/src/sim"
)

func TestCloudAtlasWraps(t *testing.T) {
	data := cloudAtlas()
	texel := func(x, y, z int) [4]byte {
		col, row := y%8*tileWidth+x, y/8*tileWidth+z
		i := (row*atlasWidth + col) * 4
		return [4]byte(data[i : i+4])
	}
	for y := range volumeSize {
		for z := range tileWidth {
			for x := range tileWidth {
				a := texel(x, y, z)
				b := texel(x, (y+1)%volumeSize, z)
				if a[2] != b[0] || a[3] != b[1] || a != texel(x%volumeSize, y, z%volumeSize) {
					t.Fatalf("discontinuous cloud volume at (%d, %d, %d)", x, y, z)
				}
			}
		}
	}
}

func TestCloudResolution(t *testing.T) {
	for _, test := range []struct {
		w, h         int32
		mobile       bool
		wantW, wantH int32
	}{
		{1280, 720, false, 640, 360},
		{3840, 2160, false, 960, 540},
		{2560, 1080, false, 960, 405},
		{1600, 1280, false, 675, 540},
		{1920, 1080, true, 480, 270},
		{0, 0, false, 1, 1},
	} {
		w, h := cloudResolution(test.w, test.h, test.mobile)
		if w != test.wantW || h != test.wantH {
			t.Errorf("%+v produced %d x %d", test, w, h)
		}
	}
}

func TestCloudLighting(t *testing.T) {
	sky := func(hour int, weather string) atmosphere {
		c := sim.DefaultSkirmish(10)
		if weather == sim.Blizzard {
			c = sim.DefaultWinterSkirmish(10)
		}
		c.Hour, c.Weather = hour, weather
		w := sim.NewSkirmish(c, 1)
		return conditions(w, w.Player().Pos)
	}
	dawn, dusk := sky(6, sim.Clear), sky(22, sim.Clear)
	if dawn.sun[0] <= 0 || dusk.sun[0] >= 0 || dusk.horizon[2] >= dawn.horizon[2] {
		t.Error("expected a warmer horizon at sunset in the west")
	}
	clear := sky(12, sim.Clear)
	for _, weather := range []string{sim.Storm, sim.Blizzard} {
		a := sky(12, weather)
		_, power := a.directionalLight()
		if a.storm <= 0 || a.cover <= clear.cover || a.ambient[0] >= clear.ambient[0] || power != 0 {
			t.Errorf("%s should reduce skylight and block direct sunlight", weather)
		}
	}
}
