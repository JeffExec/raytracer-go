// Package triangle provides triangle primitive for ray tracing
package triangle

import (
	"github.com/raytracer-go/hittable"
	"github.com/raytracer-go/ray"
	"github.com/raytracer-go/vec3"
)

// Triangle represents a triangle primitive using three vertices
type Triangle struct {
	V0, V1, V2 vec3.Vec3
	Normal     vec3.Vec3
	Material   hittable.Material
}

// New creates a new triangle from three vertices
func New(v0, v1, v2 vec3.Vec3, material hittable.Material) *Triangle {
	// Compute normal using cross product
	edge1 := v1.Sub(v0)
	edge2 := v2.Sub(v0)
	normal := edge1.Cross(edge2).Unit()
	
	return &Triangle{
		V0:       v0,
		V1:       v1,
		V2:       v2,
		Normal:   normal,
		Material: material,
	}
}

// Hit tests if a ray intersects the triangle using Möller-Trumbore algorithm
func (t *Triangle) Hit(r ray.Ray, tMin, tMax float64) (bool, hittable.HitRecord) {
	const epsilon = 1e-8

	edge1 := t.V1.Sub(t.V0)
	edge2 := t.V2.Sub(t.V0)

	h := r.Direction.Cross(edge2)
	a := edge1.Dot(h)

	// Ray is parallel to triangle
	if a > -epsilon && a < epsilon {
		return false, hittable.HitRecord{}
	}

	f := 1.0 / a
	s := r.Origin.Sub(t.V0)
	u := f * s.Dot(h)

	if u < 0.0 || u > 1.0 {
		return false, hittable.HitRecord{}
	}

	q := s.Cross(edge1)
	v := f * r.Direction.Dot(q)

	if v < 0.0 || u+v > 1.0 {
		return false, hittable.HitRecord{}
	}

	// Compute t to find intersection point
	tHit := f * edge2.Dot(q)

	if tHit < tMin || tHit > tMax {
		return false, hittable.HitRecord{}
	}

	var rec hittable.HitRecord
	rec.T = tHit
	rec.P = r.At(tHit)
	rec.SetFaceNormal(r, t.Normal)
	rec.U = u
	rec.V = v
	rec.Material = t.Material

	return true, rec
}

// Mesh represents a collection of triangles
type Mesh struct {
	Triangles []*Triangle
}

// NewMesh creates a new mesh from vertices and indices
func NewMesh(vertices []vec3.Vec3, indices []int, material hittable.Material) *Mesh {
	triangles := make([]*Triangle, 0, len(indices)/3)
	
	for i := 0; i < len(indices)-2; i += 3 {
		v0 := vertices[indices[i]]
		v1 := vertices[indices[i+1]]
		v2 := vertices[indices[i+2]]
		triangles = append(triangles, New(v0, v1, v2, material))
	}
	
	return &Mesh{Triangles: triangles}
}

// Hit tests if a ray intersects any triangle in the mesh
func (m *Mesh) Hit(r ray.Ray, tMin, tMax float64) (bool, hittable.HitRecord) {
	var rec hittable.HitRecord
	hitAnything := false
	closestSoFar := tMax

	for _, tri := range m.Triangles {
		if hit, tempRec := tri.Hit(r, tMin, closestSoFar); hit {
			hitAnything = true
			closestSoFar = tempRec.T
			rec = tempRec
		}
	}

	return hitAnything, rec
}

// MakeCube creates a cube mesh centered at origin with given size
func MakeCube(center vec3.Vec3, size float64, material hittable.Material) *Mesh {
	half := size / 2
	
	// 8 vertices of the cube
	vertices := []vec3.Vec3{
		center.Add(vec3.New(-half, -half, -half)), // 0
		center.Add(vec3.New(half, -half, -half)),  // 1
		center.Add(vec3.New(half, half, -half)),   // 2
		center.Add(vec3.New(-half, half, -half)),  // 3
		center.Add(vec3.New(-half, -half, half)),  // 4
		center.Add(vec3.New(half, -half, half)),   // 5
		center.Add(vec3.New(half, half, half)),    // 6
		center.Add(vec3.New(-half, half, half)),   // 7
	}
	
	// 12 triangles (2 per face)
	indices := []int{
		// Front face
		0, 1, 2, 0, 2, 3,
		// Back face
		5, 4, 7, 5, 7, 6,
		// Left face
		4, 0, 3, 4, 3, 7,
		// Right face
		1, 5, 6, 1, 6, 2,
		// Top face
		3, 2, 6, 3, 6, 7,
		// Bottom face
		4, 5, 1, 4, 1, 0,
	}
	
	return NewMesh(vertices, indices, material)
}
