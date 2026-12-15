package landscape

import (
	"context"
	"errors"
	"math/rand"
	"strconv"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

// smallOptions returns the default options with a small canvas, a coarse
// lattice, and a small world, which keeps the tests fast.
func smallOptions() Options {
	o := DefaultOptions()
	o.Width, o.Height = 3, 2
	o.Pitch, o.Grout, o.ComponentStrokeWidth = 0.1, 0.01, 0.005
	o.WorldWidth, o.WorldHeight = 12, 12
	o.FeatureSize = 4
	o.Samples = 2
	return o
}

// renderTestDots builds the world for o and seed and renders its dots.
func renderTestDots(t *testing.T, o Options, seed int64) (*world, []dot) {
	t.Helper()
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	w, err := newWorld(t.Context(), o, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	dots, err := renderDots(t.Context(), o, w)
	if err != nil {
		t.Fatal(err)
	}
	return w, dots
}

// countSurfaces returns the number of dots that show each surface.
func countSurfaces(dots []dot) [surfaceCount]int {
	var count [surfaceCount]int
	for _, d := range dots {
		count[d.surface]++
	}
	return count
}

func TestGenerateIsDeterministic(t *testing.T) {
	opts := smallOptions()
	opts.Seed = new(int64(7))
	first, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	svgtest.CheckWellFormed(t, first)
	second, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Error("two generations with the same seed produced different SVGs")
	}
}

func TestMetadataReproducesSVG(t *testing.T) {
	opts := smallOptions()
	opts.Orientation = "flat"
	opts.Island = 0.5

	svg, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Seed != nil {
		t.Fatal("Generate() set the seed of the caller's options")
	}
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	recorded, err := OptionsFromMetadata(metadata)
	if err != nil {
		t.Fatal(err)
	}
	if recorded.Seed == nil || *recorded.Seed != metadata.Seed {
		t.Fatalf("recorded seed = %v, want %d", recorded.Seed, metadata.Seed)
	}
	again, err := Generate(recorded)
	if err != nil {
		t.Fatal(err)
	}
	if again != svg {
		t.Error("the recorded options do not reproduce the SVG")
	}
}

func TestOptionsFromMetadataRejectsMismatches(t *testing.T) {
	metadata := hexgrid.GenerationMetadata{
		Generator:        "landscape",
		AlgorithmVersion: AlgorithmVersion + 1,
		Options:          []byte(`{"Width":12}`),
	}
	options, err := OptionsFromMetadata(metadata)
	if !errors.Is(err, ErrAlgorithmVersionMismatch) {
		t.Errorf("error for a newer version = %v, want ErrAlgorithmVersionMismatch", err)
	}
	if options.Width != 12 {
		t.Errorf("width for a newer version = %g, want the decoded value 12", options.Width)
	}

	metadata.Generator = "contour"
	if _, err := OptionsFromMetadata(metadata); err == nil || errors.Is(err, ErrAlgorithmVersionMismatch) {
		t.Errorf("error for a different generator = %v, want a different error", err)
	}
}

func TestGenerateContextStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := GenerateContext(ctx, smallOptions()); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestGenerateRejectsTooSmallCanvas(t *testing.T) {
	opts := smallOptions()
	opts.Width, opts.Height = 0.15, 0.15
	if _, err := Generate(opts); err == nil {
		t.Error("expected an error for a canvas without room for a cell")
	}
}

func TestValidateRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*Options)
	}{
		{"empty land color", func(o *Options) { o.LandColor = " " }},
		{"named water color", func(o *Options) { o.WaterColor = "blue" }},
		{"four-digit sky color", func(o *Options) { o.SkyColor = "#1234" }},
		{"empty sun color", func(o *Options) { o.SunColor = "" }},
		{"unknown orientation", func(o *Options) { o.Orientation = "round" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"negative pitch", func(o *Options) { o.Pitch = -1 }},
		{"grout as wide as the pitch", func(o *Options) { o.Grout = o.Pitch }},
		{"glow without opacity", func(o *Options) { o.LandGlow, o.GlowOpacity = true, 0 }},
		{"tiny world", func(o *Options) { o.WorldWidth = 0.5 }},
		{"huge world", func(o *Options) { o.WorldHeight = 501 }},
		{"tiny feature size", func(o *Options) { o.FeatureSize = 0.5 }},
		{"negative mountains", func(o *Options) { o.Mountains = -1 }},
		{"too much warp", func(o *Options) { o.Warp = 3 }},
		{"too much erosion", func(o *Options) { o.Erosion = 11 }},
		{"flat relief", func(o *Options) { o.Relief = 0 }},
		{"too much water", func(o *Options) { o.WaterFraction = 0.95 }},
		{"island above 1", func(o *Options) { o.Island = 2 }},
		{"negative lake area", func(o *Options) { o.MinLakeArea = -1 }},
		{"negative detail", func(o *Options) { o.Detail = -1 }},
		{"tiny detail size", func(o *Options) { o.DetailSize = 0.01 }},
		{"waves above 1", func(o *Options) { o.Waves = 1.5 }},
		{"camera east of the world", func(o *Options) { o.CameraX = o.WorldWidth }},
		{"camera south of the world", func(o *Options) { o.CameraY = -o.WorldHeight }},
		{"camera on the ground", func(o *Options) { o.CameraHeight = 0 }},
		{"camera heading beyond a turn", func(o *Options) { o.CameraHeading = 400 }},
		{"camera tilted past straight up", func(o *Options) { o.CameraTilt = 91 }},
		{"zero field of view", func(o *Options) { o.FieldOfView = 0 }},
		{"sun far below the horizon", func(o *Options) { o.SunElevation = -20 }},
		{"huge sun", func(o *Options) { o.SunSize = 30 }},
		{"negative haze distance", func(o *Options) { o.HazeDistance = -1 }},
		{"one haze level", func(o *Options) { o.HazeLevels = 1 }},
		{"halftone scale below 0.1", func(o *Options) { o.HalftoneMinScale = 0.05 }},
		{"no samples", func(o *Options) { o.Samples = 0 }},
		{"too many samples", func(o *Options) { o.Samples = 7 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultOptions()
			tt.configure(&opts)
			if err := opts.Validate(); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestValidateAcceptsShortHexColors(t *testing.T) {
	opts := DefaultOptions()
	opts.LandColor, opts.WaterColor, opts.SkyColor, opts.SunColor = "#fa0", " #0af ", "#123456", "#FFF"
	if err := opts.Validate(); err != nil {
		t.Error(err)
	}
}

func TestCameraLookingStraightUpSeesOnlySky(t *testing.T) {
	opts := smallOptions()
	opts.CameraTilt = 90
	_, dots := renderTestDots(t, opts, 1)
	if count := countSurfaces(dots); count[sky] != len(dots) {
		t.Errorf("surfaces = %v, want only sky", count)
	}
}

func TestCameraLookingStraightDownSeesNoSky(t *testing.T) {
	opts := smallOptions()
	opts.CameraTilt = -90
	_, dots := renderTestDots(t, opts, 1)
	if count := countSurfaces(dots); count[sky] != 0 || count[sun] != 0 {
		t.Errorf("surfaces = %v, want no sky or sun", count)
	}
}

// TestSunAppearsWhereItShines points the camera at a high sun, which no
// mountain can hide, and then turns the camera away from it.
func TestSunAppearsWhereItShines(t *testing.T) {
	opts := smallOptions()
	opts.SunAzimuth, opts.SunElevation = 120, 50
	opts.CameraHeading, opts.CameraTilt = 120, 50
	_, dots := renderTestDots(t, opts, 2)
	middle := hexgrid.GridPosition{}
	found := false
	for _, d := range dots {
		if d.component.Position == middle {
			found = true
			if d.surface != sun {
				t.Errorf("the middle cell shows surface %d, want the sun", d.surface)
			}
		}
	}
	if !found {
		t.Fatal("no dot lies in the middle of the canvas")
	}

	opts.CameraHeading = 300
	_, dots = renderTestDots(t, opts, 2)
	if count := countSurfaces(dots); count[sun] != 0 {
		t.Errorf("the camera sees %d sun dots while it faces away from the sun", count[sun])
	}
}

func TestCameraStandsAboveTheSurface(t *testing.T) {
	opts := smallOptions()
	opts.CameraX, opts.CameraY, opts.CameraHeight = 2, -3, 50
	o, err := normalizeOptions(opts)
	if err != nil {
		t.Fatal(err)
	}
	w, err := newWorld(t.Context(), o, rand.New(rand.NewSource(4)))
	if err != nil {
		t.Fatal(err)
	}
	cam := newCamera(o, w)
	// The heightmap's y axis grows toward the south from the northern edge,
	// so a camera 3 km south of the middle lies 9 km from the northern edge.
	if cam.position.x != 8 || cam.position.y != 9 {
		t.Errorf("camera at (%g, %g) in the heightmap's axes, want (8, 9)", cam.position.x, cam.position.y)
	}
	surface := w.surfaceHeight(cam.position.x, cam.position.y)
	if above := cam.position.z - surface; above < 0.0499 || above > 0.0501 {
		t.Errorf("camera stands %g km above the surface, want 0.05", above)
	}
}

// TestRaysThatLeaveTheWorldMeetTheSea checks that a ray that descends past
// the edge of the world meets the sea beyond it.
func TestRaysThatLeaveTheWorldMeetTheSea(t *testing.T) {
	opts := smallOptions()
	o, err := normalizeOptions(opts)
	if err != nil {
		t.Fatal(err)
	}
	w, err := newWorld(t.Context(), o, rand.New(rand.NewSource(5)))
	if err != nil {
		t.Fatal(err)
	}
	// The ray starts high above the eastern edge and descends eastward, so
	// it never passes over the world.
	start := vec{w.width, w.height / 2, 5}
	d := vec{1, 0, -0.5}.normalize()
	distance, hit := w.march(start, d)
	if !hit {
		t.Fatal("the ray does not meet the sea")
	}
	if p := start.add(d.scale(distance)); p.z > 1e-9 || p.z < -1e-9 || !w.wet(p.x, p.y) {
		t.Errorf("the ray meets the surface at %+v, want the sea at z = 0", p)
	}
}

func TestSceneDrawsEachSurfaceInItsColor(t *testing.T) {
	opts := smallOptions()
	opts.HazeLevels = 4
	opts.CameraTilt = -2
	opts.SunAzimuth, opts.SunElevation = 0, 5
	o, err := normalizeOptions(opts)
	if err != nil {
		t.Fatal(err)
	}
	_, dots := renderTestDots(t, o, 6)
	s := scene(o, dots, "")
	want := map[string]string{"sky": o.SkyColor, "sun": o.SunColor}
	for level := range o.HazeLevels {
		share := float64(level) / float64(o.HazeLevels-1)
		want["land-"+strconv.Itoa(level)] = mixColors(o.LandColor, o.SkyColor, share)
		want["water-"+strconv.Itoa(level)] = mixColors(o.WaterColor, o.SkyColor, share)
	}
	total := 0
	for _, layer := range s.Layers {
		color, ok := want[layer.Name]
		if !ok {
			t.Errorf("unexpected layer %q", layer.Name)
			continue
		}
		if layer.Color != color {
			t.Errorf("layer %q has color %s, want %s", layer.Name, layer.Color, color)
		}
		if len(layer.Components) == 0 {
			t.Errorf("layer %q is empty", layer.Name)
		}
		total += len(layer.Components)
	}
	if total != len(dots) {
		t.Errorf("the layers hold %d dots, want %d", total, len(dots))
	}
	if _, err := hexgrid.BuildGeometry(s); err != nil {
		t.Fatal(err)
	}
}

func TestMixColors(t *testing.T) {
	tests := []struct {
		a, b  string
		share float64
		want  string
	}{
		{"#000000", "#FFFFFF", 0, "#000000"},
		{"#000000", "#FFFFFF", 1, "#FFFFFF"},
		{"#000000", "#ffffff", 0.5, "#808080"},
		{"#f00", "#00F", 0.25, "#BF0040"},
	}
	for _, tt := range tests {
		if got := mixColors(tt.a, tt.b, tt.share); got != tt.want {
			t.Errorf("mixColors(%s, %s, %g) = %s, want %s", tt.a, tt.b, tt.share, got, tt.want)
		}
	}
}
