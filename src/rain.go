package main

import (
	"math"
	"math/rand"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Wrap a fixed field around the observer. Drops move in world coordinates
// and use the scene depth buffer, including the roof and the mounted gun.
type drop struct{ x, y, z, speed float64 }

var shower = func() []drop {
	r := rand.New(rand.NewSource(1944))
	drops := make([]drop, 3800)
	for i := range drops {
		drops[i] = drop{40 * r.Float64(), 15 * r.Float64(), 40 * r.Float64(), 8 + r.Float64()*5}
	}
	return drops
}()

func rainfall(cam rl.Camera3D, origin sim.Vec, seconds float64, a atmosphere) {
	if a.rain <= 0 {
		return
	}
	dir := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	brightness := float64(a.rain) * (.38 + .62*float64(a.day))
	tanV := math.Tan(float64(cam.Fovy) * math.Pi / 360)
	tanH := tanV * float64(rl.GetScreenWidth()) / float64(rl.GetScreenHeight())
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(dir, cam.Up))
	up := rl.Vector3CrossProduct(right, dir)
	tail := min(.025, float64(cam.Fovy)*.001)
	wind := a.wind.Mul(.69)
	drift := a.drift.Mul(.69)
	for _, d := range shower {
		x := math.Remainder(d.x+drift.X-origin.X, 40)
		z := math.Remainder(d.z+drift.Z-origin.Z, 40)
		y := math.Mod(d.y+15-math.Mod(d.speed*seconds, 15), 15)
		depth := x*float64(dir.X) + z*float64(dir.Z) + (y-float64(cam.Position.Y))*float64(dir.Y)
		if depth < 1.6 || depth > 20 || x*x+z*z > 400 {
			continue
		}
		alpha := brightness * max(0, min(1, (20-depth)/6)) * (.17 + .28*depth/20)
		if math.Abs(x*float64(right.X)+z*float64(right.Z)) > depth*tanH+.35 || math.Abs(x*float64(up.X)+z*float64(up.Z)+(y-float64(cam.Position.Y))*float64(up.Y)) > depth*tanV+.35 {
			continue
		}
		rl.DrawLine3D(p(x, y, z).vec(), p(x-wind.X*tail, y+d.speed*tail, z-wind.Z*tail).vec(), rl.Fade(rgb(0xd7e3ef), float32(alpha)))
	}
}
