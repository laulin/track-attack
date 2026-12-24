package main

import "math"

const (
	m3Olive = 0x69734b
	m3Trim  = 0x50583a
)

// M3 recovery conversion. The front axle is under a narrow engine hood.
// A straight frame carries the cab steps and the full-width open bed.
func (m *mesh) m3Chassis(driver bool) {
	for _, s := range sides {
		m.box(s*.48, .55, .05, .17, .32, 5.63, iron)
	}
	m.box(0, .65, -1.76, 1.08, .56, 1.79, m3Trim)
	m.rod(p(-.99, .53, -1.94), p(.99, .53, -1.94), .108, .108, 10, iron)
	m.box(0, .72, -.49, 1.96, .21, 1.57, m3Trim)
	m.box(0, .84, 1.46, 1.23, .38, 2.9, iron)
	m.m3Tracks()
	m.m3Hood()
	m.m3Cab(driver)
	m.m3Bed()
}

func (m *mesh) m3Hood() {
	// The hood widens and rises towards the windshield. Match the top
	// of the sloped radiator shutters to the leading edge of the hood.
	const nose, cowl = -2.57, -1.08
	height := func(z float64) float64 { return 1.54 + .225*(z-nose)/(cowl-nose) }
	a, b := p(-.655, 1.54, nose), p(.655, 1.54, nose)
	c, d := p(.87, height(cowl), cowl), p(-.87, height(cowl), cowl)
	m.quad(a, d, c, b, m3Olive)
	m.quad(a, b, p(.655, .76, -2.81), p(-.655, .76, -2.81), m3Trim)
	m.quad(a, p(-.655, .76, -2.81), p(-.87, .76, cowl), d, m3Olive)
	m.quad(b, c, p(.87, .76, cowl), p(.655, .76, -2.81), m3Olive)
	m.quad(c, d, p(-.87, .76, cowl), p(.87, .76, cowl), m3Trim)
	onHood := func(x, z float64) point { return p(x, height(z)+.008, z) }
	for j := range 10 {
		tip := func(i int) point {
			r := .45
			if i%2 != 0 {
				r = .19
			}
			sn, cs := math.Sincos(float64(i) * math.Pi / 5)
			return onHood(sn*r, -1.86-cs*r)
		}
		m.tri(onHood(0, -1.86), tip(j+1), tip(j), paint)
	}
	for j := range 4 {
		y := .84 + .155*float64(j)
		z := -2.82 + .048*float64(j)
		m.box(0, y, z, 1.115, .155, .072, slot)
		m.taper(0, y+.052, z-.043, 1.12, .085, .097, 1.12, .089, .036, 0x7d855d)
	}
	for j := range 8 {
		m.tube(-.56+float64(j)*.16, 1.499, -2.58, .025, .014, .014, m3Trim)
	}
	m.box(0, .62, -2.82, 2.13, .185, .185, iron)
	m.wheel(0, .532, -3.105, .195, 1.36, m3Trim)
	m.wheel(0, .532, -3.105, .059, 1.53, iron)
	for _, s := range sides {
		m.rod(p(s*.656, 1.545, nose), p(s*.87, 1.769, cowl), .016, .016, 5, m3Trim)
		m.rod(p(s*.703, .532, -3.105), p(s*.703, .76, -2.775), .09, .072, 7, m3Olive)
		m.rod(p(s*.64, 1.285, -2.43), p(s*.83, 1.31, -2.43), .033, .033, 6, iron)
		m.tube(s*.83, 1.322, -2.34, .192, .086, .128, iron)
		m.tube(s*.83, 1.322, -2.532, .021, .096, .096, 0xffefbd)
		// Headlight guard.
		guard := func(i int) point {
			sn, cs := math.Sincos(float64(i) * math.Pi / 8)
			return p(s*.83+.146*cs, 1.322+.146*sn, -2.547)
		}
		for j := -3; j < 11; j++ {
			m.rod(guard(j), guard(j+1), .013, .013, 5, m3Olive)
		}
		m.m3FrontWheel(s)
	}
}

