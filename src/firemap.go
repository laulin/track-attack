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

func observerY(i int) float64                { return 167 + float64(i)*35 }
func (f fireControl) aiming(k bindings) bool { return f.armed || rl.IsKeyDown(k[support]) }

// The last three modes and the return button share the aircraft row.
func batteryRect(w *sim.World, i, count int) (x, y, width, height float64) {
	x = sheetX
	y, height = 422, 87
	if w.Battle != nil {
		y, height = 486, 44
	}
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

func (f *fireControl) choose(w *sim.World) {
	if w.Fire.Active() {
		f.armed = false
	}
	if !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		return
	}
	modes := w.Batteries()
	if w.HasAircraft() && over(batteryRect(w, len(modes), len(modes))) {
		if w.RecallAircraft() {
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
	code(sheetX, 473, 14, sepia, "GUNS")
	row := "AIR"
	if left := w.ReloadLeft(sim.Strafe); left > 0 && w.RefuelUntil == 0 {
		row = fmtf("%d s", (left+59)/60)
	}
	code(sheetX, 507, 14, sepia, row)
	hint := ""
	for i := 0; i <= len(modes); i++ {
		x, y, width, h := batteryRect(w, i, len(modes))
		hover := over(x, y, width, h)
		bg, fg, alpha := sepia, pencil, uint8(36)
		label := "Recall"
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
			label = w.FireName(m)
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
						hint = err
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

// Both tactical maps use the same buttons, stock and reload clocks.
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
		name := w.FireName(m)
		state := "Unlimited"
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
			state = "Active"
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
		if w.Battle == nil {
			mid(x+width/2, y+26, 16, fg, fmtf("%d rounds · %.0f m", p.Count, p.Radius()))
			mid(x+width/2, y+44, 15, fg, fmtf("Impact in %d s", w.FireDelay(m)))
		}
		size = min(16., 16*(width-8)/float64(rl.MeasureTextEx(title, state, 16, 0).X))
		mid(x+width/2, y+height-22, size, fg, state)
	}
	return hint
}

func clipMap() {
	a := xy(mapLeft, mapTop)
	rl.BeginScissorMode(int32(a.X), int32(a.Y), int32(mapSize*scale), int32(mapSize*scale))
}
func discs(x, y, r float64, c int, alpha uint8) {
	color := rgb(c)
	color.A = alpha
	rl.DrawCircleV(xy(x, y), float32(r)*scale, color)
}
func observerRanges(w *sim.World, selected int, chart chartView) {
	mapScale := chart.width / chart.size

	for i, u := range w.Units[:w.Pilots()] {
		if u.Enemy || u.HP <= 0 || i == selected || u.Radio {
			continue
		}
		x, y := chart.project(u.Pos)
		r := u.Spec().Sight * mapScale
		// Broken pencil lines for other observers, solid for the selection.
		n := math.Ceil(2 * math.Pi * r / 16)
		c := rgb(rangeInk)
		c.A = 133
		for j := 0; j < int(n); j++ {
			a := 2 * math.Pi * float64(j) / n
			b := a + math.Pi/n
			rl.DrawLineEx(xy(x+r*math.Cos(a), y+r*math.Sin(a)), xy(x+r*math.Cos(b), y+r*math.Sin(b)), 1.6*scale, c)
		}
	}
	u := w.Units[selected]
	if u.HP <= 0 {
		return
	}
	x, y := chart.project(u.Pos)
	detectionZone(x, y, w.Detection(u)*mapScale)
	if u.Radio {
		return
	}
	r := u.Spec().Sight * mapScale
	discs(x, y, r, 0x317a64, 34)
	ring(x, y, r, 3, rangeInk)
	for j := range 24 {
		a := math.Pi * float64(j) / 12
		line(x+r*math.Cos(a), y+r*math.Sin(a), x+(r-6)*math.Cos(a), y+(r-6)*math.Sin(a), 2, rangeInk)
	}
	for _, angle := range []float64{-.94, -2.20, .94, 2.2, 0, math.Pi} {
		lx, ly := x+math.Cos(angle)*(r-28), y+math.Sin(angle)*(r-28)
		if lx < 100 || lx > 632 || ly < 72 || ly > 633 {
			continue
		}
		clear := true
		for _, v := range w.Units {
			ux, uy := chart.project(v.Pos)
			if math.Abs(lx-ux) < 50 && math.Abs(ly-uy) < 24 {
				clear = false
				break
			}
		}
		if clear {
			rect(lx-32, ly-11, 64, 22, rangeInk)
			mid(lx, ly-9, 16, ivory, fmtf("%d m", int(u.Spec().Sight)))
			break
		}
	}
}

func dangerLabel(w *sim.World, v sim.Vec, r float64) string {
	return friendlyFire(w, sim.Strip{A: v, B: v, Width: 2 * r})
}

func friendlyFire(w *sim.World, area sim.Strip) string {
	for _, u := range w.Units {
		if !u.Enemy && !u.Escaped && u.HP > 0 && area.Distance(u.Pos) <= area.Width/2 {
			return "ALLY IN AREA"
		}
	}
	return ""
}
func (f fireControl) footprint(w *sim.World, selected int, k bindings, chart chartView) {
	mapScale := chart.width / chart.size
	a := w.Fire
	active := a.Active()
	if !active && !(f.aiming(k) && overMap()) {
		return
	}

	v, mode := chart.point(mouse()), f.mode
	if active {
		v, mode = a.Target, a.Mode
	}
	x, y := chart.project(v)
	r := mode.Profile().Radius() * mapScale
	c := dangerInk
	if !active && w.FireError(selected, v, mode) == "" && dangerLabel(w, v, mode.Profile().Radius()) == "" {
		c = rangeInk
	}
	if !active {
		ax, ay := chart.project(w.Units[selected].Pos)
		line(ax, ay, x, y, 1.8, c)
	}
	discs(x, y, r, c, 53)
	ring(x, y, r, 3, c)
	for _, s := range []float64{-1, 1} {
		line(x+4*s, y, x+14*s, y, 2, c)
		line(x, y+4*s, x, y+14*s, 2, c)
	}
	if !active && w.FireError(selected, v, mode) != "" {
		line(x-r*.69, y-r*.69, x+r*.69, y+r*.69, 3, c)
		line(x-r*.69, y+r*.69, x+r*.69, y-r*.69, 3, c)
	}
	if active {
		for i := 0; i < a.Fired; i++ {
			px, py := chart.project(a.Points[i])
			age := float64(w.Tick-a.Start-i*mode.Profile().Interval) * sim.DT
			dot(px, py, 3, dangerInk)
			if age < .55 {
				ring(px, py, 5+age*38, 2, dangerInk)
			}
		}
	}
}

func (f fireControl) firePanel(w *sim.World, index, hover int, k bindings, chart chartView) {
	u := w.Units[index]
	a := w.Fire
	if w.Mission == 0 {
		line(757, 299, 802, 299, 3, rangeInk)
		for j := range 4 {
			x := 757 + float64(j)*12
			line(x, 326, x+6, 326, 2, rangeInk)
		}
		code(817, 290, 16, pencil, "Observation")
		ring(965, 299, 8, 2, detectionInk)
		code(983, 290, 16, pencil, "Detection")
		code(817, 317, 16, pencil, "Other vehicles' range")
		code(757, 351, 16, carmin, "Shells can hit allies too.")
	}
	rule(sheetX, 385, sheetW, pencil)
	txt(sheetX, 391, 21, pencil, "Artillery support")
	hoverBattery := f.batteries(w, k, index)
	info, color := sensorRanges(w, u), pencil
	hint := fmtf("%s + click   Call selected battery", k.name(support))
	switch {
	case a.Active():
		if w.Tick < a.Start {
			info = fmtf("First impact in %.1f s", float64(a.Start-w.Tick)*sim.DT)
		} else {
			info = fmtf("%s   %d/%d   ·   %.1f s", a.Mode.Profile().Name, a.Fired, len(a.Points), float64(a.End()-w.Tick)*sim.DT)
		}
		color = carmin
		hint = "Fire in progress · Leave the red zone"
		if dangerLabel(w, a.Target, a.Mode.Profile().Radius()) != "" {
			hint = "DANGER    ALLY IN AREA"
		}
	case hoverBattery != "":
		info = hoverBattery
	case hover >= 0:
		info = fmtf("%d  ·  %s    %d HP", hover+1, w.Units[hover].Spec().Name, w.Units[hover].HP)
		hint = "Left-click   Select vehicle"
	case u.HP == 0 || u.Radio:
		info, color = w.FireError(index, u.Pos, f.mode), carmin
		hint = "Select an available observer"
	case w.ReloadLeft(f.mode) > 0:
		info = f.mode.Profile().Name + " reloading"
		hint = "Wait or choose a ready battery."
	case f.aiming(k):
		info = fmtf("Spotting   %d m", int(u.Spec().Sight))
		hint = "Left-click   Fire    Right-click   Cancel"
		if overMap() {
			v := chart.point(mouse())
			status := "IN RANGE"
			if reason := w.FireError(index, v, f.mode); reason != "" {
				status, color = reason, carmin
			} else if danger := dangerLabel(w, v, f.mode.Profile().Radius()); danger != "" {
				status, color = danger, carmin
			}
			info = fmtf("%.0f / %.0f m    %s", v.Sub(u.Pos).Len(), u.Spec().Sight, status)
		}
	case w.Until > w.Tick:
		info = w.Message
	case w.Recovery.Phase != sim.Ready:
		info = w.RecoveryStatus()
	}
	if w.Won || w.Lost {
		info = "Close the map to see the report."
		hint = ""
	}
	fit(sheetX, 522, sheetW, 18, color, info)
	code(sheetX, 550, 16, sepia, hint)
	rule(sheetX, 580, sheetW, pencil)
	code(sheetX, 646, 15, pencil, fmtf("RIGHT-CLICK  Order    ENTER  Drive    %s  Back", k.name(openMap)))
}
