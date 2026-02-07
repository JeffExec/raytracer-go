// Package ray provides the ray structure for ray tracing
package ray

import "github.com/raytracer-go/vec3"

// Ray represents a ray with origin and direction
type Ray struct {
	Origin    vec3.Vec3
	Direction vec3.Vec3
}

// New creates a new ray
func New(origin, direction vec3.Vec3) Ray {
	return Ray{Origin: origin, Direction: direction}
}

// At returns the point at parameter t along the ray
func (r Ray) At(t float64) vec3.Vec3 {
	return r.Origin.Add(r.Direction.Mul(t))
}