// Pressed mudguard, curving over the tire and down to the running board.
func (m *mesh) m3FrontWheel(s float64) {
	const z = -1.94
	m.roadWheel(s*1.072, .53, z, .505, .315, 0x383c37)
	m.wheel(s*1.08, .53, z, .29, .046, m3Olive)
	m.wheel(s*1.086, .53, z, .243, .048, m3Trim)
	m.wheel(s*1.089, .53, z, .188, .089, m3Olive)
	m.wheel(s*1.118, .53, z, .084, .108, m3Trim)
	for i := range 24 {
		sn, cs := math.Sincos(float64(i) * math.Pi / 12)
		m.box(s*.915, .53+.495*cs-.034, z+.495*sn, .327, .068, .068, 0x34362f)
		if i%3 == 0 {
			m.wheel(s*1.134, .53+.13*cs, z+.13*sn, .021, .034, iron)
		}
	}
	// A continuous strip with a folded outer lip.
	profile := [][2]float64{{-2.67, 1.025}, {-2.48, 1.127}, {-2.24, 1.18}, {-1.95, 1.194}, {-1.69, 1.167}, {-1.48, 1.068}, {-1.32, .884}, {-1.195, .634}, {-1.07, .597}, {-.265, .597}}
	for i := 1; i < len(profile); i++ {
		strip := func(k int, x, dy float64) point { return p(x, profile[k][1]+dy, profile[k][0]) }
		l, r := min(.65*s, 1.146*s), max(.65*s, 1.146*s)
		a, b, c, d := strip(i-1, l, 0), strip(i, l, 0), strip(i, r, 0), strip(i-1, r, 0)
		m.quad(a, b, c, d, m3Olive)
		m.quad(d, c, b, a, m3Trim)
		x := s * 1.146
		left, right := i-1, i
		if s > 0 {
			left, right = right, left
		}
		m.quad(strip(left, x, 0), strip(left, x, -.046), strip(right, x, -.046), strip(right, x, 0), m3Trim)
	}
}

func (m *mesh) m3Cab(driver bool) {
	// Open split windshield with the raised armored shutter as a visor.
	m.box(0, .87, -1.078, 2.028, .899, .085, m3Olive)
	m.box(0, 1.744, -1.08, 2.09, .047, .13, m3Trim)
	m.box(0, 2.255, -.929, 2.121, .064, .114, m3Olive)
	m.taper(0, 2.254, -1.216, 2.16, .077, .535, 2.16, .535, .021, m3Olive)
	for _, x := range []float64{-1.009, 0, 1.009} {
		m.taper(x, 1.765, -1.088, .055, .5, .081, .055, .081, .151, m3Trim)
	}
	for _, s := range sides {
		m.box(s*.487, 2.253, -1.429, .389, .087, .134, m3Trim)
		m.box(s*.487, 2.287, -1.501, .31, .027, .02, slot)
		m.box(s*1.009, 2.258, -.42, .065, .061, 1.075, m3Trim)
		m.box(s*1.009, 1.7, .094, .069, .616, .081, m3Olive)
		// Low doors, hinges, handles and a strapped jerry can.
		m.box(s*.984, .714, -.504, .088, 1.048, 1.174, m3Olive)
		m.box(s*1.032, 1.727, -.485, .026, .043, 1.12, m3Trim)
		m.box(s*1.037, 1.511, -.215, .043, .115, .214, m3Trim)
		m.box(s*1.062, 1.562, -.215, .047, .032, .18, iron)
		for _, h := range []float64{.88, 1.43} {
			m.box(s*1.044, h, -1.018, .041, .09, .19, iron)
		}
		m.box(s*1.092, 1.27, -.809, .166, .423, .361, 0x65683e)
		m.box(s*1.092, 1.692, -.81, .071, .051, .23, m3Trim)
		m.box(s*1.098, 1.267, -.81, .176, .436, .06, iron)
		// Tool brackets and shovel just above the running board.
		m.box(s*.95, .596, -.658, .089, .155, .814, m3Trim)
		m.rod(p(s*1.083, .836, -.92), p(s*1.083, .836, -.415), .031, .031, 7, 0xa06c44)
		for _, h := range []float64{.777, .895} {
			m.rod(p(s*1.083, .836, -.415), p(s*1.083, h, -.31), .015, .015, 5, iron)
		}
		m.box(s*1.083, .761, -.31, .035, .15, .035, iron)
		m.box(s*1.085, .737, -.935, .043, .206, .268, iron)
		for _, z := range []float64{-.746, -.49} {
			m.box(s*1.09, .763, z, .078, .152, .04, m3Trim)
		}
		m.box(s*.48, .94, -.344, .687, .31, .57, 0x514b31)
		m.box(s*.48, 1.24, -.086, .679, .554, .107, 0x625e42)
	}
	m.rod(p(-.46, 1.22, -1.063), p(-.46, 1.716, -.705), .043, .034, 8, iron)
	if driver {
		return // The animated wheel is drawn separately.
	}
	wheel := func(i int) point {
		sn, cs := math.Sincos(float64(i) * math.Pi / 8)
		return p(-.46+.226*cs, 1.716+.18*sn, -.705-.159*sn)
	}
	for i := range 16 {
		m.rod(wheel(i), wheel(i+1), .019, .019, 6, rubber)
		if i%4 == 0 {
			m.rod(wheel(i), p(-.46, 1.716, -.705), .013, .013, 5, iron)
		}
	}
}

