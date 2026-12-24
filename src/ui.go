package main

import (
	_ "embed"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"strings"
	"trackattack/src/sim"
)

//go:embed assets/fonts/DejaVuSansCondensed-Bold.ttf
var titleData []byte

//go:embed assets/fonts/DejaVuSansMono.ttf
var monoData []byte
var title, mono rl.Font

const (
	ink   = 0x22241d
	ivory = 0xf2e7ca
	gold  = 0xdbaf66
	teal  = 0xc3c39b
	red   = 0xd57c54
	muted = 0xc3baa0
)

func initFonts() func() {
	var codes []rune
	for i := 32; i <= 255; i++ {
		if i > 126 && i < 160 {
			continue
		}
		codes = append(codes, rune(i))
	}
	codes = append(codes, []rune("œŒ’→–—«»‹›")...)
	load := func(data []byte, size int32) rl.Font {
		f := rl.LoadFontFromMemory(".ttf", data, size, codes)
		rl.SetTextureFilter(f.Texture, rl.FilterBilinear)
		return f
	}
	title = load(titleData, 86)
	mono = load(monoData, 40)
	return func() { rl.UnloadFont(title); rl.UnloadFont(mono) }
}

var scale, offsetX, offsetY float32

func layout() {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale = min(w/1280, h/720)
	offsetX = (w - 1280*scale) / 2
	offsetY = (h - 720*scale) / 2
}
func xy(x, y float64) rl.Vector2 {
	return rl.NewVector2(float32(x)*scale+offsetX, float32(y)*scale+offsetY)
}

// Scale around the icon center without moving its anchor on the map or HUD.
func beginScaledIcon(x, y, factor float64) {
	p := xy(x, y)
	rl.PushMatrix()
	rl.Translatef(p.X, p.Y, 0)
	rl.Scalef(float32(factor), float32(factor), 1)
	rl.Translatef(-p.X, -p.Y, 0)
}

