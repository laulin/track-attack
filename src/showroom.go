package main

import (
	"math"
	"slices"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type exhibitKey struct {
	vehicleID
	winter bool
	armor  armorPaint
}

type showroom struct {
	campaign, side     int
	yaw, pitch, zoom   float64
	spinning, dragging bool
	armor              bool
	gear               map[string]rl.Model
	models             map[exhibitKey]exhibit
}

func (s *showroom) cards() []vehicleCard {
	return guideLists[s.campaign][s.side]
}

// Keep the same model, angle and zoom when comparing seasonal camouflage.
func (s *showroom) switchCampaign(campaign, cursor int) int {
	current := s.cards()[cursor]
	s.campaign = campaign
	return max(0, slices.Index(s.cards(), current))
}

func (s *showroom) winterPaint(v vehicleCard) bool {
	return s.campaign == guideArdennes || s.campaign == guideAll &&
		!v.available(s.side == 1, false) && v.available(s.side == 1, true)
}

func (s *showroom) close() {
	for _, pair := range s.models {
		if pair.model.hull.Meshes != nil {
			pair.model.close()
		}
	}
	for _, m := range s.gear {
		rl.UnloadModel(m)
	}
	*s = showroom{}
}

func (s *showroom) reset() {
	s.yaw, s.pitch, s.zoom = .96, .34, 1
	s.spinning, s.dragging = true, false
}

func (s *showroom) orbit() {
	dt := min(float64(rl.GetFrameTime()), .05)
	if over(300, 82, 680, 556) {
		s.zoom = min(2.4, max(.65, s.zoom*math.Pow(1.12, float64(rl.GetMouseWheelMove()))))
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			s.dragging, s.spinning = true, false
		}
	}
	if !rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		s.dragging = false
	}
	if s.dragging {
		delta := rl.GetMouseDelta()
		s.yaw += float64(delta.X/scale) * .009
		s.pitch = min(math.Pi/2-.001, max(0., s.pitch+float64(delta.Y/scale)*.006))
	}
	if s.spinning {
		s.yaw += .24 * dt
	}
}

type exhibit struct {
	model           vehicleModel
	span, height, z float64
}

// Centre the actual silhouette, including engineering equipment, and
// leave room for the corners of the hull throughout a complete rotation.
func (v *vehicleMesh) framing() (span, height, z float64) {
	front, back := 0., 0.
	for _, part := range []*mesh{&v.hull, &v.turret} {
		for i := 0; i < len(part.xyz); i += 3 {
			d := float64(part.xyz[i+2])
			front, back = min(front, d), max(back, d)
			height = max(height, float64(part.xyz[i+1]))
		}
	}
	z = (front + back) / 2
	height *= .43
	for _, part := range []*mesh{&v.hull, &v.turret} {
		for i := 0; i < len(part.xyz); i += 3 {
			r := math.Hypot(float64(part.xyz[i]), float64(part.xyz[i+2])-z)
			// Fit the bounding sphere in the shorter side of the viewport.
			diameter := 2 * math.Hypot(r, float64(part.xyz[i+1])-height)
			span = max(span, diameter*680/556*1.03)
		}
	}
	return
}

// The turntable uses Raylib's unlit material. Bake a soft studio light
// here only, so paint in the field never carries a fixed light direction.
func studioModel(m mesh) rl.Model {
	return studioMesh(m, originalPaint).upload()
}

func studioMesh(m mesh, armor armorPaint) mesh {
	m.parkWheels()
	for i := 0; i < len(m.xyz); i += 9 {
		v := func(j int) rl.Vector3 {
			return rl.NewVector3(m.xyz[i+j], m.xyz[i+j+1], m.xyz[i+j+2])
		}
		n := rl.Vector3Normalize(rl.Vector3CrossProduct(rl.Vector3Subtract(v(3), v(0)), rl.Vector3Subtract(v(6), v(0))))
		if armor != originalPaint {
			armor.tintFace(&m, i, n)
		}
		gain := .86 + .29*n.Y - .19*n.X + .11*n.Z
		for j := i / 3 * 4; j < i/3*4+12; j += 4 {
			for k := range 3 {
				m.rgba[j+k] = byte(min(255, gain*float32(m.rgba[j+k])))
			}
		}
	}
	return m
}

