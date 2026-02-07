// Package texture provides texture types for ray tracing
package texture

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"

	"github.com/raytracer-go/vec3"
)

// Texture is the interface for textures
type Texture interface {
	Value(u, v float64, p vec3.Vec3) vec3.Vec3
}

// SolidColor represents a constant color texture
type SolidColor struct {
	Color vec3.Vec3
}

// NewSolidColor creates a new solid color texture
func NewSolidColor(c vec3.Vec3) *SolidColor {
	return &SolidColor{Color: c}
}

// Value returns the color at the given UV coordinates
func (s *SolidColor) Value(u, v float64, p vec3.Vec3) vec3.Vec3 {
	return s.Color
}

// Checker represents a 3D checker pattern texture
type Checker struct {
	Even, Odd Texture
	Scale     float64
}

// NewChecker creates a new checker texture
func NewChecker(scale float64, even, odd Texture) *Checker {
	return &Checker{
		Even:  even,
		Odd:   odd,
		Scale: scale,
	}
}

// NewCheckerColor creates a checker texture from two colors
func NewCheckerColor(scale float64, c1, c2 vec3.Vec3) *Checker {
	return NewChecker(scale, NewSolidColor(c1), NewSolidColor(c2))
}

// Value returns the color at the given UV coordinates
func (c *Checker) Value(u, v float64, p vec3.Vec3) vec3.Vec3 {
	sines := math.Sin(c.Scale*p.X) * math.Sin(c.Scale*p.Y) * math.Sin(c.Scale*p.Z)
	if sines < 0 {
		return c.Odd.Value(u, v, p)
	}
	return c.Even.Value(u, v, p)
}

// Noise represents a Perlin noise texture
type Noise struct {
	Scale float64
	perm  [256]int
	ranvec [256]vec3.Vec3
}

// NewNoise creates a new noise texture
func NewNoise(scale float64) *Noise {
	n := &Noise{Scale: scale}
	n.init()
	return n
}

func (n *Noise) init() {
	// Initialize random vectors
	for i := 0; i < 256; i++ {
		n.ranvec[i] = vec3.RandomRange(-1, 1).Unit()
	}
	
	// Initialize permutation table
	for i := 0; i < 256; i++ {
		n.perm[i] = i
	}
	
	// Shuffle
	for i := 255; i > 0; i-- {
		j := int(256 * math.Abs(float64(i)*0.00392156862)) % 256
		if j > i {
			j = i
		}
		n.perm[i], n.perm[j] = n.perm[j], n.perm[i]
	}
}

// noise computes Perlin noise at a point
func (n *Noise) noise(p vec3.Vec3) float64 {
	u := p.X - math.Floor(p.X)
	v := p.Y - math.Floor(p.Y)
	w := p.Z - math.Floor(p.Z)

	i := int(math.Floor(p.X))
	j := int(math.Floor(p.Y))
	k := int(math.Floor(p.Z))

	var c [2][2][2]vec3.Vec3

	for di := 0; di < 2; di++ {
		for dj := 0; dj < 2; dj++ {
			for dk := 0; dk < 2; dk++ {
				idx := n.perm[(i+di)&255] ^ n.perm[(j+dj)&255] ^ n.perm[(k+dk)&255]
				c[di][dj][dk] = n.ranvec[idx]
			}
		}
	}

	return trilinearInterp(c, u, v, w)
}

func trilinearInterp(c [2][2][2]vec3.Vec3, u, v, w float64) float64 {
	// Hermitian smoothing
	uu := u * u * (3 - 2*u)
	vv := v * v * (3 - 2*v)
	ww := w * w * (3 - 2*w)

	accum := 0.0
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				weightV := vec3.New(u-float64(i), v-float64(j), w-float64(k))
				accum += (float64(i)*uu + float64(1-i)*(1-uu)) *
					(float64(j)*vv + float64(1-j)*(1-vv)) *
					(float64(k)*ww + float64(1-k)*(1-ww)) *
					c[i][j][k].Dot(weightV)
			}
		}
	}
	return accum
}

// turb computes turbulence (summed noise)
func (n *Noise) turb(p vec3.Vec3, depth int) float64 {
	accum := 0.0
	tempP := p
	weight := 1.0

	for i := 0; i < depth; i++ {
		accum += weight * n.noise(tempP)
		weight *= 0.5
		tempP = tempP.Mul(2)
	}

	return math.Abs(accum)
}

// Value returns the color at the given point using turbulence
func (n *Noise) Value(u, v float64, p vec3.Vec3) vec3.Vec3 {
	// Marble-like texture
	return vec3.New(1, 1, 1).Mul(0.5 * (1 + math.Sin(n.Scale*p.Z+10*n.turb(p, 7))))
}

// ImageTexture represents a texture loaded from an image file
type ImageTexture struct {
	Image  image.Image
	Width  int
	Height int
}

// NewImageTexture loads an image texture from a file
func NewImageTexture(filename string) (*ImageTexture, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	return &ImageTexture{
		Image:  img,
		Width:  bounds.Max.X - bounds.Min.X,
		Height: bounds.Max.Y - bounds.Min.Y,
	}, nil
}

// Value returns the color at the given UV coordinates
func (t *ImageTexture) Value(u, v float64, p vec3.Vec3) vec3.Vec3 {
	if t.Image == nil {
		return vec3.New(0, 1, 1) // Cyan for debugging
	}

	// Clamp UV coordinates
	u = clamp(u, 0, 1)
	v = 1.0 - clamp(v, 0, 1) // Flip V for image coordinates

	i := int(u * float64(t.Width))
	j := int(v * float64(t.Height))

	if i >= t.Width {
		i = t.Width - 1
	}
	if j >= t.Height {
		j = t.Height - 1
	}

	r, g, b, _ := t.Image.At(i, j).RGBA()
	
	// Convert from uint32 (0-65535) to float64 (0-1)
	scale := 1.0 / 65535.0
	return vec3.New(float64(r)*scale, float64(g)*scale, float64(b)*scale)
}

func clamp(x, min, max float64) float64 {
	if x < min {
		return min
	}
	if x > max {
		return max
	}
	return x
}
