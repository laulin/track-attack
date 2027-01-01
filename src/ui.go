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
	codes = append(codes, []rune("œŒ’←→–—«»‹›")...)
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

// Localize formats before substituting arguments. Player names and key
// labels can be identical to English UI words.
func fmtf(s string, a ...any) string { return fmt.Sprintf(tr(s), a...) }

// Keep damage reports in the sight so an unseen blast never reveals a vehicle.
func enemyDamage(u *sim.Unit, tick int) string {
	if u == nil || !u.Enemy {
		return ""
	}
	var faults []string
	for _, part := range u.Components() {
		if *part.Fault {
			faults = append(faults, tr(part.Name))
		}
	}
	if len(faults) == 0 {
		return ""
	}
	if len(faults) > 2 {
		// Cycle through longer lists without covering the reticle.
		index := tick / 120 % len(faults)
		return fmtf("Damaged · %s  (%d/%d)", faults[index], index+1, len(faults))
	}
	return tr("Damaged · ") + strings.Join(faults, ", ")
}

func (s *scene) hud(w *sim.World, o optics, k bindings, wheel commandWheel, points waypoints) {
	u := w.Player()
	sight := o.direction(u)
	driver := o.view == sim.Main && (u.HasDriver() || o.tankDriver())
	coax := o.view == sim.Main && o.coax && o.gunner
	switch o.view {
	case sim.Main:
		if u.HasDriver() {
			fuelGauge(782, 558, u.Fuel)
			equipmentPanel(u)
		}
	case sim.Glasses:
		binocularMask()
	}
	var target sim.Contact
	labelX, labelY := 640., 160.
	if o.mortar && o.view == sim.Mounted && u.Scope {
		mortarMask()
		panel(332, 52, 616, 616, ink, 235)
		mid(640, 345, 22, gold, tr("Mortar sight damaged"))
	} else if o.view == sim.Main && !u.HasDriver() {
		if !u.Scope {
			if o.gunner {
				var axis sim.Sight
				target, axis = w.SightReadout(sight, o.view, coax)
				o.gunReticle(w, axis)
				labelX, labelY = 170, 95
			} else {
				target = w.SightContact(sight, o.view)
				ring(640, 360, 3, 1.3, ivory)
			}
		}
	} else if !driver {
		var axis sim.Sight
		target, axis = w.SightReadout(sight, o.view, coax)
		if o.reticle(w, axis) {
			labelX = 950
		}
	} else if driver && s.marks != (playerMarks{}) {
		if contact := w.SightContact(sight, o.view); s.marks.lookup(contact.Unit).name != "" {
			target = contact
		}
	}
	drawCompass(w, o, sight.Yaw, u.SightPosition(o.view), target, points)
	if !wheel.open && w.AtCheckpoint() {
		o.checkpointOverlay(w, k)
	}
	if !wheel.open && target != (sim.Contact{}) && (target.Unit == nil || !target.Unit.Uncertain()) {
		c := teal
		if target.Hostile() {
			c = red
			var hint string
			if w.Fire.Active() {
				hint = tr("Support active")
			} else if ticks := w.ReloadLeft(sim.LightArtillery); ticks > 0 {
				hint = fmtf("Support   ·   Ready in %d s", int(math.Ceil(float64(ticks)*sim.DT)))
			} else if reason := w.FireError(w.Active, target.Position(), sim.LightArtillery); reason != "" {
				hint = tr("Artillery   ·   ") + tr(reason)
			} else if warning := dangerLabel(w, target.Position(), sim.LightArtillery.Profile().Radius()); warning != "" {
				hint = "75 mm   ·   " + warning
			}
			y := labelY + 31
			if damage := enemyDamage(target.Unit, w.Tick); damage != "" {
				panel(labelX-140, y, 280, 24, ink, 211)
				fit(labelX-132, y+2, 264, 15, gold, damage)
				y += 24
			}
			if hint != "" && w.Salvos(sim.LightArtillery) != 0 {
				panel(labelX-140, y, 280, 24, ink, 211)
				fitCenter(labelX, y+2, 268, 15, ivory, hint)
			}
		} else if mark := s.marks.lookup(target.Unit); mark.name != "" {
			panel(labelX-140, labelY+31, 280, 26, ink, 211)
			mid(labelX, labelY+34, 17, mark.color, mark.name)
		}
		panel(labelX-140, labelY, 280, 31, ink, 211)
		label := report(target.Label())
		if target.Unit != nil && target.Unit.Suppressed(w.Tick) {
			if target.Unit.Role == "MG" {
				label = tr("MG")
			}
			label += tr(" · Suppressed")
		}
		fitCenter(labelX, labelY+5, 268, 18, c, fmtf("%s   %d m", label, int(target.Position().Sub(u.SightPosition(o.view)).Len())))
	}
	if (w.Battle.WinterMission > 0 || w.Battle.Mode == sim.Training) && !w.Won && !w.Lost {
		panel(30, 18, 370, 65, ink, 225)
		rect(30, 18, 4, 65, gold)
		fit(48, 26, 336, 17, gold, fmtf("%s   %s   ×%d", w.Battle.Op().ID, report(w.Battle.Op().Title), w.TimeScale()))
		tip := k.prompt(w.Dispatch())
		if w.Battle.Mode == sim.Training {
			switch {
			case o.tankDriver() && w.PracticingGunnery():
				tip = tr("Right-click   Enter gun sight")
			case coax && w.PracticingGunnery():
				tip = k.name(cycleAmmo) + tr("   Select AP against the Panzer II")
			case driver && u.PrimaryMG():
				tip = k.name(changePost) + tr("   Gunner · Hold right-click to aim")
			case strings.HasPrefix(tip, tr("Map · ")):
				tip = k.name(openMap) + "   " + strings.TrimPrefix(tip, tr("Map · "))
			}
		}
		if w.AtCheckpoint() {
			checkpointScore(w)
		} else {
			fit(48, 49, 336, 18, ivory, tip)
		}
		if w.Battle.Winter != nil && w.Battle.WinterMission == 10 {
			panel(30, 83, 313, 29, ink, 225)
			fit(43, 87, 289, 16, teal, report(w.CrossingStatus()))
		}
	} else if w.Battle.Skirmish != nil {
		panel(30, 18, 345, 65, ink, 225)
		rect(30, 18, 4, 65, gold)
		code(48, 27, 15, gold, fmtf("%s   ×%d", strings.ToUpper(report(w.Battle.Op().Title)), w.TimeScale()))
		fit(48, 49, 312, 18, ivory, k.prompt(w.Dispatch()))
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
	weapon, state := u.Gun().Name, tr("READY")
	switch {
	case o.tankDriver():
		weapon, state = tr("DRIVER"), tr("PERISCOPE")
	case driver:
		weapon, state = tr("DRIVE"), k.name(changePost)+tr("  GUNNER")
		if o.mortar {
			state = k.name(changePost) + tr("  MORTAR")
		}
	case o.view == sim.Glasses:
		weapon, state = tr("BINOCULARS"), k.name(binoculars)+tr("  BACK")
	case o.view == sim.Mounted && u.Type != sim.HalfTrack:
		weapon = tr("MOUNT .50")
		if u.Type == sim.Jeep {
			weapon = tr("MOUNT .30")
		}
	case u.PrimaryMG():
		weapon = u.Gun().Name
	case coax:
		weapon = tr("COAX. .30")
	case u.Landing:
		state = "LCT"
	case u.Role == "CRAB" && w.Battle.Flail && len(w.Battle.Mines) > 0:
		state = tr("FLAIL")
	case u.ShellStock()[w.SelectedRound()] == 0:
		state = tr("EMPTY")
	case u.Reload > 0:
		state = fmtf("%.1f s", u.Reload)
	}
	if o.view == sim.Mounted && !o.mortar || coax {
		b := u.Belts[o.mgStation(u)]
		state = fmtf("%02d / %02d", u.BeltCapacity()-b.Used, u.BeltCapacity())
		if b.Used == u.BeltCapacity() {
			state = fmtf("%.1f s", b.Wait)
		}
	}
	if !driver && o.view != sim.Glasses && u.GunFault(o.view, coax) {
		state = tr("OUT")
	}
	panel(945, 18, 305, 40, ink, 225)
	code(960, 28, 18, ivory, tr(weapon))
	if !driver {
		code(1075, 29, 17, gold, fmtf("×%.1f", o.magnification()))
	}
	fit(1139, 29, 100, 16, teal, state)
	if (u.HasCoax() || u.HasDriver() && !o.mortar) && (driver || o.view == sim.Glasses || o.view == sim.Main && !coax) {
		station := o.mgStation(u)
		if b := u.Belts[station]; b.Used == u.BeltCapacity() {
			name := tr("COAXIAL")
			if station == sim.Mounted || u.PrimaryMG() {
				name = tr("MOUNT")
			}
			panel(945, 59, 305, 27, ink, 225)
			fit(960, 64, 275, 16, gold, fmtf("%s   RELOAD   %.1f s", name, b.Wait))
		}
	}
	service := report(w.RecoveryStatus())
	if service == "" {
		service = report(w.RepairStatus(w.Active))
	}
	if service == "" {
		service = depotHint(w, k.name(openMap))
	}
	if !wheel.open && len(u.Path) > 0 && w.Until <= w.Tick && !w.Fire.Danger(u.Pos) && service == "" {
		const top = 100.
		panel(503, top, 274, 32, ink, 220)
		mid(640, top+6, 17, teal, tr("AUTOPILOT"))
	}
	vehicleReadout(w, o.view, k)
	if w.Fire.Danger(u.Pos) {
		a := w.Fire
		msg := fmtf("%s   ·   CLEAR THE AREA   %.1f s", report(w.FireName(a.Mode)), float64(a.End()-w.Tick)*sim.DT)
		if w.Tick < a.Start {
			msg = fmtf("CLEAR THE AREA   ·   IMPACT IN %.1f s", float64(a.Start-w.Tick)*sim.DT)
		}
		panel(348, 105, 584, 38, 0x732f1e, 240)
		fitCenter(640, 112, 560, 19, ivory, msg)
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
			fit(364, 133, 552, 16, teal, k.prompt(w.Message))
		}
	} else if !wheel.open && w.Until > w.Tick {
		panel(348, 105, 584, 38, ink, 220)
		fitCenter(640, 112, 552, 20, ivory, k.prompt(w.Message))
	}
	if wheel.open {
		wheel.draw(points[0].color)
	}
	if w.Won {
		panel(30, 18, 335, 65, ink, 225)
		heading := tr("Mission complete")
		hint := k.name(battleConfirm) + tr("   Report")
		if w.CanContinueCampaign() {
			hint = fmtf("%s   Travel options    %s   Report    %s   Map", k.name(travelOptions), k.name(battleConfirm), k.name(openMap))
		}
		if w.Battle.Liaison {
			heading = fmtf("%s   /   %s to deployment", w.Atlas().Missions[w.Battle.NextMission()-1].ID, distanceLabel(w.Flag.Sub(u.Pos)))
		}
		if w.Guest() {
			hint = tr("Host manages travel and mission reports")
		}
		code(48, 27, 17, gold, heading)
		fit(48, 50, 305, 16, ivory, hint)
	}
	restartHint := tr("ESC   Open game menu to restart")
	if w.Guest() {
		restartHint = tr("Waiting for the host to restart   /   Esc   Menu")
	}
	if w.PositionLost() {
		positionLost(w, restartHint)
	} else if w.Lost {
		panel(355, 158, 570, 95, ink, 245)
		fitCenter(640, 169, 546, 29, red, report(w.Battle.Reason))
		mid(640, 213, 18, ivory, restartHint)
	}
}

