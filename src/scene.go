package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

type scene struct {
	winter          bool
	front           distantFront
	shadows         shadowMaps
	glass           rainGlass
	transition      transition
	sky             skyRenderer
	lights          lightUniforms
	windLocation    int32
	ambientLocation int32
	directLocation  int32
	previous        []pose
	fraction        float64
	origin          sim.Vec
	gear            map[string]rl.Model
	works           []sim.FieldWork
	land            map[sim.TileID]terrainModel
	terrainScratch  mesh
	fogLocation     int32
	flashLocation   int32
	fireLocation    int32
	fx              effects
	station         gunStation
	cab             driverCab
	ground          rl.Model
	sectors         []sector
	vehicles        map[vehicleID]*fieldModel
	falls           map[int]*collapse
	rev             int
	shader          rl.Shader
}

func newScene(w *sim.World) *scene {
	var m mesh
	if w.Battle == nil {
		m.terrain(w)
	} else {
		m.ground(0, -4, 0, 6200, 6200, 0x697f6c)
	}
	s := &scene{winter: w.Winter(), falls: make(map[int]*collapse), vehicles: make(map[vehicleID]*fieldModel), ground: m.upload(), station: newGunStation(), rev: -1}
	s.fx.muzzles = make(map[vehicleID]point)
	if w.Battle != nil {
		s.gear = fittings(mesh.upload)
		if w.HasAircraft() {
			s.loadFighter()
		}
		s.loadFieldWorks(w)
		if w.Battle.Skirmish == nil {
			s.gear["barricade"] = barricade().upload()
			s.gear["crater"] = shellCrater().upload()
		}
	}
	if s.gear == nil {
		s.gear = make(map[string]rl.Model)
	}
	s.loadInfantry()
	s.gear["tent"] = commandTent().upload()
	s.gear["recovery"] = recoveryHalfTrack().upload()
	s.gear["fuelLoad"] = fuelLoad().upload()
	s.gear["ammoLoad"] = ammoLoad().upload()
	s.fx.atlas = rl.LoadTextureFromImage(rl.NewImage(smokeAtlas(), tile*2, tile*2, 1, rl.UncompressedR8g8b8a8))
	rl.SetTextureFilter(s.fx.atlas, rl.FilterBilinear)
	for _, u := range w.Units {
		if w.Battle == nil || u.Type == sim.Pillbox || !u.Infantry() && u.Role != "GOLIATH" {
			s.vehicle(modelID(u))
		}
	}
	s.front = newDistantFront(w)
	s.sky = newSky()
	s.shader = loadShader(windGLSL+`
 uniform mat4 mvp;
 out vec3 worldPos, albedo;
 flat out float water;
 void main(){
   vec3 pos=windPosition();
   gl_Position=mvp*vec4(pos,1.0);
   worldPos=(matModel*vec4(pos,1.)).xyz;
   albedo=vertexColor.rgb;
   water=1.-step(.001,vertexColor.a);
 }`, atmosphereGLSL+cloudsGLSL+groundFragment)
	bindCloudSampler(s.shader)
	s.shadows = newShadowMaps(s.shader)
	s.lights = uniforms(s.shader)
	s.windLocation = rl.GetShaderLocation(s.shader, "treeWind")
	s.ambientLocation = rl.GetShaderLocation(s.shader, "ambient")
	s.directLocation = rl.GetShaderLocation(s.shader, "directLight")
	s.shader.UpdateLocation(rl.ShaderLocMatrixModel, rl.GetShaderLocation(s.shader, "matModel"))
	s.fogLocation = rl.GetShaderLocation(s.shader, "groundFog")
	s.flashLocation = rl.GetShaderLocation(s.shader, "burst")
	s.fireLocation = rl.GetShaderLocation(s.shader, "fires[0]")
	return s
}
func (s *scene) close() {
	s.shadows.close()
	s.glass.close()
	rl.UnloadTexture(s.fx.atlas)
	s.station.close()
	s.cab.close()
	for _, c := range s.falls {
		c.close()
	}
	rl.UnloadModel(s.ground)
	for _, v := range s.gear {
		rl.UnloadModel(v)
	}
	for _, v := range s.land {
		rl.UnloadModel(v.model)
	}
	for _, part := range s.sectors {
		rl.UnloadModel(part.model)
	}
	for _, m := range s.vehicles {
		m.live.close()
		m.wreck.close()
		if m.onboard.Meshes != nil {
			rl.UnloadModel(m.onboard)
		}
	}
	s.sky.close()
	rl.UnloadShader(s.shader)
}
func (s *scene) draw(obj rl.Model, at point, yaw float64) {
	at = at.relative(s.origin)
	t := rl.MatrixRotateY(-float32(yaw))
	t.M12 = float32(at.x)
	t.M13 = float32(at.y)
	t.M14 = float32(at.z)
	s.transformed(obj, t)
}
func (s *scene) render(w *sim.World, o optics) {
	eye := s.viewpoint(w, w.Active, o)
	if w.Battle == nil && s.rev != w.Revision {
		s.rebuild(w)
	}
	if w.Battle != nil {
		s.origin = eye.pos
	}
	cam := eye.camera(s.origin)
	s.fx.origin = s.origin
	light := conditions(w, s.origin)
	s.fx.wind = w.Weather().Prevailing
	seconds := float32((float64(w.Tick) + s.fraction) * sim.DT)
	exposure := s.transition.exposure(o.view)
	wet := light.rain > 0 && exposure > 0
	source, power := light.directionalLight()
	wind := []float32{float32(light.wind.X), float32(light.wind.Z), seconds}
	rl.SetShaderValue(s.shader, s.windLocation, wind, rl.ShaderUniformVec3)
	if s.shadows.depth.ID != 0 {
		rl.SetShaderValue(s.shadows.depth, s.shadows.wind, wind, rl.ShaderUniformVec3)
	}
	s.castShadows(w, eye, source, power)
	s.sky.prepare(cam, light, s.origin, seconds)
	if wet {
		s.glass.begin()
	}
	front := s.front.lights(light)
	light.horizonFlash = front.flash
	s.sky.draw(cam, light, s.origin, seconds, front)
	s.lights.set(s.shader, light, cam.Position, s.origin, seconds)
	rl.SetShaderValue(s.shader, s.ambientLocation, light.ambient[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(s.shader, s.directLocation, []float32{light.direct[0], light.direct[1], light.direct[2], power}, rl.ShaderUniformVec4)
	visibility := w.Visibility()
	fog := light.groundFog(visibility, s.winter)
	rl.SetShaderValue(s.shader, s.fogLocation, fog[:], rl.ShaderUniformVec3)
	flash := s.fx.lighting(eye.pos)
	rl.SetShaderValue(s.shader, s.flashLocation, flash[:], rl.ShaderUniformVec4)
	fires := fireLights(w, eye.pos, s.origin, float64(seconds))
	rl.SetShaderValueV(s.shader, s.fireLocation, fires[:], rl.ShaderUniformVec4, fireCount)
	// Reserve the very near depth range for the hatch, gun and cab.
	// In the sight, a farther near plane keeps window panes and armour
	// distinct from the surfaces immediately behind them at 1 km.
	near := .075
	if w.Battle != nil && !s.transition.active() && (o.view == sim.Glasses || o.view == sim.Main && !w.Player().HasDriver()) {
		near = 1
	}
	rl.SetClipPlanes(near, 2800)
	rl.BeginMode3D(cam)
	if w.Battle == nil {
		visibility = 2800 // Training uses fog alone, including its backdrop.
	}
	view := newFrustum(eye, float64(rl.GetScreenWidth())/float64(rl.GetScreenHeight()), visibility)
	s.shadows.bind()
	s.drawWorld(w, eye, view)
	s.welding(w, cam)
	s.fx.draw(cam, w, s.fraction)
	s.fx.incoming(w)
	if s.winter && o.view == sim.Mounted && !s.transition.active() && w.Player().IsTank() && w.Player().HP > 0 {
		s.breath(eye, float64(seconds), light.wind)
	}
	s.fx.drawSmoke(cam)
	s.fx.gunfire(cam, w, o.view)
	if !s.transition.flight || eye.height < 4.3 && w.Player().Pos.Sub(eye.pos).Len() < 4 {
		s.drawCab(w, o)
	}
	if !o.mortar && !s.transition.flight && (o.view == sim.Mounted || s.transition.active() && s.transition.view == sim.Mounted) {
		lower := 0.
		if t := s.transition; t.active() {
			progress := t.elapsed / t.duration
			if o.view == sim.Mounted {
				progress = 1 - progress
			}
			lower = smooth(progress / .45)
		}
		if lower < 1 {
			s.mounted(w, o.iron, cam, lower)
		}
	}
	s.shadows.unbind()
	s.sky.unbind()
	if s.winter {
		snowfall(eye, float64(seconds), w.Weather())
	} else {
		rainfall(cam, s.origin, float64(seconds), light)
	}
	rl.EndMode3D()
	if s.fx.light > .01 {
		panel(-1500, -1200, 4400, 3200, 0xffdda0, uint8(255*s.fx.light))
	}
	if wet {
		s.glass.end(float64(seconds), exposure, light)
	}
	s.defenseIcon(w, eye, cam)
	s.serviceIcons(w, eye, cam)
}

// Render the same meshes and interpolated poses to the camera and the light.
func (s *scene) drawWorld(w *sim.World, eye viewpoint, view frustum) {
	if w.Battle != nil {
		s.drawTerrain(w, &view)
		s.drawFieldWorks(&view)
		s.drawRoadblocks(w, &view)
		s.drawAircraft(w)
		s.landing(w, &view)
		// The distant backdrop only fills gaps outside the streamed tiles.
		if !s.shadows.casting {
			s.draw(s.ground, p(s.origin.X, 0, s.origin.Z), 0)
		}
	} else {
		s.draw(s.ground, point{}, 0)
		if !s.shadows.casting {
			s.fires(w.Objects, eye.pos, &view, (float64(w.Tick)+s.fraction)*sim.DT)
		}
		if w.Mission != 1 {
			flag := 0xb23b28
			if w.Captured || w.Won {
				flag = 0x397bb0
			}
			s.beginWorldBatch()
			rl.DrawCube(p(w.Flag.X, 4, w.Flag.Z).vec(), .16, 8, .16, rgb(0x514b37))
			rl.DrawCube(p(w.Flag.X+1.6, 7, w.Flag.Z).vec(), 3.2, 1.8, .12, rgb(flag))
			rl.EndShaderMode()
		}
	}
	s.drawCamps(w, eye.pos, &view)
	s.drawRecovery(w, eye.pos, &view)
	for _, part := range s.sectors {
		if !view.visible(part.center.Sub(eye.pos), 62, 28) {
			continue
		}
		s.draw(part.model, point{}, 0)
	}
	if !s.shadows.casting {
		s.fx.marks()
		if s.winter {
			s.tracksInSnow(w, view)
		}
	}
	s.drawFalls(w)
	for i, u := range w.Units {
		if u.Escaped || u.Arrival > w.Tick {
			continue
		}
		delta := u.Pos.Sub(eye.pos)
		// Allow for a detached turret and the drifting smoke of a wreck.
		radius, height := 9., 5.
		if u.HP <= 0 {
			radius, height = 14, 23
		}
		if delta.X*delta.X+delta.Z*delta.Z > view.limit*view.limit || !view.visible(delta, radius, height) {
			continue
		}
		// During a transfer, even a shadow could reveal unspotted troops.
		// The crew's own chassis still casts onto the road from under the camera.
		if s.transition.flight && u.Enemy && (!u.Seen || u.ProximityOnly) && u.HP > 0 {
			continue
		}
		hideChassis := i == w.Active
		if s.transition.flight {
			hideChassis = eye.height < 4.3 && delta.Len() < 4
		}
		if !s.shadows.casting && hideChassis {
			continue
		}
		v := s.pose(i, u)
		a := p(v.pos.X, sim.ChassisLift, v.pos.Z)
		if u.Infantry() || u.Role == "GOLIATH" {
			if u.Role == "GOLIATH" {
				if u.HP > 0 {
					s.draw(s.gear[u.Role], a, v.yaw)
				}
				continue
			}
			if u.Role == "MG" {
				m := s.vehicle(modelID(u))
				s.draw(m.live.hull, a, v.yaw)
				if u.HP > 0 {
					s.draw(m.live.turret, a, v.aim)
				}
			}
			if u.HP > 0 {
				lift := 0.
				if u.Landing {
					c := w.Battle.TroopCraft[u.Group-1]
					lift = .57 + craftHeave(w.Tick, c.Pos)
					if c.Beached {
						lift = .57 * smooth(c.Ramp.Add(c.Dir.Mul(2)).Sub(v.pos).Len()/2)
					}
				}
				s.drawTeam(v, w.Tick, delta.Len(), lift)
			}
			continue
		}
		if u.Fortification() && u.HP <= 0 {
			s.draw(s.gear["ruin"], a, v.yaw)
			continue
		}
		if u.Landing {
			a.y += .45
		}
		if u.HP <= 0 {
			s.wreck(u, w.Tick)
			continue
		}
		m := s.vehicle(modelID(u))
		s.drawHull(m, v, a)
		s.drawPassengers(w, i, v)
		s.drawTurret(m, v, a)
		if w.Battle != nil && u.Type == sim.Pillbox && !u.Fortification() && u.Role != "" {
			s.drawTeam(v, w.Tick, delta.Len(), 0)
		}
	}
}

// Rebuild only the sectors whose intact/ruined state changed.
type sector struct {
	center  sim.Vec
	indices []int
	model   rl.Model
	ruined  int
}

func (s *scene) rebuild(w *sim.World) {
	if s.rev < 0 {
		groups := map[[2]int]int{}
		for i, o := range w.Objects {
			key := [2]int{int(o.X+180) / 60, int(o.Z+180) / 60}
			at, ok := groups[key]
			if !ok {
				at = len(s.sectors)
				groups[key] = at
				s.sectors = append(s.sectors, sector{ruined: -1, center: sim.V(float64(key[0]*60-150), float64(key[1]*60-150))})
			}
			part := &s.sectors[at]
			part.indices = append(part.indices, i)
		}
	}
	for i := range s.sectors {
		part := &s.sectors[i]
		n := 0
		for _, j := range part.indices {
			if w.Objects[j].HP <= 0 {
				n++
			}
		}
		if part.ruined == n {
			continue
		}
		if part.ruined >= 0 {
			rl.UnloadModel(part.model)
		}
		var m mesh
		for _, j := range part.indices {
			o := w.Objects[j]
			if o.HP == 0 && s.falls[j] == nil && (o.Kind == sim.Tree || float64(w.Tick-o.Destroyed)*sim.DT < 2) {
				if c := collapseModel(o, j); c != nil {
					s.falls[j] = c
				}
			}
			m.object(o, j)
		}
		part.model = m.upload()
		part.ruined = n
	}
	s.rev = w.Revision
}

func (s *scene) drawTurret(m *fieldModel, v pose, a point) {
	u := v.unit
	if u.CasemateGun() {
		s.transformed(m.live.turret, stugGunTransform(a.relative(s.origin), v.yaw, v.aim, v.pitch))
	} else if m.live.turret.Meshes != nil {
		offset := u.GunOffset(v.yaw)
		s.draw(m.live.turret, a.add(p(offset.X, 0, offset.Z)), v.aim)
	}
}

func (s *scene) drawPassengers(w *sim.World, i int, v pose) {
	if v.unit.Role != "M3" {
		return
	}
	if team := w.RifleTeam(i); team != nil && !team.Escaped {
		return
	}
	for j := range 3 {
		side := float64(1 - 2*(j%2))
		pos := v.pos.Sub(sim.Forward(v.yaw).Mul(.6 + .79*float64(j))).Add(sim.Forward(v.yaw + side*math.Pi/2).Mul(.64))
		s.draw(s.gear["passenger"], p(pos.X, sim.ChassisLift+1.84, pos.Z), v.yaw-side*math.Pi/2)
	}
}