func mouse() (float64, float64) {
	a := rl.GetMousePosition()
	return float64((a.X - offsetX) / scale), float64((a.Y - offsetY) / scale)
}
func over(x, y, w, h float64) bool { a, b := mouse(); return a >= x && a <= x+w && b >= y && b <= y+h }
func panel(x, y, w, h float64, c int, alpha uint8) {
	a := xy(x, y)
	t := rgb(c)
	t.A = alpha
	rl.DrawRectangleRec(rl.NewRectangle(a.X, a.Y, float32(w)*scale, float32(h)*scale), t)
}
func rect(x, y, w, h float64, c int) { panel(x, y, w, h, c, 255) }
func line(x, y, a, b, width float64, c int) {
	rl.DrawLineEx(xy(x, y), xy(a, b), float32(width)*scale, rgb(c))
}
func dot(x, y, r float64, c int) { rl.DrawCircleV(xy(x, y), float32(r)*scale, rgb(c)) }
func ring(x, y, r, thick float64, c int) {
	rl.DrawCircleLinesEx(xy(x, y), float32(r)*scale, float32(thick)*scale, rgb(c))
}
func label(f rl.Font, x, y, size float64, c int, s string, center bool) {
	a := xy(x, y)
	h := float32(size) * scale
	if center {
		a.X -= rl.MeasureTextEx(f, s, h, 0).X / 2
	}
	rl.DrawTextEx(f, s, a, h, 0, rgb(c))
}
func txt(x, y, size float64, c int, s string)  { label(title, x, y, size, c, s, false) }
func mid(x, y, size float64, c int, s string)  { label(title, x, y, size, c, s, true) }
func code(x, y, size float64, c int, s string) { label(mono, x, y, size, c, s, false) }
func fmtf(s string, a ...any) string           { return fmt.Sprintf(s, a...) }
func (g *game) drawMap(k bindings) {
	w, selected, f := g.w, g.selected, g.fireControl
	chart := g.mapView()
	chart.mapPaper(w)
	clipMap()
	observerRanges(w, selected, chart)
	if w.Mission == 1 {
		x, y := chart.project(sim.V(-116, -31))
		end, _ := chart.project(sim.V(118, -31))
		line(x, y, end, y, 2, carmin)
		if !w.Won {
			cx, cy := chart.project(convoyCrossing)
			objectiveIcon(cx, cy, gold)
		}
		line(end, y, end-12, y-5, 2, carmin)
		line(end, y, end-12, y+5, 2, carmin)
		if x < mapLeft+mapSize && end > mapLeft && y > mapTop+44 && y < mapTop+mapSize {
			label := max(mapLeft+4, min(x-79, mapLeft+mapSize-123))
			panel(label, y-44, 119, 20, 0xeed4a1, 203)
			code(label+6, y-42, 16, carmin, "CONVOY ROUTE")
		}
	} else {
		x, y := chart.project(sim.V(-104, -52))
		panel(x-33, y-10, 66, 21, 0xeed4a1, 208)
		code(x-25, y-8, 16, ink, "ORCHARD")
	}
	if w.Mission != 1 {
		x, y := chart.project(w.Flag)
		objectiveIcon(x, y, gold)
		panel(x+12, y-11, 64, 22, 0xeed4a1, 222)
		txt(x+16, y-10, 17, ink, "FLAG")
	}
	x, y := chart.project(sim.V(13, sim.River))
	code(x, y-8, 17, ivory, "BRIDGE")
	for _, u := range w.Units {
		if u.HP > 0 || u.Infantry() {
			continue
		}
		x, y := chart.project(u.Pos)
		c := ivory
		if u.Enemy {
			c = red
		}
		dot(x, y, 10, ink)
		line(x-5, y-5, x+5, y+5, 3, c)
		line(x+5, y-5, x-5, y+5, 3, c)
		if over(x-10, y-10, 20, 20) {
			panel(x+12, y-12, 166, 24, ink, 239)
			code(x+18, y-8, 15, c, u.Label()+"  /  Wreck")
		}
	}
	for _, u := range w.Units {
		if u.HP <= 0 || u.Escaped {
			continue
		}
		x, y := chart.project(u.Pos)
		if u.Enemy {
			if u.SeenAt == 0 || w.Tick-u.SeenAt > 900 {
				continue
			}
			x, y = chart.project(u.Last)
			dot(x, y, 10, ink)
			if u.Seen {
				if u.ProximityOnly {
					ring(x, y, 7, 2.5, red)
				} else {
					dot(x, y, 7, red)
				}
				if over(x-14, y-14, 28, 28) || u.Type == sim.Truck || u.Type == sim.Tiger {
					txt(x+12, y-11, 16, ink, u.Label())
				}
			} else {
				mid(x, y-9, 16, ivory, "?")
			}
			continue
		}
		if u.Infantry() {
			dot(x, y, 4, teal)
			continue
		}
		a, b := x, y
		for _, v := range u.Path {
			c, d := chart.project(v)
			line(a, b, c, d, 2, ink)
			a, b = c, d
		}
		if len(u.Path) > 0 {
			ring(a, b, 6, 2, ink)
		}
	}
	pins := chart.markers(w)
	mx, my := mouse()
	hover := markerAt(pins, mx, my)
	if hover < 0 || w.Fire.Active() {
		f.footprint(w, selected, k, chart)
	}
	g.recoveryMap(pins)
	g.drawPins(pins, hover)
	g.drawDepots(pins)
	g.drawWaypoint()
	rl.EndScissorMode()
	g.depotTab()
	if g.depot.open {
		fit(sheetX, 99, sheetW, 22, pencil, "Training camp")
		g.drawDepotPanel(390)
		return
	}
	g.roster(hover)
	f.firePanel(w, selected, hover, k, chart)
	g.selectionHints()
}

