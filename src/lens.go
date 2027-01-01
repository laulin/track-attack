package main

import (
	_ "embed"
	"math"
	"math/rand/v2"
	"sync"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	binocularLens    = 1
	gunLens          = 2
	driverLens       = 3
	commanderGoggles = 4
)

// Dimensions on the instrument plane, with the origin at screen centre and Y up.
type lensWindow struct {
	kind                       int
	x, y, width, height, bevel float64
}

func (s *scene) lensWindow(u *sim.Unit, o optics, v tankView) lensWindow {
	if s.observing {
		return lensWindow{}
	}
	if !s.transition.active() {
		if o.view == sim.Glasses {
			return lensWindow{binocularLens, 0, 0, binocularRadius, binocularRadius, binocularOffset}
		}
		if o.view == sim.Mounted && u.IsTank() && u.HP > 0 {
			return lensWindow{kind: commanderGoggles}
		}
	}
	if v.unit == nil || v.unit.Scope {
		return lensWindow{}
	}
	z := eyeDistance / v.distance
	if v.gunner {
		return lensWindow{gunLens, -v.x * z, -v.y * z, lensRadius * z, lensRadius * z, 0}
	}
	l := interiorFor(modelID(v.unit))
	return lensWindow{driverLens, -v.x * z, (portCenter - v.y) * z, l.width * z, l.height * z, l.bevel * z}
}

// The texture stays on the glass as the landscape moves. Its channels hold
// dust, hairline scratches and the larger patches of cleaning residue.
const wearSize = 1024

var lensWear = sync.OnceValue(func() []byte {
	pixels := make([]byte, wearSize*wearSize*3)
	rng := rand.New(rand.NewPCG(1944, 1945))
	r := rng.Float64
	spot := func(channel int, x, y, radius, opacity float64) {
		for j := max(0, int(y-radius)); j <= min(wearSize-1, int(y+radius)); j++ {
			for i := max(0, int(x-radius)); i <= min(wearSize-1, int(x+radius)); i++ {
				dx, dy := float64(i)-x, float64(j)-y
				falloff := 1 - (dx*dx+dy*dy)/(radius*radius)
				if falloff <= 0 {
					continue
				}
				index := 3*(j*wearSize+i) + channel
				pixels[index] = max(pixels[index], byte(255*opacity*falloff*falloff))
			}
		}
	}
	// A soft print surrounded by much smaller, irregular dried specks.
	for range 170 {
		x, y := r()*wearSize, r()*wearSize
		size := 8 + 48*r()
		spot(2, x, y, size, .2+.7*r())
		for range 22 {
			dx, dy := rng.NormFloat64()*size, rng.NormFloat64()*size
			spot(0, x+dx, y+dy, 1.1+5.9*math.Pow(r(), 5), .2+.8*r())
		}
	}
	// Wiping grit leaves groups of slightly curved, tapering grooves.
	for range 88 {
		x, y := r()*wearSize, r()*wearSize
		sn, cs := math.Sincos(r() * math.Pi)
		bend := 12*r() - 6
		for n := range 1 + rng.IntN(3) {
			length := (14 + 165*math.Pow(r(), 2)) / (1 + .6*float64(n))
			offset := float64(n) * (1 + 6*r())
			strength := (.35 + .65*r()) / (1 + .5*float64(n))
			for d := 0.; d < length; d += .5 {
				t := d / length
				side := offset + bend*t*t
				spot(1, x+d*cs-side*sn, y+d*sn+side*cs, 1.32, strength*4*t*(1-t)*(.66+.34*r()))
			}
		}
	}
	return pixels
})

// Project a sky direction into the same bottom-up texture coordinates as
// sky_view.glsl. Radius is angular and grows with the optical magnification.
func (v viewpoint) glareSource(dir tone, aspect, radius float64, strength float32) [4]float32 {
	if strength <= 0 {
		return [4]float32{}
	}
	sy, cy := math.Sincos(v.yaw)
	sp, cp := math.Sincos(v.pitch)
	x, y, z := float64(dir[0]), float64(dir[1]), float64(dir[2])
	forward := sy*x - cy*z
	depth := cp*forward + sp*y
	if depth <= 0 {
		return [4]float32{}
	}
	focal := .5 / math.Tan(v.fov*math.Pi/360)
	u := .5 + (cy*x+sy*z)*focal/(depth*aspect)
	t := .5 + (cp*y-sp*forward)*focal/depth
	if u <= 0 || u >= 1 || t <= 0 || t >= 1 {
		return [4]float32{}
	}
	return [4]float32{float32(u), float32(t), float32(radius * focal), strength}
}

// Match the disc sizes and horizon fades in sky.fs. Flare coordinates
// are relative to the camera origin on the ground, unlike the sky directions.
func (v viewpoint) skyGlare(a atmosphere, aspect float64) (sun, moon, flare [4]float32) {
	sun = v.glareSource(a.sun, aspect, .023, 1.18*(1-a.cover)*float32(smooth((float64(a.sun[1])+.04)/.08)))
	moon = v.glareSource(a.moon, aspect, .023, .47*(1-a.day)*float32(smooth((float64(a.moon[1])+.02)/.06)))
	f := a.flare
	flare = v.glareSource(tone{f[0], f[1] - float32(v.height), f[2]}, aspect, .009, f[3])
	return
}

//go:embed assets/shaders/aperture.glsl
var apertureGLSL string

//go:embed assets/shaders/scatter.fs
var scatterFragment string

