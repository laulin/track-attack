package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

type scene struct {
	observing      bool
	marks          playerMarks
	remote, buffer []pose
	blend          float64
	local          *sim.Unit
	correction     sim.Vec

	winter           bool
	front            distantFront
	shadows          shadowMaps
	glass            sceneGlass
	transition       transition
	sky              skyRenderer
	lights           lightUniforms
	travel           map[*sim.Unit]wheelTravel
	recoveryTravel   wheelTravel
	recoveryContacts footprint
	travelLocation   int32
	windLocation     int32
	ambientLocation  int32
	directLocation   int32
	previous         []pose
	fraction         float64
	origin           sim.Vec
	gear             map[string]rl.Model
	works            []sim.FieldWork
	land             map[sim.TileID]terrainModel
	terrainScratch   mesh
	fogLocation      int32
	contrastLocation int32
	flashLocation    int32
	fireLocation     int32
	fx               effects
	station          gunStation
	cab              driverCab
	tank             tankCab
	ground           rl.Model
	vehicles         map[vehicleID]*fieldModel
	falls            map[int]*collapse
	shader           rl.Shader
}

func newScene(w *sim.World) *scene {
	var m mesh
	m.ground(0, -4, 0, 6200, 6200, 0x697f6c)
	s := &scene{winter: w.Winter(), falls: make(map[int]*collapse), vehicles: make(map[vehicleID]*fieldModel), ground: m.upload(), station: newGunStation(w.Winter())}
	s.travel = make(map[*sim.Unit]wheelTravel)
	s.fx.muzzles = make(map[vehicleID]point)
	s.gear = fittings(mesh.upload)
	if w.HasAircraft() || w.Battle.Number == 41 && w.Battle.Field != nil {
		s.loadFighter()
	}
	s.loadFieldWorks(w)
	if w.Battle.Skirmish == nil {
		s.gear["barricade"] = barricade().upload()
		s.gear["crater"] = shellCrater().upload()
	}
	s.loadInfantry()
	for _, name := range campModels {
		s.gear[name] = themedTent(name).upload()
	}
	recovery := recoveryHalfTrack()
	s.recoveryContacts = recovery.contacts
	s.gear["recovery"] = recovery.upload()
	s.gear["fuelLoad"] = fuelLoad().upload()
	s.gear["ammoLoad"] = ammoLoad().upload()
	s.fx.atlas = rl.LoadTextureFromImage(rl.NewImage(smokeAtlas(), tile*2, tile*2, 1, rl.UncompressedR8g8b8a8))
	rl.SetTextureFilter(s.fx.atlas, rl.FilterBilinear)
	for _, u := range w.Units {
		if u.Type == sim.Pillbox || !u.Infantry() {
			s.vehicle(modelID(u))
		}
	}
	s.front = newDistantFront(w)
	s.sky = newSky()
	s.shader = loadShader(windGLSL+`
 uniform mat4 mvp;
 out vec3 worldPos, albedo;
 flat out int surface;
 out float rowCoord;
 void main(){
   vec3 pos=animatedPosition();
   gl_Position=mvp*vec4(pos,1.0);
   worldPos=(matModel*vec4(pos,1.)).xyz;
   albedo=vertexColor.rgb;
   surface=int(round(vertexColor.a*255.));
   rowCoord=surface==16 ? pos.x : pos.z;
   if(vehicleTravel.z>0. && vertexTexCoord.y<0.){
       surface=48;
       rowCoord=(vertexTexCoord.x-wheelDistance())/(-vertexTexCoord.y);
   }
 }`, atmosphereGLSL+cloudsGLSL+groundFragment)
	bindCloudSampler(s.shader)
	s.shadows = newShadowMaps(s.shader)
	s.lights = uniforms(s.shader)
	s.travelLocation = rl.GetShaderLocation(s.shader, "vehicleTravel")
	s.windLocation = rl.GetShaderLocation(s.shader, "treeWind")
	s.ambientLocation = rl.GetShaderLocation(s.shader, "ambient")
	s.directLocation = rl.GetShaderLocation(s.shader, "directLight")
	s.shader.UpdateLocation(rl.ShaderLocMatrixModel, rl.GetShaderLocation(s.shader, "matModel"))
	s.fogLocation = rl.GetShaderLocation(s.shader, "groundFog")
	s.contrastLocation = rl.GetShaderLocation(s.shader, "unitContrast")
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
	s.tank.close()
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
func (s *scene) render(w *sim.World, o optics, k bindings, filter colorFilter) {
	s.advanceWheels(w)
	eye := s.viewpoint(w, w.Active, o)
	s.origin = eye.pos
	cam := eye.camera(s.origin)
	s.fx.origin = s.origin
	light := conditions(w, s.origin)
	s.fx.wind = w.Weather().Prevailing
	seconds := float32((float64(w.Tick) + s.fraction) * sim.DT)
	exposure := s.transition.exposure(o.view)
	radius := 0.
	if !s.observing && !s.transition.active() && o.view == sim.Main && o.gunner && !w.Player().HasDriver() {
		radius = sightRadius(w.Player())
	}
	throughGlass := filter != filterOriginal || radius > 0 || light.rain > 0 && exposure > 0
	source, power := light.directionalLight()
	wind := []float32{float32(light.wind.X), float32(light.wind.Z), seconds}
	rl.SetShaderValue(s.shader, s.windLocation, wind, rl.ShaderUniformVec3)
	if s.shadows.depth.ID != 0 {
		rl.SetShaderValue(s.shadows.depth, s.shadows.wind, wind, rl.ShaderUniformVec3)
	}
	s.castShadows(w, eye, source, power)
	s.sky.prepare(cam, light, s.origin, seconds)
	if throughGlass {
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
	if !s.observing && !s.transition.active() && (o.view == sim.Glasses || o.view == sim.Main && !w.Player().HasDriver()) {
		near = 1
	}
	rl.SetClipPlanes(near, 2800)
	rl.BeginMode3D(cam)
	view := newFrustum(eye, float64(rl.GetScreenWidth())/float64(rl.GetScreenHeight()), visibility)
	s.shadows.bind()
	s.drawWorld(w, eye, view)
	s.welding(w, cam)
	for _, burst := range s.fx.phosphorus {
		if view.visible(sim.V(burst.at.x, burst.at.z).Sub(s.origin), 28, burst.at.y+24) {
			s.fx.phosphorusBurst(burst)
		}
	}
	s.fx.draw(cam, w, s.fraction)
	s.fx.incoming(w)
	if s.winter && o.view == sim.Mounted && !s.transition.active() && w.Player().IsTank() && w.Player().HP > 0 {
		s.breath(eye, float64(seconds), light.wind)
	}
	s.fx.drawSmoke(cam)
	s.gunfire(cam, w, o.view)
	if !s.observing && (!s.transition.flight || eye.height < 4.3 && w.Player().Pos.Sub(eye.pos).Len() < 4) {
		s.drawCab(w, o)
	}
	if !s.observing && !o.mortar && !s.transition.flight && (o.view == sim.Mounted || s.transition.active() && s.transition.view == sim.Mounted) {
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
	if throughGlass {
		s.glass.end(float64(seconds), exposure, light, radius, filter, s.winter)
	}
	s.defenseIcon(w, eye, cam)
	s.serviceIcons(w, eye, cam)
	s.drawTankInterior(w, o, k)
}

// Render the same meshes and interpolated poses to the camera and the light.
func (s *scene) drawWorld(w *sim.World, eye viewpoint, view frustum) {
	s.drawTerrain(w, &view)
	s.drawFieldWorks(&view)
	s.drawRoadblocks(w, &view)
	s.drawAircraft(w)
	s.landing(w, &view)
	// The distant backdrop only fills gaps outside the streamed tiles.
	if !s.shadows.casting {
		s.draw(s.ground, p(s.origin.X, 0, s.origin.Z), 0)
	}
	s.drawCamps(w, eye.pos, &view)
	s.drawRecovery(w, eye.pos, &view)
	if !s.shadows.casting {
		s.fx.marks()
		if s.winter {
			s.tracksInSnow(w, view)
		}
	}
	s.drawFalls(w)
	if !s.shadows.casting {
		// Keep silhouettes readable up to the optical limit without
		// lifting the fog over the surrounding landscape.
		rl.SetShaderValue(s.shader, s.contrastLocation, []float32{.34}, rl.ShaderUniformFloat)
		defer rl.SetShaderValue(s.shader, s.contrastLocation, []float32{0}, rl.ShaderUniformFloat)
	}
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
		hideChassis := !s.observing && i == w.Active
		if s.transition.flight {
			hideChassis = eye.height < 4.3 && delta.Len() < 4
		}
		if !s.shadows.casting && hideChassis {
			continue
		}
		v := s.pose(i, u)
		a := p(v.pos.X, s.chassisBase(u), v.pos.Z)
		if u.Role == "GOLIATH" && u.HP <= 0 {
			continue
		}
		if u.Infantry() {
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
		if u.HP <= 0 {
			s.wreck(w, u)
			continue
		}
		m := s.vehicle(modelID(u))
		s.drawHull(m, v, a)
		s.drawPassengers(w, i, v, a.y)
		s.drawTurret(m, v, a)
		if mark := s.marks.lookup(u); mark.name != "" {
			s.drawPennant(w, v, m.antenna.position(v, a), mark.color)
		}
		if u.Type == sim.Pillbox && !u.Fortification() && u.Role != "" {
			s.drawTeam(v, w.Tick, delta.Len(), 0)
		}
	}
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

func (s *scene) drawPassengers(w *sim.World, i int, v pose, base float64) {
	if v.unit.Role != "M3" {
		return
	}
	if w.Evacuation() && !w.HasPassengers(i) {
		return
	}
	if team := w.RifleTeam(i); team != nil && !team.Escaped {
		return
	}
	for j := range 3 {
		side := float64(1 - 2*(j%2))
		pos := v.pos.Sub(sim.Forward(v.yaw).Mul(.6 + .79*float64(j))).Add(sim.Forward(v.yaw + side*math.Pi/2).Mul(.64))
		s.draw(s.gear["passenger"], p(pos.X, base+1.84, pos.Z), v.yaw-side*math.Pi/2)
	}
}
