package main

import (
	"math"
	"trackattack/src/sim"
)

func (m *mesh) wheel(x, y, z, r, depth float64, col int) {
	at := func(j int, side float64) point {
		a := math.Pi * float64(j) / 6
		return p(x+side*depth/2, y+math.Cos(a)*r, z+math.Sin(a)*r)
	}
	for j := range 12 {
		m.quad(at(j, -1), at(j+1, -1), at(j+1, 1), at(j, 1), col)
		m.tri(p(x+depth/2, y, z), at(j, 1), at(j+1, 1), col)
		m.tri(p(x-depth/2, y, z), at(j+1, -1), at(j, -1), col)
	}
}

// Type selects the simulation rules. Role selects the actual bodywork.
type vehicleID struct {
	kind sim.Vehicle
	role string
}

func modelID(u *sim.Unit) vehicleID {
	return vehicleID{u.Type, u.Role}
}

type vehicleMesh struct {
	hull, turret mesh
	muzzle       point
	antenna      aerialMount
}

func (id vehicleID) build(onboard bool) (v vehicleMesh) {
	switch id.kind {
	case sim.Pillbox:
		v.emplacement(id.role)
	case sim.Jeep:
		if id.role == "GOLIATH" {
			v.hull = goliathHull()
			break
		}
		v.hull, v.turret = jeep()
		v.aerial(&v.hull, -.84, 1.31, 1.68, 2.04)
		v.muzzle = p(0, jeepGunY, jeepGunZ-lightReach)
	case sim.Truck:
		v.truck()
	case sim.HalfTrack:
		v.carrier(id.role, onboard)
	case sim.Stuart:
		if id.role == "M8" {
			v.scott(onboard)
		} else if id.role == "M24" {
			v.chaffee(onboard)
		} else if id.role == "AC" {
			v.scoutCar(onboard)
		} else {
			v.stuart(onboard)
		}
	case sim.Sherman:
		switch id.role {
		case "CHURCHILL", "CROC", "AVRE":
			v.churchill(id.role, onboard)
		case "CROMWELL":
			v.cromwell(onboard)
		case "M10", "M36", "M18", "ACHILLES":
			v.destroyer(id.role == "ACHILLES", onboard)
			v.aerial(&v.turret, -.76, 2.71, 1.38, 1.66)
		default:
			v.sherman(id.role, onboard)
		}
	case sim.PanzerII:
		switch id.role {
		case "DECOY":
			v.hull, v.turret = jeep()
		case "FRTANK":
			v.hotchkiss(false)
		case "HT":
			v.halfTrack()
		default:
			v.panzerII()
		}
	case sim.PanzerIV:
		switch id.role {
		case "HETZER", "BRUMMBAR", "WIRBELWIND", "GRILLE", "HUMMEL", "WESPE":
			v.winterAxis(id.role)
		case "STUG":
			v.stug()
		case "BECKER":
			v.hotchkiss(true)
		default:
			v.panzerIV(id.role == "JPZ4")
		}
	case sim.Tiger:
		switch id.role {
		case "ERSATZ":
			v.destroyer(false, onboard)
		case "PANTHER", "JPANTHER", "TIGER2":
			v.pantherFamily(id.role)
		default:
			v.tiger()
		}
	}
	return v
}

// A casemate and its barrel belong to the same mesh. When aiming, the
// complete vehicle turns in place. Unarmed trucks follow their road heading.
func (v vehicleMesh) fixedGun() bool {
	return len(v.turret.xyz) == 0 && v.muzzle.z != 0
}

func (m *mesh) scaleBy(f float64) {
	for i := range m.xyz {
		m.xyz[i] *= float32(f)
	}
	for i := range m.contacts {
		m.contacts[i] = m.contacts[i].Mul(f)
	}
	for i := range m.parts {
		part := &m.parts[i]
		part.pivot = p(part.pivot.x*f, part.pivot.y*f, part.pivot.z*f)
		part.radius *= f
		part.start *= f
		part.end *= f
	}
}

// The hatch follows the simulation's local camera pivot. British tanks
// carry their pintle gun stowed until the player takes the mount.
func (m *mesh) commander(y, r float64, c int, onboard bool) {
	m.origin = p(sim.HatchX, 0, sim.HatchZ)
	m.frustum(0, y, 0, r, r*.97, .12, 16, shade(c, .65))
	m.frustum(0, y+.12, 0, r*1.04, r*1.04, .07, 16, c)
	if onboard {
		m.frustum(0, y+.19, 0, r*.8, r*.8, .012, 16, slot)
		for i := range 12 {
			a := float64(i) * math.Pi / 6
			m.frustum(.91*r*math.Cos(a), y+.19, .91*r*math.Sin(a), .024, .024, .022, 6, 0x9b9973)
		}
	} else {
		m.box(0, y+.19, -r*.68, .21, .091, .11, iron)
	}
	m.origin = point{}
}

func (m *mesh) pintle(y float64, c int) {
	m.origin = p(sim.HatchX, 0, sim.HatchZ)
	m.frustum(0, y, 0, .115, .084, .085, 10, iron)
	m.frustum(0, y+.08, 0, .05, .05, sim.MountHeight-.16-y, 10, iron)
	m.box(0, sim.MountHeight-.09, -.19, .19, .17, .72, 0x30332b)
	m.box(-.15, sim.MountHeight-.13, -.23, .15, .19, .3, shade(c, .8))
	support := m.drilledSleeve(supportM2, 0, sim.MountHeight, -.55, .05, 4, 0x383c37)
	m.tube(0, sim.MountHeight, -.55-support, .79-support, .036, .032, 0x353934)
	m.origin = point{}
}

