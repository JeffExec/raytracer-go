// Ray Tracer in Go
// Following "Ray Tracing in One Weekend" by Peter Shirley
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"time"

	"github.com/raytracer-go/camera"
	"github.com/raytracer-go/hittable"
	"github.com/raytracer-go/material"
	"github.com/raytracer-go/renderer"
	"github.com/raytracer-go/sphere"
	"github.com/raytracer-go/vec3"
)

func main() {
	// Command line flags
	width := flag.Int("width", 800, "Image width")
	height := flag.Int("height", 450, "Image height")
	samples := flag.Int("samples", 100, "Samples per pixel")
	depth := flag.Int("depth", 50, "Maximum ray bounces")
	workers := flag.Int("workers", 0, "Number of workers (0 = number of CPUs)")
	output := flag.String("output", "render.png", "Output filename")
	scene := flag.String("scene", "complex", "Scene to render: simple, cornell, complex")
	benchmark := flag.Bool("benchmark", false, "Run benchmark comparing single vs parallel")
	ppm := flag.Bool("ppm", false, "Output as PPM instead of PNG")

	flag.Parse()

	// Seed random number generator
	rand.Seed(time.Now().UnixNano())

	if *benchmark {
		runBenchmark(*width, *height, *samples, *depth)
		return
	}

	// Set up scene
	var world *hittable.HittableList
	var cam *camera.Camera
	aspectRatio := float64(*width) / float64(*height)

	switch *scene {
	case "simple":
		world, cam = simpleScene(aspectRatio)
	case "cornell":
		world, cam = cornellScene(aspectRatio)
	default:
		world, cam = complexScene(aspectRatio)
	}

	// Create renderer
	cfg := renderer.Config{
		Width:           *width,
		Height:          *height,
		SamplesPerPixel: *samples,
		MaxDepth:        *depth,
		UseSkyGradient:  true,
	}
	r := renderer.New(cfg, cam, world)

	// Render
	fmt.Fprintf(os.Stderr, "Rendering %dx%d image with %d samples per pixel...\n", *width, *height, *samples)
	
	numWorkers := *workers
	if numWorkers == 0 {
		numWorkers = runtime.NumCPU()
	}
	
	start := time.Now()
	var img = r.RenderParallel(numWorkers)
	elapsed := time.Since(start)

	fmt.Fprintf(os.Stderr, "Render time: %v (using %d workers)\n", elapsed, numWorkers)

	// Save output
	var err error
	if *ppm {
		err = renderer.SavePPM(img, *output)
	} else {
		err = renderer.SavePNG(img, *output)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error saving image: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "Saved to %s\n", *output)
}

// simpleScene creates a simple test scene
func simpleScene(aspectRatio float64) (*hittable.HittableList, *camera.Camera) {
	world := hittable.NewHittableList()

	// Ground
	groundMat := material.NewLambertian(vec3.New(0.5, 0.5, 0.5))
	world.Add(sphere.New(vec3.New(0, -100.5, -1), 100, groundMat))

	// Center sphere (diffuse)
	centerMat := material.NewLambertian(vec3.New(0.1, 0.2, 0.5))
	world.Add(sphere.New(vec3.New(0, 0, -1), 0.5, centerMat))

	// Left sphere (glass)
	leftMat := material.NewDielectric(1.5)
	world.Add(sphere.New(vec3.New(-1, 0, -1), 0.5, leftMat))
	// Hollow glass (bubble inside)
	world.Add(sphere.New(vec3.New(-1, 0, -1), -0.45, leftMat))

	// Right sphere (metal)
	rightMat := material.NewMetal(vec3.New(0.8, 0.6, 0.2), 0.0)
	world.Add(sphere.New(vec3.New(1, 0, -1), 0.5, rightMat))

	// Camera
	cam := camera.New(camera.Config{
		LookFrom:    vec3.New(0, 0, 0),
		LookAt:      vec3.New(0, 0, -1),
		VUp:         vec3.New(0, 1, 0),
		VFov:        90,
		AspectRatio: aspectRatio,
		Aperture:    0,
		FocusDist:   1,
	})

	return world, cam
}

// cornellScene creates a Cornell box-inspired scene
func cornellScene(aspectRatio float64) (*hittable.HittableList, *camera.Camera) {
	world := hittable.NewHittableList()

	// Ground
	groundMat := material.NewLambertian(vec3.New(0.48, 0.83, 0.53))
	world.Add(sphere.New(vec3.New(0, -1000, 0), 1000, groundMat))

	// Light (emissive sphere in the sky)
	lightMat := material.NewDiffuseLight(vec3.New(7, 7, 7))
	world.Add(sphere.New(vec3.New(0, 10, 0), 3, lightMat))

	// Various spheres
	redMat := material.NewLambertian(vec3.New(0.65, 0.05, 0.05))
	world.Add(sphere.New(vec3.New(-2, 0.5, -2), 0.5, redMat))

	whiteMat := material.NewLambertian(vec3.New(0.73, 0.73, 0.73))
	world.Add(sphere.New(vec3.New(0, 0.5, -2), 0.5, whiteMat))

	greenMat := material.NewLambertian(vec3.New(0.12, 0.45, 0.15))
	world.Add(sphere.New(vec3.New(2, 0.5, -2), 0.5, greenMat))

	glassMat := material.NewDielectric(1.5)
	world.Add(sphere.New(vec3.New(0, 1.5, 0), 1.5, glassMat))

	metalMat := material.NewMetal(vec3.New(0.7, 0.6, 0.5), 0.0)
	world.Add(sphere.New(vec3.New(-3, 1, 1), 1, metalMat))

	// Camera
	cam := camera.New(camera.Config{
		LookFrom:    vec3.New(10, 3, 10),
		LookAt:      vec3.New(0, 1, 0),
		VUp:         vec3.New(0, 1, 0),
		VFov:        30,
		AspectRatio: aspectRatio,
		Aperture:    0.1,
		FocusDist:   14,
	})

	return world, cam
}

