// Package sim contains the game rules. Distances are in metres, headings in radians.
package sim

import "math"

const DT = 1.0 / 60

type Clock struct{ remainder float64 }

func (c *Clock) Steps(elapsed float64) int {
	c.remainder += min(elapsed, .2)
	steps := int(c.remainder / DT)
	c.remainder -= float64(steps) * DT
	return steps
}

// Fraction locates the display frame between the last two fixed steps.
func (c Clock) Fraction() float64 { return c.remainder / DT }

type Vec struct{ X, Z float64 }

func V(x, z float64) Vec         { return Vec{x, z} }
func (a Vec) Add(b Vec) Vec      { return V(a.X+b.X, a.Z+b.Z) }
func (a Vec) Sub(b Vec) Vec      { return V(a.X-b.X, a.Z-b.Z) }
func (a Vec) Mul(k float64) Vec  { return V(a.X*k, a.Z*k) }
func (a Vec) Len() float64       { return math.Hypot(a.X, a.Z) }
func (a Vec) Heading() float64   { return math.Atan2(a.X, -a.Z) }
func Forward(yaw float64) Vec    { return V(math.Sin(yaw), -math.Cos(yaw)) }
func Delta(a, b float64) float64 { return math.Remainder(a-b, 2*math.Pi) }