func hud(w *sim.World, o optics, k bindings, wheel commandWheel) {
	u := w.Player()
	sight := o.direction(u)
	driver := o.view == sim.Main && u.HasDriver()
	switch o.view {
	case sim.Main:
		cockpit(u, w.Daylight())
	case sim.Glasses:
		binocularMask()
	}
	var target sim.Contact
	labelX := 640.
	if o.mortar && o.view == sim.Mounted && u.Scope {
		mortarMask()
		panel(332, 52, 616, 616, ink, 235)
		mid(640, 345, 22, gold, "Mortar sight damaged")
	} else if !driver && !(u.Scope && o.view == sim.Main) {
		var axis sim.Sight
		target, axis = w.SightReadout(sight, o.view, o.coax)
		if o.reticle(w, axis) {
			labelX = 950
		}
	}
	drawCompass(w, sight.Yaw, u.SightPosition(o.view), target)
	if !wheel.open && target != (sim.Contact{}) {
		c := teal
		if target.Hostile() {
			c = red
			var hint string
			if w.Fire.Active() {
				hint = "Support active"
			} else if ticks := w.ReloadLeft(sim.LightArtillery); ticks > 0 {
				hint = fmtf("Support   ·   Ready in %d s", int(math.Ceil(float64(ticks)*sim.DT)))
			} else if reason := w.FireError(w.Active, target.Position(), sim.LightArtillery); reason != "" {
				hint = "Artillery   ·   " + reason
			} else if warning := dangerLabel(w, target.Position(), sim.LightArtillery.Profile().Radius()); warning != "" {
				hint = "75 mm   ·   " + warning
			}
			if hint != "" {
				panel(labelX-140, 191, 280, 24, ink, 211)
				mid(labelX, 193, 15, ivory, hint)
			}
		}
		panel(labelX-140, 160, 280, 31, ink, 211)
		label := target.Label()
		if target.Unit != nil && target.Unit.Suppressed(w.Tick) {
			if target.Unit.Role == "MG" {
				label = "MG"
			}
			label += " · Suppressed"
		}
		mid(labelX, 165, 18, c, fmtf("%s   %d m", label, int(target.Position().Sub(u.SightPosition(o.view)).Len())))
	}
	if w.Battle == nil {
		panel(30, 18, 335, 65, ink, 225)
		rect(30, 18, 4, 65, gold)
		code(48, 27, 15, gold, fmtf("%02d  /  %s", w.Mission+1, strings.ToUpper(sim.Missions[w.Mission].Title)))
		txt(48, 48, 21, ivory, w.Objective())
	} else if w.Battle.WinterMission > 0 && !w.Won && !w.Lost {
		panel(30, 18, 370, 65, ink, 225)
		rect(30, 18, 4, 65, gold)
		fit(48, 26, 336, 17, gold, fmtf("%s   %s   ×%d", w.Battle.Op().ID, w.Battle.Op().Title, w.TimeScale()))
		fit(48, 49, 336, 18, ivory, w.Dispatch())
	} else if w.Battle.Skirmish != nil {
		panel(30, 18, 345, 65, ink, 225)
		rect(30, 18, 4, 65, gold)
		code(48, 27, 15, gold, fmtf("%s   ×%d", strings.ToUpper(w.Battle.Op().Title), w.TimeScale()))
		fit(48, 49, 312, 18, ivory, w.Dispatch())
	} else {
		y := 25.
		if d, ok := w.Defense(); ok && d.State != sim.Defended && d.State != sim.SecurePosition {
			defenseStatus(30, y, d)
			y += 38
		}
		if w.TimeScale() > 1 {
			panel(30, y, 78, 33, ink, 205)
			code(43, y+7, 18, gold, fmtf("×%d", w.TimeScale()))
		}
	}
	weapon, state := u.Gun().Name, "READY"
	switch {
	case driver:
		weapon, state = "DRIVE", k.name(changePost)+"  GUNNER"
		if o.mortar {
			state = k.name(changePost) + "  MORTAR"
		}
	case o.view == sim.Glasses:
		weapon, state = "BINOCULARS", k.name(binoculars)+"  BACK"
	case o.view == sim.Mounted && u.Type != sim.HalfTrack:
		weapon = "MOUNT .50"
		if u.Type == sim.Jeep {
			weapon = "MOUNT .30"
		}
	case u.PrimaryMG():
		weapon = u.Gun().Name
	case o.coax:
		weapon = "COAX. .30"
	case u.Landing:
		state = "LCT"
	case w.Battle != nil && u.Role == "CRAB" && w.Battle.Flail && len(w.Battle.Mines) > 0:
		state = "FLAIL"
	case u.Ammo == 0:
		state = "EMPTY"
	case u.Reload > 0:
		state = fmtf("%.1f s", u.Reload)
	}
	if o.view == sim.Mounted && !o.mortar || o.view == sim.Main && o.coax {
		b := u.Belts[o.mgStation(u)]
		state = fmtf("%02d / %02d", u.BeltCapacity()-b.Used, u.BeltCapacity())
		if b.Used == u.BeltCapacity() {
			state = fmtf("%.1f s", b.Wait)
		}
	}
	if !driver && o.view != sim.Glasses && u.GunFault(o.view, o.coax) {
		state = "OUT"
	}
	panel(945, 18, 305, 40, ink, 225)
	code(960, 28, 18, ivory, weapon)
	if !driver {
		code(1075, 29, 17, gold, fmtf("×%.1f", o.magnification()))
	}
	fit(1139, 29, 100, 16, teal, state)
	if !o.mortar && (driver || o.view == sim.Glasses || o.view == sim.Main && !o.coax) {
		station := o.mgStation(u)
		if b := u.Belts[station]; b.Used == u.BeltCapacity() {
			name := "COAXIAL"
			if station == sim.Mounted || u.PrimaryMG() {
				name = "MOUNT"
			}
			panel(945, 59, 305, 27, ink, 225)
			code(960, 64, 16, gold, fmtf("%s   RELOAD   %.1f s", name, b.Wait))
		}
	}
	service := w.RecoveryStatus()
	if service == "" {
		service = w.RepairStatus(w.Active)
	}
	if service == "" {
		service = depotHint(w, k.name(openMap))
	}
	if !wheel.open && len(u.Path) > 0 && w.Until <= w.Tick && !w.Fire.Danger(u.Pos) && service == "" {
		const top = 100.
		panel(503, top, 274, 32, ink, 220)
		mid(640, top+6, 17, teal, "AUTOPILOT")
	}
	vehicleReadout(w, o.view, k)
	if w.Fire.Danger(u.Pos) {
		a := w.Fire
		msg := fmtf("%s   ·   CLEAR THE AREA   %.1f s", w.FireName(a.Mode), float64(a.End()-w.Tick)*sim.DT)
		if w.Tick < a.Start {
			msg = fmtf("CLEAR THE AREA   ·   IMPACT IN %.1f s", float64(a.Start-w.Tick)*sim.DT)
		}
		panel(348, 105, 584, 38, 0x732f1e, 240)
		mid(640, 112, 19, ivory, msg)
	} else if !wheel.open && service != "" {
		panel(348, 94, 584, 33, ink, 235)
		rect(348, 94, 4, 33, gold)
		if kind, active := w.ServiceIcon(w.Active); kind != "" {
			serviceBadge(w, 374, 110, kind, active)
			fit(398, 100, 518, 18, ivory, service)
		} else {
			fit(364, 100, 552, 18, ivory, service)
		}
		if w.Until > w.Tick {
			panel(348, 128, 584, 28, ink, 220)
			fit(364, 133, 552, 16, teal, w.Message)
		}
	} else if !wheel.open && w.Until > w.Tick {
		panel(348, 105, 584, 38, ink, 220)
		mid(640, 112, 20, ivory, w.Message)
	}
	if wheel.open {
		wheel.draw()
	}
	if w.Won && w.Battle != nil {
		panel(30, 18, 335, 65, ink, 225)
		heading := "Mission complete"
		hint := "ENTER   Report"
		if w.CanContinueCampaign() {
			hint = fmtf("N   Travel options    ENTER   Report    %s   Map", k.name(openMap))
		}
		if w.Battle.Liaison {
			heading = fmtf("M%02d   /   %s to deployment", w.Battle.NextMission(), distanceLabel(w.Flag.Sub(u.Pos)))
		}
		code(48, 27, 17, gold, heading)
		fit(48, 50, 305, 16, ivory, hint)
	}
	if w.PositionLost() {
		positionLost(w, "ESC   Open pause menu to restart")
	} else if w.Lost || w.Won && w.Battle == nil {
		panel(355, 158, 570, 95, ink, 245)
		if w.Lost {
			reason := "Platoon lost"
			if w.Battle != nil {
				reason = w.Battle.Reason
			}
			mid(640, 169, 29, red, reason)
			mid(640, 213, 18, ivory, "ESC   Open pause menu to restart")
		} else {
			mid(640, 169, 32, gold, "Mission complete")
			mid(640, 213, 18, ivory, "ENTER   Report and next operation")
		}
	}
}

