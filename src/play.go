package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

type game struct {
	session
	mapCursor            int32
	others               uint16
	multi, empty         bool
	lastGroup, lastClick repeatPress
	wheel                commandWheel
	chart                chartView
	drag                 mapDrag
	depot                depotPanel
	reviewedDepots       []bool
	w                    *sim.World
	sc                   *scene
	optics
	fireControl
	selected                           int
	ignoreMouse, trigger, blockButtons bool
	tactical                           bool
	clock                              sim.Clock
}

func (g *game) load(w *sim.World) {
	if g.sc != nil {
		g.sc.close()
	}
	*g = game{w: w, selected: w.Active}
	for _, d := range w.Camps().Sites {
		g.reviewedDepots = append(g.reviewedDepots, d.Captured())
	}
	g.chart.focus(w)
	g.mode = sim.LightArtillery
	g.sc = newScene(g.w)
	g.reset(g.w.Player())
	g.ignoreMouse = true
}
func (g *game) controls(k bindings, captured bool, audio *sounds) sim.Input {
	w := g.w
	observing := g.spectator()
	// Observers can still replace losses at a teammate's camp.
	if rl.IsKeyPressed(k[openMap]) {
		g.tactical = !g.tactical
		g.depot = depotPanel{}
		g.drag = mapDrag{}
		if g.tactical {
			g.openChart()
		}
		g.sc.transition = transition{}
		g.armed = false
		g.trigger = false
		g.ignoreMouse = true
		g.wheel = commandWheel{}
		g.ironHeld = false
	}
	if observing && !g.tactical {
		if rl.IsKeyPressed(k[watchPrev]) {
			w.Watch(-1)
		}
		if rl.IsKeyPressed(k[watchNext]) {
			w.Watch(1)
		}
		return sim.Input{}
	}
	g.multi = g.tactical && rl.IsKeyDown(k[mapQueue])
	if !observing {
		g.specialControls(k)
	}
	g.updateSelection()
	if g.tactical {
		g.mapControls(k)
		return sim.Input{}
	}
	for i := range w.Pilots() {
		if rl.IsKeyPressed(k[slot1+i]) && g.available(i) {
			g.takeControl(i)
			g.selectCrew(i, false)
		}
	}
	u := w.Player()
	if !captured || g.ignoreMouse || g.sc.transition.active() {
		g.wheel = commandWheel{}
	} else if g.wheelControls(k[openWheel]) {
		return g.weaponInput(u, axis(k[forward], k[reverse]), axis(k[right], k[left]), false)
	}
	if captured && !g.ignoreMouse && !g.blockButtons && g.view == sim.Main && !u.HasDriver() &&
		!g.sc.transition.active() && rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		g.switchInterior()
	} else if rl.IsKeyPressed(k[changePost]) && !g.sc.transition.flight && !g.sc.transition.interior {
		clip := g.switchPost()
		audio.playHatch(clip)
	}
	if g.sc.transition.active() {
		// Movement continues, but don't fire through an unaligned sight.
		g.ignoreMouse = true
		return sim.Input{View: g.view, Periscope: g.tankDriver(), Gas: axis(k[forward], k[reverse]), Turn: axis(k[right], k[left])}
	}
	if rl.IsKeyPressed(k[reloadMG]) {
		if g.guest != nil {
			g.extra.Reload = g.mgStation(u) + 1
		} else {
			w.ReloadMG(g.mgStation(u))
		}
	}
	if rl.IsKeyPressed(k[binoculars]) {
		if g.view == sim.Glasses {
			g.post(u, g.previous)
		} else {
			g.post(u, sim.Glasses)
		}
	}
	if rl.IsKeyPressed(k[centerGun]) {
		g.center(u)
	}
	if u.Role == "M3" && rl.IsKeyPressed(k[passengers]) {
		if g.guest != nil {
			g.extra.Passengers = true
		} else {
			w.TogglePassengers()
		}
	}
	if !captured || g.ignoreMouse {
		g.blockButtons = rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonDown(rl.MouseButtonRight)
		g.ignoreMouse = false
		g.trigger = false
		return sim.Input{View: g.view, Periscope: g.tankDriver()}
	}
	d := rl.GetMouseDelta()
	if (u.HasDriver() || g.tankDriver()) && g.view == sim.Main {
		g.moveHead(float64(d.X), float64(d.Y))
	} else {
		g.ironHeld = !g.blockButtons && rl.IsMouseButtonDown(rl.MouseButtonRight) && g.view == sim.Mounted && !g.mortar
		g.move(float64(d.X), float64(d.Y), float64(rl.GetMouseWheelMove()))
	}
	if g.blockButtons && !rl.IsMouseButtonDown(rl.MouseButtonLeft) && !rl.IsMouseButtonDown(rl.MouseButtonRight) {
		g.blockButtons = false
	}
	var pressed, held bool
	if key := k[fire]; key != rl.KeyNull {
		pressed, held = rl.IsKeyPressed(key), rl.IsKeyDown(key)
	} else if !g.blockButtons {
		pressed, held = rl.IsMouseButtonPressed(rl.MouseButtonLeft), rl.IsMouseButtonDown(rl.MouseButtonLeft)
	}
	g.trigger = g.trigger || pressed
	shot := g.trigger || held
	in := g.weaponInput(u, axis(k[forward], k[reverse]), axis(k[right], k[left]), shot)
	if g.view == sim.Mounted && !u.HasDriver() {
		in.Turret = axis(k[turretRight], k[turretLeft])
	}
	return in
}
func (g *game) play(audio *sounds, p *profile, captured, blocked bool) {
	k := p.Keys
	g.sc.transition.advance(float64(rl.GetFrameTime()))
	var input sim.Input
	if !blocked {
		input = g.controls(k, captured, audio)
	} else {
		g.trigger = false
		g.extra = sim.Control{}
	}
	if !g.tactical {
		g.advance(float64(rl.GetFrameTime()))
		g.sc.cab.steer(input.Turn, float64(rl.GetFrameTime()))
	}
	active := g.w.Active
	fast := g.w.TimeScale()
	steps := g.clock.Steps(float64(rl.GetFrameTime())) * fast
	for i := range steps {
		if i == steps-fast {
			g.sc.sample(g.w)
		}
		if g.guest != nil {
			g.extra.Input = input
			g.extra.Round = g.w.Battle.Round
			g.guest.Predict(g.w, g.extra)
			g.extra = sim.Control{}
			g.trigger = false
			continue
		}
		if g.host != nil {
			model := g.w.Player().VehicleCode()
			g.host.Inputs(g.w)
			if model != g.w.Player().VehicleCode() {
				g.resetVehicle()
				input = sim.Input{}
			}
		}
		g.w.Step(input)
		g.syncSeat()
		if g.w.Arrived() {
			break
		}
		if b := g.w.Battle; b != nil && b.Liaison && b.Mode != sim.Campaign && b.Mode != sim.Ardennes && (input.Gas != 0 || input.Turn != 0 || g.w.Player().HP <= 0 || len(g.w.Player().Path) == 0 || g.w.Player().Wait > 30) {
			b.Fast = 1
		}
		g.trigger = false
		if active != g.w.Active {
			if !g.spectator() {
				g.changeCrew(active)
			}
			input = sim.Input{}
			active = g.w.Active
		}
		// Hand control back on the very tick of a shot, contact or travel warning.
		if fast > 1 && g.w.TimeScale() == 1 {
			break
		}
	}
	if g.host != nil {
		g.host.Publish(g.w, false)
	}
	g.sc.fraction = g.clock.Fraction()
	g.sc.blend = min(1, g.sc.blend+float64(rl.GetFrameTime())*20)
	g.updateHit(g.w.Cues.Hit, float64(rl.GetFrameTime()))
	g.sc.updateEffects(g.w, g.optics, float64(rl.GetFrameTime()))
	g.sc.front.advance(min(.2, float64(rl.GetFrameTime())), func(v distantReport) {
		audio.distant(v, g.w.Player(), g.optics)
	})
	audio.update(g.w, g.optics)
	if g.tactical && !blocked {
		g.drawChart(k)
		if g.w.PositionLost() {
			positionLost(g.w, tr("ESC   Close map"))
		}
	} else {
		g.drawView(p)
	}
	g.w.ClearEvents()
}

func (g *game) drawView(p *profile) {
	k := p.Keys
	g.sc.marks = markPlayers(g.w, g.players())
	g.sc.render(g.w, g.optics, k, p.ColorFilter)
	if g.sc.observing {
		panel(305, 605, 670, 77, ink, 205)
		mid(640, 617, 22, gold, fmtf("OBSERVER    /    %d    %s", g.w.Active+1, report(g.w.Player().Label())))
		hint := k.name(watchPrev) + " / " + k.name(watchNext) + tr("    Change vehicle")
		if g.w.Lost {
			hint = tr("Operation failed    /    Esc   Menu")
		} else if g.w.Won {
			hint = tr("Operation complete")
		}
		if !g.w.DepotClosed() {
			hint += "    /    " + k.name(openMap) + tr("   Camps")
		}
		mid(640, 650, 17, ivory, hint)
		return
	}
	if g.sc.transition.active() {
		g.sc.transition.overlay()
	} else {
		g.sc.hud(g.w, g.optics, k, g.wheel, g.waypoints())
	}
}
