// Package renderer provides rendering functionality with parallel support
package renderer

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"math/rand"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/raytracer-go/camera"
	"github.com/raytracer-go/color"
	"github.com/raytracer-go/hittable"
	"github.com/raytracer-go/ray"
	"github.com/raytracer-go/vec3"
)

// Config holds renderer configuration
type Config struct {
	Width           int
	Height          int
	SamplesPerPixel int
	MaxDepth        int
	Background      vec3.Vec3 // Background color (if nil, uses sky gradient)
	UseSkyGradient  bool
}

// DefaultConfig returns a default renderer configuration
func DefaultConfig() Config {
	return Config{
		Width:           800,
		Height:          450,
		SamplesPerPixel: 100,
		MaxDepth:        50,
		UseSkyGradient:  true,
	}
}

// Renderer handles ray tracing rendering
type Renderer struct {
	Config Config
	Camera *camera.Camera
	World  hittable.Hittable
}

// New creates a new renderer
func New(cfg Config, cam *camera.Camera, world hittable.Hittable) *Renderer {
	return &Renderer{
		Config: cfg,
		Camera: cam,
		World:  world,
	}
}

// rayColor computes the color for a ray
func (r *Renderer) rayColor(ray ray.Ray, depth int) vec3.Vec3 {
	if depth <= 0 {
		return vec3.Zero()
	}

	if hit, rec := r.World.Hit(ray, 0.001, math.Inf(1)); hit {
		emitted := rec.Material.Emitted(rec.U, rec.V, rec.P)
		if scattered, attenuation, scatteredRay := rec.Material.Scatter(ray, rec); scattered {
			return emitted.Add(attenuation.MulVec(r.rayColor(scatteredRay, depth-1)))
		}
		return emitted
	}

	// Background
	if r.Config.UseSkyGradient {
		unitDirection := ray.Direction.Unit()
		t := 0.5 * (unitDirection.Y + 1.0)
		return vec3.Lerp(vec3.New(1.0, 1.0, 1.0), vec3.New(0.5, 0.7, 1.0), t)
	}
	return r.Config.Background
}

// Tile represents a rendering tile
type Tile struct {
	X, Y          int // Top-left corner
	Width, Height int
}

// RenderResult holds the result of rendering a tile
type RenderResult struct {
	Tile   Tile
	Pixels []vec3.Vec3 // Row-major order
}

// Render renders the scene (single-threaded)
func (r *Renderer) Render() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, r.Config.Width, r.Config.Height))

	for j := r.Config.Height - 1; j >= 0; j-- {
		fmt.Fprintf(os.Stderr, "\rScanlines remaining: %d ", j)
		for i := 0; i < r.Config.Width; i++ {
			pixelColor := vec3.Zero()
			for s := 0; s < r.Config.SamplesPerPixel; s++ {
				u := (float64(i) + rand.Float64()) / float64(r.Config.Width-1)
				v := (float64(j) + rand.Float64()) / float64(r.Config.Height-1)
				ray := r.Camera.GetRay(u, v)
				pixelColor = pixelColor.Add(r.rayColor(ray, r.Config.MaxDepth))
			}

			rr, gg, bb := color.ToRGB(pixelColor, r.Config.SamplesPerPixel)
			// Image coordinates are flipped (0,0 is top-left)
			imgY := r.Config.Height - 1 - j
			img.Pix[(imgY*r.Config.Width+i)*4+0] = rr
			img.Pix[(imgY*r.Config.Width+i)*4+1] = gg
			img.Pix[(imgY*r.Config.Width+i)*4+2] = bb
			img.Pix[(imgY*r.Config.Width+i)*4+3] = 255
		}
	}
	fmt.Fprintln(os.Stderr, "\nDone.")
	return img
}

