package main

import (
	_ "embed"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed assets/shaders/spatter.fs
var spatterFragment string

const maxFlecks = 96

// Positions are fractions of the aperture. A mark moves with the glass,
// including recoil and head movement, independently of magnification.
type fleck struct {
	kind                 int
	x, y, size, angle    float64
	start, life, opacity float64
	seed, wet, metal     uint8
	bounces              bool
}

type lensSpatter struct {
	unit     *sim.Unit
	marks    []fleck
	shader   rl.Shader
	aperture apertureUniforms
	daylight int32
}

func (s *scene) updateEffects(w *sim.World, o optics, dt float64) {
	s.fx.update(w, dt)
	u := w.Player()
	d := &s.glass.spatter
	if d.unit != u {
		d.unit = u
		d.marks = d.marks[:0]
	}
	now := float64(w.Tick) * sim.DT
	d.marks = slices.DeleteFunc(d.marks, func(m fleck) bool { return now >= m.start+m.life })
	if len(w.Events) == 0 || s.observing || s.transition.active() || !u.IsTank() || u.HP <= 0 {
		return
	}
	lens := s.lensWindow(u, o, s.tankView(w, o))
	if lens.kind == 0 {
		return
	}
	yaw := o.direction(u).Yaw
	for i, e := range w.Events {
		d.impact(w, e, lens.kind, yaw, uint64(i))
	}
}

// Use contact rather than damage. The impact event also exists for a stopped
// round, a ricochet and a shot that falls short of the hull.
func (d *lensSpatter) impact(w *sim.World, e sim.Event, kind int, yaw float64, sequence uint64) {
	if (!e.Impact && !e.Blast) || e.Water || e.Soft || e.Phosphorus || e.Debris != nil {
		return
	}
	at := w.Player().Pos
	delta := e.To.Sub(at)
	distance := math.Hypot(delta.Len(), max(0, e.EndY-3))
	// Small arms throw grit a few metres. Allow a wider spray from
	// explosive rounds and heavy artillery.
	power := math.Sqrt(impactPower(e))
	reach := 5 + 13*power
	if distance >= reach || w.DebrisBlocked(at, e.To) {
		return
	}
	bearing := delta.Heading() - yaw
	if delta.Len() < .5 {
		bearing = e.From.Sub(at).Heading() - yaw
	}
	strength := min(1, power) * (1 - smooth(distance/reach)) * (.76 + .24*math.Cos(bearing))
	if strength < .055 {
		return
	}

	met := w.Weather()
	wet := met.Wetness
	if e.Metal || e.EndY > .3 {
		wet = 0
	}
	rng := rand.New(rand.NewPCG(uint64(w.Tick), sequence+1))
	r := rng.Float64
	n := 3 + int(21*strength)
	// Shed older marks under sustained fire to keep the view usable.
	if extra := len(d.marks) + n - maxFlecks; extra > 0 {
		d.marks = slices.Delete(d.marks, 0, extra)
	}
	for i := range n {
		// The heaviest clumps arrive from the impact side. Smaller grains
		// spread farther and most bounce away immediately.
		size := .15 + .46*r()*r()
		x := .64*math.Sin(bearing) + 1.45*(r()-.5)
		y := -.31 + 1.6*(r()-.5)
		if e.Metal {
			y += .27
		}
		if dist := math.Hypot(x, y); dist > 1 {
			x *= .91 / dist
			y *= .91 / dist
		}
		if math.Hypot(x, y) < .32 {
			x += math.Copysign(.34, x)
		}
		m := fleck{
			kind: kind, x: x, y: y, size: size * (.6 + .64*strength), angle: r() * 360,
			start:   float64(w.Tick)*sim.DT + .016*distance + .085*r(),
			life:    (1.8 + 2.4*r() + 2.1*wet) / (1 + 1.3*met.Rain),
			opacity: (.54 + .43*r()) * (.63 + .37*strength),
			seed:    uint8(rng.IntN(256)), wet: uint8(255 * wet), bounces: i%2 != 0,
		}
		if e.Metal {
			m.metal = 255
			m.size *= .64
			m.life *= .51
		}
		if m.bounces {
			m.size *= .53
			m.life = .16 + .18*r()
		}
		d.marks = append(d.marks, m)
	}
}

func (d *lensSpatter) init() {
	d.shader = loadShader("", noiseGLSL+apertureGLSL+spatterFragment)
	d.aperture = apertureLocations(d.shader)
	d.daylight = rl.GetShaderLocation(d.shader, "daylight")
}

func (d *lensSpatter) close() {
	if d.shader.ID != 0 {
		rl.UnloadShader(d.shader)
	}
}

func (d *lensSpatter) draw(world rl.Texture2D, v lensWindow, seconds float64, light atmosphere, winter bool) {
	if v.kind == 0 || len(d.marks) == 0 {
		return
	}
	snow := float32(0)
	if winter {
		snow = 1
	}
	d.aperture.set(d.shader, v)
	rl.SetShaderValue(d.shader, d.daylight, []float32{light.day, snow}, rl.ShaderUniformVec2)
	rl.BeginShaderMode(d.shader)
	width, height := v.width, v.height
	switch v.kind {
	case binocularLens:
		width += v.bevel
	case commanderGoggles:
		width, height = float64(world.Width)/(2*float64(scale)), float64(world.Height)/(2*float64(scale))
	}
	src := rl.NewRectangle(0, 0, float32(world.Width), float32(world.Height))
	for _, m := range d.marks {
		t := seconds - m.start
		if m.kind != v.kind || t < 0 || t >= m.life {
			continue
		}
		f := t / m.life
		alpha := m.opacity * smooth(t/.025) * (1 - smooth((f-.28)/.72))
		x, y := m.x, m.y
		if m.bounces {
			y += 1.55*t - 13*t*t
			x += .65 * x * t
		} else {
			y -= float64(m.wet) / 255 * .14 * f * f
		}
		pos := xy(640+v.x+x*width, 360-v.y-y*height)
		size := float32(m.size*height*(.73+.27*smooth(t/.065))) * scale
		dst := rl.NewRectangle(pos.X, pos.Y, size, size)
		data := color.RGBA{m.seed, m.wet, m.metal, uint8(255 * alpha)}
		rl.DrawTexturePro(world, src, dst, rl.NewVector2(size/2, size/2), float32(m.angle), data)
	}
	rl.EndShaderMode()
}
