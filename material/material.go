// Package material provides various material types for ray tracing
package material

import (
	"math"
	"math/rand"

	"github.com/raytracer-go/hittable"
	"github.com/raytracer-go/ray"
	"github.com/raytracer-go/vec3"
)

// Lambertian represents a diffuse material
type Lambertian struct {
	Albedo vec3.Vec3
}

// NewLambertian creates a new diffuse material
func NewLambertian(albedo vec3.Vec3) *Lambertian {
	return &Lambertian{Albedo: albedo}
}

// Scatter implements Material interface for Lambertian
func (l *Lambertian) Scatter(rIn ray.Ray, rec hittable.HitRecord) (bool, vec3.Vec3, ray.Ray) {
	scatterDirection := rec.Normal.Add(vec3.RandomUnitVector())

	// Catch degenerate scatter direction
	if scatterDirection.NearZero() {
		scatterDirection = rec.Normal
	}

	scattered := ray.New(rec.P, scatterDirection)
	return true, l.Albedo, scattered
}

// Emitted implements Material interface for Lambertian (no emission)
func (l *Lambertian) Emitted(u, v float64, p vec3.Vec3) vec3.Vec3 {
	return vec3.Zero()
}

// Metal represents a metallic reflective material
type Metal struct {
	Albedo vec3.Vec3
	Fuzz   float64 // 0 = perfect mirror, 1 = very fuzzy
}

// NewMetal creates a new metal material
func NewMetal(albedo vec3.Vec3, fuzz float64) *Metal {
	if fuzz > 1 {
		fuzz = 1
	}
	return &Metal{Albedo: albedo, Fuzz: fuzz}
}

// Scatter implements Material interface for Metal
func (m *Metal) Scatter(rIn ray.Ray, rec hittable.HitRecord) (bool, vec3.Vec3, ray.Ray) {
	reflected := rIn.Direction.Unit().Reflect(rec.Normal)
	scattered := ray.New(rec.P, reflected.Add(vec3.RandomInUnitSphere().Mul(m.Fuzz)))
	return scattered.Direction.Dot(rec.Normal) > 0, m.Albedo, scattered
}

// Emitted implements Material interface for Metal (no emission)
func (m *Metal) Emitted(u, v float64, p vec3.Vec3) vec3.Vec3 {
	return vec3.Zero()
}

// Dielectric represents a transparent material (glass, water)
type Dielectric struct {
	RefractionIndex float64
}

// NewDielectric creates a new dielectric material
func NewDielectric(refractionIndex float64) *Dielectric {
	return &Dielectric{RefractionIndex: refractionIndex}
}

// Scatter implements Material interface for Dielectric
func (d *Dielectric) Scatter(rIn ray.Ray, rec hittable.HitRecord) (bool, vec3.Vec3, ray.Ray) {
	attenuation := vec3.New(1.0, 1.0, 1.0)

	var refractionRatio float64
	if rec.FrontFace {
		refractionRatio = 1.0 / d.RefractionIndex
	} else {
		refractionRatio = d.RefractionIndex
	}

	unitDirection := rIn.Direction.Unit()
	cosTheta := math.Min(unitDirection.Neg().Dot(rec.Normal), 1.0)
	sinTheta := math.Sqrt(1.0 - cosTheta*cosTheta)

	cannotRefract := refractionRatio*sinTheta > 1.0

	var direction vec3.Vec3
	if cannotRefract || reflectance(cosTheta, refractionRatio) > rand.Float64() {
		direction = unitDirection.Reflect(rec.Normal)
	} else {
		direction = unitDirection.Refract(rec.Normal, refractionRatio)
	}

	scattered := ray.New(rec.P, direction)
	return true, attenuation, scattered
}

// Emitted implements Material interface for Dielectric (no emission)
func (d *Dielectric) Emitted(u, v float64, p vec3.Vec3) vec3.Vec3 {
	return vec3.Zero()
}

// reflectance computes reflectance using Schlick's approximation
func reflectance(cosine, refIdx float64) float64 {
	r0 := (1 - refIdx) / (1 + refIdx)
	r0 = r0 * r0
	return r0 + (1-r0)*math.Pow(1-cosine, 5)
}

// DiffuseLight represents an emissive material
type DiffuseLight struct {
	Emit vec3.Vec3
}

// NewDiffuseLight creates a new light-emitting material
func NewDiffuseLight(emit vec3.Vec3) *DiffuseLight {
	return &DiffuseLight{Emit: emit}
}

// Scatter implements Material interface for DiffuseLight (no scattering)
func (l *DiffuseLight) Scatter(rIn ray.Ray, rec hittable.HitRecord) (bool, vec3.Vec3, ray.Ray) {
	return false, vec3.Zero(), ray.Ray{}
}

// Emitted implements Material interface for DiffuseLight
func (l *DiffuseLight) Emitted(u, v float64, p vec3.Vec3) vec3.Vec3 {
	return l.Emit
}
