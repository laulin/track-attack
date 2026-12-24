package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

const (
	skin    = 0xc29372
	leather = 0x392c23
	boot    = 0x282622
)

// The mesh origin is the hip. The flared skirt hides the upper leg joints.
func (m *mesh) tunic(cloth, helmet int, weapon string) {
	seam := shade(cloth, .72)
	m.taper(0, -.094, 0, .47, .23, .342, .37, .275, 0, cloth)
	m.taper(0, .136, 0, .37, .38, .275, .48, .316, -.015, cloth)
	m.taper(0, .516, -.015, .48, .068, .316, .25, .24, 0, cloth)
	m.box(0, .094, 0, .423, .082, .324, leather)
	m.box(0, .102, -.17, .102, .065, .022, 0xaa9367)
	m.box(0, .115, -.183, .063, .041, .01, 0x645b48)
	m.box(0, .19, -.166, .021, .34, .024, seam)
	for i := range 4 {
		m.box(0, .215+float64(i)*.08, -.181, .018, .018, .009, 0xb7ae89)
	}
	for _, s := range sides {
		m.box(s*.126, .326, -.17, .144, .123, .039, shade(cloth, .9))
		m.taper(s*.126, .421, -.19, .119, .046, .026, .153, .032, 0, shade(cloth, 1.12))
		m.box(s*.126, .423, -.208, .015, .016, .009, 0xc0ad7b)
		m.taper(s*.13, .5, -.172, .028, .096, .034, .137, .063, .041, seam)
		for j := range 2 {
			x := s * (.099 + float64(j)*.079)
			m.box(x, .042, -.193, .073, .129, .071, leather)
			m.box(x, .126, -.199, .076, .035, .075, 0x554435)
		}
		m.box(s*.187, .504, -.015, .07, .046, .224, seam)
	}
	m.rod(p(.197, .566, -.141), p(-.171, .158, -.237), .034, .036, 5, leather)
	m.box(.053, .367, -.209, .072, .054, .03, 0xb89c62)
	m.taper(0, .163, .208, .352, .32, .178, .331, .164, 0, seam)
	m.box(0, .4, .22, .35, .08, .19, cloth)
	m.rod(p(-.238, .28, .314), p(.238, .28, .314), .079, .079, 8, 0x424837)
	m.frustum(.243, -.012, .051, .081, .087, .164, 7, 0x745839)
	m.frustum(.243, .15, .051, .055, .036, .048, 7, gunMetal)
	// Neck, angular jaw and face under the rim.
	m.frustum(0, .551, -.024, .09, .078, .115, 7, skin)
	m.taper(0, .606, -.072, .141, .129, .165, .237, .242, .01, skin)
	m.taper(0, .735, -.062, .237, .095, .242, .221, .217, .015, skin)
	m.taper(0, .698, -.185, .044, .068, .059, .03, .021, .011, 0xb78164)
	m.box(0, .665, -.173, .066, .009, .013, 0x714939)
	for _, s := range sides {
		m.box(s*.115, .686, -.042, .038, .074, .054, 0xab795d)
		m.box(s*.059, .742, -.184, .049, .015, .011, 0x443329)
		m.rod(p(s*.024, .764, -.19), p(s*.091, .777, -.19), .01, .012, 4, 0x644630)
		m.rod(p(s*.113, .763, -.096), p(s*.071, .623, -.119), .014, .011, 5, leather)
	}
	// The German helmet dips over the ears and the nape, the Allied brim is level.
	if weapon != "allied" && weapon != "passenger" {
		m.taper(0, .721, .028, .35, .105, .225, .292, .2, 0, helmet)
	}
	m.frustum(0, .788, -.058, .204, .167, .052, 10, shade(helmet, .83))
	m.frustum(0, .84, -.058, .167, .147, .084, 10, helmet)
	m.frustum(0, .924, -.058, .147, .089, .056, 10, helmet)
	m.frustum(0, .979, -.058, .09, .04, .012, 10, helmet)
	if weapon == "passenger" {
		m.seatedRifleman(cloth)
		return
	}
	// Bent elbows, firing hand and supporting hand.
	for _, side := range sides {
		shoulder := p(side*.229, .472, -.016)
		elbow := p(side*.306, .234, -.201)
		hand := p(.134, .465, -.339)
		if side < 0 {
			elbow = p(-.184, .279, -.304)
			hand = p(.082, .478, -.588)
		}
		if weapon == "crew" {
			elbow = p(side*.254, .223, -.183)
			hand = p(side*.093, .384, -.485)
		}
		m.rod(shoulder, elbow, .116, .085, 7, cloth)
		m.rod(elbow, hand, .091, .058, 7, cloth)
		m.rod(elbow.add(p(0, -.046, 0)), elbow.add(p(0, .025, 0)), .066, .094, 7, cloth)
		m.rod(hand.add(p(0, -.041, .035)), hand.add(p(0, .052, -.049)), .061, .051, 6, skin)
	}
	switch weapon {
	case "crew":
		return
	case "Panzerfaust":
		m.tube(.14, .55, .28, 1, .045, .045, 0x857550)
		m.tube(.14, .55, -.72, .18, .045, .107, 0xa18b57)
		m.tube(.14, .55, -.9, .17, .107, .042, 0x726644)
		m.box(.14, .59, -.44, .03, .14, .04, gunMetal)
	case "PSK":
		m.tube(.157, .554, .53, 1.71, .095, .092, 0x656642)
		m.tube(.157, .554, -1.179, .012, .075, .075, 0x121414)
		m.box(.19, .369, -.654, .361, .371, .038, 0x7d754e)
		m.box(.087, .57, -.676, .102, .068, .012, gunShadow)
	default:
		m.taper(.124, .469, -.297, .083, .101, .38, .065, .38, -.045, 0x724728)
		m.box(.124, .505, -.614, .077, .068, .38, 0x805031)
		m.box(.124, .561, -.438, .065, .041, .248, gunMetal)
		m.tube(.124, .567, -.548, .674, .026, .021, gunMetal)
		m.box(.124, .567, -1.16, .024, .064, .043, gunMetal)
		if weapon == "SNP" {
			m.tube(.124, .638, -.293, .362, .039, .043, gunShadow)
		}
	}
}

