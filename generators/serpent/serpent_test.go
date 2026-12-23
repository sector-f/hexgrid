package serpent

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

func TestGenerateIsDeterministic(t *testing.T) {
	opts := DefaultOptions()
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
	opts := DefaultOptions()
	opts.AccentGlow = true
	opts.CloudCover = 0.3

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
		Generator:        "serpent",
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

	metadata.Generator = "pcb"
	if _, err := OptionsFromMetadata(metadata); err == nil || errors.Is(err, ErrAlgorithmVersionMismatch) {
		t.Errorf("error for a different generator = %v, want a different error", err)
	}
}

func TestGenerateContextStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := GenerateContext(ctx, DefaultOptions()); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestValidateRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*Options)
	}{
		{"empty base color", func(o *Options) { o.BaseColor = " " }},
		{"unknown orientation", func(o *Options) { o.Orientation = "round" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"unknown pose", func(o *Options) { o.Pose = "asleep" }},
		{"empty head", func(o *Options) { o.Head = "" }},
		{"unknown skin", func(o *Options) { o.Skin = "fur" }},
		{"unknown cloud style", func(o *Options) { o.CloudStyle = "rain" }},
		{"negative legs", func(o *Options) { o.Legs = -1 }},
		{"too many legs", func(o *Options) { o.Legs = 9 }},
		{"cloud cover above one", func(o *Options) { o.CloudCover = 1.1 }},
		{"cloud cover is not a number", func(o *Options) { o.CloudCover = math.NaN() }},
		{"traces too wide", func(o *Options) { o.TraceStrokeWidth = 0.05 }},
	}
	if err := DefaultOptions().Validate(); err != nil {
		t.Fatalf("default options are invalid: %v", err)
	}
	for _, tt := range tests {
		opts := DefaultOptions()
		tt.configure(&opts)
		if err := opts.Validate(); err == nil {
			t.Errorf("%s: Validate() returned nil", tt.name)
		}
	}
}

func TestGenerateRejectsTooSmallCanvas(t *testing.T) {
	for _, pose := range append(poses, Auto) {
		opts := DefaultOptions()
		opts.Pose = pose
		opts.Width, opts.Height = 3, 3
		if _, err := Generate(opts); !errors.Is(err, errTooSmall) {
			t.Errorf("%s: error = %v, want errTooSmall", pose, err)
		}
	}
}

// TestLineWeight checks that the lines can become wider without a notice.
func TestLineWeight(t *testing.T) {
	o := DefaultOptions()
	o.LineWeight, o.Seed = 1.5, new(int64(1))
	scene, err := GenerateScene(genopts.WithNotices(t.Context(), func(notice string) { t.Error(notice) }), o)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := scene.Options.TraceStrokeWidth, 1.5*o.TraceStrokeWidth; math.Abs(got-want) > 1e-9 {
		t.Errorf("the traces are %g wide, want %g", got, want)
	}
}

// TestHeadOutlinesClose checks that the outline of each head leads back to the neck
// without touching itself, and that the head stays inside its room.
func TestHeadOutlinesClose(t *testing.T) {
	for kind, design := range designs {
		f := frame{direction: 0, side: -1}
		outline := f.walk(-0.5, halfWidth, design.outline...)
		if end := outline[len(outline)-1]; end != f.at(-0.5, -halfWidth) {
			t.Errorf("%s: the outline ends at %v, want %v", kind, end, f.at(-0.5, -halfWidth))
		}
		seen := map[pos]bool{}
		for _, p := range outline {
			if seen[p] {
				t.Errorf("%s: the outline visits %v twice", kind, p)
			}
			seen[p] = true
		}
	}
}

// TestEveryChoiceFits renders each head in each pose, on canvases of different
// proportions and in both orientations.
func TestEveryChoiceFits(t *testing.T) {
	for i, pose := range poses {
		for j, kind := range headKinds {
			for k, orientation := range []string{"pointy", "flat"} {
				t.Run(pose+" "+kind+" "+orientation, func(t *testing.T) {
					t.Parallel()
					o := DefaultOptions()
					o.Pose, o.Head, o.Orientation = pose, kind, orientation
					o.Skin, o.CloudStyle = skins[(i+j)%len(skins)], cloudStyles[(j+k)%len(cloudStyles)]
					o.Seed = new(int64(i*len(headKinds) + j))
					size := [][2]float64{{16, 9}, {11, 14}, {12, 12}}[(i+j+k)%3]
					o.Width, o.Height = size[0], size[1]
					check(t, o)
				})
			}
		}
	}
}

func TestRandomOptions(t *testing.T) {
	runs := 200
	if testing.Short() {
		runs = 20
	}
	for seed := range int64(runs) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			rng := rand.New(rand.NewSource(seed))
			o := DefaultOptions()
			o.Seed = &seed
			o.Width, o.Height = 9+8*rng.Float64(), 9+8*rng.Float64()
			o.Pitch = 0.05 + 0.02*rng.Float64()
			o.TraceStrokeWidth = (0.1 + 0.4*rng.Float64()) * o.Pitch
			if rng.Intn(2) == 0 {
				o.Orientation = "flat"
			}
			if rng.Intn(3) == 0 {
				o.BottomWidth = o.Width * (0.8 + 0.2*rng.Float64())
			}
			o.Legs = rng.Intn(maxLegs + 1)
			o.Pearl = rng.Intn(4) > 0
			o.CloudCover = rng.Float64()
			check(t, o)
		})
	}
}

