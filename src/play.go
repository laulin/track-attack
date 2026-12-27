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
	selected                                        int
	ignoreMouse, trigger, blockButtons, coaxTrigger bool
	tactical                                        bool
	clock                                           sim.Clock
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
func (g *game) controls(k bindings, captured bool) sim.Input {
	w := g.w
	observing := g.spectator()
	// A host without a seat can still rebuild lost vehicles at a guest's camp.
	if (!observing || g.host != nil) && rl.IsKeyPressed(k[openMap]) {
		g.tactical = !g.tactical
		g.depot = depotPanel{}
		g.drag = mapDrag{}
		if g.tactical {
			if g.guest != nil {
				g.chart.focus(w)
			} else {
				g.openChart()
			}
		}
		g.sc.transition = transition{}
		g.armed = false
		g.trigger, g.coaxTrigger = false, false
		g.ignoreMouse = true
		g.wheel = commandWheel{}
		g.ironHeld = false
	}
	if observing && !g.tactical {
		if rl.IsKeyPressed(rl.KeyLeft) {
			w.Watch(-1)
		}
		if rl.IsKeyPressed(rl.KeyRight) {
			w.Watch(1)
		}
		return sim.Input{}
	}
	g.multi = rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	if !observing {
		g.specialControls(k)
	}
	g.updateSelection()
	if g.tactical {
		if g.guest != nil {
			g.navigateChart()
			g.navigationKeys(k)
		} else {
			g.mapControls(k)
		}
		return sim.Input{}
	}
	for i := range w.Pilots() {
		if k.shortcut(rl.KeyOne+int32(i)) && g.available(i) {
			if g.guest != nil {
				g.extra.Take = i + 1
				continue
			}
			g.takeControl(i)
			g.selectCrew(i, false)
		}
	}
	u := w.Player()
	if !captured || g.ignoreMouse || g.sc.transition.active() {
		g.wheel = commandWheel{}
	} else if g.wheelControls(k[openWheel]) {
		return sim.Input{View: g.view, Sight: &g.look, Gas: axis(k[forward], k[reverse]), Turn: axis(k[right], k[left])}
	}
	if rl.IsKeyPressed(k[changePost]) && !g.sc.transition.flight {
		g.switchPost()
	}
	if g.sc.transition.active() {
		// Movement continues, but don't fire through an unaligned sight.
		g.ignoreMouse = true
		return sim.Input{View: g.view, Gas: axis(k[forward], k[reverse]), Turn: axis(k[right], k[left])}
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
	if rl.IsKeyPressed(k[machineGun]) {
		if u.Role == "M3" {
			if g.guest != nil {
				g.extra.Passengers = true
			} else {
				w.TogglePassengers()
			}
		} else if u.HasCoax() && g.view == sim.Main {
			g.coax = !g.coax
		}
	}
	if !captured || g.ignoreMouse {
		g.blockButtons = rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonDown(rl.MouseButtonRight)
		g.ignoreMouse = false
		g.trigger, g.coaxTrigger = false, false
		return sim.Input{View: g.view}
	}
	d := rl.GetMouseDelta()
	if u.HasDriver() && g.view == sim.Main {
		g.moveHead(float64(d.X), float64(d.Y))
	} else {
		g.ironHeld = !g.blockButtons && rl.IsMouseButtonDown(rl.MouseButtonRight) && (g.view == sim.Mounted && !g.mortar || g.view == sim.Main && g.coax)
		g.move(float64(d.X), float64(d.Y), float64(rl.GetMouseWheelMove()))
	}
	if g.blockButtons && !rl.IsMouseButtonDown(rl.MouseButtonLeft) && !rl.IsMouseButtonDown(rl.MouseButtonRight) {
		g.blockButtons = false
	}
	g.trigger = g.trigger || !g.blockButtons && rl.IsMouseButtonPressed(rl.MouseButtonLeft) || rl.IsKeyPressed(k[fire])
	g.coaxTrigger = g.coaxTrigger || !g.coax && !g.blockButtons && rl.IsMouseButtonPressed(rl.MouseButtonRight)
	shot := g.trigger || !g.blockButtons && rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsKeyDown(k[fire])
	secondary := !g.coax && (g.coaxTrigger || !g.blockButtons && rl.IsMouseButtonDown(rl.MouseButtonRight))
	mg := u.HasCoax() && g.view == sim.Main && (g.coax && shot || secondary)
	in := sim.Input{
		Gas: axis(k[forward], k[reverse]), Turn: axis(k[right], k[left]),
		Iron: g.ironHeld, Sight: &g.look, Fire: shot, MG: mg, View: g.view,
	}
	if g.view == sim.Mounted && !u.HasDriver() {
		in.Turret = k.turretAxis()
	}
	return in
}
func (g *game) play(audio *sounds, k bindings, captured, blocked bool) {
	g.sc.transition.advance(float64(rl.GetFrameTime()))
	var input sim.Input
	if !blocked {
		input = g.controls(k, captured)
	} else {
		g.trigger, g.coaxTrigger = false, false
		g.extra = sim.Control{}
	}
	if !g.tactical {
		g.advance(float64(rl.GetFrameTime()))
		if g.w.Player().HasDriver() {
			g.sc.cab.steer(input.Turn, float64(rl.GetFrameTime()))
		}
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
			g.trigger, g.coaxTrigger = false, false
			continue
		}
		if g.host != nil {
			g.host.Inputs(g.w)
		}
		g.w.Step(input)
		g.syncSeat()
		if g.w.Arrived() {
			break
		}
		if b := g.w.Battle; b != nil && b.Liaison && b.Mode != sim.Campaign && (input.Gas != 0 || input.Turn != 0 || g.w.Player().HP <= 0 || len(g.w.Player().Path) == 0 || g.w.Player().Wait > 30) {
			b.Fast = 1
		}
		g.trigger, g.coaxTrigger = false, false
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
	g.sc.fx.update(g.w, float64(rl.GetFrameTime()))
	g.sc.front.advance(min(.2, float64(rl.GetFrameTime())), func(v distantReport) {
		audio.distant(v, g.w.Player(), g.optics)
	})
	audio.update(g.w, g.optics)
	if g.tactical && !blocked {
		g.drawChart(k)
		if g.w.PositionLost() {
			positionLost(g.w, "ESC   Close map")
		}
	} else {
		g.drawView(k, input.MG)
	}
	g.w.ClearEvents()
}

func (g *game) drawView(k bindings, firingCoax bool) {
	g.sc.marks = markPlayers(g.w, g.players())
	g.sc.render(g.w, g.optics)
	if g.sc.observing {
		panel(305, 605, 670, 77, ink, 205)
		mid(640, 617, 22, gold, fmtf("OBSERVER    /    %d    %s", g.w.Active+1, g.w.Player().Label()))
		hint := "Left / Right    Change vehicle"
		if g.w.Lost {
			hint = "Operation failed    /    Esc   Menu"
		} else if g.w.Won {
			hint = "Operation complete"
		}
		if g.host != nil && !g.w.DepotClosed() {
			hint += "    /    " + k.name(openMap) + "   Camps"
		}
		mid(640, 650, 17, ivory, hint)
		return
	}
	if g.sc.transition.active() {
		g.sc.transition.overlay(g.w, g.optics)
	} else {
		// Right-click can fire the coaxial without changing the selection.
		o := g.optics
		o.coax = o.coax || firingCoax
		g.sc.hud(g.w, o, k, g.wheel, g.waypoints())
	}
}