// The rifle rests butt-down beside the right knee, clear of the aisle.
func (m *mesh) seatedRifleman(cloth int) {
	for _, side := range sides {
		x := side * .14
		knee := p(x, -.01, -.43)
		m.rod(p(x, 0, 0), knee, .132, .104, 9, cloth)
		m.rod(knee, p(x, -.25, -.4), .109, .095, 9, shade(cloth, .83))
		m.rod(p(x, -.24, -.4), p(x, -.49, -.375), .097, .073, 9, boot)
		m.taper(x, -.595, -.45, .16, .13, .32, .13, .18, .052, boot)
		elbow := p(side*.282, .211, -.109)
		hand := p(-.134, .124, -.346)
		if side > 0 {
			hand = p(.244, .298, -.367)
		}
		m.rod(p(side*.222, .472, -.016), elbow, .111, .086, 8, cloth)
		m.rod(elbow, hand, .089, .056, 8, cloth)
		m.rod(hand.add(p(0, -.045, 0)), hand.add(p(0, .046, -.024)), .059, .055, 8, skin)
	}
	m.taper(.247, -.59, -.378, .067, .41, .127, .056, .076, 0, 0x765030)
	m.box(.247, -.18, -.378, .057, .59, .071, 0x815536)
	m.box(.247, -.18, -.333, .05, .22, .038, gunMetal)
	m.frustum(.247, .41, -.378, .027, .02, .23, 8, gunMetal)
}

