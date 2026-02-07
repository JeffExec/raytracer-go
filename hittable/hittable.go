// Package hittable provides interfaces and structures for ray-object intersection
package hittable

import (
	"github.com/raytracer-go/ray"
	"github.com/raytracer-go/vec3"
)

// HitRecord stores information about a ray-object intersection
type HitRecord struct {
	P         vec3.Vec3   // Hit point
	Normal    vec3.Vec3   // Surface normal (always points against the ray)
	T         float64     // Parameter along the ray
	FrontFace bool        // True if ray hit the front face
	Material  Material    // Material at the hit point
	U, V      float64     // Texture coordinates
}

// SetFaceNormal sets the normal to always point against the ray
func (h *HitRecord) SetFaceNormal(r ray.Ray, outwardNormal vec3.Vec3) {
	h.FrontFace = r.Direction.Dot(outwardNormal) < 0
	if h.FrontFace {
		h.Normal = outwardNormal
	} else {
		h.Normal = outwardNormal.Neg()
	}
}

// Hittable is the interface for objects that can be hit by rays
type Hittable interface {
	Hit(r ray.Ray, tMin, tMax float64) (bool, HitRecord)
}

// Material is the interface for materials that scatter rays
type Material interface {
	Scatter(rIn ray.Ray, rec HitRecord) (bool, vec3.Vec3, ray.Ray)
	Emitted(u, v float64, p vec3.Vec3) vec3.Vec3
}

// HittableList is a collection of hittable objects
type HittableList struct {
	Objects []Hittable
}

// NewHittableList creates a new empty hittable list
func NewHittableList() *HittableList {
	return &HittableList{Objects: make([]Hittable, 0)}
}

// Add adds an object to the list
func (h *HittableList) Add(object Hittable) {
	h.Objects = append(h.Objects, object)
}

// Clear removes all objects from the list
func (h *HittableList) Clear() {
	h.Objects = h.Objects[:0]
}

// Hit tests intersection with all objects, returning the closest hit
func (h *HittableList) Hit(r ray.Ray, tMin, tMax float64) (bool, HitRecord) {
	var rec HitRecord
	hitAnything := false
	closestSoFar := tMax

	for _, object := range h.Objects {
		if hit, tempRec := object.Hit(r, tMin, closestSoFar); hit {
			hitAnything = true
			closestSoFar = tempRec.T
			rec = tempRec
		}
	}

	return hitAnything, rec
}
