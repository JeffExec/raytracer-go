// Textured materials for ray tracing
package material

import (
	"github.com/raytracer-go/hittable"
	"github.com/raytracer-go/ray"
	"github.com/raytracer-go/texture"
	"github.com/raytracer-go/vec3"
)

// TexturedLambertian represents a diffuse material with a texture
type TexturedLambertian struct {
	Texture texture.Texture
}

// NewTexturedLambertian creates a new textured diffuse material
func NewTexturedLambertian(tex texture.Texture) *TexturedLambertian {
	return &TexturedLambertian{Texture: tex}
}

// Scatter implements Material interface for TexturedLambertian
func (l *TexturedLambertian) Scatter(rIn ray.Ray, rec hittable.HitRecord) (bool, vec3.Vec3, ray.Ray) {
	scatterDirection := rec.Normal.Add(vec3.RandomUnitVector())

	if scatterDirection.NearZero() {
		scatterDirection = rec.Normal
	}

	scattered := ray.New(rec.P, scatterDirection)
	attenuation := l.Texture.Value(rec.U, rec.V, rec.P)
	return true, attenuation, scattered
}

// Emitted implements Material interface for TexturedLambertian
func (l *TexturedLambertian) Emitted(u, v float64, p vec3.Vec3) vec3.Vec3 {
	return vec3.Zero()
}

// CheckerMaterial creates a checker pattern material
func CheckerMaterial(scale float64, c1, c2 vec3.Vec3) *TexturedLambertian {
	return NewTexturedLambertian(texture.NewCheckerColor(scale, c1, c2))
}

// NoiseMaterial creates a Perlin noise marble-like material
func NoiseMaterial(scale float64) *TexturedLambertian {
	return NewTexturedLambertian(texture.NewNoise(scale))
}