func (m *mesh) m3Bed() {
	m.box(0, 1.104, 1.487, 2.092, .136, 2.91, m3Trim)
	m.box(0, 1.239, .111, 2.069, .559, .062, m3Trim)
	m.box(0, 1.23, 2.926, 2.086, .85, .08, m3Olive)
	m.box(0, 1.137, 2.991, 2.18, .108, .198, iron)
	for _, s := range sides {
		m.box(s*1.011, 1.21, 1.49, .082, 1.047, 2.935, m3Olive)
		m.box(s*1.058, 1.207, 1.49, .048, .118, 2.956, m3Trim)
		m.box(s*1.018, 2.248, 1.49, .09, .031, 2.95, m3Trim)
		for j := range 11 {
			z := .182 + float64(j)*.265
			m.box(s*1.064, 2.109, z, .031, .034, .079, m3Trim)
			m.box(s*1.06, 2.187, z, .022, .021, .022, iron)
		}
		m.box(s*.844, 1.338, 2.987, .17, .128, .088, 0xad442b)
		m.box(s*.454, 1.262, 2.982, .261, .084, .055, iron)
		m.box(s*.823, 1.25, 1.234, .276, .387, 1.684, 0x57513b)
	}
	m.star(1.06, 1.735, 1.62, .386, 0)
}

// A high drive sprocket and idler carry the top run. The two paired
// bogies sit below them with open space around the suspension arms.
func (m *mesh) m3Tracks() {
	const front, rear = .15, 2.54
	type arc struct{ z, y, r, start, end float64 }
	corners := []arc{
		{rear, .685, .392, 0, 2.34},
		{rear - .49, .286, .28, 2.34, math.Pi},
		{front + .49, .286, .28, math.Pi, 2*math.Pi - 2.34},
		{front, .685, .392, 2*math.Pi - 2.34, 2 * math.Pi},
	}
	type node struct{ y, z, dy, dz float64 }
	var path []node
	for _, c := range corners {
		n := int(math.Ceil((c.end - c.start) * 4))
		for i := 0; i <= n; i++ {
			sn, cs := math.Sincos(c.start + (c.end-c.start)*float64(i)/float64(n))
			path = append(path, node{c.y + c.r*cs, c.z + c.r*sn, cs, sn})
		}
	}
	for i, a := range path {
		b := path[(i+1)%len(path)]
		for _, s := range sides {
			l, r := s*.889-.164, s*.889+.164
			edge := func(v node, x, d float64) point { return p(x, v.y-v.dy*d, v.z-v.dz*d) }
			m.quad(edge(a, l, 0), edge(b, l, 0), edge(b, r, 0), edge(a, r, 0), rubber)
			m.quad(edge(a, r, .067), edge(b, r, .067), edge(b, l, .067), edge(a, l, .067), iron)
			m.quad(edge(a, l, .067), edge(b, l, .067), edge(b, l, 0), edge(a, l, 0), iron)
			m.quad(edge(a, r, 0), edge(b, r, 0), edge(b, r, .067), edge(a, r, .067), iron)
		}
	}
	for _, s := range sides {
		x := s * .886
		for i := range 18 {
			m.box(x, 1.071, front+float64(i)*(rear-front)/17, .356, .025, .048, iron)
		}
		for _, z := range []float64{front, rear} {
			m.wheel(x, .685, z, .326, .298, m3Trim)
			m.wheel(x, .685, z, .27, .309, slot)
			for i := range 8 {
				sn, cs := math.Sincos(float64(i) * math.Pi / 4)
				m.rod(p(s*1.04, .685, z), p(s*1.04, .685+.277*cs, z+.277*sn), .034, .024, 5, m3Olive)
			}
			m.wheel(x, .685, z, .122, .384, m3Olive)
			m.wheel(x, .685, z, .059, .412, iron)
		}
		m.roadWheel(s*1.013, .884, (front+rear)/2, .127, .238, m3Trim)
		for _, center := range []float64{front + .71, rear - .71} {
			m.box(x, .65, center, .269, .318, .261, m3Trim)
			for _, side := range sides {
				z := center + side*.22
				m.roadWheel(s*1.032, .286, z, .213, .296, m3Olive)
				m.rod(p(s*1.066, .286, z), p(s*1.066, .629, center), .048, .074, 6, m3Olive)
				m.wheel(s*1.063, .286, z, .074, .133, iron)
			}
			m.wheel(s*1.06, .632, center, .107, .174, m3Olive)
			m.rod(p(s*1.076, .65, center), p(s*1.076, .909, center), .078, .105, 7, iron)
			for j := range 4 {
				m.frustum(s*1.076, .692+float64(j)*.048, center, .096, .112, .031, 7, m3Trim)
			}
		}
	}
}
