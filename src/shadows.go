package main

import (
	"math"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Orthographic projection along the light onto the XZ plane. Encoding
// height as depth keeps the full precision for this flat theatre, even
// at low sun angles. The closest surface to the light is the highest.
const shadowVertex = `
uniform vec4 projection; // centre.xz, width, metres per texel
uniform vec2 slope;
void main(){
    vec3 p=(matModel*vec4(animatedPosition(),1.)).xyz;
    vec2 uv=(p.xz-p.y*slope-projection.xy)/projection.z;
    gl_Position=vec4(uv*2.,1.-(p.y+2.)/20.,1.);
}`

type shadowLayer struct {
	target             rl.RenderTexture2D
	width              float64
	sampler, transform int32
	overhead           bool
}

type shadowMaps struct {
	depth                                      rl.Shader
	projection, slope, direction, wind, travel int32
	layers                                     [3]shadowLayer
	casting                                    bool
	casterRange                                float64
}

func newShadowMaps(shader rl.Shader) shadowMaps {
	depth := loadShader(windGLSL+shadowVertex, "void main(){}")
	if depth.ID == 0 || depth.ID == rl.GetShaderIdDefault() {
		return shadowMaps{}
	}
	depth.UpdateLocation(rl.ShaderLocMatrixModel, rl.GetShaderLocation(depth, "matModel"))
	maps := shadowMaps{
		depth:      depth,
		wind:       rl.GetShaderLocation(depth, "treeWind"),
		travel:     rl.GetShaderLocation(depth, "vehicleTravel"),
		projection: rl.GetShaderLocation(depth, "projection"),
		slope:      rl.GetShaderLocation(depth, "slope"),
		direction:  rl.GetShaderLocation(shader, "shadowSlope"),
	}
	for i, spec := range [...]struct {
		name  string
		size  int32
		width float64
	}{
		{"near", 1536, 96}, {"far", 1536, 512}, {"overhead", 1024, 144},
	} {
		f := rl.RenderTexture2D{ID: rl.LoadFramebuffer()}
		if f.ID == 0 {
			maps.close()
			return shadowMaps{}
		}
		f.Texture.Width, f.Texture.Height = spec.size, spec.size
		f.Depth.ID = rl.LoadTextureDepth(spec.size, spec.size, false)
		rl.FramebufferAttach(f.ID, f.Depth.ID, rl.AttachmentDepth, rl.AttachmentTexture2d, 0)
		maps.layers[i] = shadowLayer{
			target: f, width: spec.width, overhead: spec.name == "overhead",
			sampler:   rl.GetShaderLocation(shader, spec.name+"Depth"),
			transform: rl.GetShaderLocation(shader, spec.name+"Map"),
		}
		if f.Depth.ID == 0 || !rl.FramebufferComplete(f.ID) {
			maps.close()
			return shadowMaps{}
		}
		if maps.layers[i].overhead {
			rl.SetTextureFilter(f.Depth, rl.FilterBilinear)
		}
	}
	rl.EnableShader(shader.ID)
	for i, l := range maps.layers {
		rl.SetUniform(l.sampler, []int32{shadowSlot + int32(i)}, int32(rl.ShaderUniformInt), 1)
	}
	rl.DisableShader()
	return maps
}

func (m *shadowMaps) close() {
	for _, l := range m.layers {
		if l.target.ID != 0 {
			rl.UnloadRenderTexture(l.target)
		}
	}
	if m.depth.ID != 0 {
		rl.UnloadShader(m.depth)
	}
}

// Keep shadow texels fixed in absolute map coordinates while the camera
// moves and the main pass rebases the terrain around the viewer.
func shadowProjection(pos, origin sim.Vec, width float64, size int32) [4]float32 {
	step := width / float64(size)
	return [4]float32{
		float32(math.Round(pos.X/step)*step - origin.X),
		float32(math.Round(pos.Z/step)*step - origin.Z),
		float32(width), float32(step),
	}
}

func (s *scene) castShadows(w *sim.World, eye viewpoint, source tone, power float32) {
	m := &s.shadows
	if m.depth.ID == 0 {
		return
	}
	y := max(.14, source[1])
	slope := [2]float32{source[0] / y, source[2] / y}
	rl.SetShaderValue(s.shader, m.direction, slope[:], rl.ShaderUniformVec2)
	m.casterRange = 0
	m.casting = true
	for i := range m.layers {
		l := &m.layers[i]
		direction := slope
		if l.overhead {
			direction = [2]float32{}
		} else if power == 0 {
			continue
		}
		params := shadowProjection(eye.pos, s.origin, l.width, l.target.Texture.Width)
		rl.SetShaderValue(s.shader, l.transform, params[:], rl.ShaderUniformVec4)
		rl.BeginTextureMode(l.target)
		rl.ClearBackground(rl.White)
		rl.EnableDepthTest()
		rl.DisableBackfaceCulling()
		rl.SetShaderValue(m.depth, m.projection, params[:], rl.ShaderUniformVec4)
		rl.SetShaderValue(m.depth, m.slope, direction[:], rl.ShaderUniformVec2)
		// The tallest church spires can cast into the frame from behind us.
		radius := l.width*math.Sqrt(.5) + 30*math.Hypot(float64(direction[0]), float64(direction[1]))
		m.casterRange = max(m.casterRange, radius)
		s.drawWorld(w, eye, frustum{limit: radius, facadeRange: 1050})
		rl.EnableBackfaceCulling()
		rl.DisableDepthTest()
		rl.EndTextureMode()
	}
	m.casting = false
}

// DrawMesh manages the material's own textures. Reserve separate units for
// the depth maps so that the immediate-mode batches cannot overwrite them.
const shadowSlot = 8

func (m *shadowMaps) bind() {
	if m.depth.ID == 0 {
		return
	}
	for i, l := range m.layers {
		rl.ActiveTextureSlot(shadowSlot + int32(i))
		rl.EnableTexture(l.target.Depth.ID)
	}
	rl.ActiveTextureSlot(0)
}

func (m *shadowMaps) unbind() {
	if m.depth.ID == 0 {
		return
	}
	for i := range m.layers {
		rl.ActiveTextureSlot(shadowSlot + int32(i))
		rl.DisableTexture()
	}
	rl.ActiveTextureSlot(0)
}

func (s *scene) worldShader() rl.Shader {
	if s.shadows.casting {
		return s.shadows.depth
	}
	return s.shader
}

// Raylib has already transformed immediate-mode vertices into world
// coordinates. Reset the model matrix left behind by the last DrawMesh.
func (s *scene) beginWorldBatch() {
	sh := s.worldShader()
	rl.SetShaderValueMatrix(sh, sh.GetLocation(rl.ShaderLocMatrixModel), rl.MatrixIdentity())
	rl.BeginShaderMode(sh)
}
