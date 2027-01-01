package main

import (
	_ "embed"
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed assets/shaders/noise.glsl
var noiseGLSL string

//go:embed assets/shaders/atmosphere.glsl
var skyColorsGLSL string

var atmosphereGLSL = noiseGLSL + skyColorsGLSL

//go:embed assets/shaders/sky_view.glsl
var skyViewGLSL string

//go:embed assets/shaders/sky.fs
var skyFragment string

//go:embed assets/shaders/wind.glsl
var windGLSL string

//go:embed assets/shaders/ground.fs
var groundFragment string

// Use the same horizon for sky and distance fog. The key colours describe
// clear weather from midnight to solar noon. Evening runs in reverse.
type lightKey struct {
	hour                             float64
	zenith, horizon, ambient, direct int
}

var lightKeys = []lightKey{
	{0, 0x040b20, 0x465e79, 0x415b84, 0x507298},
	{4, 0x040f2a, 0x465f81, 0x405e8c, 0x4d7092},
	{5, 0x192748, 0x947d88, 0x615f86, 0x575778},
	{5.7, 0x33466d, 0xe29d80, 0x908198, 0x985e55},
	{6.2, 0x4b6888, 0xffc28a, 0x9d9db3, 0xff9556},
	{7.3, 0x6085a4, 0xffdfa7, 0xb3b6c8, 0xffc77f},
	{10, 0x3976a7, 0xd7d9d3, 0xd8dce2, 0xffebc5},
	{14, 0x356fa2, 0xc8d4da, 0xd4dae3, 0xfff2d8},
}

type tone [3]float32

func toneOf(c int) tone {
	v := rgb(c)
	return tone{float32(v.R) / 255, float32(v.G) / 255, float32(v.B) / 255}
}
func (a tone) mix(b tone, t float64) tone {
	for i := range a {
		a[i] += (b[i] - a[i]) * float32(t)
	}
	return a
}
func (a tone) tint(c int) int {
	v := rgb(c)
	return int(float32(v.R)*a[0])<<16 | int(float32(v.G)*a[1])<<8 | int(float32(v.B)*a[2])
}

type atmosphere struct {
	zenith, horizon, ambient, direct, sun, moon tone
	day, rain, cover                            float32
	wetness, fog, storm, lightning              float32
	wind, drift                                 sim.Vec
	bolt                                        tone
	flare, horizonFlash                         [4]float32
}

// Ground fog parameters are the sight limit in metres, the fraction where
// the horizon fade starts and the ground mist extinction per metre.
func (a atmosphere) groundFog(limit float64, winter bool) [3]float32 {
	clearAir := a.day * (1 - a.rain) * float32(smooth((limit-1200)/900))
	start, extinction := .14+.17*clearAir, float32(.011)
	if winter {
		// Winter visibility already accounts for fog. Let low mist carry
		// the near field and reserve the horizon fade for distant targets.
		start += (.62 - start) * float32(smooth(float64(a.fog)/.65))
		extinction = .85 / float32(limit)
	}
	return [3]float32{float32(limit), start, extinction}
}

// Fade through diffuse twilight before changing shadow direction. Under
// dense cloud the vertical sky-occlusion map alone is sufficient.
func (a atmosphere) directionalLight() (tone, float32) {
	transmission := 1 - smooth((float64(a.cover)-.2)/.65)
	elevation := float64(a.sun[1])
	if elevation > 0 {
		warmth := 1 - smooth((elevation-.06)/.62)
		return a.sun, float32(transmission * smooth(elevation/.14) * (1.43 + .28*warmth))
	}
	moon := .22 * (1 - float64(a.day)) * smooth(float64(a.moon[1])/.11) * smooth(-elevation/.09)
	return a.moon, float32(transmission * moon)
}

func skyDirection(az, el float64) tone {
	return tone{float32(math.Sin(az) * math.Cos(el)), float32(math.Sin(el)), float32(-math.Cos(az) * math.Cos(el))}
}
func conditions(w *sim.World, origin sim.Vec) atmosphere {
	h := w.Hour()
	// Solar noon at 14:00, with a sixteen-hour summer day. Keep the
	// midnight crossing continuous even when time is accelerated.
	solar := 14 - math.Abs(math.Remainder(h-14, 24))
	if w.Winter() {
		solar = max(0, 14-1.6*math.Abs(math.Remainder(h-12, 24)))
	}
	met := w.Weather()
	day, rain := w.Daylight(), met.Rain
	var a atmosphere
	for i := 1; i < len(lightKeys); i++ {
		lo, hi := lightKeys[i-1], lightKeys[i]
		if solar > hi.hour {
			continue
		}
		t := (solar - lo.hour) / (hi.hour - lo.hour)
		blend := func(x, y int) tone { return toneOf(x).mix(toneOf(y), t) }
		a.zenith = blend(lo.zenith, hi.zenith)
		a.horizon = blend(lo.horizon, hi.horizon)
		a.ambient = blend(lo.ambient, hi.ambient)
		a.direct = blend(lo.direct, hi.direct)
		break
	}
	overcast := max(met.Cloud, rain, min(1, max(0, (300-w.Visibility())/150))*day)
	// The low western sun warms the land and reddens the horizon.
	dusk := smooth((solar-4.5)/1.4) * (1 - smooth((solar-6.1)/2.8))
	if h > 14 {
		a.zenith = a.zenith.mix(toneOf(0x424579), .57*dusk)
		a.horizon = a.horizon.mix(toneOf(0xff8858), .78*dusk)
		a.ambient = a.ambient.mix(toneOf(0xaf8998), .50*dusk)
		a.direct = a.direct.mix(toneOf(0xff773f), .45*dusk)
	}
	storm := max(met.Storm, .55*met.Blizzard)
	a.wind, a.drift = met.Wind, met.Drift
	a.wetness, a.storm, a.fog = float32(met.Wetness), float32(storm), float32(met.Fog)
	bolt := w.Lightning()
	a.lightning = float32(bolt.Flash)
	a.bolt = skyDirection(bolt.Bearing, .27)
	a.zenith = a.zenith.mix(toneOf(0x0b1626).mix(toneOf(0x536273), day), overcast*.87)
	a.horizon = a.horizon.mix(toneOf(0x3c5066).mix(toneOf(0xc3c6c1), day), overcast*.94)
	a.ambient = a.ambient.mix(toneOf(0xc4ccd3), overcast*day)
	a.zenith = a.zenith.mix(toneOf(0x080f20).mix(toneOf(0x263344), day), storm*.85)
	a.horizon = a.horizon.mix(toneOf(0x263149).mix(toneOf(0x8996a2), day), storm*.86)
	a.ambient = a.ambient.mix(toneOf(0x34415a).mix(toneOf(0x8492a7), day), storm*.91)
	a.cover = float32(overcast)
	a.rain, a.day = float32(rain), float32(day)
	angle := math.Pi * (h - 14) / 12
	a.sun = skyDirection(math.Pi+angle, .7*(.5+math.Cos(angle)))
	if w.Winter() {
		angle = math.Pi * (h - 12) / 12
		a.sun = skyDirection(math.Pi+angle, .7*(math.Cos(angle)-.38))
	}
	a.moon = skyDirection(.82+h*math.Pi/12, .19+.27*math.Sin(h*math.Pi/12))
	if f := w.Flare(); f > 0 {
		// Illuminate a fixed site, never a point attached to the camera.
		index := 0
		if w.Battle.Number == 29 {
			index = 1
		}
		base := w.Battle.Op().Objectives[index].XY.Pos()
		age := float64(w.Tick%1800) * sim.DT
		base = base.Add(sim.V(28*math.Sin(float64(w.Tick/1800)*2.4)+age*2, 36)).Sub(origin)
		a.flare = [4]float32{float32(base.X), float32(61 - age*4), float32(base.Z), float32(f)}
	}
	return a
}

type skyRenderer struct {
	sky, clouds    skyPass
	tracers, count int32
	atlas          rl.Texture2D
	layer          rl.RenderTexture2D
	mobile         bool
}

type skyPass struct {
	shader       rl.Shader
	screen, view int32
	common       lightUniforms
}
type lightUniforms struct {
	horizon, zenith, sun, moon, weather, flare int32
	eye, origin, elapsed, horizonFlash         int32
	climate, drift, bolt                       int32
}

func uniforms(s rl.Shader) lightUniforms {
	loc := func(name string) int32 { return rl.GetShaderLocation(s, name) }
	return lightUniforms{
		climate: loc("climate"), drift: loc("drift"), bolt: loc("bolt"),
		horizonFlash: loc("horizonFlash"), horizon: loc("horizon"), zenith: loc("zenith"), sun: loc("sun"), moon: loc("moon"),
		weather: loc("weather"), flare: loc("flare"), eye: loc("eye"), origin: loc("origin"), elapsed: loc("elapsed"),
	}
}
func (l lightUniforms) set(s rl.Shader, a atmosphere, eye rl.Vector3, origin sim.Vec, seconds float32) {
	rl.SetShaderValue(s, l.horizonFlash, a.horizonFlash[:], rl.ShaderUniformVec4)
	rl.SetShaderValue(s, l.horizon, a.horizon[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(s, l.zenith, a.zenith[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(s, l.sun, a.sun[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(s, l.moon, a.moon[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(s, l.climate, []float32{a.wetness, a.fog, a.storm, a.lightning}, rl.ShaderUniformVec4)
	rl.SetShaderValue(s, l.drift, []float32{float32(a.drift.X), float32(a.drift.Z)}, rl.ShaderUniformVec2)
	rl.SetShaderValue(s, l.bolt, a.bolt[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(s, l.weather, []float32{a.day, a.rain, a.cover}, rl.ShaderUniformVec3)
	rl.SetShaderValue(s, l.flare, a.flare[:], rl.ShaderUniformVec4)
	rl.SetShaderValue(s, l.eye, []float32{eye.X, eye.Y, eye.Z}, rl.ShaderUniformVec3)
	rl.SetShaderValue(s, l.origin, []float32{float32(origin.X), float32(origin.Z)}, rl.ShaderUniformVec2)
	rl.SetShaderValue(s, l.elapsed, []float32{seconds}, rl.ShaderUniformFloat)
}
func newSkyPass(fragment string) skyPass {
	s := loadShader("", atmosphereGLSL+skyViewGLSL+fragment)
	return skyPass{shader: s, screen: rl.GetShaderLocation(s, "screen"), view: rl.GetShaderLocation(s, "viewDir"), common: uniforms(s)}
}

func newSky() skyRenderer {
	mobile := rl.GetVersion() == rl.OpenglEs20 || rl.GetVersion() == rl.OpenglEs30
	steps := "#define CLOUD_STEPS 32\n"
	if mobile {
		steps = "#define CLOUD_STEPS 16\n"
	}
	s := newSkyPass(skyFragment)
	clouds := newSkyPass(steps + cloudsGLSL + cloudsFragment)
	bindCloudSampler(clouds.shader)
	atlas := rl.LoadTextureFromImage(rl.NewImage(cloudAtlas(), atlasWidth, atlasWidth, 1, rl.UncompressedR8g8b8a8))
	rl.SetTextureFilter(atlas, rl.FilterBilinear)
	return skyRenderer{sky: s, clouds: clouds, mobile: mobile, atlas: atlas,
		tracers: rl.GetShaderLocation(s.shader, "tracers[0]"), count: rl.GetShaderLocation(s.shader, "tracerCount")}
}

func (s *skyRenderer) close() {
	if s.layer.ID != 0 {
		rl.UnloadRenderTexture(s.layer)
	}
	rl.UnloadTexture(s.atlas)
	rl.UnloadShader(s.clouds.shader)
	rl.UnloadShader(s.sky.shader)
}

func (s skyPass) set(cam rl.Camera3D, a atmosphere, origin sim.Vec, seconds float32, w, h int32) {
	focal := float32(float64(h) / 2 / math.Tan(float64(cam.Fovy)*math.Pi/360))
	v := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	s.common.set(s.shader, a, cam.Position, origin, seconds)
	rl.SetShaderValue(s.shader, s.screen, []float32{float32(w), float32(h), focal}, rl.ShaderUniformVec3)
	rl.SetShaderValue(s.shader, s.view, []float32{v.X, v.Y, v.Z}, rl.ShaderUniformVec3)
}

// Render before the wet windscreen pass, since EndTextureMode restores
// the window framebuffer. Leave the volume bound for ground lighting.
func (s *skyRenderer) prepare(cam rl.Camera3D, a atmosphere, origin sim.Vec, seconds float32) {
	w, h := cloudResolution(int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), s.mobile)
	if s.layer.Texture.Width != w || s.layer.Texture.Height != h {
		if s.layer.ID != 0 {
			rl.UnloadRenderTexture(s.layer)
		}
		s.layer = rl.LoadRenderTexture(w, h)
		rl.SetTextureFilter(s.layer.Texture, rl.FilterBilinear)
	}
	rl.ActiveTextureSlot(cloudSlot)
	rl.EnableTexture(s.atlas.ID)
	rl.ActiveTextureSlot(0)
	s.clouds.set(cam, a, origin, seconds, w, h)
	rl.BeginTextureMode(s.layer)
	rl.DisableColorBlend()
	rl.BeginShaderMode(s.clouds.shader)
	rl.DrawRectangle(0, 0, w, h, rl.White)
	rl.EndShaderMode()
	rl.EnableColorBlend()
	rl.EndTextureMode()
}

func (s *skyRenderer) draw(cam rl.Camera3D, a atmosphere, origin sim.Vec, seconds float32, front frontLights) {
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	s.sky.set(cam, a, origin, seconds, w, h)
	shader := s.sky.shader
	rl.SetShaderValue(shader, s.count, []float32{float32(front.count)}, rl.ShaderUniformFloat)
	if front.count > 0 {
		rl.SetShaderValueV(shader, s.tracers, front.tracers[:], rl.ShaderUniformVec4, int32(2*front.count))
	}
	rl.BeginShaderMode(shader)
	t := s.layer.Texture
	rl.DrawTexturePro(t, rl.NewRectangle(0, 0, float32(t.Width), float32(t.Height)), rl.NewRectangle(0, 0, float32(w), float32(h)), rl.Vector2{}, 0, rl.White)
	rl.EndShaderMode()
}

func (s *skyRenderer) unbind() {
	rl.ActiveTextureSlot(cloudSlot)
	rl.DisableTexture()
	rl.ActiveTextureSlot(0)
}

// Keep lights behind the viewer as they can still illuminate a visible
// wall. Limit the shader to the four nearest burning ruins or wrecks.
const fireCount = 4

func fireLights(w *sim.World, eye, origin sim.Vec, seconds float64) (lights [fireCount * 4]float32) {
	var distances [fireCount]float64
	add := func(pos sim.Vec, power, phase float64) {
		d := pos.Sub(eye).Len()
		if d >= 110 || power <= 0 {
			return
		}
		for i, other := range distances {
			if lights[i*4+3] != 0 && other <= d {
				continue
			}
			copy(distances[i+1:], distances[i:])
			distances[i] = d
			copy(lights[4*i+4:], lights[4*i:])
			local := pos.Sub(origin)
			flicker := 1 + .115*math.Sin(phase*17) + .065*math.Sin(phase*29)
			lights[4*i], lights[4*i+1], lights[4*i+2] = float32(local.X), 2.6, float32(local.Z)
			lights[4*i+3] = float32(power * flicker * (1 - smooth((d-75)/35)))
			return
		}
	}
	index := 0
	for o := range w.Near(eye, eye, 110) {
		id, smokes := ruinFire(o, index)
		if smokes && id%5 != 0 {
			add(o.Vec, 1.35, seconds+float64(id%97))
		}
		index++
	}
	for _, u := range w.Units {
		age := seconds - float64(u.Destroyed)*sim.DT
		if u.HP > 0 || u.Escaped || u.Arrival > w.Tick || age < 0 || age >= 10 {
			continue
		}
		if !u.Infantry() && !u.Fortification() && u.Role != "GOLIATH" {
			add(u.Pos, 1-smooth((age-8)/2), age+u.Pos.X*.32+u.Pos.Z)
		}
	}
	return lights
}
