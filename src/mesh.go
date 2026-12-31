package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"image/color"
	"math"
	"trackattack/src/sim"
)

type point struct{ x, y, z float64 }

func p(x, y, z float64) point     { return point{x, y, z} }
func (a point) add(b point) point { return p(a.x+b.x, a.y+b.y, a.z+b.z) }
func (a point) vec() rl.Vector3   { return rl.NewVector3(float32(a.x), float32(a.y), float32(a.z)) }

func (a point) relative(origin sim.Vec) point {
	return p(a.x-origin.X, a.y, a.z-origin.Z)
}

type mesh struct {
	axis     sim.Vec // horizontal local X, zero for unrotated geometry
	base     sim.Vec // tile centre in world coordinates
	xyz      []float32
	rgba     []byte
	origin   point
	parts    []runningPart
	contacts footprint
	barrel   [2]int // Range of xyz coordinates excluded from the armor overlay.
}

func rgb(hex int) color.RGBA { return color.RGBA{byte(hex >> 16), byte(hex >> 8), byte(hex), 255} }
func shade(c int, f float64) int {
	v := rgb(c)
	ch := func(b byte) int { return int(min(255, float64(b)*f)) }
	return ch(v.R)<<16 | ch(v.G)<<8 | ch(v.B)
}

// Vertex alpha encodes water (0), field row coordinates (16 or 32),
// tree phase (64–191) or ordinary solid surfaces (255).
const (
	waterSurface = 1 << (24 + iota)
	fieldRowsX
	fieldRowsZ
)

func (m *mesh) tri(a, b, c point, tint int) {
	col := rgb(tint)
	switch {
	case tint&waterSurface != 0:
		col.A = 0
	case tint&fieldRowsX != 0:
		col.A = 16
	case tint&fieldRowsZ != 0:
		col.A = 32
	}
	for _, v := range []point{a, b, c} {
		if m.axis != (sim.Vec{}) {
			v.x, v.z = m.axis.X*v.x-m.axis.Z*v.z, m.axis.Z*v.x+m.axis.X*v.z
		}
		q := v.add(m.origin).relative(m.base)
		m.xyz = append(m.xyz, float32(q.x), float32(q.y), float32(q.z))
		m.rgba = append(m.rgba, col.R, col.G, col.B, col.A)
	}
}
func (m *mesh) quad(a, b, c, d point, tint int) {
	m.tri(a, b, c, tint)
	m.tri(a, c, d, tint)
}
func (m *mesh) box(x, y, z, w, h, d float64, tint int) {
	m.taper(x, y, z, w, h, d, w, d, 0, tint)
}

// y is the base. The smaller upper rectangle can be shifted along the hull.
func (m *mesh) taper(x, y, z, w, h, d, tw, td, dz float64, tint int) {
	a, b, c, e := p(x-w/2, y, z-d/2), p(x+w/2, y, z-d/2), p(x+w/2, y, z+d/2), p(x-w/2, y, z+d/2)
	y += h
	z += dz
	f, g, i, j := p(x-tw/2, y, z-td/2), p(x+tw/2, y, z-td/2), p(x+tw/2, y, z+td/2), p(x-tw/2, y, z+td/2)
	m.quad(a, b, c, e, tint)
	m.quad(f, j, i, g, tint)
	m.quad(a, f, g, b, tint)
	m.quad(b, g, i, c, tint)
	m.quad(c, i, j, e, tint)
	m.quad(e, j, f, a, tint)
}
func (m *mesh) frustum(x, y, z, r, top, h float64, n int, tint int) {
	at := func(j int, r, dy float64) point {
		a := 2 * math.Pi * float64(j) / float64(n)
		return p(x+r*math.Cos(a), y+dy, z+r*math.Sin(a))
	}
	for j := range n {
		a, b, c, d := at(j, r, 0), at(j, top, h), at(j+1, top, h), at(j+1, r, 0)
		m.quad(a, b, c, d, tint)
		m.tri(p(x, y+h, z), c, b, tint)
	}
}
func (m mesh) upload() rl.Model {
	n := int32(len(m.xyz) / 3)
	uv := make([]float32, 2*n)
	obj := rl.Mesh{VertexCount: n, TriangleCount: n / 3, Vertices: &m.xyz[0], Colors: &m.rgba[0], Texcoords: &uv[0]}
	if pivots := m.runningGear(uv); pivots != nil {
		obj.Normals = &pivots[0]
	}
	rl.UploadMesh(&obj, false)
	// Raylib owns the GPU buffers. Go owns the CPU slices.
	obj.Normals = nil
	obj.Vertices = nil
	obj.Colors = nil
	obj.Texcoords = nil
	return rl.LoadModelFromMesh(obj)
}
