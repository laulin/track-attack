package sim

import "math"

// Plate gives nominal thickness in millimetres and slope from vertical.
// Each vehicle uses one representative plate per zone, including the
// fighting compartment roof. An open compartment has a zero-mm roof.
type Plate struct{ MM, Slope int }

type Armour struct{ Front, Side, Rear, Roof Plate }

func plates(front, slope, side, rear, roof int) Armour {
	return Armour{Plate{front, slope}, Plate{side, 0}, Plate{rear, 0}, Plate{roof, 90}}
}

// These are gameplay profiles shared by combat and the encyclopedia.
// Roles override the chassis, which is also used for movement and AI.
var roleArmour = map[string]Armour{
	"M4A1":       plates(64, 47, 38, 38, 19),
	"M4A2":       plates(64, 47, 38, 38, 19),
	"M105":       plates(64, 47, 38, 38, 19),
	"JUMBO":      plates(102, 47, 76, 38, 19),
	"CHURCHILL":  plates(102, 0, 76, 51, 19),
	"AVRE":       plates(102, 0, 76, 51, 19),
	"CROC":       plates(152, 0, 95, 51, 19),
	"CROMWELL":   plates(76, 0, 32, 32, 14),
	"M10":        plates(38, 55, 19, 19, 0),
	"ACHILLES":   plates(38, 55, 19, 19, 0),
	"M18":        plates(13, 38, 13, 13, 0),
	"M36":        plates(38, 55, 19, 19, 0),
	"M8":         plates(29, 48, 25, 25, 0),
	"M24":        plates(25, 60, 25, 19, 13),
	"AC":         plates(19, 45, 10, 10, 0),
	"HT":         plates(14, 30, 8, 8, 0),
	"FRTANK":     plates(40, 20, 40, 32, 12),
	"DECOY":      {},
	"TIGER2":     {Plate{150, 50}, Plate{80, 25}, Plate{80, 30}, Plate{40, 90}},
	"PANTHER":    {Plate{80, 55}, Plate{40, 40}, Plate{40, 30}, Plate{16, 90}},
	"ERSATZ":     {Plate{80, 55}, Plate{40, 40}, Plate{40, 30}, Plate{16, 90}},
	"JPANTHER":   {Plate{80, 55}, Plate{50, 30}, Plate{40, 30}, Plate{25, 90}},
	"JPZ4":       plates(80, 50, 40, 20, 20),
	"STUG":       plates(80, 10, 30, 30, 11),
	"HETZER":     {Plate{60, 60}, Plate{20, 40}, Plate{8, 70}, Plate{8, 90}},
	"BRUMMBAR":   plates(100, 40, 50, 20, 20),
	"WIRBELWIND": plates(80, 10, 30, 20, 0),
	"BECKER":     plates(20, 20, 15, 15, 0),
	"WESPE":      plates(30, 10, 15, 15, 0),
	"HUMMEL":     plates(30, 15, 15, 15, 0),
	"GRILLE":     plates(25, 15, 15, 15, 0),
}

func (u *Unit) Armour() Armour {
	if a, ok := roleArmour[u.Role]; ok {
		return a
	}
	switch u.Type {
	case Sherman:
		return plates(51, 56, 38, 38, 19)
	case Stuart:
		return plates(51, 45, 28, 25, 13)
	case HalfTrack:
		return plates(13, 25, 6, 6, 0)
	case PanzerII:
		return plates(30, 10, 15, 15, 10)
	case PanzerIV:
		return plates(80, 10, 30, 20, 12)
	case Tiger:
		return Armour{Plate{100, 9}, Plate{80, 0}, Plate{80, 9}, Plate{25, 90}}
	}
	return Armour{}
}

// Facing uses the bearing to the shooter relative to the hull nose.
// Roof contact is determined by the projectile crossing the top surface.
func (a Armour) Facing(frontCos float64, roof bool) Plate {
	switch {
	case roof:
		return a.Roof
	case frontCos >= math.Sqrt2/2:
		return a.Front
	case frontCos <= -math.Sqrt2/2:
		return a.Rear
	}
	return a.Side
}

// Effective returns the path through the plate along the incoming ray.
// Elevation is in radians above the horizon, positive for descending fire.
func (a Armour) Effective(frontCos, elevation float64, roof bool) float64 {
	plate := a.Facing(frontCos, roof)
	horizontal := math.Abs(frontCos)
	if horizontal < math.Sqrt2/2 {
		horizontal = math.Sqrt(1 - horizontal*horizontal)
	}
	sin, cos := math.Sincos(float64(plate.Slope) * math.Pi / 180)
	incidence := horizontal*math.Cos(elevation)*cos + math.Sin(elevation)*sin
	return float64(plate.MM) / max(.001, incidence)
}

// Penetration is the AP rating against a vertical plate at normal incidence.
// The three 75 mm gun families share a display name.
func (g Weapon) Penetration() int {
	switch g {
	case Guns[Sherman]:
		return 90
	case pantherGun:
		return 145
	}
	switch g.Name {
	case "20 mm", "Quad 20 mm":
		return 35
	case "37 mm":
		return 55
	case "75 mm M6", "57 mm", "6-pounder":
		return 90
	case "75 mm", "75 mm PaK 39", "105 mm":
		return 110
	case "76 mm", "3-inch":
		return 130
	case "88 mm", "150 mm":
		return 155
	case "90 mm", "17-pdr", "Panzerfaust", "Panzerschreck", "Petard":
		return 185
	}
	return 0
}
