package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func defenseLabel(d sim.Defense) (int, string) {
	switch d.State {
	case sim.Defended:
		return 0x85e2ad, tr("Defended")
	case sim.Unguarded:
		return 0xffda88, tr("Unguarded")
	case sim.UnderAttack:
		return 0xffae46, tr("Under attack")
	case sim.LosingPosition:
		return 0xff8069, fmtf("Lost in %d s", d.Seconds())
	default:
		return ivory, tr("Secure position")
	}
}

func defenseBadge(x, y float64, d sim.Defense) {
	color, _ := defenseLabel(d)
	dot(x, y, 16, ink)
	ring(x, y, 14, 2, 0x606465)
	if d.State == sim.LosingPosition {
		badgeProgress(x, y, float64(d.Remaining)/sim.OccupationTicks, color)
	}
	stroke := func(x1, y1, x2, y2 float64) {
		line(x+x1, y+y1, x+x2, y+y2, 2, color)
	}
	for _, s := range []float64{-1, 1} {
		if d.State == sim.Unguarded {
			stroke(s, -9, s*6, -7)
			stroke(s*7, -5, s*7, -1)
			stroke(s*7, 1, s*5, 5)
			stroke(s*4, 7, s, 9)
			continue
		}
		stroke(0, -9, s*7, -6)
		stroke(s*7, -6, s*7, 2)
		stroke(s*7, 2, s*5, 6)
		stroke(s*5, 6, 0, 10)
	}
	switch d.State {
	case sim.Defended:
		stroke(-4, 0, -1, 3)
		stroke(-1, 3, 4, -3)
	case sim.UnderAttack:
		stroke(-3, -3, 3, 3)
		stroke(3, -3, -3, 3)
	case sim.LosingPosition:
		stroke(0, -5, 0, 1)
		dot(x, y+4, 1.4, color)
	case sim.SecurePosition:
		stroke(-3, 1, 0, -2)
		stroke(0, -2, 3, 1)
	}
}

// Anchor the shield over the site. Limit its elevation on approach so it
// stays in the viewing port even when the tank is inside the perimeter.
func (s *scene) defenseIcon(w *sim.World, eye viewpoint, cam rl.Camera3D) {
	d, ok := w.Defense()
	if !ok {
		return
	}
	delta, dir := d.Center.Sub(eye.pos), sim.Forward(eye.yaw)
	depth := delta.X*dir.X + delta.Z*dir.Z
	// The objective is known even before it comes into view at night.
	if depth <= 0 || delta.Len() > max(600, w.Visibility()) {
		return
	}
	height := min(26., eye.height+depth*.28*math.Tan(eye.fov*math.Pi/360))
	v := rl.GetWorldToScreen(p(d.Center.X, height, d.Center.Z).relative(s.origin).vec(), cam)
	x, y := float64((v.X-offsetX)/scale), float64((v.Y-offsetY)/scale)-20
	// Keep the gunner's aim point clear when looking directly at the site.
	if math.Abs(x-640) < 120 && y > 297 && y < 430 {
		y = 297
	}
	width := float64(rl.MeasureTextEx(title, tr(d.Name), 16, 0).X) + 16
	panel(x-width/2, y-40, width, 22, ink, 232)
	mid(x, y-37, 16, ivory, tr(d.Name))
	defenseBadge(x, y, d)
}

func defenseStatus(x, y float64, d sim.Defense) float64 {
	color, text := defenseLabel(d)
	nameWidth := float64(rl.MeasureTextEx(title, tr(d.Name), 17, 0).X)
	statusWidth := float64(rl.MeasureTextEx(title, text, 17, 0).X)
	width := nameWidth + statusWidth + 65
	panel(x, y, width, 36, ink, 240)
	defenseBadge(x+19, y+18, d)
	txt(x+42, y+9, 17, ivory, tr(d.Name))
	txt(x+54+nameWidth, y+9, 17, color, text)
	return width
}

func positionLost(w *sim.World, hint string) {
	panel(355, 158, 570, 126, ink, 245)
	fitCenter(640, 169, 546, 29, red, report(w.Battle.Reason))
	mid(640, 209, 18, ivory, fmtf("The enemy held the center unopposed for %d s.", sim.OccupationTicks/60))
	mid(640, 231, 18, ivory, fmtf("Keep a unit within %d m to block capture.", sim.DefenseRadius))
	mid(640, 257, 16, gold, hint)
}
