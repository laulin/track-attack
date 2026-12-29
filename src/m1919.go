package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Browning M1919A4, drawn at 1.4 times its true size like the other mounted
// weapons. The bore runs along -Z from the front of the receiver.
const (
	jacketRadius = .0322
	lightSight   = .121 // sight line above the bore
	lightReach   = .738 // from the front of the receiver to the muzzle

	// The pedestal lifts the gun clear of the jeep's windshield.
	jeepGunY = 2.155
	jeepGunZ = -.1

	// Placement around the gunner's eye. The peep sight meets the same
	// sight line as the posts of the .50.
	lightBore   = mountSight - lightSight
	lightBreech = -.82

	webbing = 0x9a8e6b
)

func (m *mesh) browningReceiver(steel int) {
	dark := shade(steel, .7)
	m.box(0, -.058, .256, .088, .128, .513, steel)
	m.taper(0, .07, .235, .084, .008, .43, .076, .42, 0, dark)
	m.box(0, -.06, .018, .096, .136, .042, dark)
	m.box(0, .076, .18, .02, .018, .022, dark)
	for _, s := range sides {
		m.box(s*.046, -.056, .385, .007, .024, .25, dark)
		for i := range 5 {
			z := .285 + .05*float64(i)
			m.rod(p(s*.049, -.044, z), p(s*.052, -.044, z), .005, .004, 6, steel)
		}
		m.rod(p(s*.04, -.04, .024), p(s*.056, -.04, .024), .015, .015, 10, steel)
		// The belt passes through the feedway from left to right.
		m.box(s*.0445, .008, .1, .003, .044, .13, slot)
		m.box(s*.05, .052, .1, .016, .007, .135, dark)
	}
	// Retracting handle and its slot on the right.
	m.box(.0445, .03, .3, .003, .012, .17, slot)
	m.rod(p(.044, .036, .225), p(.092, .036, .225), .008, .011, 9, dark)
	m.rod(p(.044, -.012, .19), p(.049, -.012, .19), .011, .011, 10, dark)
}

func (m *mesh) browning30(facets, steel int) {
	m.browningReceiver(steel)
	dark := shade(steel, .7)
	m.taper(-.047, -.012, .425, .007, .09, .03, .007, .1, 0, dark)
	m.box(-.047, .06, .425, .007, .018, .1, dark)

	// Rear sight: a folding leaf with a peep hole on its slide.
	const leaf = .485
	m.box(0, .078, .4, .05, .01, .18, dark)
	m.box(0, .087, .43, .042, .01, .09, steel)
	m.rod(p(.02, .092, .47), p(.044, .092, .47), .01, .01, 10, dark)
	for _, s := range sides {
		m.box(s*.0205, .085, leaf, .005, .076, .006, dark)
		m.box(s*.0158, lightSight-.0035, leaf, .008, .007, .005, dark)
	}
	m.box(0, .159, leaf, .046, .005, .006, dark)
	const n = 20
	ring := func(i int, r, z float64) point {
		sn, cs := math.Sincos(float64(i) * 2 * math.Pi / n)
		return p(r*cs, lightSight+r*sn, leaf+z)
	}
	const hole, edge = .0095, .0135
	for i := range n {
		j := i + 1
		m.quad(ring(i, hole, .003), ring(i, edge, .003), ring(j, edge, .003), ring(j, hole, .003), dark)
		m.quad(ring(j, hole, -.003), ring(j, edge, -.003), ring(i, edge, -.003), ring(i, hole, -.003), dark)
		m.quad(ring(i, edge, .003), ring(i, edge, -.003), ring(j, edge, -.003), ring(j, edge, .003), dark)
		m.quad(ring(j, hole, .003), ring(j, hole, -.003), ring(i, hole, -.003), ring(i, hole, .003), shade(steel, .5))
	}
	// The front sight stands on the trunnion block, behind the jacket.
	m.box(0, .072, .012, .032, .014, .026, dark)
	m.taper(0, .086, .012, .012, lightSight-.086, .016, .005, .008, 0, dark)

	// Back plate, buffer tube, trigger and a single pistol grip.
	m.box(0, -.058, .518, .092, .132, .012, dark)
	m.tube(0, .018, .63, .11, .019, .019, steel)
	m.rod(p(0, .012, .585), p(0, -.045, .596), .019, .017, 9, 0x5a3b27)
	m.rod(p(0, -.045, .596), p(0, -.1, .625), .017, .02, 9, 0x5a3b27)
	m.rod(p(0, -.04, .522), p(0, -.062, .546), .005, .004, 6, dark)

	jacket := m.drilledSleeve(jacketM1919, 0, 0, 0, jacketRadius, facets, shade(steel, 1.08))
	m.tube(0, 0, -jacket, lightReach-jacket, .0275, .026, dark)
	m.tube(0, 0, -lightReach, .0005, .009, .009, 0x0c0e0c)
}