// complexScene creates the classic "Ray Tracing in One Weekend" cover scene
func complexScene(aspectRatio float64) (*hittable.HittableList, *camera.Camera) {
	world := hittable.NewHittableList()

	// Ground
	groundMat := material.NewLambertian(vec3.New(0.5, 0.5, 0.5))
	world.Add(sphere.New(vec3.New(0, -1000, 0), 1000, groundMat))

	// Generate random small spheres
	for a := -11; a < 11; a++ {
		for b := -11; b < 11; b++ {
			chooseMat := rand.Float64()
			center := vec3.New(float64(a)+0.9*rand.Float64(), 0.2, float64(b)+0.9*rand.Float64())

			// Avoid placing spheres too close to the big spheres
			if center.Sub(vec3.New(4, 0.2, 0)).Length() > 0.9 {
				var sphereMat hittable.Material

				if chooseMat < 0.8 {
					// Diffuse
					albedo := vec3.Random().MulVec(vec3.Random())
					sphereMat = material.NewLambertian(albedo)
				} else if chooseMat < 0.95 {
					// Metal
					albedo := vec3.RandomRange(0.5, 1)
					fuzz := rand.Float64() * 0.5
					sphereMat = material.NewMetal(albedo, fuzz)
				} else {
					// Glass
					sphereMat = material.NewDielectric(1.5)
				}

				world.Add(sphere.New(center, 0.2, sphereMat))
			}
		}
	}

	// Big spheres
	glassMat := material.NewDielectric(1.5)
	world.Add(sphere.New(vec3.New(0, 1, 0), 1.0, glassMat))

	diffuseMat := material.NewLambertian(vec3.New(0.4, 0.2, 0.1))
	world.Add(sphere.New(vec3.New(-4, 1, 0), 1.0, diffuseMat))

	metalMat := material.NewMetal(vec3.New(0.7, 0.6, 0.5), 0.0)
	world.Add(sphere.New(vec3.New(4, 1, 0), 1.0, metalMat))

	// Camera - classic viewpoint
	cam := camera.New(camera.Config{
		LookFrom:    vec3.New(13, 2, 3),
		LookAt:      vec3.New(0, 0, 0),
		VUp:         vec3.New(0, 1, 0),
		VFov:        20,
		AspectRatio: aspectRatio,
		Aperture:    0.1,
		FocusDist:   10,
	})

	return world, cam
}

// runBenchmark compares single-threaded vs parallel rendering
func runBenchmark(width, height, samples, depth int) {
	fmt.Println("=== Ray Tracer Benchmark ===")
	fmt.Printf("Resolution: %dx%d\n", width, height)
	fmt.Printf("Samples per pixel: %d\n", samples)
	fmt.Printf("Max depth: %d\n", depth)
	fmt.Printf("CPU cores: %d\n", runtime.NumCPU())
	fmt.Println()

	// Use a smaller configuration for benchmarking
	aspectRatio := float64(width) / float64(height)
	world, cam := simpleScene(aspectRatio)

	cfg := renderer.Config{
		Width:           width,
		Height:          height,
		SamplesPerPixel: samples,
		MaxDepth:        depth,
		UseSkyGradient:  true,
	}
	r := renderer.New(cfg, cam, world)

	// Single-threaded
	fmt.Println("Running single-threaded render...")
	start := time.Now()
	_ = r.RenderParallel(1)
	singleTime := time.Since(start)
	fmt.Printf("Single-threaded time: %v\n\n", singleTime)

	// Parallel with all cores
	numCores := runtime.NumCPU()
	fmt.Printf("Running parallel render (%d workers)...\n", numCores)
	start = time.Now()
	_ = r.RenderParallel(numCores)
	parallelTime := time.Since(start)
	fmt.Printf("Parallel time: %v\n\n", parallelTime)

	// Calculate speedup
	speedup := float64(singleTime) / float64(parallelTime)
	efficiency := speedup / float64(numCores) * 100

	fmt.Println("=== Results ===")
	fmt.Printf("Speedup: %.2fx\n", speedup)
	fmt.Printf("Parallel efficiency: %.1f%%\n", efficiency)
}
