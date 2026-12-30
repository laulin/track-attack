package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

const rangeInk = 0x235853
const dangerInk = 0xa1321d
const detectionInk = 0x254979

func sensorRanges(w *sim.World, u *sim.Unit) string {
	return fmtf("Spotting %.0f m  ·  Detection %.0f m", w.Sight(u), w.Detection(u))
}

func detectionZone(x, y, r float64) {
	if r > 12 {
		discs(x, y, r, detectionInk, 34)
		ring(x, y, r, 2, detectionInk)
	}
}

type fireControl struct {
	mode  sim.FireMode
	armed bool
}

func (f fireControl) aiming(k bindings) bool {
	return !rl.IsKeyDown(k[areaKey]) && (f.armed || rl.IsKeyDown(k[support]))
}

// The last three modes and the return button share the aircraft row.
func batteryRect(w *sim.World, i, count int) (x, y, width, height float64) {
	x = sheetX
	y, height = 486, 44
	if w.HasAircraft() {
		x += 61
		count -= 3
		y, height = 465, 31
		if i >= count {
			i, count = i-count, 4
			y = 499
		}
	}
	width = (sheetX+sheetW-x+4)/float64(count) - 4
	x += float64(i) * (width + 4)
	return
}

func (g *game) requestFire(point sim.Vec) bool {
	if reason := g.w.FireError(g.selected, point, g.mode); reason != "" {
		g.w.Notify(reason)
		return false
	}
	return g.order(sim.VehicleOrder{
		MapOrder: sim.MapOrder{Kind: sim.RequestFire, Point: point},
		Group:    []int{g.selected}, Mode: g.mode,
	})
}

func (g *game) choose() {
	f, w := &g.fireControl, g.w
	if w.Fire.Active() {
		f.armed = false
	}
	if !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		return
	}
	modes := w.Batteries()
	if w.HasAircraft() && over(batteryRect(w, len(modes), len(modes))) {
		if w.CanRecall() && g.order(sim.VehicleOrder{MapOrder: sim.MapOrder{Kind: sim.RecallAir}}) {
			f.armed = false
		}
		return
	}
	if w.Fire.Active() {
		return
	}
	for i, m := range modes {
		if over(batteryRect(w, i, len(modes))) {
			f.armed = w.Salvos(m) != 0 && w.ReloadLeft(m) == 0 && (!m.Aircraft() || w.AircraftReady()) && (!f.armed || f.mode != m)
			f.mode = m
		}
	}
}

func supportHint(w *sim.World, m sim.FireMode) string {
	switch m {
	case sim.Strafe:
		return fmtf("Strafing run · %d s · Infantry and light vehicles", w.FireDelay(m))
	case sim.Rockets:
		return fmtf("%d rockets · %d s · Armored column", m.Profile().Count, w.FireDelay(m))
	case sim.Bomb:
		return fmtf("500 kg bomb · %d s · Radius %.0f m", w.FireDelay(m), m.Profile().Radius())
	}
	return fmtf("Impact in %d s   ·   Radius %.0f m   ·   Reload %d s", w.FireDelay(m), m.Profile().Radius(), m.Profile().ReloadSeconds)
}

