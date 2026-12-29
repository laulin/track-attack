package main

import (
	_ "embed"
	"image/color"
	"math"
	"math/rand/v2"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed assets/shaders/rain_glass.fs
var glassFragment string

//go:embed assets/shaders/gun_sight.fs
var gunSightFragment string

type sceneGlass struct {
	sight    rl.Shader
	lens     int32
	frame    rl.RenderTexture2D
	rain     rl.Shader
	daylight int32
}

func (g *sceneGlass) close() {
	if g.sight.ID != 0 {
		rl.UnloadShader(g.sight)
	}
	if g.frame.ID != 0 {
		rl.UnloadRenderTexture(g.frame)
	}
	if g.rain.ID != 0 {
		rl.UnloadShader(g.rain)
	}
}

// Rain and the gun sight share one world texture. The cab, reticle and
// instruments are drawn later and stay sharp.
func (g *sceneGlass) begin() {
	width, height := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	if g.frame.Texture.Width != width || g.frame.Texture.Height != height {
		if g.frame.ID != 0 {
			rl.UnloadRenderTexture(g.frame)
		}
		g.frame = rl.LoadRenderTexture(width, height)
		rl.SetTextureFilter(g.frame.Texture, rl.FilterBilinear)
	}
	rl.BeginTextureMode(g.frame)
	rl.ClearBackground(rl.Black)
}

func glassExposure(view int) float64 {
	switch view {
	case sim.Mounted:
		return 1
	case sim.Glasses:
		return .56
	default:
		return .32
	}
}

func (t transition) exposure(view int) float64 {
	to := glassExposure(view)
	if !t.active() {
		return to
	}
	progress := t.elapsed / t.duration
	from := glassExposure(t.view)
	if t.flight {
		return from*(1-smooth(progress*4)) + to*smooth(4*progress-3)
	}
	return from + (to-from)*smooth(progress)
}

type bead struct{ x, y, radius, trail, phase, opacity float64 }

// Derive each impact from simulation time. Zooming, pausing and opening
// the map don't reset the pattern or consume the combat random stream.
func glassDrops(seconds, aspect, exposure, rain float64, draw func(bead)) {
	for i := range int(320 * aspect / (16. / 9)) {
		moving := i%5 == 0
		period := 2.8 + float64(i*59%97)*.034
		cycle, age := math.Modf(seconds/period + float64(i)*.618034)
		rng := rand.New(rand.NewPCG(uint64(i+1), uint64(cycle)))
		density := smooth((rain*(.24+.76*exposure) - rng.Float64()) * 10)
		if density == 0 {
			continue
		}
		b := bead{x: rng.Float64() * 720 * aspect, y: rng.Float64() * 720, phase: rng.Float64(), radius: 1.5 + 2.35*rng.Float64()}
		if moving {
			b.radius += 2 + 4*rng.Float64()
			b.y = b.y*1.14 - 130
			// Surface tension pins a fresh drop until it grows heavy enough.
			slide := max(0, (age-.13)/.87)
			fall := slide * slide * (180 + 480*rng.Float64())
			fall += 5 * math.Sin(fall*.13)
			b.y += fall
			b.trail = min(fall/b.radius, 9+14*rng.Float64())
		}
		b.radius *= .69 + .31*exposure
		b.opacity = density * smooth(age*18) * smooth((1-age)*5) * (.31 + .63*exposure) * smooth(exposure/.32)
		// Keep the central aiming area legible through the shower.
		b.opacity *= .32 + .68*smooth(math.Hypot(b.x-360*aspect, b.y-360)/86)
		if b.y+b.radius*2 > 0 && b.y-(b.trail+2)*b.radius < 720 {
			draw(b)
		}
	}
}

func (g *sceneGlass) end(seconds, exposure float64, light atmosphere, radius float64) {
	rl.EndTextureMode()
	tex := g.frame.Texture
	w, h := float32(tex.Width), float32(tex.Height)
	if radius > 0 {
		if g.sight.ID == 0 {
			g.sight = loadShader("", gunSightFragment)
			g.lens = rl.GetShaderLocation(g.sight, "lens")
		}
		rl.SetShaderValue(g.sight, g.lens, []float32{float32(radius) * scale, lensEdge}, rl.ShaderUniformVec2)
		rl.BeginShaderMode(g.sight)
	}
	rl.DrawTextureRec(tex, rl.NewRectangle(0, 0, w, -h), rl.Vector2{}, rl.White)
	if radius > 0 {
		rl.EndShaderMode()
	}
	if light.rain <= 0 || exposure <= 0 {
		return
	}
	if g.rain.ID == 0 {
		g.rain = loadShader("", glassFragment)
		g.daylight = rl.GetShaderLocation(g.rain, "daylight")
	}
	rl.SetShaderValue(g.rain, g.daylight, []float32{light.day}, rl.ShaderUniformFloat)
	rl.BeginShaderMode(g.rain)
	scale := float64(h) / 720
	glassDrops(seconds, float64(w/h), exposure, float64(light.rain), func(b bead) {
		r := b.radius * scale
		rect := rl.NewRectangle(float32(b.x*scale-2*r), float32(b.y*scale-(1.7+b.trail)*r), float32(4*r), float32((3.4+b.trail)*r))
		data := color.RGBA{R: uint8(255 * b.phase), G: uint8(255 * b.trail / 24), B: uint8(255 * b.radius / 16), A: uint8(255 * b.opacity)}
		rl.DrawTexturePro(tex, rl.NewRectangle(0, 0, w, h), rect, rl.Vector2{}, 0, data)
	})
	rl.EndShaderMode()
}
