// Package bvh provides Bounding Volume Hierarchy acceleration structure
package bvh

import (
	"math"
	"math/rand"
	"sort"

	"github.com/raytracer-go/hittable"
	"github.com/raytracer-go/ray"
	"github.com/raytracer-go/vec3"
)

// AABB represents an Axis-Aligned Bounding Box
type AABB struct {
	Min, Max vec3.Vec3
}

// NewAABB creates a new AABB
func NewAABB(min, max vec3.Vec3) AABB {
	return AABB{Min: min, Max: max}
}

// Hit tests if a ray intersects the AABB
func (b AABB) Hit(r ray.Ray, tMin, tMax float64) bool {
	for a := 0; a < 3; a++ {
		var invD, t0, t1 float64
		
		switch a {
		case 0:
			invD = 1.0 / r.Direction.X
			t0 = (b.Min.X - r.Origin.X) * invD
			t1 = (b.Max.X - r.Origin.X) * invD
		case 1:
			invD = 1.0 / r.Direction.Y
			t0 = (b.Min.Y - r.Origin.Y) * invD
			t1 = (b.Max.Y - r.Origin.Y) * invD
		case 2:
			invD = 1.0 / r.Direction.Z
			t0 = (b.Min.Z - r.Origin.Z) * invD
			t1 = (b.Max.Z - r.Origin.Z) * invD
		}

		if invD < 0 {
			t0, t1 = t1, t0
		}

		if t0 > tMin {
			tMin = t0
		}
		if t1 < tMax {
			tMax = t1
		}

		if tMax <= tMin {
			return false
		}
	}
	return true
}

// SurroundingBox computes the AABB surrounding two AABBs
func SurroundingBox(box0, box1 AABB) AABB {
	small := vec3.New(
		math.Min(box0.Min.X, box1.Min.X),
		math.Min(box0.Min.Y, box1.Min.Y),
		math.Min(box0.Min.Z, box1.Min.Z),
	)
	big := vec3.New(
		math.Max(box0.Max.X, box1.Max.X),
		math.Max(box0.Max.Y, box1.Max.Y),
		math.Max(box0.Max.Z, box1.Max.Z),
	)
	return NewAABB(small, big)
}

// Bounded is an interface for objects that have a bounding box
type Bounded interface {
	hittable.Hittable
	BoundingBox() (bool, AABB)
}

// BVHNode represents a node in the BVH tree
type BVHNode struct {
	Left, Right hittable.Hittable
	Box         AABB
}

// NewBVHNode creates a BVH from a list of bounded objects
func NewBVHNode(objects []Bounded) *BVHNode {
	if len(objects) == 0 {
		return nil
	}

	node := &BVHNode{}
	
	// Choose random axis to split on
	axis := rand.Intn(3)
	
	// Sort objects by the chosen axis
	sort.Slice(objects, func(i, j int) bool {
		_, boxI := objects[i].BoundingBox()
		_, boxJ := objects[j].BoundingBox()
		
		switch axis {
		case 0:
			return boxI.Min.X < boxJ.Min.X
		case 1:
			return boxI.Min.Y < boxJ.Min.Y
		default:
			return boxI.Min.Z < boxJ.Min.Z
		}
	})
	
	switch len(objects) {
	case 1:
		node.Left = objects[0]
		node.Right = objects[0]
	case 2:
		node.Left = objects[0]
		node.Right = objects[1]
	default:
		mid := len(objects) / 2
		node.Left = NewBVHNode(objects[:mid])
		node.Right = NewBVHNode(objects[mid:])
	}
	
	// Compute bounding box
	var boxLeft, boxRight AABB
	var hasBoxLeft, hasBoxRight bool
	
	if bounded, ok := node.Left.(Bounded); ok {
		hasBoxLeft, boxLeft = bounded.BoundingBox()
	}
	if bounded, ok := node.Right.(Bounded); ok {
		hasBoxRight, boxRight = bounded.BoundingBox()
	}
	
	if hasBoxLeft && hasBoxRight {
		node.Box = SurroundingBox(boxLeft, boxRight)
	} else if hasBoxLeft {
		node.Box = boxLeft
	} else if hasBoxRight {
		node.Box = boxRight
	}
	
	return node
}

// Hit tests if a ray intersects any object in the BVH
func (n *BVHNode) Hit(r ray.Ray, tMin, tMax float64) (bool, hittable.HitRecord) {
	if !n.Box.Hit(r, tMin, tMax) {
		return false, hittable.HitRecord{}
	}

	hitLeft, recLeft := n.Left.Hit(r, tMin, tMax)
	
	rightMax := tMax
	if hitLeft {
		rightMax = recLeft.T
	}
	
	hitRight, recRight := n.Right.Hit(r, tMin, rightMax)

	if hitRight {
		return true, recRight
	}
	if hitLeft {
		return true, recLeft
	}
	return false, hittable.HitRecord{}
}

// BoundingBox returns the bounding box of the BVH node
func (n *BVHNode) BoundingBox() (bool, AABB) {
	return true, n.Box
}

// BoundedSphere wraps a sphere with bounding box support
type BoundedSphere struct {
	hittable.Hittable
	Center vec3.Vec3
	Radius float64
}

// NewBoundedSphere creates a bounded sphere
func NewBoundedSphere(h hittable.Hittable, center vec3.Vec3, radius float64) *BoundedSphere {
	return &BoundedSphere{
		Hittable: h,
		Center:   center,
		Radius:   radius,
	}
}

// BoundingBox returns the AABB for the sphere
func (s *BoundedSphere) BoundingBox() (bool, AABB) {
	return true, NewAABB(
		s.Center.Sub(vec3.New(s.Radius, s.Radius, s.Radius)),
		s.Center.Add(vec3.New(s.Radius, s.Radius, s.Radius)),
	)
}
