// Package vec3 provides 3D vector operations for ray tracing
package vec3

import (
	"math"
	"math/rand"
)

// Vec3 represents a 3D vector or point
type Vec3 struct {
	X, Y, Z float64
}

// New creates a new Vec3
func New(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

// Zero returns the zero vector
func Zero() Vec3 {
	return Vec3{0, 0, 0}
}

// Add returns v + u
func (v Vec3) Add(u Vec3) Vec3 {
	return Vec3{v.X + u.X, v.Y + u.Y, v.Z + u.Z}
}

// Sub returns v - u
func (v Vec3) Sub(u Vec3) Vec3 {
	return Vec3{v.X - u.X, v.Y - u.Y, v.Z - u.Z}
}

// Mul returns v * t (scalar multiplication)
func (v Vec3) Mul(t float64) Vec3 {
	return Vec3{v.X * t, v.Y * t, v.Z * t}
}

// MulVec returns component-wise multiplication v * u
func (v Vec3) MulVec(u Vec3) Vec3 {
	return Vec3{v.X * u.X, v.Y * u.Y, v.Z * u.Z}
}

// Div returns v / t
func (v Vec3) Div(t float64) Vec3 {
	return v.Mul(1 / t)
}

// Neg returns -v
func (v Vec3) Neg() Vec3 {
	return Vec3{-v.X, -v.Y, -v.Z}
}

// Dot returns the dot product of v and u
func (v Vec3) Dot(u Vec3) float64 {
	return v.X*u.X + v.Y*u.Y + v.Z*u.Z
}

// Cross returns the cross product of v and u
func (v Vec3) Cross(u Vec3) Vec3 {
	return Vec3{
		v.Y*u.Z - v.Z*u.Y,
		v.Z*u.X - v.X*u.Z,
		v.X*u.Y - v.Y*u.X,
	}
}

// LengthSquared returns |v|^2
func (v Vec3) LengthSquared() float64 {
	return v.X*v.X + v.Y*v.Y + v.Z*v.Z
}

// Length returns |v|
func (v Vec3) Length() float64 {
	return math.Sqrt(v.LengthSquared())
}

// Unit returns the unit vector of v
func (v Vec3) Unit() Vec3 {
	return v.Div(v.Length())
}

// NearZero returns true if all components are very close to zero
func (v Vec3) NearZero() bool {
	const s = 1e-8
	return math.Abs(v.X) < s && math.Abs(v.Y) < s && math.Abs(v.Z) < s
}

// Reflect returns the reflection of v around normal n
func (v Vec3) Reflect(n Vec3) Vec3 {
	return v.Sub(n.Mul(2 * v.Dot(n)))
}

// Refract returns the refracted ray using Snell's law
func (v Vec3) Refract(n Vec3, etaiOverEtat float64) Vec3 {
	cosTheta := math.Min(v.Neg().Dot(n), 1.0)
	rOutPerp := v.Add(n.Mul(cosTheta)).Mul(etaiOverEtat)
	rOutParallel := n.Mul(-math.Sqrt(math.Abs(1.0 - rOutPerp.LengthSquared())))
	return rOutPerp.Add(rOutParallel)
}

// Random returns a random vector with components in [0, 1)
func Random() Vec3 {
	return Vec3{rand.Float64(), rand.Float64(), rand.Float64()}
}

// RandomRange returns a random vector with components in [min, max)
func RandomRange(min, max float64) Vec3 {
	return Vec3{
		min + (max-min)*rand.Float64(),
		min + (max-min)*rand.Float64(),
		min + (max-min)*rand.Float64(),
	}
}

// RandomInUnitSphere returns a random point inside the unit sphere
func RandomInUnitSphere() Vec3 {
	for {
		p := RandomRange(-1, 1)
		if p.LengthSquared() < 1 {
			return p
		}
	}
}

// RandomUnitVector returns a random unit vector
func RandomUnitVector() Vec3 {
	return RandomInUnitSphere().Unit()
}

// RandomInHemisphere returns a random vector in the hemisphere around normal
func RandomInHemisphere(normal Vec3) Vec3 {
	inUnitSphere := RandomInUnitSphere()
	if inUnitSphere.Dot(normal) > 0.0 {
		return inUnitSphere
	}
	return inUnitSphere.Neg()
}

// RandomInUnitDisk returns a random point in the unit disk (z=0)
func RandomInUnitDisk() Vec3 {
	for {
		p := Vec3{
			rand.Float64()*2 - 1,
			rand.Float64()*2 - 1,
			0,
		}
		if p.LengthSquared() < 1 {
			return p
		}
	}
}

// Lerp performs linear interpolation between a and b
func Lerp(a, b Vec3, t float64) Vec3 {
	return a.Mul(1 - t).Add(b.Mul(t))
}