func (s *scene) loadInfantry() {
	var passenger mesh
	passenger.tunic(0x898358, 0x616644, "passenger")
	s.gear["passenger"] = passenger.upload()
	for _, weapon := range []string{"rifle", "crew", "PSK", "SNP", "allied", "Panzerfaust"} {
		var m mesh
		cloth, helmet := 0x727c70, 0x535e55
		if weapon == "allied" {
			cloth, helmet = 0x898358, 0x616644
		}
		m.tunic(cloth, helmet, weapon)
		s.gear[weapon] = m.upload()
		// At long range draw the silhouette in one call per soldier.
		m = mesh{}
		m.taper(0, .71, 0, .415, .68, .32, .49, .32, -.04, cloth)
		for _, side := range sides {
			m.box(.13*side, 0, 0, .185, .79, .25, shade(cloth, .72))
		}
		m.box(0, 1.39, -.07, .23, .27, .25, skin)
		m.frustum(0, 1.56, -.065, .205, .135, .187, 6, helmet)
		if weapon != "crew" {
			m.box(.124, 1.28, -.67, .08, .113, 1.12, gunMetal)
		}
		s.gear["far-"+weapon] = m.upload()
	}
	bags := mesh{origin: p(0, 1.04, 3.78)}
	bags.bagWall(4, 2, 1)
	s.gear["window"] = bags.upload()
	var thigh, shin, foot, m mesh
	thigh.rod(p(0, .015, 0), p(0, -.41, 0), .126, .091, 7, 0x61665c)
	shin.rod(p(0, .051, 0), p(0, -.142, 0), .102, .111, 7, 0x575e53)
	shin.rod(p(0, -.133, 0), p(0, -.421, 0), .101, .073, 7, boot)
	shin.rod(p(0, -.133, 0), p(0, -.17, 0), .11, .107, 7, 0x413830)
	foot.taper(0, -.091, -.064, .165, .137, .324, .136, .174, .046, boot)
	foot.box(0, -.112, -.065, .169, .034, .325, 0x1b1916)
	s.gear["thigh"], s.gear["shin"], s.gear["boot"] = thigh.upload(), shin.upload(), foot.upload()
	m.frustum(0, -.06, 0, .41, .35, .16, 10, gunMetal)
	m.rod(p(0, .07, 0), p(0, 1.6, -.65), .103, .083, 10, gunMetal)
	m.rod(p(0, 1.47, -.59), p(0, 1.6, -.65), .107, .107, 10, 0x666950)
	m.rod(p(0, 1.6, -.65), p(0, 1.61, -.655), .07, .07, 10, 0x101410)
	for _, side := range sides {
		m.rod(p(0, 1, -.4), p(side*.53, 0, -.89), .047, .032, 6, 0x666950)
	}
	m.rod(p(-.3, .51, -.65), p(.3, .51, -.65), .028, .028, 5, gunMetal)
	m.ammoBox(-.68, 0, .79)
	s.gear["MORT"] = m.upload()
}

// Solve a two-link leg against an ankle on the ground during the support
// phase. The foot travels back relative to the hip as the body advances.
func legPose(phase, pace, crouch, side float64) (hip, thigh, shin, lift, reach float64) {
	sn, cs := math.Sincos(phase)
	hip = .875 - pace*.126*cs*cs - crouch*.399
	lift = .112 + pace*.215*max(0, -sn)
	// Stride advances once every two metres. Cancel exactly one metre
	// of motion during stance and ease the boot forward on the return.
	travel := -.5 * cs
	if sn >= 0 {
		travel = -math.Asin(cs) / math.Pi
	}
	reach = side*(.097*(1-pace)+.261*crouch) + pace*travel
	angle := math.Atan2(-reach, hip-lift)
	bend := math.Acos(min(1, math.Hypot(reach, hip-lift)/.82))
	return hip, angle + bend, angle - bend, lift, reach
}

func (s *scene) soldier(at sim.Vec, height, yaw, twist, phase, pace, crouch, breath, kick float64, weapon string) {
	base := rl.MatrixRotateY(-float32(yaw))
	base.M12, base.M13, base.M14 = float32(at.X-s.origin.X), float32(height-.095), float32(at.Z-s.origin.Z)
	part := func(name string, x, y, z, angle float64) {
		t := rl.MatrixRotateX(float32(angle))
		t.M12, t.M13, t.M14 = float32(x), float32(y), float32(z)
		s.transformed(s.gear[name], rl.MatrixMultiply(t, base))
	}
	var hip float64
	for i := range 2 {
		side := float64(2*i - 1)
		h, a, b, lift, z := legPose(phase+float64(i)*math.Pi, pace, crouch, side)
		hip = h
		x := side * (.119 + .059*crouch)
		part("thigh", x, h, 0, a)
		part("shin", x, h-.41*math.Cos(a), -.41*math.Sin(a), b)
		part("boot", x, lift, z, -2*(lift-.112))
	}
	lean := -.033 - .18*pace - .18*crouch - .54*smooth((crouch-.86)/.35) + .08*kick + .012*breath
	torso := rl.MatrixMultiply(rl.MatrixRotateX(float32(lean)), rl.MatrixRotateY(-float32(twist+.104*pace*math.Cos(phase))))
	torso.M12, torso.M13, torso.M14 = float32(.026*pace*math.Sin(phase)), float32(hip+.009*breath), float32(.054*kick)
	s.transformed(s.gear[weapon], rl.MatrixMultiply(torso, base))
}