func (s *showroom) exhibit(v vehicleCard, armor armorPaint) exhibit {
	id := vehicleID{v.kind, v.role}
	key := exhibitKey{id, armor == originalPaint && s.winterPaint(v), armor}
	if e, ok := s.models[key]; ok {
		return e
	}
	var e exhibit
	switch v.role {
	case "LCT":
		e.span, e.height = 20, 2.45
	case "GOLIATH":
		e.model.hull = studioModel(goliathHull())
		e.span, e.height = 3, .41
	default:
		var parts vehicleMesh
		switch v.role {
		case "RECOVERY":
			b := &parts.hull
			*b = recoveryHalfTrack()
			// The battlefield crane animates separately. Park the jib over the bed.
			base, tip := p(0, 2.56, .63), p(0, 4.04, 2.66)
			b.rod(base, tip, .17, .11, 8, 0xb78536)
			b.rod(p(0, 2.34, .98), p(0, 3.27, 1.60), .065, .065, 8, iron)
			b.rod(tip, p(0, 3.41, 2.66), .025, .025, 8, slot)
			b.wheel(0, 4.04, 2.66, .18, .16, iron)
		case "FIGHTER":
			parts.hull, parts.turret = fighterMeshes()
			for _, m := range []*mesh{&parts.hull, &parts.turret} {
				for i := 1; i < len(m.xyz); i += 3 {
					m.xyz[i] += 2.2
				}
			}
		default:
			parts = id.finish(false, key.winter)
		}
		offset := (&sim.Unit{Role: v.role}).GunOffset(0)
		if offset.Z != 0 {
			for i := 2; i < len(parts.turret.xyz); i += 3 {
				parts.turret.xyz[i] += float32(offset.Z)
			}
		}
		e.span, e.height, e.z = parts.framing()
		e.model = parts.upload(func(m mesh) rl.Model { return studioMesh(m, armor).upload() })
	}
	s.models[key] = e
	return e
}

func (s *showroom) drawModel(v vehicleCard, armor armorPaint) {
	if s.gear == nil {
		s.gear = fittings(studioModel)
		s.models = make(map[exhibitKey]exhibit)
	}
	e := s.exhibit(v, armor)
	span, height, z := e.span, e.height, e.z
	target := p(0, height, z)
	sine, cosine := math.Sincos(s.yaw)
	up, horizontal := math.Sincos(s.pitch)
	eye := target.add(p(-sine*horizontal*30, up*30, -cosine*horizontal*30))
	// BeginMode3D uses the entire window, even with a scissor rectangle.
	fov := span * float64(rl.GetScreenHeight()) / (680 * float64(scale) * s.zoom)
	cam := rl.NewCamera3D(eye.vec(), target.vec(), p(0, 1, 0).vec(), float32(fov), rl.CameraOrthographic)
	at := xy(300, 82)
	rl.BeginScissorMode(int32(at.X), int32(at.Y), int32(680*scale), int32(556*scale))
	rl.BeginMode3D(cam)
	// Survey grid and turntable markings on the floor.
	floor := 0.
	if v.role == "LCT" {
		floor = -.56
	}
	for i := -20; i <= 20; i++ {
		d := float64(i) * span / 10
		rl.DrawLine3D(p(d, floor, -span*2).vec(), p(d, floor, span*2).vec(), rgb(0xb6b697))
		rl.DrawLine3D(p(-span*2, floor, d).vec(), p(span*2, floor, d).vec(), rgb(0xb6b697))
	}
	for i := range 72 {
		a := float64(i) * math.Pi / 36
		r := .48
		if i%6 == 0 {
			r = .46
		}
		pos := func(k float64) rl.Vector3 { return p(math.Cos(a)*span*k, floor+.005, z+math.Sin(a)*span*k).vec() }
		rl.DrawLine3D(pos(r), pos(.49), rgb(0x736f54))
	}
	rl.DrawCircle3D(p(0, floor+.005, z).vec(), float32(span*.45), p(1, 0, 0).vec(), 90, rgb(0x948e70))
	if armor != originalPaint {
		armor.ring(span, z)
	}
	rl.PushMatrix()
	rl.Scalef(.58, 1, 1)
	for i := range 6 {
		r := float32(span) * (.44 - .025*float32(i))
		rl.DrawCylinder(p(0, floor+.01+.005*float64(i), 0).vec(), r, r, .002, 64, rl.Fade(rgb(ink), .1))
	}
	rl.PopMatrix()
	draw := func(m rl.Model) { rl.DrawModel(m, rl.Vector3{}, 1, rl.White) }
	switch v.role {
	case "LCT":
		draw(s.gear["LCT"])
		draw(s.gear["bow"])
	default:
		draw(e.model.hull)
		if e.model.turret.Meshes != nil {
			draw(e.model.turret)
		}
		if v.role == "DD" && armor == originalPaint {
			draw(s.gear["DD"])
		}
	}
	rl.EndMode3D()
	rl.EndScissorMode()
}
