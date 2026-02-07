// Package sphere provides sphere primitive for ray tracing
package sphere

import (
	"math"

	"github.com/raytracer-go/hittable"
	"github.com/raytracer-go/ray"
	"github.com/raytracer-go/vec3"
)

// Sphere represents a sphere primitive
type Sphere struct {
	Center   vec3.Vec3
	Radius   float64
	Material hittable.Material
}

// New creates a new sphere
func New(center vec3.Vec3, radius float64, material hittable.Material) *Sphere {
	return &Sphere{
		Center:   center,
		Radius:   radius,
		Material: material,
	}
}

// Hit tests if a ray intersects the sphere
func (s *Sphere) Hit(r ray.Ray, tMin, tMax float64) (bool, hittable.HitRecord) {
	oc := r.Origin.Sub(s.Center)
	a := r.Direction.LengthSquared()
	halfB := oc.Dot(r.Direction)
	c := oc.LengthSquared() - s.Radius*s.Radius

	discriminant := halfB*halfB - a*c
	if discriminant < 0 {
		return false, hittable.HitRecord{}
	}

	sqrtd := math.Sqrt(discriminant)

	// Find the nearest root that lies in the acceptable range
	root := (-halfB - sqrtd) / a
	if root < tMin || tMax < root {
		root = (-halfB + sqrtd) / a
		if root < tMin || tMax < root {
			return false, hittable.HitRecord{}
		}
	}

	var rec hittable.HitRecord
	rec.T = root
	rec.P = r.At(rec.T)
	outwardNormal := rec.P.Sub(s.Center).Div(s.Radius)
	rec.SetFaceNormal(r, outwardNormal)
	rec.U, rec.V = getSphereUV(outwardNormal)
	rec.Material = s.Material

	return true, rec
}

// getSphereUV computes texture coordinates for a point on a unit sphere
func getSphereUV(p vec3.Vec3) (u, v float64) {
	// p: a point on the unit sphere centered at origin
	// u: returned value [0,1] of angle around the Y axis from X=-1
	// v: returned value [0,1] of angle from Y=-1 to Y=+1
	theta := math.Acos(-p.Y)
	phi := math.Atan2(-p.Z, p.X) + math.Pi

	u = phi / (2 * math.Pi)
	v = theta / math.Pi
	return
}