//go:embed assets/shaders/glare.fs
var glareFragment string

type apertureUniforms struct {
	window, shape int32
}

func apertureLocations(shader rl.Shader) apertureUniforms {
	return apertureUniforms{rl.GetShaderLocation(shader, "windowRect"), rl.GetShaderLocation(shader, "lensShape")}
}

func (a apertureUniforms) set(shader rl.Shader, v lensWindow) {
	rl.SetShaderValue(shader, a.shape, []float32{float32(v.kind), float32(v.bevel) * scale, lensEdge}, rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, a.window, []float32{float32(v.x) * scale, float32(v.y) * scale, float32(v.width) * scale, float32(v.height) * scale}, rl.ShaderUniformVec4)
}

type lensSurface struct {
	wear                                    rl.Texture2D
	light, glare                            rl.RenderTexture2D
	scatter, bloom                          rl.Shader
	sightWindow, scatterWindow, glareWindow apertureUniforms
	wearMap, lightMap, step                 int32
	worldMap, sun, moon, flare              int32
}

func (l *lensSurface) init(shader rl.Shader) {
	l.sightWindow = apertureLocations(shader)
	l.wearMap = rl.GetShaderLocation(shader, "wearMap")
	l.lightMap = rl.GetShaderLocation(shader, "lightMap")
	l.scatter = loadShader("", apertureGLSL+scatterFragment)
	l.scatterWindow = apertureLocations(l.scatter)
	l.step = rl.GetShaderLocation(l.scatter, "sampleStep")
	l.bloom = loadShader("", apertureGLSL+glareFragment)
	l.glareWindow = apertureLocations(l.bloom)
	l.worldMap = rl.GetShaderLocation(l.bloom, "worldMap")
	l.sun = rl.GetShaderLocation(l.bloom, "sunSource")
	l.moon = rl.GetShaderLocation(l.bloom, "moonSource")
	l.flare = rl.GetShaderLocation(l.bloom, "flareSource")
}

func (l *lensSurface) close() {
	if l.wear.ID != 0 {
		rl.UnloadTexture(l.wear)
	}
	if l.scatter.ID != 0 {
		rl.UnloadShader(l.scatter)
		rl.UnloadShader(l.bloom)
		rl.UnloadRenderTexture(l.light)
		rl.UnloadRenderTexture(l.glare)
	}
}

// Gather visible highlights before drawing any instruments or UI. Each sample
// covers about eight pixels at 720p, independently of the display resolution.
func (l *lensSurface) prepare(world rl.Texture2D, eye viewpoint, a atmosphere, lens lensWindow) {
	if lens.kind != 0 && l.wear.ID == 0 {
		l.wear = rl.LoadTextureFromImage(rl.NewImage(lensWear(), wearSize, wearSize, 1, rl.UncompressedR8g8b8))
		rl.GenTextureMipmaps(&l.wear)
		rl.SetTextureFilter(l.wear, rl.FilterTrilinear)
	}
	w, h := float32(world.Width), float32(world.Height)
	width, height := max(1, int32(w/(8*scale))), max(1, int32(h/(8*scale)))
	for _, target := range []*rl.RenderTexture2D{&l.light, &l.glare} {
		if target.Texture.Width == width && target.Texture.Height == height {
			continue
		}
		if target.ID != 0 {
			rl.UnloadRenderTexture(*target)
		}
		*target = rl.LoadRenderTexture(width, height)
		rl.SetTextureFilter(target.Texture, rl.FilterBilinear)
		rl.SetTextureWrap(target.Texture, rl.WrapClamp)
	}
	dst := rl.NewRectangle(0, 0, float32(width), float32(height))
	rl.BeginTextureMode(l.light)
	rl.DisableColorBlend()
	l.scatterWindow.set(l.scatter, lens)
	rl.SetShaderValue(l.scatter, l.step, []float32{1 / dst.Width, 1 / dst.Height}, rl.ShaderUniformVec2)
	rl.BeginShaderMode(l.scatter)
	rl.DrawTexturePro(world, rl.NewRectangle(0, 0, w, -h), dst, rl.Vector2{}, 0, rl.White)
	rl.EndShaderMode()
	rl.EnableColorBlend()
	rl.EndTextureMode()

	sun, moon, flare := eye.skyGlare(a, float64(w/h))
	rl.BeginTextureMode(l.glare)
	l.glareWindow.set(l.bloom, lens)
	rl.SetShaderValue(l.bloom, l.sun, sun[:], rl.ShaderUniformVec4)
	rl.SetShaderValue(l.bloom, l.moon, moon[:], rl.ShaderUniformVec4)
	rl.SetShaderValue(l.bloom, l.flare, flare[:], rl.ShaderUniformVec4)
	rl.BeginShaderMode(l.bloom)
	rl.SetShaderValueTexture(l.bloom, l.worldMap, world)
	rl.DrawTexturePro(l.light.Texture, rl.NewRectangle(0, 0, dst.Width, -dst.Height), dst, rl.Vector2{}, 0, rl.White)
	rl.EndShaderMode()
	rl.EndTextureMode()
}

func (l *lensSurface) bind(shader rl.Shader, v lensWindow) {
	l.sightWindow.set(shader, v)
	if v.kind == 0 {
		return
	}
	rl.SetShaderValueTexture(shader, l.wearMap, l.wear)
	rl.SetShaderValueTexture(shader, l.lightMap, l.light.Texture)
}
