package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"trackattack/src/sim"
)

type command int

// Clockwise from the top of the sight.
const (
	designate command = iota
	call75
	callRecovery
	markPoint
	halt
	follow
	commandCount
	noCommand = -1
)

const (
	sectorAngle   = 2 * math.Pi / float64(commandCount)
	wheelInner    = 58
	wheelOuter    = 128
	wheelDeadzone = 21
	wheelReach    = wheelInner - 8
)

type commandWheel struct {
	open   bool
	cursor sim.Vec
}

func (order command) guestAllowed() bool {
	return order == callRecovery || order == markPoint
}

func (c commandWheel) selection() command {
	if c.cursor.Len() < wheelDeadzone {
		return noCommand
	}
	return (commandCount + command(math.Round(c.cursor.Heading()/sectorAngle))) % commandCount
}

// A relative cursor keeps the sight on the target, even at the screen edge.
func (c *commandWheel) move(delta sim.Vec) {
	c.cursor = c.cursor.Add(delta)
	if r := c.cursor.Len(); r > wheelReach {
		c.cursor = c.cursor.Mul(wheelReach / r)
	}
}

func (g *game) wheelControls(key int32) bool {
	c := &g.wheel
	if !c.open {
		if !rl.IsKeyPressed(key) {
			return false
		}
		c.open = true
	} else {
		d := rl.GetMouseDelta()
		c.move(sim.V(float64(d.X/scale), float64(d.Y/scale)))
	}
	// Consume the release frame too. A click used here must never fire a gun.
	g.trigger, g.coaxTrigger = false, false
	g.blockButtons = rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonDown(rl.MouseButtonRight)
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		*c = commandWheel{}
	} else if !rl.IsKeyDown(key) {
		g.issueCommand(c.selection())
		*c = commandWheel{}
	}
	return true
}

func (g *game) issueCommand(order command) {
	if g.guest != nil && !order.guestAllowed() {
		return
	}
	w := g.w
	switch order {
	case designate:
		w.Designate(g.group(true), g.direction(w.Player()), g.view)
	case call75:
		target := w.SightContact(g.direction(w.Player()), g.view)
		if target.Hostile() {
			w.CallFire(w.Active, target.Position(), sim.LightArtillery)
		} else {
			w.Notify("No target spotted")
		}
	case callRecovery:
		g.requestRecovery(w.Active)
	case markPoint:
		hit := w.Inspect(g.direction(w.Player()), g.view)
		// A ray ending in midair at the visibility limit has no map point.
		if hit.Unit == nil && hit.Object == nil && hit.Height > .000001 {
			w.Notify("Aim at the ground or an object")
		} else if !g.setWaypoint(hit.Pos) {
			w.Notify("Point outside the map")
		} else {
			w.Notify("Marker set · " + distanceLabel(hit.Pos.Sub(w.Player().Pos)))
		}
	case halt:
		for _, i := range g.group(true) {
			w.Stop(i)
		}
		w.Notify("Holding position")
	case follow:
		w.FollowMe(g.group(true))
	}
}

func (c commandWheel) draw(markerColor int, guest bool) {
	selected := c.selection()
	center := xy(640, 360)
	for order := range commandCount {
		angle := float64(order) * sectorAngle
		degrees := float32(angle*180/math.Pi - 90)
		fill, edge, icon := 0x20231c, 0x989578, gold
		radius := float32(wheelOuter)
		if guest && !order.guestAllowed() {
			edge, icon = 0x515549, 0x737668
		} else if order == selected {
			fill, edge, icon = gold, ivory, ink
			radius += 6
		}
		arc := func(inner, outer float32, color int, alpha uint8) {
			tint := rgb(color)
			tint.A = alpha
			const halfArc = 180.0/float32(commandCount) - 1
			rl.DrawRing(center, inner*scale, outer*scale, degrees-halfArc, degrees+halfArc, 36, tint)
		}
		arc(wheelInner, radius, fill, 238)
		arc(wheelInner, wheelInner+2, edge, 255)
		arc(radius-3, radius, edge, 255)
		p := sim.Forward(angle).Mul((wheelInner + wheelOuter) / 2)
		if order == markPoint {
			icon = markerColor
		}
		commandIcon(order, 640+p.X, 360+p.Z, icon)
	}
	// Leave the actual sight visible inside the wheel.
	ring(640, 360, wheelDeadzone, 1.5, muted)
	x, y := 640+c.cursor.X, 360+c.cursor.Z
	dot(x, y, 6, ink)
	dot(x, y, 4, ivory)
}

func commandIcon(order command, x, y float64, color int) {
	switch order {
	case designate:
		ring(x, y, 15, 3, color)
		dot(x, y, 3, color)
		for _, s := range []float64{-1, 1} {
			line(x+s*9, y, x+s*22, y, 3, color)
			line(x, y+s*9, x, y+s*22, 3, color)
		}
	case call75:
		// Field gun.
		line(x-6, y, x+17, y-14, 7, color)
		line(x+13, y-10, x+19, y-14, 10, color)
		line(x-5, y+5, x-20, y+15, 4, color)
		ring(x-3, y+8, 9, 3, color)
		dot(x-3, y+8, 3, color)
	case callRecovery:
		rect(x-17, y-5, 34, 10, color)
		rect(x-5, y-17, 10, 34, color)
	case markPoint:
		diamond(x, y, 18, color)
	case halt:
		for i := range 8 {
			a := (float64(i) + .5) * math.Pi / 4
			p, q := sim.Forward(a).Mul(18), sim.Forward(a+math.Pi/4).Mul(18)
			line(x+p.X, y+p.Z, x+q.X, y+q.Z, 3.5, color)
		}
		rect(x-9, y-3, 18, 6, color)
	case follow:
		for _, dy := range []float64{-3, 10} {
			line(x-16, y+dy+5, x+1, y+dy-6, 5, color)
			line(x+16, y+dy+5, x-1, y+dy-6, 5, color)
		}
	}
}