func (s *scene) drawTeam(v pose, tick int, distance, height float64) {
	u := v.unit
	time := (float64(tick) + s.fraction) * sim.DT
	if u.Garrison != 0 {
		s.draw(s.gear["window"], p(v.pos.X, 0, v.pos.Z), v.yaw)
		cover := u.Cover(tick)
		if cover < 1 {
			at := v.pos.Sub(sim.Forward(v.yaw).Mul(1.6 * cover))
			weapon := "rifle"
			if u.Reload == 0 {
				weapon = "Panzerfaust"
			}
			s.draw(s.gear[weapon], p(at.X, 1.04-.9*cover, at.Z), v.aim)
		}
		return
	}
	yaw := v.aim
	pace := min(1, u.March.Len()/2)
	if pace > 0 {
		yaw = u.March.Heading()
	}
	if u.Type == sim.Pillbox && u.Role != "MG" {
		yaw = v.yaw
	}
	forward := sim.Forward(yaw)
	right := sim.V(-forward.Z, forward.X)
	if u.Role == "MORT" {
		s.draw(s.gear["MORT"], p(v.pos.X, 0, v.pos.Z), v.aim)
	}
	for j := range 3 {
		side := float64(j - 1)
		x, z, turn, crouch := .87*side, .36*math.Abs(side)+.19*side, .065*side, 0.
		weapon := "rifle"
		switch u.Role {
		case "MG":
			weapon = "crew"
			x, z, turn, crouch = .76*side, .53, -side*.82, .49
		case "MORT":
			if j == 1 {
				continue
			}
			weapon = "crew"
			x, z, turn, crouch = .61*side, -.16, -side*1.36, .74
		case "PSK", "SNP":
			if j == 1 {
				weapon = u.Role
			}
		default:
			if u.Type == sim.Pillbox {
				if j == 1 {
					continue
				}
				weapon = "crew"
				x, z, turn, crouch = 1.24*side, .96, -side*1.2, .29
				switch u.Role {
				case "PAK", "AT3", "AT57", "AT6", "NEB":
					crouch = .82
				}
			} else if !u.Enemy {
				weapon = "allied"
			} else if j == 2 && (u.Role == "INF" || u.Role == "PZG") && u.Reload == 0 {
				weapon = "Panzerfaust"
			}
		}
		at := v.pos.Add(right.Mul(x)).Sub(forward.Mul(z))
		if weapon != "crew" && j == 0 {
			crouch = .68 * (1 - pace)
			turn -= .13
		}
		crouch += (1.21 - crouch) * u.Cover(tick)
		if distance > 190 || s.shadows.casting && distance > 45 {
			bob := .06 * pace * math.Cos(v.stride*4*math.Pi+side)
			s.draw(s.gear["far-"+weapon], p(at.X, height-.09-.4*crouch+bob, at.Z), yaw+turn)
			continue
		}
		breath := math.Sin(2.85*time + float64(j)*2.12 + float64(u.Group))
		kick := 0.
		if u.Role == "PSK" && j == 1 && u.Reload > 0 {
			kick = max(0, 1-(u.Gun().Delay-u.Reload)*7)
		} else if shot := max(u.Belts[sim.Mounted].Shots[0], u.Belts[sim.Main].Shots[0]); shot != 0 && j == 1 {
			kick = max(0, 1-(float64(tick-shot)+s.fraction)*sim.DT*11)
		}
		phase := v.stride*2*math.Pi + 2.32*side + float64(u.Group)*.78
		twist := max(-.85, min(.85, sim.Delta(v.aim, yaw)))
		if weapon == "crew" {
			twist *= .22
		}
		s.soldier(at, height, yaw+turn, twist, phase, pace, crouch, breath, kick, weapon)
	}
}
