package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

type game struct {
	others         uint16
	multi          bool
	wheel          commandWheel
	chart          chartView
	drag           mapDrag
	depot          depotPanel
	reviewedDepots []bool
	w              *sim.World
	sc             *scene
	optics
	fireControl
	selected                                        int
	ignoreMouse, trigger, blockButtons, coaxTrigger bool
	tactical                                        bool
	clock                                           sim.Clock
}

func (g *game) start(index, difficulty int) {
	g.load(sim.Mission(index, difficulty))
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
	if rl.IsKeyPressed(k[openMap]) {
		g.tactical = !g.tactical
		g.depot = depotPanel{}
		g.drag = mapDrag{}
		if g.tactical {
			g.openChart()
		}
		g.sc.transition = transition{}
		g.armed = false
		g.trigger, g.coaxTrigger = false, false
		g.ignoreMouse = true
		g.wheel = commandWheel{}
		g.ironHeld = false
	}
	g.multi = rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	if w.Battle != nil {
		g.specialControls(k)
	}
	for i, u := range w.Units[:w.Pilots()] {
		if u.Enemy || u.HP == 0 {
			continue
		}
		if k.shortcut(rl.KeyOne+int32(i)) || w.Battle == nil && g.tactical && !g.depot.open && over(sheetX, observerY(i), sheetW, 33) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			if g.tactical {
				g.selectCrew(i, g.multi)
			} else {
				g.takeControl(i)
				g.selectCrew(i, false)
			}
		}
	}
	g.updateSelection()
	if g.tactical {
		g.navigateChart()
		if g.navigationKeys(k) {
			return sim.Input{}
		}
		if !g.depot.open {
			g.choose(w)
		}
		if w.Battle != nil {
			return g.chartControls(k)
		}
		if rl.IsKeyPressed(rl.KeyEnter) && g.takeControl(g.selected) {
			return sim.Input{}
		}
		if !g.drag.active && overMap() && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			x, y := mouse()
			g.mapClick(x, y, g.aiming(k))
		}
		return sim.Input{}
	}
	u := w.Player()
	if !captured || g.ignoreMouse || g.sc.transition.active() {
		g.wheel = commandWheel{}
	} else if g.wheelControls(k[openWheel]) {
		return sim.Input{View: g.view, Sight: &g.look, Gas: axis(k[forward], k[reverse]), Turn: axis(k[right], k[left])}
	}
	if rl.IsKeyPressed(k[changePost]) && !g.sc.transition.flight {
		if !u.PrimaryMG() {
			g.switchPost()
		} else if u.Role == "M3" {
			w.TogglePassengers()
		}
	}
	if g.sc.transition.active() {
		// Movement continues, but don't fire through an unaligned sight.
		g.ignoreMouse = true
		return sim.Input{View: g.view, Gas: axis(k[forward], k[reverse]), Turn: axis(k[right], k[left])}
	}
	if rl.IsKeyPressed(k[reloadMG]) {
		w.ReloadMG(g.mgStation(u))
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
	if rl.IsKeyPressed(k[machineGun]) && u.HasCoax() && g.view == sim.Main {
		g.coax = !g.coax
	}
	if !captured || g.ignoreMouse {
		g.blockButtons = rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonDown(rl.MouseButtonRight)
		g.ignoreMouse = false
		g.trigger, g.coaxTrigger = false, false
		return sim.Input{View: g.view}
	}
	d := rl.GetMouseDelta()
	if u.Type == sim.Jeep && g.view == sim.Main {
		g.moveHead(float64(d.X), float64(d.Y))
	} else {
		g.ironHeld = !g.blockButtons && rl.IsMouseButtonDown(rl.MouseButtonRight) && (g.view == sim.Mounted || g.view == sim.Main && (g.coax || u.PrimaryMG()))
		g.move(float64(d.X), float64(d.Y), float64(rl.GetMouseWheelMove()))
	}
	if g.blockButtons && !rl.IsMouseButtonDown(rl.MouseButtonLeft) && !rl.IsMouseButtonDown(rl.MouseButtonRight) {
		g.blockButtons = false
	}
	g.trigger = g.trigger || !g.blockButtons && rl.IsMouseButtonPressed(rl.MouseButtonLeft) || rl.IsKeyPressed(k[fire])
	g.coaxTrigger = g.coaxTrigger || !g.coax && !g.blockButtons && rl.IsMouseButtonPressed(rl.MouseButtonRight)
	shot := g.trigger || !g.blockButtons && rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsKeyDown(k[fire])
	secondary := g.view == sim.Main && !g.coax && (g.coaxTrigger || !g.blockButtons && rl.IsMouseButtonDown(rl.MouseButtonRight))
	mg := u.HasCoax() && (g.view == sim.Main && g.coax && shot || secondary)
	in := sim.Input{
		Gas: axis(k[forward], k[reverse]), Turn: axis(k[right], k[left]),
		FireAtMarker: u.Role == "M21" && secondary,
		Iron:         g.ironHeld, Sight: &g.look, Fire: shot, MG: mg, View: g.view,
	}
	if g.view == sim.Mounted && u.Type != sim.Jeep {
		in.Turret = k.turretAxis()
	}
	return in
}
func (g *game) play(audio *sounds, k bindings, captured bool) {
	g.sc.transition.advance(float64(rl.GetFrameTime()))
	input := g.controls(k, captured)
	if !g.tactical {
		g.advance(float64(rl.GetFrameTime()))
		if g.w.Player().Type == sim.Jeep {
			g.sc.cab.steer(input.Turn, float64(rl.GetFrameTime()))
		}
	}
	active := g.w.Active
	fast := g.w.TimeScale()
	steps := g.clock.Steps(float64(rl.GetFrameTime())) * fast
	for i := range steps {
		if i == steps-fast && g.w.Battle != nil {
			g.sc.sample(g.w)
		}
		g.w.Step(input)
		if g.w.Arrived() {
			break
		}
		if b := g.w.Battle; b != nil && b.Liaison && b.Mode != sim.Campaign && (input.Gas != 0 || input.Turn != 0 || g.w.Player().HP <= 0 || len(g.w.Player().Path) == 0 || g.w.Player().Wait > 30) {
			b.Fast = 1
		}
		g.trigger, g.coaxTrigger = false, false
		if active != g.w.Active {
			g.changeCrew(active)
			input = sim.Input{}
			active = g.w.Active
		}
		// Hand control back on the very tick of a shot, contact or travel warning.
		if fast > 1 && g.w.TimeScale() == 1 {
			break
		}
	}
	g.sc.fraction = g.clock.Fraction()
	g.updateHit(g.w.Cues.Hit, float64(rl.GetFrameTime()))
	g.sc.fx.update(g.w, float64(rl.GetFrameTime()))
	g.sc.front.advance(min(.2, float64(rl.GetFrameTime())), func(v distantReport) {
		audio.distant(v, g.w.Player(), g.optics)
	})
	audio.update(g.w, g.optics)
	if g.tactical {
		if g.w.Battle != nil {
			g.drawChart(k)
			if g.w.PositionLost() {
				positionLost(g.w, "ESC   Close map")
			}
		} else {
			g.drawMap(k)
		}
	} else {
		g.drawView(k, input.MG)
	}
	g.w.ClearEvents()
}

func (g *game) drawView(k bindings, firingCoax bool) {
	g.sc.render(g.w, g.optics)
	if g.sc.transition.active() {
		g.sc.transition.overlay(g.w, g.optics)
	} else {
		// Right-click can fire the coaxial without changing the selection.
		o := g.optics
		o.coax = o.coax || firingCoax
		hud(g.w, o, k, g.wheel)
	}
}
