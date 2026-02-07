# Ray Tracer in Go

A feature-complete ray tracer implemented in Go, following Peter Shirley's "Ray Tracing in One Weekend" book series.

![Sample Render](renders/complex_scene.png)

## Features

### Core Features
- **Vector Math** — Full 3D vector operations (Vec3) with dot product, cross product, reflection, refraction
- **Ray-Object Intersection** — Efficient ray-sphere and ray-triangle intersection
- **Materials**
  - Lambertian (diffuse) — Matte surfaces
  - Metal — Reflective surfaces with configurable fuzziness
  - Dielectric — Transparent materials (glass, water) with Schlick's approximation
  - Emissive — Light-emitting materials
- **Camera** — Positionable camera with:
  - Configurable field of view
  - Depth of field (defocus blur)
  - Arbitrary positioning and orientation
- **Antialiasing** — Multi-sample per pixel for smooth edges
- **Gamma Correction** — Proper gamma 2.0 correction for realistic colors

### Advanced Features
- **Parallel Rendering** — Tile-based parallel rendering using goroutines
- **Triangles & Meshes** — Support for triangle primitives and mesh objects
- **Textures**
  - Solid color
  - Checker pattern (3D procedural)
  - Perlin noise (marble-like)
  - Image textures (PNG/JPEG)
- **BVH Acceleration** — Bounding Volume Hierarchy for faster ray-scene intersection

### Output Formats
- PNG (default)
- PPM (Portable Pixmap)

## Installation

```bash
git clone https://github.com/raytracer-go
cd raytracer-go
go build -o raytracer ./cmd/raytracer
```

## Usage

### Basic Render

```bash
# Render the complex scene (default)
./raytracer -output render.png

# Render with custom settings
./raytracer -width 1920 -height 1080 -samples 500 -output hd_render.png
```

### Command Line Options

| Flag | Default | Description |
|------|---------|-------------|
| `-width` | 800 | Image width in pixels |
| `-height` | 450 | Image height in pixels |
| `-samples` | 100 | Samples per pixel (antialiasing quality) |
| `-depth` | 50 | Maximum ray bounce depth |
| `-workers` | 0 | Number of worker goroutines (0 = CPU count) |
| `-output` | render.png | Output filename |
| `-scene` | complex | Scene to render: simple, cornell, complex |
| `-benchmark` | false | Run performance benchmark |
| `-ppm` | false | Output as PPM instead of PNG |

### Scenes

**Simple Scene** — Basic test scene with three spheres:
```bash
./raytracer -scene simple -output simple.png
```

**Cornell Scene** — Cornell box-inspired scene with lighting:
```bash
./raytracer -scene cornell -output cornell.png
```

**Complex Scene** — Classic "Ray Tracing in One Weekend" cover:
```bash
./raytracer -scene complex -output complex.png
```

### Benchmarking

Compare single-threaded vs parallel rendering:

```bash
./raytracer -benchmark -width 400 -height 225 -samples 50
```

Sample output:
```
=== Ray Tracer Benchmark ===
Resolution: 400x225
Samples per pixel: 50
Max depth: 50
CPU cores: 8

Running single-threaded render...
Single-threaded time: 45.2s

Running parallel render (8 workers)...
Parallel time: 6.8s

=== Results ===
Speedup: 6.65x
Parallel efficiency: 83.1%
```

## Project Structure

```
raytracer-go/
├── cmd/raytracer/       # Main executable
│   └── main.go
├── vec3/                # 3D vector math
│   ├── vec3.go
│   └── vec3_test.go
├── ray/                 # Ray structure
│   └── ray.go
├── color/               # Color utilities
│   └── color.go
├── hittable/            # Hittable interface and list
│   └── hittable.go
├── sphere/              # Sphere primitive
│   └── sphere.go
├── triangle/            # Triangle and mesh primitives
│   └── triangle.go
├── material/            # Materials (Lambertian, Metal, Dielectric)
│   ├── material.go
│   └── textured.go
├── texture/             # Texture types
│   └── texture.go
├── camera/              # Positionable camera
│   └── camera.go
├── renderer/            # Rendering engine
│   └── renderer.go
├── bvh/                 # BVH acceleration structure
│   └── bvh.go
└── renders/             # Sample render outputs
```

## How It Works

### Ray Tracing Algorithm

1. **Camera Setup** — Position camera, calculate viewport
2. **Ray Generation** — For each pixel, generate rays through the viewport
3. **Intersection Testing** — Find closest object hit by each ray
4. **Shading** — Calculate color based on material and lighting
5. **Recursion** — For reflective/refractive materials, trace secondary rays
6. **Antialiasing** — Average multiple samples per pixel
7. **Output** — Apply gamma correction and write image

### Parallel Rendering

The renderer divides the image into 32x32 pixel tiles and distributes them across worker goroutines. Each worker:
- Has its own random number generator (avoids contention)
- Processes tiles independently
- Reports results through a channel

This achieves near-linear speedup on multi-core systems.

## Performance Tips

1. **Samples** — Start with 10-50 samples for preview, use 100-500 for final renders
2. **Resolution** — Lower resolution renders much faster; use for testing
3. **Depth** — 50 bounces is usually sufficient; more adds render time
4. **Workers** — Default (CPU count) is usually optimal

## References

- [Ray Tracing in One Weekend](https://raytracing.github.io/books/RayTracingInOneWeekend.html) by Peter Shirley
- [Ray Tracing: The Next Week](https://raytracing.github.io/books/RayTracingTheNextWeek.html) by Peter Shirley
- [Physically Based Rendering](https://www.pbr-book.org/) by Pharr, Jakob, Humphreys

## License

MIT License — See LICENSE file for details.

## Sample Renders

### Complex Scene (100 samples)
The classic "one weekend" cover scene with hundreds of spheres featuring diffuse, metal, and glass materials.

### Simple Scene
Three spheres demonstrating diffuse, metal, and glass materials with a ground plane.

### Cornell Scene  
A Cornell box-inspired scene with colored spheres and emissive lighting.

---

Built with ❤️ in Go
