// Package camera provides a positionable camera with depth of field
package camera

import (
	"math"

	"github.com/raytracer-go/ray"
	"github.com/raytracer-go/vec3"
)

// Camera represents a positionable camera with depth of field
type Camera struct {
	Origin          vec3.Vec3
	LowerLeftCorner vec3.Vec3
	Horizontal      vec3.Vec3
	Vertical        vec3.Vec3
	U, V, W         vec3.Vec3 // Orthonormal basis
	LensRadius      float64
}

// Config holds camera configuration parameters
type Config struct {
	LookFrom     vec3.Vec3 // Camera position
	LookAt       vec3.Vec3 // Point camera is looking at
	VUp          vec3.Vec3 // Up vector
	VFov         float64   // Vertical field of view in degrees
	AspectRatio  float64   // Width / height
	Aperture     float64   // Lens aperture (0 = no DOF)
	FocusDist    float64   // Distance to focus plane
}

// New creates a new camera with the given configuration
func New(cfg Config) *Camera {
	theta := cfg.VFov * math.Pi / 180
	h := math.Tan(theta / 2)
	viewportHeight := 2.0 * h
	viewportWidth := cfg.AspectRatio * viewportHeight

	w := cfg.LookFrom.Sub(cfg.LookAt).Unit()
	u := cfg.VUp.Cross(w).Unit()
	v := w.Cross(u)

	origin := cfg.LookFrom
	horizontal := u.Mul(viewportWidth * cfg.FocusDist)
	vertical := v.Mul(viewportHeight * cfg.FocusDist)
	lowerLeftCorner := origin.Sub(horizontal.Div(2)).Sub(vertical.Div(2)).Sub(w.Mul(cfg.FocusDist))

	return &Camera{
		Origin:          origin,
		LowerLeftCorner: lowerLeftCorner,
		Horizontal:      horizontal,
		Vertical:        vertical,
		U:               u,
		V:               v,
		W:               w,
		LensRadius:      cfg.Aperture / 2,
	}
}

// GetRay returns a ray from the camera through the viewport at (s, t)
func (c *Camera) GetRay(s, t float64) ray.Ray {
	rd := vec3.RandomInUnitDisk().Mul(c.LensRadius)
	offset := c.U.Mul(rd.X).Add(c.V.Mul(rd.Y))

	direction := c.LowerLeftCorner.
		Add(c.Horizontal.Mul(s)).
		Add(c.Vertical.Mul(t)).
		Sub(c.Origin).
		Sub(offset)

	return ray.New(c.Origin.Add(offset), direction)
}

// DefaultConfig returns a default camera configuration
func DefaultConfig(aspectRatio float64) Config {
	return Config{
		LookFrom:    vec3.New(13, 2, 3),
		LookAt:      vec3.New(0, 0, 0),
		VUp:         vec3.New(0, 1, 0),
		VFov:        20,
		AspectRatio: aspectRatio,
		Aperture:    0.1,
		FocusDist:   10,
	}
}