// check builds a dragon and checks that its parts stay apart and that the renderer
// accepts it.
func check(t *testing.T, o Options) *design {
	t.Helper()
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	d, err := buildSerpent(t.Context(), o, 1)
	if err != nil {
		t.Fatal(err)
	}
	checkPath(t, d)
	checkTraces(t, d)
	if d.legs > o.Legs || d.headKind == HeadViper && d.legs > 0 {
		t.Errorf("the %s has %d legs, and the limit is %d", d.headKind, d.legs, o.Legs)
	}
	if d.hasPearl && !o.Pearl {
		t.Error("the dragon has a pearl, want none")
	}
	if o.CloudCover == 0 && len(d.clouds) > 0 {
		t.Errorf("the picture has %d clouds, want none", len(d.clouds))
	}
	// The dragon stays on the canvas, and only clouds run past the edges.
	for i := dimLayer; i < layerCount; i++ {
		for _, c := range d.layers[i].Components {
			if !o.inside(c.Position.Add(d.shift), 0) {
				t.Fatalf("the dragon leaves the canvas at %v", c.Position)
			}
		}
	}
	if _, err := hexgrid.Render(d.scene("")); err != nil {
		t.Error(err)
	}
	return d
}

// checkPath checks that the body crosses itself only straight through, and that one
// part of each crossing is on top.
func checkPath(t *testing.T, d *design) {
	t.Helper()
	visits := map[pos][]int{}
	for i, p := range d.points {
		visits[p] = append(visits[p], i)
	}
	crossings := 0
	for p, at := range visits {
		if len(at) == 1 {
			continue
		}
		crossings++
		if len(at) > 2 {
			t.Fatalf("the body visits %v %d times", p, len(at))
		}
		for _, i := range at {
			if i == 0 || i == len(d.dirs) || d.dirs[i-1] != d.dirs[i] {
				t.Fatalf("the body turns or ends at the crossing %v", p)
			}
		}
	}
	want := map[string][2]int{PoseWave: {0, 0}, PoseBends: {0, 0}, PoseLoop: {1, 1}, PoseCoiled: {0, longestPath}}[d.pose]
	if crossings < want[0] || crossings > want[1] || crossings != len(d.crossings) {
		t.Errorf("the pose %s has %d crossings and lists %d", d.pose, crossings, len(d.crossings))
	}
	for _, c := range d.crossings {
		if c[0].over == c[1].over {
			t.Error("no part of a crossing is on top")
		}
	}
}

// checkTraces checks that no two traces share a step and that no two components of a
// layer share a position.
func checkTraces(t *testing.T, d *design) {
	t.Helper()
	steps := map[step]bool{}
	for i, l := range d.layers {
		seen := map[pos]bool{}
		for _, c := range l.Components {
			if seen[c.Position] {
				t.Fatalf("layer %d has two components at %v", i, c.Position)
			}
			seen[c.Position] = true
		}
		for _, trace := range l.Traces {
			path := join(append([]pos{trace.Start}, trace.Path...)...)
			for j := range path[1:] {
				s := step{path[j], path[j+1]}
				if steps[s] || steps[step{s.to, s.from}] {
					t.Fatalf("two traces share the step from %v to %v", s.from, s.to)
				}
				steps[s] = true
			}
		}
	}
}

// TestBackFacesUp checks that the dragons in the stretched poses do not fly with
// their legs in the air.
func TestBackFacesUp(t *testing.T) {
	for _, pose := range []string{PoseWave, PoseBends} {
		for seed := range int64(20) {
			t.Run(fmt.Sprint(pose, seed), func(t *testing.T) {
				t.Parallel()
				o := DefaultOptions()
				o.Pose, o.Seed = pose, &seed
				d, err := buildSerpent(t.Context(), o, 1)
				if err != nil {
					t.Fatal(err)
				}
				l := o.plane()
				up := 0
				for _, direction := range d.dirs {
					if l.at(toward(pos{}, direction+d.side, 1)).y+l.at(toward(pos{}, direction+2*d.side, 1)).y < 0.01 {
						up++
					}
				}
				if share := float64(up) / float64(len(d.dirs)); share < 0.75 {
					t.Errorf("the back faces up along %.0f%% of the body", 100*share)
				}
			})
		}
	}
}

// TestOptionsChangeOnlyTheirPart checks that the clouds and the pattern of the skin do
// not change the path of a seed.
func TestOptionsChangeOnlyTheirPart(t *testing.T) {
	build := func(configure func(*Options)) *design {
		o := DefaultOptions()
		o.Seed = new(int64(3))
		configure(&o)
		d, err := buildSerpent(t.Context(), o, 1)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	want := build(func(*Options) {})
	for name, configure := range map[string]func(*Options){
		"skin":        func(o *Options) { o.Skin = SkinLinks },
		"no legs":     func(o *Options) { o.Legs = 0 },
		"no clouds":   func(o *Options) { o.CloudCover = 0 },
		"cloud style": func(o *Options) { o.CloudStyle = CloudStripes },
	} {
		if got := build(configure); !slices.Equal(got.points, want.points) || got.headKind != want.headKind {
			t.Errorf("%s: the option changes the path or the head", name)
		}
	}
}