// RenderParallel renders the scene using multiple goroutines
func (r *Renderer) RenderParallel(numWorkers int) *image.RGBA {
	if numWorkers <= 0 {
		numWorkers = runtime.NumCPU()
	}

	img := image.NewRGBA(image.Rect(0, 0, r.Config.Width, r.Config.Height))

	// Create tiles
	tileSize := 32
	var tiles []Tile
	for y := 0; y < r.Config.Height; y += tileSize {
		for x := 0; x < r.Config.Width; x += tileSize {
			tw := min(tileSize, r.Config.Width-x)
			th := min(tileSize, r.Config.Height-y)
			tiles = append(tiles, Tile{X: x, Y: y, Width: tw, Height: th})
		}
	}

	totalTiles := len(tiles)
	var completedTiles int64

	// Create work channel
	tileChan := make(chan Tile, len(tiles))
	resultChan := make(chan RenderResult, len(tiles))

	// Start workers
	var wg sync.WaitGroup
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			// Each worker has its own RNG
			localRand := rand.New(rand.NewSource(time.Now().UnixNano() + int64(workerID)))
			
			for tile := range tileChan {
				pixels := make([]vec3.Vec3, tile.Width*tile.Height)
				
				for ty := 0; ty < tile.Height; ty++ {
					for tx := 0; tx < tile.Width; tx++ {
						i := tile.X + tx
						j := tile.Y + ty
						
						pixelColor := vec3.Zero()
						for s := 0; s < r.Config.SamplesPerPixel; s++ {
							u := (float64(i) + localRand.Float64()) / float64(r.Config.Width-1)
							v := (float64(j) + localRand.Float64()) / float64(r.Config.Height-1)
							ray := r.Camera.GetRay(u, v)
							pixelColor = pixelColor.Add(r.rayColorWithRand(ray, r.Config.MaxDepth, localRand))
						}
						
						pixels[ty*tile.Width+tx] = pixelColor
					}
				}
				
				resultChan <- RenderResult{Tile: tile, Pixels: pixels}
				
				completed := atomic.AddInt64(&completedTiles, 1)
				fmt.Fprintf(os.Stderr, "\rTiles: %d/%d (%.1f%%)", completed, totalTiles, float64(completed)/float64(totalTiles)*100)
			}
		}(w)
	}

	// Send tiles to workers
	for _, tile := range tiles {
		tileChan <- tile
	}
	close(tileChan)

	// Collect results in a separate goroutine
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Process results
	for result := range resultChan {
		for ty := 0; ty < result.Tile.Height; ty++ {
			for tx := 0; tx < result.Tile.Width; tx++ {
				i := result.Tile.X + tx
				j := result.Tile.Y + ty
				pixelColor := result.Pixels[ty*result.Tile.Width+tx]
				
				rr, gg, bb := color.ToRGB(pixelColor, r.Config.SamplesPerPixel)
				// Image coordinates are flipped (0,0 is top-left)
				imgY := r.Config.Height - 1 - j
				img.Pix[(imgY*r.Config.Width+i)*4+0] = rr
				img.Pix[(imgY*r.Config.Width+i)*4+1] = gg
				img.Pix[(imgY*r.Config.Width+i)*4+2] = bb
				img.Pix[(imgY*r.Config.Width+i)*4+3] = 255
			}
		}
	}

	fmt.Fprintln(os.Stderr, "\nDone.")
	return img
}

// rayColorWithRand computes the color using a specific random source
func (r *Renderer) rayColorWithRand(rayIn ray.Ray, depth int, rng *rand.Rand) vec3.Vec3 {
	if depth <= 0 {
		return vec3.Zero()
	}

	if hit, rec := r.World.Hit(rayIn, 0.001, math.Inf(1)); hit {
		emitted := rec.Material.Emitted(rec.U, rec.V, rec.P)
		if scattered, attenuation, scatteredRay := rec.Material.Scatter(rayIn, rec); scattered {
			return emitted.Add(attenuation.MulVec(r.rayColorWithRand(scatteredRay, depth-1, rng)))
		}
		return emitted
	}

	// Background
	if r.Config.UseSkyGradient {
		unitDirection := rayIn.Direction.Unit()
		t := 0.5 * (unitDirection.Y + 1.0)
		return vec3.Lerp(vec3.New(1.0, 1.0, 1.0), vec3.New(0.5, 0.7, 1.0), t)
	}
	return r.Config.Background
}

// SavePNG saves the image as PNG
func SavePNG(img *image.RGBA, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// SavePPM saves the image in PPM format
func SavePPM(img *image.RGBA, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	bounds := img.Bounds()
	width := bounds.Max.X - bounds.Min.X
	height := bounds.Max.Y - bounds.Min.Y

	fmt.Fprintf(f, "P3\n%d %d\n255\n", width, height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := img.RGBAAt(x, y)
			fmt.Fprintf(f, "%d %d %d\n", c.R, c.G, c.B)
		}
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
