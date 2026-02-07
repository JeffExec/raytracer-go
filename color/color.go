// Package color provides color utilities for ray tracing
package color

import (
	"math"

	"github.com/raytracer-go/vec3"
)

// Color is an alias for Vec3 representing RGB color
type Color = vec3.Vec3

// New creates a new color
func New(r, g, b float64) Color {
	return vec3.New(r, g, b)
}

// White returns white color
func White() Color {
	return New(1, 1, 1)
}

// Black returns black color
func Black() Color {
	return New(0, 0, 0)
}

// Clamp clamps a value between min and max
func Clamp(x, min, max float64) float64 {
	if x < min {
		return min
	}
	if x > max {
		return max
	}
	return x
}

// ToRGB converts a color to 8-bit RGB values with gamma correction
func ToRGB(c Color, samplesPerPixel int) (r, g, b uint8) {
	// Divide by number of samples and apply gamma correction (gamma=2.0)
	scale := 1.0 / float64(samplesPerPixel)
	
	// Gamma-correct with gamma=2.0 (square root)
	rr := math.Sqrt(c.X * scale)
	gg := math.Sqrt(c.Y * scale)
	bb := math.Sqrt(c.Z * scale)

	// Clamp and convert to [0, 255]
	r = uint8(256 * Clamp(rr, 0, 0.999))
	g = uint8(256 * Clamp(gg, 0, 0.999))
	b = uint8(256 * Clamp(bb, 0, 0.999))
	return
}

// FromHex creates a color from a hex value
func FromHex(hex uint32) Color {
	r := float64((hex>>16)&0xFF) / 255.0
	g := float64((hex>>8)&0xFF) / 255.0
	b := float64(hex&0xFF) / 255.0
	return New(r, g, b)
}