// Show all three remaining loads even while the aircraft is turning.
func (f fireControl) combinedSupport(w *sim.World, k bindings, modes []sim.FireMode, selected int) string {
	code(sheetX, 473, 14, sepia, tr("GUNS"))
	row := tr("AIR")
	if left := w.ReloadLeft(sim.Strafe); left > 0 && w.RefuelUntil == 0 {
		row = fmtf("%d s", (left+59)/60)
	}
	code(sheetX, 507, 14, sepia, row)
	hint := ""
	for i := 0; i <= len(modes); i++ {
		x, y, width, h := batteryRect(w, i, len(modes))
		hover := over(x, y, width, h)
		bg, fg, alpha := sepia, pencil, uint8(36)
		label := tr("Recall")
		if i == len(modes) {
			if !w.CanRecall() {
				fg = sepia
			}
			if hover {
				hint = fmtf("Return to base · Full resupply in %d min", sim.AirRefuelSeconds/60)
			}
			if w.RefuelUntil > w.Tick {
				left := (w.RefuelUntil - w.Tick + 59) / 60
				label = fmtf("Base · %d:%02d", left/60, left%60)
			}
		} else {
			m := modes[i]
			label = report(w.FireName(m))
			if m.Aircraft() {
				label += fmtf(" ×%d", w.Salvos(m))
				if w.Salvos(m) == 0 || !w.AircraftReady() {
					fg = sepia
				}
			} else if left := w.ReloadLeft(m); left > 0 {
				label = fmtf("%s · %ds", label, (left+59)/60)
				fg = carmin
				rect(x, y+h-3, width*(1-float64(left)*sim.DT/float64(m.Profile().ReloadSeconds)), 3, carmin)
			}
			if hover {
				hint = supportHint(w, m)
				if m.Aircraft() && !w.Fire.Active() {
					if err := w.FireError(selected, w.Units[selected].Pos, m); err != "" {
						hint = tr(err)
					}
				}
			}
			if f.mode == m {
				bg, alpha = rangeInk, 72
				rect(x, y, 3, h, rangeInk)
			}
			if w.Fire.Active() && w.Fire.Mode == m || f.mode == m && f.aiming(k) && !w.Fire.Active() {
				bg, fg, alpha = rangeInk, ivory, 230
			}
		}
		if hover && alpha < 100 {
			bg, alpha = rangeInk, 104
		}
		panel(x, y, width, h, bg, alpha)
		size := min(16., 16*(width-8)/max(1, float64(rl.MeasureTextEx(title, label, 16, 0).X)))
		mid(x+width/2, y+(h-size)/2-1, size, fg, label)
	}
	return hint
}

func (f fireControl) batteries(w *sim.World, k bindings, selected int) string {
	modes := w.Batteries()
	if w.HasAircraft() {
		return f.combinedSupport(w, k, modes, selected)
	}
	hint := ""
	for i, m := range modes {
		x, y, width, height := batteryRect(w, i, len(modes))
		p := m.Profile()
		left := w.ReloadLeft(m)
		name := report(w.FireName(m))
		state := tr("Unlimited")
		fg, bg, alpha := pencil, sepia, uint8(32)
		if m == f.mode {
			bg, alpha = rangeInk, 60
		}
		if over(x, y, width, height) {
			bg, alpha = rangeInk, 88
			hint = supportHint(w, m)
		}
		switch {
		case w.Fire.Active() && w.Fire.Mode == m:
			state = tr("Active")
			fg, bg, alpha = ivory, rangeInk, 224
		case left > 0:
			seconds := int(math.Ceil(float64(left) * sim.DT))
			state, fg = fmtf("Ready in %d s", seconds), carmin
		case m == f.mode && f.aiming(k):
			fg, bg, alpha = ivory, rangeInk, 224
		}
		panel(x, y, width, height, bg, alpha)
		if m == f.mode {
			rect(x, y, 3, height, bg)
		}
		if left > 0 {
			rect(x, y+height-3, width*(1-float64(left)*sim.DT/float64(p.ReloadSeconds)), 3, carmin)
		}
		size := min(18., 18*(width-10)/float64(rl.MeasureTextEx(title, name, 18, 0).X))
		mid(x+width/2, y+3, size, fg, name)
		size = min(16., 16*(width-8)/float64(rl.MeasureTextEx(title, state, 16, 0).X))
		mid(x+width/2, y+height-22, size, fg, state)
	}
	return hint
}

func discs(x, y, r float64, c int, alpha uint8) {
	color := rgb(c)
	color.A = alpha
	rl.DrawCircleV(xy(x, y), float32(r)*scale, color)
}
func dangerLabel(w *sim.World, v sim.Vec, r float64) string {
	return friendlyFire(w, sim.Strip{A: v, B: v, Width: 2 * r})
}

func friendlyFire(w *sim.World, area sim.Strip) string {
	for _, u := range w.Units {
		if !u.Enemy && !u.Escaped && u.HP > 0 && area.Distance(u.Pos) <= area.Width/2 {
			return tr("ALLY IN AREA")
		}
	}
	return ""
}