// Steel chest and tray on the left side of the gun. The cartridges lie
// across the narrow width of the chest, parallel to the bore.
func (m *mesh) lightFeed() {
	const (
		x, z          = -.302, .1
		w, h, d       = .39, .257, .136
		top           = -.045
		wall, c       = .006, 0x5c6643
		bottom, inner = top - h, .006
	)
	m.box(x, bottom, z, w, wall, d, c)
	for _, s := range sides {
		m.box(x+s*(w-wall)/2, bottom, z, wall, h, d, c)
		m.box(x, bottom, z+s*(d-wall)/2, w, h, wall, c)
		m.box(x+s*w/2, top-.02, z, .008, .012, d+.008, shade(c, 1.15))
		m.box(x, top-.02, z+s*d/2, w+.008, .012, .008, shade(c, 1.15))
	}
	// Folded belt inside, with the latch on the outer end.
	m.box(x, bottom, z, w-2*inner, h-.075, d-2*inner, shade(webbing, .62))
	m.box(x-w/2-.006, top-.075, z, .01, .055, .045, iron)
	m.box(x, bottom-.012, z, w+.02, .012, d+.022, iron)
	m.box(-.1, bottom-.012, z, .008, h-.05, .07, iron)
	m.box(-.075, -.1, z, .06, .01, .07, iron)
}

// Center of a cartridge at a given distance along the belt, relative to the
// bore. The belt leaves the receiver level and curves down into the chest.
func lightBelt(d float64) (x, y, roll float64) {
	const start, run, r = -.052, .07, .055
	s := .0215 * d
	if s < run {
		return start - s, .03, 0
	}
	roll = min(math.Pi/2, (s-run)/r)
	sn, cs := math.Sincos(roll)
	return start - run - r*sn, .03 - r*(1-cs) - max(0, s-run-r*math.Pi/2), roll
}

// Cartridges of the .30, with the loop of the woven belt that holds them.
func (m *mesh) lightCase() {
	m.tube(0, 0, .048, .004, .0088, .0088, 0xcca15a)
	m.tube(0, 0, .044, .077, .0084, .0078, 0xc69749)
	m.tube(0, 0, -.033, .009, .0078, .0056, 0xb8893b)
}

func (m *mesh) lightRound() {
	m.lightCase()
	m.tube(0, 0, -.042, .029, .0055, .001, 0xb16339)
	m.box(0, -.0105, .006, .0212, .021, .05, webbing)
}

func (m *mesh) jeepGun() {
	m.frustum(0, .95, -.07, .075, .05, .05, 10, iron)
	m.frustum(0, 1, -.07, .036, .036, .87, 12, 0x4b5338)
	m.frustum(0, 1.84, -.07, .047, .047, .07, 12, iron)
	m.rod(p(0, 1.5, -.04), p(0, 2.09, .33), .013, .013, 7, iron)
	for _, s := range sides {
		m.rod(p(s*.028, 1.89, -.07), p(s*.062, 2.0, -.075), .017, .015, 7, iron)
		m.rod(p(s*.062, 2.0, -.075), p(s*.062, 2.125, -.076), .015, .015, 7, iron)
	}
	m.origin = p(0, jeepGunY, jeepGunZ)
	m.browning30(4, gunMetal)
	m.lightFeed()
	for i := range 9 {
		x, y, _ := lightBelt(float64(i))
		m.origin = p(x, jeepGunY+y, jeepGunZ+.11)
		m.rod(p(0, 0, .048), p(0, 0, -.038), .0084, .0078, 7, 0xc69749)
		m.rod(p(0, 0, -.038), p(0, 0, -.071), .0056, .001, 6, 0xb16339)
		m.box(0, -.0105, .006, .0212, .021, .05, webbing)
	}
	m.origin = point{}
}

// The gunner's view of the weapon, and the two states of its cartridges.
func newLightGun() (body, round, brass rl.Model) {
	var gun, belted, spent mesh
	gun.origin = p(0, lightBore, lightBreech)
	gun.browning30(10, 0x474c48)
	gun.lightFeed()
	belted.lightRound()
	spent.lightCase()
	return gun.upload(), belted.upload(), spent.upload()
}
