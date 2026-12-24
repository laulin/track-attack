package main

import (
	_ "embed"
	"math"
	"math/rand/v2"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed assets/shaders/clouds.glsl
var cloudsGLSL string

//go:embed assets/shaders/clouds.fs
var cloudsFragment string

// A periodic volume shared by all missions. Each tile holds two consecutive
// horizontal slices so a single bilinear fetch plus a mix gives trilinear
// filtering on both desktop GL and ES. Duplicate the far edges for wrapping.
const (
	volumeSize = 64
	tileWidth  = volumeSize + 1
	atlasWidth = 8 * tileWidth
)

var cloudAtlas = sync.OnceValue(func() []byte {
	rng := rand.New(rand.NewPCG(314, 159))
	type cell struct{ x, y, z, value float64 }
	var grid [8][8][8]cell
	for y := range grid {
		for z := range grid[y] {
			for x := range grid[y][z] {
				grid[y][z][x] = cell{rng.Float64(), rng.Float64(), rng.Float64(), rng.Float64()}
			}
		}
	}
	// Broad changes in humidity and the distance to the nearest droplet
	// centre (Worley noise) control the banks and their rounded lobes.
	sample := func(x, y, z int) (byte, byte) {
		i, j, k := x/8, y/8, z/8
		u, v, w := float64(x%8)/8, float64(y%8)/8, float64(z%8)/8
		d2 := 1.
		for dy := -1; dy <= 1; dy++ {
			for dz := -1; dz <= 1; dz++ {
				for dx := -1; dx <= 1; dx++ {
					c := grid[(j+dy)&7][(k+dz)&7][(i+dx)&7]
					a, b, d := c.x+float64(dx)-u, c.y+float64(dy)-v, c.z+float64(dz)-w
					d2 = min(d2, a*a+b*b+d*d)
				}
			}
		}
		u, v, w = smooth(u), smooth(v), smooth(w)
		row := func(y, z int) float64 {
			r := &grid[y&7][z&7]
			return r[i&7].value*(1-u) + r[(i+1)&7].value*u
		}
		layer := func(y int) float64 { return row(y, k)*(1-w) + row(y, k+1)*w }
		return byte(255 * (layer(j)*(1-v) + layer(j+1)*v)), byte(255 * (1 - math.Sqrt(d2)))
	}
	data := make([]byte, atlasWidth*atlasWidth*4)
	for y := range volumeSize {
		offset := func(slice int) int { return 4 * tileWidth * (slice/8*atlasWidth + slice%8) }
		current, previous := offset(y), offset((y+volumeSize-1)%volumeSize)
		for z := range tileWidth {
			for x := range tileWidth {
				a, b := sample(x, y, z)
				p := 4 * (z*atlasWidth + x)
				data[current+p], data[current+p+1] = a, b
				data[previous+p+2], data[previous+p+3] = a, b
			}
		}
	}
	return data
})

// Keep the noise volume clear of the material and shadow texture units.
const cloudSlot = shadowSlot + 3

func bindCloudSampler(shader rl.Shader) {
	rl.EnableShader(shader.ID)
	rl.SetUniform(rl.GetShaderLocation(shader, "cloudAtlas"), []int32{cloudSlot}, int32(rl.ShaderUniformInt), 1)
	rl.DisableShader()
}

func cloudResolution(w, h int32, mobile bool) (int32, int32) {
	limit := 960.
	if mobile {
		limit = 480
	}
	scale := min(.5, limit/float64(w), limit*9/16/float64(h))
	return max(1, int32(float64(w)*scale)), max(1, int32(float64(h)*scale))
}