func jeep() (b, g mesh) {
	c := 0x667044
	b.box(0, .42, 0, 1.88, .5, 3.8, c)
	b.box(0, .94, -1.23, 1.76, .36, 1.22, c)
	for _, s := range []float64{-1, 1} {
		for _, z := range []float64{-1.23, 1.25} {
			b.tire(s*.94, z, .47, .39, .24, .42, 0x59613e)
		}
		b.box(s*.82, 1.25, -.63, .085, .8, .07, c)
		b.box(s*.84, .93, 1.1, .09, .39, 1.42, c)
		b.box(s*.47, .88, .4, .68, .65, .15, 0x45442e)
		b.box(s*.69, .92, -1.93, .26, .26, .12, 0xffeca7)
	}
	for i := range 7 {
		b.box(float64(i)*.14-.42, .62, -1.93, .07, .5, .1, 0x262b1e)
	}
	b.box(0, 1.26, -.63, .042, .75, .07, c)
	b.box(0, .41, -2, 2.1, .16, .15, iron)
	b.box(0, .9, -.55, 1.6, .47, .12, shade(c, .78))
	b.star(.89, 1.12, -1.23, .16, 0)
	b.box(0, 2, -.63, 1.72, .085, .08, c)
	b.box(0, .91, 1.85, 1.82, .5, .1, c)
	b.stowage()
	g.jeepGun()
	return
}

// Rear stowage, including the spare wheel mounted across the back panel.
func (m *mesh) stowage() {
	for j := range 16 {
		at := func(i int, r, z float64) point {
			a := float64(i) * math.Pi / 8
			return p(.32+r*math.Cos(a), 1.31+r*math.Sin(a), z)
		}
		m.quad(at(j, .46, 1.91), at(j+1, .46, 1.91), at(j+1, .46, 2.14), at(j, .46, 2.14), 0x24261f)
		m.quad(at(j, .46, 2.14), at(j+1, .46, 2.14), at(j+1, .26, 2.14), at(j, .26, 2.14), 0x30332e)
		m.tri(at(j, 0, 2.15), at(j, .26, 2.15), at(j+1, .26, 2.15), 0x60643e)
	}
	m.box(.32, 1.225, 2.17, .17, .17, .07, 0x414637)
	m.box(-.51, .92, 1.98, .49, .68, .26, 0x4a5234)
	m.box(-.51, 1.61, 1.98, .27, .075, .14, 0x383c2c)
	m.box(-.51, 1.27, 1.99, .53, .08, .28, 0x736344)
	m.box(0, .52, 1.9, 1.94, .13, .22, 0x363a2e)
	for _, s := range []float64{-1, 1} {
		m.box(.76*s, .72, 1.91, .15, .1, .07, 0x893823)
	}
}

func (v *vehicleMesh) truck() {
	m := &v.hull
	const c = 0x81785a
	m.box(0, .49, 0, 1.38, .35, 5.73, iron)
	m.box(0, .84, -1.35, 2.14, .72, 1.61, c)
	m.taper(0, 1.55, -1.35, 2.12, .87, 1.6, 1.96, 1.34, .08, c)
	m.box(0, 2.39, -1.27, 2.14, .13, 1.54, shade(c, .8))
	m.taper(0, .84, -2.61, 1.46, .83, 1.13, 1.3, 1.12, 0, c)
	m.box(0, .85, -3.18, 1.2, .72, .045, slot)
	for j := -4; j <= 4; j++ {
		m.box(float64(j)*.12, .89, -3.21, .046, .64, .04, c)
	}
	m.box(0, .54, -3.21, 2.26, .19, .18, iron)
	for _, s := range sides {
		m.taper(s*.48, 1.75, -2.14, .88, .52, .06, .85, .06, .12, 0x293737)
		m.box(s*1.024, 1.76, -1.45, .09, .49, .95, 0x293737)
		m.box(s*.97, 1.09, -2.5, .51, .15, 1.39, c)
		m.tube(s*.9, 1.33, -2.95, .19, .14, .12, paint)
		for _, z := range []float64{-2.46, 1.93} {
			m.tire(s*.94, z, .56, .45, .32, .49, shade(c, .68))
		}
	}
	m.box(0, .82, 1.38, 1.8, .35, 3.8, shade(c, .67))
	m.box(0, 1.16, 1.38, 2.31, .59, 3.8, c)
	m.taper(0, 1.75, 1.38, 2.29, .94, 3.76, 2.18, 3.76, 0, 0x958565)
	m.taper(0, 2.69, 1.38, 2.18, .27, 3.76, 1.55, 3.76, 0, 0x958565)
	for i := range 5 {
		z := -.45 + float64(i)*.91
		m.taper(0, 1.73, z, 2.32, .97, .055, 2.21, .055, 0, c)
		m.taper(0, 2.7, z, 2.21, .27, .055, 1.58, .055, 0, c)
	}
	for _, side := range sides {
		m.box(side*.91, .84, 3.19, .21, .14, .24, 0x983f2e)
		m.box(side*1.05, 1.14, -1.23, .094, .062, .27, iron)
		m.box(side*1.1, .59, -1.02, .37, .09, .97, shade(c, .66))
	}
	m.box(0, 1.76, 3.27, 1.84, .93, .04, 0x393a2d)
}