// Keep the spare space below the weapon readout for ammunition and
// training controls. The Jeep has a separate panel beside the wheel.
func vehicleReadout(w *sim.World, view int, k bindings) {
	u := w.Player()
	driver := view == sim.Main && u.HasDriver()
	if view == sim.Main {
		if driver {
			top := 626.
			if w.Battle == nil {
				top = 602
			}
			panel(30, top, 342, 693-top, ink, 220)
			code(46, 662, 16, gold, k.name(centerGun)+"  Center view")
		}
	} else {
		panel(30, 631, 294, 57, ink, 220)
		txt(47, 646, 21, ivory, fmtf("%s     %d HP", u.Label(), u.HP))
		rect(30, 685, 294*float64(u.HP)/float64(u.Spec().MaxHP), 3, teal)
	}
	if u.Type == sim.HalfTrack && view != sim.Glasses {
		hint := k.name(changePost) + "  Driver   ·   " + k.name(reloadMG) + "  Reload"
		if driver {
			hint = fmtf("%s   ·   %s", u.Gun().Name, ammoReadout(u))
		}
		if u.Role == "M3" {
			hint = k.name(machineGun) + "  Unload rifle team"
			if team := w.RifleTeam(w.Active); team != nil && !team.Escaped {
				hint = k.name(machineGun) + fmtf("  Board rifle team · %d m", int(team.Pos.Sub(u.Pos).Len()))
				if team.HP == 0 {
					hint = "Rifle team lost"
				}
			}
		}
		if driver {
			fit(46, 635, 310, 16, ivory, hint)
		} else if u.Role == "M21" {
			round := "HE"
			if w.Battle != nil && w.SelectedRound() == 2 {
				round = "SMOKE"
			}
			panel(905, 597, 345, 91, ink, 220)
			code(920, 607, 16, ivory, fmtf("%s   %02d RDS    65–1200 m", round, u.Ammo))
			hint = "Right-click · Set a map marker first"
			if w.Waypoint != nil {
				hint = fmtf("Right-click · Marker %d m", int(w.Waypoint.Sub(u.SightPosition(sim.Mounted)).Len()))
			}
			fit(920, 634, 315, 17, gold, hint)
			code(920, 661, 16, teal, k.name(changePost)+"  Driver   ·   Wheel  Zoom")
		} else {
			panel(905, 631, 345, 57, ink, 220)
			fit(920, 648, 315, 18, gold, hint)
		}
		return
	}
	if w.Battle == nil {
		keys := fmtf("%s Map  %s Station  %s Binoculars", k.name(openMap), k.name(changePost), k.name(binoculars))
		more := fmtf("1-%d Drive   %s Reload", w.Pilots(), k.name(reloadMG))
		switch {
		case driver:
			fit(46, 611, 310, 16, ivory, keys)
			fit(46, 636, 310, 16, ivory, more)
		case view == sim.Main:
			fit(526, 641, 220, 15, ivory, keys)
			fit(526, 663, 220, 15, gold, more)
		default:
			panel(904, 618, 346, 70, ink, 218)
			code(920, 629, 15, ivory, keys)
			code(920, 656, 15, gold, more)
		}
	} else if u.Type == sim.HalfTrack {
		return
	} else if u.IsJeep() {
		hint := fmtf("REPAIR   Stop %d s within %d m", sim.JeepRepairTicks/60, sim.JeepRepairRadius)
		if driver {
			code(46, 635, 16, ivory, hint)
		} else {
			panel(905, 618, 345, 29, ink, 205)
			code(920, 624, 16, gold, hint)
		}
	} else {
		round := []string{"AP", "HE", "SMK"}[w.SelectedRound()]
		if u.Role == "CRAB" && w.Battle.Flail {
			round = "FLAIL"
		}
		if view == sim.Main {
			code(526, 650, 18, ivory, "SELECTED")
			code(687, 650, 18, gold, round)
		} else {
			panel(905, 618, 345, 29, ink, 205)
			code(920, 624, 16, gold, fmtf("%s   %s   %02d km/h", u.Gun().Name, round, int(math.Round(math.Abs(u.Speed)*3.6))))
		}
	}
}
