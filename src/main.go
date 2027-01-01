package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func axis(pos, neg int32) float64 {
	v := 0.
	if rl.IsKeyDown(pos) {
		v++
	}
	if rl.IsKeyDown(neg) {
		v--
	}
	return v
}
func main() {
	frames := flag.Int("frames", 0, "Quit after N frames")
	shot := flag.String("capture", "", "Save a PNG screenshot")
	silent := flag.Bool("silent", false, "Disable audio")
	screen := flag.String("screen", "menu", "Initial screen")
	winter := flag.Int("ardennes", 0, "Ardennes operation number (1–38)")
	operation := flag.Int("operation", 0, "Normandy operation number (1–45)")
	entry := flag.Int("entry", 0, "Start point (0 for start, 1 for contact, higher numbers for checkpoints)")
	mission := flag.Int("mission", 1, "Training mission number")
	measure := flag.Bool("bench", false, "Benchmark rendering at 1920 × 1080 with no frame rate limit")
	flag.Parse()
	rl.SetTraceLogLevel(rl.LogWarning)
	if *measure {
		rl.SetConfigFlags(rl.FlagWindowHidden | rl.FlagWindowAlwaysRun)
		rl.InitWindow(1920, 1080, "Track Attack · Benchmark")
	} else {
		rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagWindowAlwaysRun)
		rl.InitWindow(1280, 720, "Track Attack")
	}
	if !rl.IsWindowReady() {
		fmt.Fprintln(os.Stderr, "Display unavailable")
		os.Exit(1)
	}
	defer rl.CloseWindow()
	rl.SetWindowMinSize(800, 450)
	rl.SetTargetFPS(60)
	rl.SetExitKey(rl.KeyNull)
	initKeyboard()
	defer initFonts()()
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	a := app{path: filepath.Join(dir, "track-attack", "progress.json")}
	a.cover = loadArt(coverPNG)
	folio = loadArt(folioPNG)
	defer rl.UnloadTexture(folio)
	defer rl.UnloadTexture(a.cover)
	a.p = readProfile(a.path)
	language = a.p.Language
	if a.p.newName && !*measure && *frames == 0 {
		a.save()
	}
	if !*silent {
		a.audio = initSounds()
		defer a.audio.close()
	}
	lesson := max(1, min(*mission, len(sim.Missions)))
	if *measure {
		rl.SetTargetFPS(0)

		if *frames == 0 {
			*frames = 240
		}
		*screen = "game"
	} else {
		a.applyDisplay()
	}
	if *frames != 0 {
		a.p.Offline = true
	}
	a.volume()
	a.preview = *measure || *screen != "menu" || *operation != 0
	if *winter != 0 {
		w := sim.PrepareArdennes(*winter, a.p.Difficulty, sim.Ardennes, nil)
		if w != nil && *screen != "assembly" {
			w = w.DeployDraft()
		}
		if w == nil {
			fmt.Fprintln(os.Stderr, "Invalid Ardennes operation")
			return
		}
		a.op, a.mode, a.preview = *winter, sim.Ardennes, true
		a.begin(w)
	} else if *operation != 0 {
		w := sim.Deploy(*operation, a.p.Difficulty, sim.Single, *entry, nil)
		if *screen == "assembly" || *screen == "field" || *screen == "field-map" {
			w = sim.Prepare(*operation, a.p.Difficulty, nil)
			if w != nil && *screen != "assembly" {
				w = w.DeployDraft()
			}
		}
		if w == nil {
			fmt.Fprintln(os.Stderr, "Invalid operation or start point")
			return
		}
		a.op = *operation
		a.entry = *entry
		a.mode = sim.Single
		a.begin(w)
	} else {
		a.begin(sim.Mission(lesson-1, a.p.Difficulty))
	}
	a.refreshSlots()
	defer func() {
		if a.captured {
			rl.EnableCursor()
		}
		if a.screen == playing || a.screen == pause || a.screen == travel {
			a.saveBattle()
		}
		a.session.close()
		a.browser.close()
		a.sc.close()
		a.garage.close()
	}()
	switch *screen {
	case "training":
		a.show(training)
		a.cursor = lesson - 1
	case "encyclopedia":
		a.show(encyclopedia)
	case "settings":
		a.show(options)
	case "menu":
		if *operation == 0 && *winter == 0 {
			a.show(home)
		}
	case "briefing":
		if *operation != 0 || *winter != 0 {
			a.show(orders)
		} else {
			a.plan(lesson, sim.Training)
		}
	case "campaign":
		a.op = max(1, *operation, *winter)
		a.show(operations)
	case "map", "field-map":
		a.tactical = true
		a.selected = a.w.Active
	case "gunner":
		if !a.w.Player().HasDriver() {
			a.gunner = true
		}
	case "mounted":
		a.post(a.w.Player(), sim.Mounted)
	case "binoculars":
		a.post(a.w.Player(), sim.Glasses)
	}
	var begin time.Time
	var before, after runtime.MemStats
	for i := 1; !a.quit && !rl.WindowShouldClose(); i++ {
		if *measure && i == 11 {
			runtime.ReadMemStats(&before)
			begin = time.Now()
		}
		layout()
		rl.BeginDrawing()
		rl.ClearBackground(rgb(0xe4e5c9))
		if *measure {
			for range 4 {
				a.w.Step(sim.Input{Gas: 1, Fire: true})
			}
			a.sc.updateEffects(a.w, a.optics, 4*sim.DT)
			a.sc.render(a.w, a.optics, a.p.Keys, a.p.ColorFilter)
			a.sc.hud(a.w, a.optics, a.p.Keys, commandWheel{}, a.waypoints())
			a.w.ClearEvents()
		} else {
			a.frame()
			a.audio.updateMenuMusic(a.usesMenuMusic())
		}
		rl.EndDrawing()
		if i == *frames {
			if *measure && i > 10 {
				elapsed := time.Since(begin).Seconds()
				runtime.ReadMemStats(&after)
				n := float64(i - 10)
				fmt.Printf("%dx%d  %.1f FPS  %.2f ms/frame  %.0f Go bytes/frame  (%d frames)\n", rl.GetScreenWidth(), rl.GetScreenHeight(), n/elapsed, 1000*elapsed/n, float64(after.TotalAlloc-before.TotalAlloc)/n, i-10)
			}
			if *shot != "" {
				rl.TakeScreenshot(*shot)
			}
			break
		}
	}
}
