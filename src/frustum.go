package main

import (
	"math"
	"trackattack/src/sim"
)

// Plane normals in camera-local horizontal (forward, right) and world
// vertical coordinates. The camera can pitch almost straight down in flight.
type viewPlane struct {
	forward, right, up float64
	horizontal         float64
}

func plane(forward, right, up float64) viewPlane {
	return viewPlane{forward, right, up, math.Hypot(forward, right)}
}

type frustum struct {
	dir           sim.Vec
	height, limit float64
	facadeRange   float64
	planes        [4]viewPlane
}

func newFrustum(eye viewpoint, aspect, limit float64) frustum {
	v := math.Tan(eye.fov * math.Pi / 360)
	h := v * aspect
	s, c := math.Sincos(eye.pitch)
	return frustum{
		dir: sim.Forward(eye.yaw), height: eye.height, limit: limit,
		// In the optics keep a 1.5 m window while it covers at least
		// two pixels at the reference height of 720 px.
		facadeRange: max(1050, 1.5*360/(2*v)),
		planes: [4]viewPlane{
			plane(h*c, 1, h*s), plane(h*c, -1, h*s),
			plane(v*c-s, 0, v*s+c), plane(v*c+s, 0, v*s-c),
		},
	}
}

// Test the whole bounding cylinder, including roofs and the portion of a
// tile in front of the camera when its centre is behind the viewer.
func (f *frustum) visible(delta sim.Vec, radius, height float64) bool {
	if delta.X*delta.X+delta.Z*delta.Z > (f.limit+radius)*(f.limit+radius) {
		return false
	}
	forward := delta.X*f.dir.X + delta.Z*f.dir.Z
	right := delta.Z*f.dir.X - delta.X*f.dir.Z
	for _, p := range f.planes {
		y := -.5 - f.height
		if p.up > 0 {
			y = height - f.height
		}
		if forward*p.forward+right*p.right+y*p.up < -radius*p.horizontal {
			return false
		}
	}
	return true
}
