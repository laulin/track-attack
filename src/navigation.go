package main

import (
	"cmp"
	"math"
	"slices"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const waypointColor = 0x56e2dc

// The map watch shows local time. Elapsed time still drives mission timers.
func watch(x, y, r, hour float64) {
	dot(x+2, y+3, r+4, 0x151713)
	rect(x+r-2, y-5, 10, 10, 0x927547)
	for i := range 4 {
		rect(x+r+float64(i*2), y-4, 1, 8, 0xc4ad79)
	}
	dot(x, y, r+3, 0x63533a)
	dot(x-1, y-1, r+2, 0xd3bc8a)
	dot(x, y, r, 0x3e4037)
	dot(x, y, r-2, 0x181e1c)
	ring(x, y, r-4, 1, 0x726952)
	for i := range 60 {
		a := float64(i) * math.Pi / 30
		dx, dy := math.Sin(a), -math.Cos(a)
		length, thick, c := 2., 1., 0x968c73
		if i%5 == 0 {
			length, thick, c = 5, 2, ivory
		}
		line(x+dx*(r-5), y+dy*(r-5), x+dx*(r-5-length), y+dy*(r-5-length), thick, c)
		if i%15 == 0 {
			mid(x+dx*(r-16), y+dy*(r-16)-6, 12, ivory, fmtf("%d", (i/5+11)%12+1))
		}
	}
	for i, angle := range []float64{hour * math.Pi / 6, hour * 2 * math.Pi} {
		dx, dy := math.Sin(angle), -math.Cos(angle)
		length := r * []float64{.47, .74}[i]
		t := 4. - float64(i)
		line(x-4*dx, y-4*dy, x+dx*length, y+dy*length, t+2, 0x121210)
		line(x-4*dx, y-4*dy, x+dx*length, y+dy*length, t, []int{gold, ivory}[i])
	}
	dot(x, y, 3.3, 0x9b4832)
	dot(x, y, 1.4, gold)
}

func localTime(w *sim.World) string {
	m := int(w.Hour()*60+1e-8) % 1440
	return fmtf("%02d:%02d", m/60, m%60)
}

func distanceLabel(v sim.Vec) string {
	if v.Len() >= 1000 {
		return fmtf("%.1f km", v.Len()/1000)
	}
	return fmtf("%.0f m", v.Len())
}

func (g *game) markAt(x, y float64) bool {
	c := g.mapView()
	if !c.contains(x, y) {
		return false
	}
	return g.setWaypoint(c.point(x, y))
}

func (g *game) setWaypoint(v sim.Vec) bool {
	if !g.w.OnMap(v) {
		return false
	}
	g.updateWaypoint(&v)
	return true
}

func (g *game) updateWaypoint(pos *sim.Vec) {
	g.w.Waypoint = pos
	if g.guest != nil {
		g.guest.SetWaypoint(pos)
	}
}

// Navigation never issues movement or artillery orders.
func (g *game) navigationKeys(k bindings) bool {
	if rl.IsKeyPressed(k[clearMarker]) {
		g.updateWaypoint(nil)
	}
	click := rl.IsKeyDown(k[markerClick]) && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	if click || rl.IsKeyPressed(k[mapMarker]) {
		g.markAt(mouse())
		return true
	}
	return false
}

func diamond(x, y, r float64, color int) {
	for i, c := range []int{ink, color} {
		for _, d := range []float64{-1, 1} {
			for _, s := range []float64{-1, 1} {
				line(x, y+d*r, x+s*r, y, []float64{5, 2.4}[i], c)
			}
		}
	}
	dot(x, y, 2, ink)
}

type waypoint struct {
	pos   *sim.Vec
	color int
	name  string
}

// The first entry always belongs to the viewer. Use the local value even
// when a snapshot still contains the previous position or a deleted marker.
type waypoints [sim.MaxPlayers]waypoint

func (g *game) waypoints() (points waypoints) {
	if !g.online() {
		points[0] = waypoint{pos: g.w.Waypoint, color: waypointColor}
		return points
	}
	for i, player := range g.players() {
		points[i] = waypoint{player.Waypoint, playerColors[i], player.Name}
	}
	if g.guest != nil {
		i := g.guest.Slot
		points[0], points[i] = points[i], points[0]
	}
	points[0].pos = g.w.Waypoint
	return points
}

func (g *game) drawWaypoints() {
	c := g.chart
	points := g.waypoints()
	mx, my := mouse()
	var hovered []waypoint
	for i, point := range points {
		if point.pos == nil {
			continue
		}
		x, y := c.project(*point.pos)
		// Nested outlines keep colors visible when players mark the same spot.
		r := 13.
		for _, other := range points[:i] {
			if other.pos != nil {
				ox, oy := c.project(*other.pos)
				if math.Hypot(ox-x, oy-y) < 6 {
					r += 8
				}
			}
		}
		diamond(x, y, r, point.color)
		if point.name != "" && math.Hypot(mx-x, my-y) <= r+3 {
			hovered = append(hovered, point)
		}
	}
	if len(hovered) == 0 || !c.contains(mx, my) {
		return
	}
	var labels [sim.MaxPlayers]string
	width := 0.
	for i, point := range hovered {
		labels[i] = point.name + "   " + distanceLabel(point.pos.Sub(g.w.Player().Pos))
		width = max(width, float64(rl.MeasureTextEx(title, labels[i], 16, 0).X)+16)
	}
	h := 24 * float64(len(hovered))
	x, y := mx+20, my-h/2
	if x+width > c.x+c.width {
		x = mx - width - 20
	}
	y = max(c.y, min(y, c.y+c.height-h))
	panel(x, y, width, h, ink, 235)
	for i, point := range hovered {
		txt(x+8, y+3+float64(i*24), 16, point.color, labels[i])
	}
}

func waypointOffset(delta sim.Vec, look float64) float64 {
	if delta.Len() < 1 {
		return 0
	}
	return sim.Delta(delta.Heading(), look) * 180 / math.Pi * compassScale
}

func (points waypoints) bearings(from sim.Vec, look float64) []compassOrder {
	var bearings []compassOrder
	for i, point := range points {
		if point.pos != nil {
			bearings = append(bearings, compassOrder{
				offset: waypointOffset(point.pos.Sub(from), look),
				color:  point.color, priority: i == 0,
			})
		}
	}
	placeCompassOrders(bearings)
	return bearings
}

func (points waypoints) drawBearings(from sim.Vec, look float64, orders []compassOrder) {
	for _, b := range points.bearings(from, look) {
		if math.Abs(b.offset) > 205 {
			side := math.Copysign(1, b.offset)
			for _, d := range []float64{-6, 6} {
				line(b.x-8*side, 46+d, b.x, 46, 3, b.color)
			}
		} else {
			if math.Abs(640+b.offset-b.x) > 2 {
				line(640+b.offset, 57, b.x, 46, 1.5, b.color)
			}
			diamond(b.x, 46, 8, b.color)
		}
		// Keep the distance readout for the local destination.
		if b.priority {
			x := waypointLabelX(b.x, orders)
			panel(x-37, 74, 74, 22, ink, 222)
			label(mono, x, 76, 15, b.color, distanceLabel(points[0].pos.Sub(from)), true)
		}
	}
}

func weatherLabel(w *sim.World) string {
	a := w.Weather()
	switch {
	case a.Blizzard >= .5:
		return "BLIZZARD"
	case a.Snow > 0:
		return tr("SNOW")
	case a.Clearing == 1 && !w.Night():
		return tr("CLEAR")
	case a.Rain > .05:
		return tr("RAIN")
	case w.Visibility() <= 150:
		return tr("MIST")
	case w.Hour() >= 4.5 && w.Hour() < 7:
		return tr("DAWN")
	case w.Hour() >= 21 && w.Hour() < 23.5:
		return tr("DUSK")
	case w.Night():
		return tr("NIGHT")
	}
	return tr("DAY")
}

func objectiveIcon(x, y float64, col int) {
	if col == gold {
		dot(x, y, 10, ink)
		dot(x, y, 6, gold)
		return
	}
	ring(x, y, 9, 3, col)
	dot(x, y, 3, col)
}

func objectiveColor(b *sim.Battle, i int) int {
	if b.Done[i] {
		return rangeInk
	}
	if !b.Required(i) || b.Plan != nil && !b.Available(i) {
		return sepia
	}
	return carmin
}

// Seen and Last are shared by all crews. The reticle can also identify
// a target outside automatic spotting range, only while it is in sight.
func compassContact(u, sighted *sim.Unit, tick int) (sim.Vec, bool) {
	// Pillbox roles include guns and infantry positions as well as concrete works.
	casemate := u.Fortification() || u.Type == sim.Pillbox && u.Role == ""
	if !u.Enemy || (!u.IsTank() && !casemate) || u.HP <= 0 || u.Escaped || u.Arrival > tick || u.Landing {
		return sim.Vec{}, false
	}
	if u == sighted {
		return u.Pos, true
	}
	return u.Last, u.Seen
}

// Anchor each group on a real bearing, giving priority to the contact
// closest to the sight. Dense batteries can otherwise cover the whole arc.
func groupContacts(offsets []float64, draw func(float64, int)) {
	slices.SortFunc(offsets, func(a, b float64) int {
		return cmp.Or(cmp.Compare(math.Abs(a), math.Abs(b)), cmp.Compare(a, b))
	})
	for len(offsets) > 0 {
		x := offsets[0]
		rest := offsets[:0]
		for _, other := range offsets[1:] {
			if math.Abs(x-other) >= 21 {
				rest = append(rest, other)
			}
		}
		draw(x, len(offsets)-len(rest))
		offsets = rest
	}
}

func contactIndex(x float64, n int) {
	if n > 1 {
		rect(x-10, 1, 20, 13, 0x191510)
		rl.DrawTriangle(xy(x-10, 13), xy(x, 24), xy(x+10, 13), rgb(0x191510))
		rl.DrawTriangle(xy(x-7, 13), xy(x, 21), xy(x+7, 13), rgb(0xff4638))
		label(mono, x, 0, 14, ivory, fmtf("%d", n), true)
		return
	}
	rl.DrawTriangle(xy(x-10, 2), xy(x, 22), xy(x+10, 2), rgb(0x191510))
	rl.DrawTriangle(xy(x-7, 4), xy(x, 18), xy(x+7, 4), rgb(0xff4638))
}

func drawCompass(w *sim.World, o optics, look float64, from sim.Vec, sighted sim.Contact, points waypoints) {
	azimuth(look, w.Player().Yaw)
	if o.view == sim.Main && !w.Player().HasDriver() {
		o.tankCompass(w.Player(), look)
	}
	var outside [2]int
	offsets := make([]float64, 0, 32)
	mark := func(pos sim.Vec) {
		offset := waypointOffset(pos.Sub(from), look)
		switch {
		case offset < -205:
			outside[0]++
		case offset > 205:
			outside[1]++
		default:
			offsets = append(offsets, offset)
		}
	}
	for _, u := range w.Units {
		if pos, ok := compassContact(u, sighted.Unit, w.Tick); ok {
			mark(pos)
		}
	}
	for pos := range w.SpottedBunkers(sighted.Bunker) {
		mark(pos)
	}
	groupContacts(offsets, func(offset float64, n int) { contactIndex(640+offset, n) })
	// Contacts outside the graduated arc share an edge indicator. Never
	// suggest an exact bearing for a contact behind the observer.
	for i, n := range outside {
		if n == 0 {
			continue
		}
		side := float64(2*i - 1)
		x := 640 + side*231
		contactIndex(x, n)
	}
	orders := compassOrders(w, look, from)
	drawCompassOrders(orders)
	points.drawBearings(w.Player().Pos, look, orders)
}

func (c chartView) contains(x, y float64) bool {
	return x >= c.x && x <= c.x+c.width && y >= c.y && y <= c.y+c.height
}

func (c *chartView) pan(delta sim.Vec) {
	c.center = c.center.Sub(delta.Mul(c.size / c.width))
}

func (c *chartView) normandy() {
	c.center = sim.V(sim.Width/2, sim.Depth/2)
	c.size = 44000
}

func (g *game) navigateChart(k bindings) {
	c := &g.chart
	mx, my := mouse()
	if rl.IsKeyPressed(k[mapCenter]) {
		c.focus(g.w)
	}
	if rl.IsKeyPressed(k[mapFull]) {
		c.normandy()
		if g.w.Winter() {
			lo, hi := g.w.Atlas().Bounds()
			c.center = lo.Add(hi).Mul(.5)
			c.size = max(29000, 27000*c.width/c.height)
		}
		if g.w.Atlas().Generated {
			c.size = 5700
		}
	}
	if d := rl.GetMouseWheelMove(); d != 0 && c.contains(mx, my) {
		before := c.point(mx, my)
		lo, hi := 240., 45000.
		if g.w.Atlas().Generated {
			hi = 6000
		}
		c.size = min(hi, max(lo, c.size*math.Pow(.7, float64(d))))
		c.center = c.center.Add(before.Sub(c.point(mx, my)))
	}
	if c.contains(mx, my) && rl.IsMouseButtonDown(rl.MouseButtonMiddle) {
		d := rl.GetMouseDelta()
		c.pan(sim.V(float64(d.X), float64(d.Y)).Mul(1 / float64(scale)))
	}
	if g.w.Atlas().Generated || g.w.Winter() {
		lo, hi := g.w.Atlas().Bounds()
		c.center.X = min(hi.X, max(lo.X, c.center.X))
		c.center.Z = min(hi.Z, max(lo.Z, c.center.Z))
	}
}