func vehicleReadout(w *sim.World, view int, k bindings) {
	u := w.Player()
	driver := view == sim.Main && u.HasDriver()
	if view == sim.Main {
		if driver {
			panel(30, 626, 342, 67, ink, 220)
			code(46, 662, 16, gold, k.name(centerGun)+tr("  Center view"))
		}
	} else {
		panel(30, 631, 294, 57, ink, 220)
		fit(47, 646, 260, 21, ivory, fmtf("%s     %d HP", tr(u.Label()), u.HP))
		rect(30, 685, 294*float64(u.HP)/float64(u.Spec().MaxHP), 3, teal)
	}
	if u.Type == sim.HalfTrack && view != sim.Glasses {
		hint := k.name(changePost) + tr("  Driver   ·   ") + k.name(reloadMG) + tr("  Reload")
		if driver {
			hint = fmtf("%s   ·   %s", tr(u.Gun().Name), ammoReadout(u))
		}
		if u.Role == "M3" {
			hint = k.name(passengers) + tr("  Unload rifle team")
			if w.Evacuation() {
				hint = k.name(passengers) + tr("  Pick up survivors")
				if w.HasPassengers(w.Active) {
					hint = k.name(passengers) + tr("  Unload survivors")
				}
			}
			if team := w.RifleTeam(w.Active); team != nil && !team.Escaped {
				hint = k.name(passengers) + fmtf("  Board rifle team · %d m", int(team.Pos.Sub(u.Pos).Len()))
				if team.HP == 0 {
					hint = tr("Rifle team lost")
				}
			}
		}
		if driver {
			fit(46, 635, 310, 16, ivory, hint)
		} else if u.Role == "M21" {
			panel(905, 597, 345, 91, ink, 220)
			code(920, 607, 16, ivory, fmtf("HE %02d   SMK %02d    65–1200 m", u.AreaAmmo(false), u.AreaAmmo(true)))
			hint = k.name(openMap) + tr("  Map   ·   ") + k.name(areaKey) + tr(" + click  Area fire")
			fit(920, 634, 315, 17, gold, hint)
			code(920, 661, 16, teal, k.name(changePost)+tr("  Driver   ·   Wheel  Zoom"))
		} else {
			panel(905, 631, 345, 57, ink, 220)
			fit(920, 648, 315, 18, gold, hint)
		}
		return
	}
	if u.Type == sim.HalfTrack {
		return
	} else if u.IsJeep() {
		hint := fmtf("REPAIR   Stop %d s within %d m", sim.JeepRepairTicks/60, sim.JeepRepairRadius)
		if driver {
			fit(46, 635, 310, 16, ivory, hint)
		} else {
			panel(905, 618, 345, 29, ink, 205)
			fit(920, 624, 315, 16, gold, hint)
		}
	} else {
		rounds := [...]string{"AP", "HE", "SMK"}
		round := rounds[w.SelectedRound()]
		if u.Role == "CRAB" && w.Battle.Flail {
			round = tr("FLAIL")
		}
		if view != sim.Main {
			panel(905, 618, 345, 29, ink, 205)
			code(920, 624, 16, gold, fmtf("%s   %s   %02d km/h", tr(u.Gun().Name), round, int(math.Round(math.Abs(u.Speed)*3.6))))
		}
	}
}
