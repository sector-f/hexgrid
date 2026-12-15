package contour

import (
	"context"
	"errors"
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

// smallOptions returns the default options on a small canvas, which keeps the
// tests fast.
func smallOptions() Options {
	o := DefaultOptions()
	o.Width, o.Height = 5, 4
	return o
}

// buildTestMap builds a map with the given options and seed.
func buildTestMap(t *testing.T, o Options, seed int64) *drawing {
	t.Helper()
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	d, err := buildMap(t.Context(), o, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// tracePath returns every cell that a trace passes through, including its
// two ends.
func tracePath(trace hexgrid.GridTrace) []hexgrid.GridPosition {
	path := []hexgrid.GridPosition{trace.Start}
	for _, waypoint := range trace.Path {
		from := path[len(path)-1]
		steps := from.DistanceTo(waypoint)
		d := waypoint.Sub(from)
		step := hexgrid.GridPosition{Q: d.Q / steps, R: d.R / steps}
		for range steps {
			path = append(path, path[len(path)-1].Add(step))
		}
	}
	return path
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
	opts.LandStyle = LandContours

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
		Generator:        "contour",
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

	metadata.Generator = "hive"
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
	opts := DefaultOptions()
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
		{"empty base color", func(o *Options) { o.BaseColor = " " }},
		{"empty accent color", func(o *Options) { o.AccentColor = "" }},
		{"unknown orientation", func(o *Options) { o.Orientation = "round" }},
		{"unknown land style", func(o *Options) { o.LandStyle = "relief" }},
		{"unknown water style", func(o *Options) { o.WaterStyle = "" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"negative pitch", func(o *Options) { o.Pitch = -1 }},
		{"grout as wide as the pitch", func(o *Options) { o.Grout = o.Pitch }},
		{"glow without opacity", func(o *Options) { o.AccentGlow, o.AccentGlowOpacity = true, 0 }},
		{"tiny feature size", func(o *Options) { o.FeatureSize = 0.1 }},
		{"negative mountains", func(o *Options) { o.Mountains = -1 }},
		{"too much warp", func(o *Options) { o.Warp = 3 }},
		{"too much erosion", func(o *Options) { o.Erosion = 11 }},
		{"no water", func(o *Options) { o.WaterFraction = 0 }},
		{"too much water", func(o *Options) { o.WaterFraction = 0.95 }},
		{"negative lake area", func(o *Options) { o.MinLakeArea = -1 }},
		{"negative river area", func(o *Options) { o.RiverArea = -1 }},
		{"one contour level", func(o *Options) { o.ContourLevels = 1 }},
		{"negative index interval", func(o *Options) { o.IndexEvery = -1 }},
		{"no contour lines", func(o *Options) { o.ContourLines = 0 }},
		{"five index lines", func(o *Options) { o.IndexLines = 5 }},
		{"zero water interval", func(o *Options) { o.WaterInterval = 0 }},
		{"no water lines", func(o *Options) { o.WaterLines = 0 }},
		{"one halftone level", func(o *Options) { o.HalftoneLevels = 1 }},
		{"halftone scale below 0.1", func(o *Options) { o.HalftoneMinScale = 0.05 }},
		{"no hillshade relief", func(o *Options) { o.HillshadeRelief = 0 }},
		{"contours too wide", func(o *Options) { o.LandStyle, o.TraceSpacing = LandContours, 0.1 }},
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

// TestValidateChecksLineWidthOnlyForLines checks that wide contours are
// accepted when no style draws lines.
func TestValidateChecksLineWidthOnlyForLines(t *testing.T) {
	opts := DefaultOptions()
	opts.TraceSpacing = 0.1
	if err := opts.Validate(); err != nil {
		t.Errorf("hillshade and halftone water with wide contours: %v", err)
	}
	opts.WaterStyle = WaterRings
	if err := opts.Validate(); err == nil {
		t.Error("rings with wide contours: expected an error")
	}
}

// TestEveryStyleBuildsValidGeometry checks every combination of the land and
// water styles in both orientations.
func TestEveryStyleBuildsValidGeometry(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, land := range landStyles {
			for _, water := range waterStyles {
				t.Run(orientation+"/"+land+"/"+water, func(t *testing.T) {
					t.Parallel()
					opts := smallOptions()
					opts.Orientation, opts.LandStyle, opts.WaterStyle = orientation, land, water
					d := buildTestMap(t, opts, 3)
					if _, err := hexgrid.BuildGeometry(d.scene("")); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}

// TestMapAlwaysHasWater checks that the sea keeps at least one cell when
// every hollow below sea level is smaller than the smallest lake.
func TestMapAlwaysHasWater(t *testing.T) {
	for seed := range int64(5) {
		opts := smallOptions()
		opts.WaterFraction = 0.01
		opts.MinLakeArea = 100
		d := buildTestMap(t, opts, seed)
		if len(d.l.surface) == 0 {
			t.Errorf("seed %d: the map has no water", seed)
		}
		if len(d.waterDots) == 0 {
			t.Errorf("seed %d: the map draws no water", seed)
		}
	}
}

// TestSeaCoversTheWaterFraction checks that the sea covers at least the
// requested fraction of the cells when every hollow may hold water.
func TestSeaCoversTheWaterFraction(t *testing.T) {
	opts := smallOptions()
	opts.MinLakeArea = 0
	d := buildTestMap(t, opts, 1)
	sea := 0
	for _, p := range d.l.cells {
		if s, wet := d.l.surface[p]; wet && s == d.l.seaLevel {
			sea++
		}
	}
	if fraction := float64(sea) / float64(len(d.l.cells)); fraction < opts.WaterFraction {
		t.Errorf("the sea covers %.3f of the cells, want at least %g", fraction, opts.WaterFraction)
	}
}

// TestRiversReachTheWater checks that every river cell continues into another
// river cell, into the water, or off the canvas, and that a river area of
// zero turns the rivers off.
func TestRiversReachTheWater(t *testing.T) {
	d := buildTestMap(t, smallOptions(), 1)
	l := d.l
	rivers := 0
	for _, p := range l.cells {
		if !l.river(p) {
			continue
		}
		rivers++
		continues := l.onEdge(p)
		for _, q := range neighbors(p) {
			if l.flow[q] > l.flow[p] && (l.river(q) || l.wet(q)) {
				continues = true
			}
		}
		if !continues {
			t.Errorf("the river ends at %v", p)
		}
	}
	if rivers == 0 {
		t.Fatal("the map has no rivers")
	}

	opts := smallOptions()
	opts.RiverArea = 0
	if dry := buildTestMap(t, opts, 1); len(dry.waterDots) != len(dry.l.surface) {
		t.Errorf("the map has %d accent dots, want one for each of the %d water cells", len(dry.waterDots), len(dry.l.surface))
	}
}

// TestContourLinesStayApart checks that no two contour lines share a cell,
// that no line passes through a dot or the water, that each line runs around
// land above its level, and that each open line ends at a river, at the
// water, or beyond the canvas.
func TestContourLinesStayApart(t *testing.T) {
	opts := smallOptions()
	opts.LandStyle = LandContours
	d := buildTestMap(t, opts, 2)
	l := d.l
	if len(d.landTraces) == 0 {
		t.Fatal("the map has no contour lines")
	}
	seen := make(map[hexgrid.GridPosition]int)
	for i, trace := range d.landTraces {
		path := tracePath(trace)
		start, end := path[0], path[len(path)-1]
		closed := trace.HideTerminal && start == end && !d.anchors[start]
		if closed {
			path = path[:len(path)-1]
		} else {
			for _, p := range []hexgrid.GridPosition{start, end} {
				if l.onCanvas[p] && !d.anchors[p] {
					t.Errorf("line %d ends at %v, which is neither an anchor nor beyond the canvas", i, p)
				}
			}
		}
		for _, p := range path {
			if d.anchors[p] || !l.onCanvas[p] {
				continue
			}
			if l.wet(p) || l.river(p) {
				t.Errorf("line %d passes through the water or a river at %v", i, p)
			}
			if other, taken := seen[p]; taken {
				t.Errorf("lines %d and %d share the cell %v", other, i, p)
			}
			seen[p] = i
		}
	}
}

// TestContourLinesFollowTheHeight checks that each closed contour line runs
// through cells above its level, and that the index lines have more lines.
func TestContourLinesFollowTheHeight(t *testing.T) {
	opts := smallOptions()
	opts.LandStyle = LandContours
	o, err := normalizeOptions(opts)
	if err != nil {
		t.Fatal(err)
	}
	d := buildTestMap(t, o, 2)
	l := d.l
	interval := l.interval()
	inBand := func(p hexgrid.GridPosition, level int) bool {
		return l.surfaceHeight(p) > l.seaLevel+float64(level)*interval
	}
	start := make(map[hexgrid.GridPosition]bool)
	for _, p := range l.cells {
		start[p] = true
	}
	paths, err := d.peel(t.Context(), start, inBand, nil, nil, 1, o.ContourLevels-1)
	if err != nil {
		t.Fatal(err)
	}
	levels := make(map[int]bool)
	for _, path := range paths {
		levels[path.level] = true
		for _, p := range path.Cells {
			if !inBand(p, path.level) {
				t.Errorf("the line of level %d passes through %v, which lies below that level", path.level, p)
			}
		}
	}
	if len(levels) < 3 {
		t.Errorf("the lines have %d levels, want several", len(levels))
	}
	if d.lines(o.IndexEvery) != o.IndexLines || d.lines(1) != o.ContourLines {
		t.Errorf("lines(%d), lines(1) = %d, %d, want %d, %d", o.IndexEvery, d.lines(o.IndexEvery), d.lines(1), o.IndexLines, o.ContourLines)
	}
}

// TestWaterLinesStayInTheWater checks that the lines of the water styles run
// only through water cells and use the accent layer.
func TestWaterLinesStayInTheWater(t *testing.T) {
	for _, style := range []string{WaterContours, WaterRings} {
		opts := smallOptions()
		opts.WaterStyle = style
		d := buildTestMap(t, opts, 1)
		if len(d.waterTraces) == 0 {
			t.Fatalf("%s: the map has no lines in the water", style)
		}
		for i, trace := range d.waterTraces {
			for _, p := range tracePath(trace) {
				if d.l.onCanvas[p] && !d.l.wet(p) && !d.edge[p] {
					t.Errorf("%s: line %d passes through the land at %v", style, i, p)
				}
			}
		}
		scene := d.scene("")
		if accent := scene.Layers[len(scene.Layers)-1]; accent.Name != "accent" || len(accent.Traces) != len(d.waterTraces) {
			t.Errorf("%s: the accent layer does not hold the lines in the water", style)
		}
	}
}

func TestDrainageVisitsOutletsFirst(t *testing.T) {
	m := &heightmap{w: 4, h: 3, v: []float64{
		0.9, 0.8, 0.7, 0.9,
		0.6, 0.2, 0.5, 0.4,
		0.9, 0.8, 0.7, 0.9,
	}}
	outlet := make([]bool, len(m.v))
	outlet[4] = true
	order, receiver := m.drainage(outlet)
	position := make(map[int]int)
	for i, pixel := range order {
		position[pixel] = i
	}
	if len(order) != len(m.v) || order[0] != 4 {
		t.Fatalf("order = %v, want every pixel, starting with the outlet 4", order)
	}
	for i, r := range receiver {
		if i == 4 {
			if r != -1 {
				t.Errorf("the outlet drains into %d, want -1", r)
			}
			continue
		}
		if position[r] >= position[i] {
			t.Errorf("pixel %d drains into %d, which the flood reaches later", i, r)
		}
	}
	// Pixel 5 lies in a pit, so its water runs back along the flood to the
	// outlet.
	if receiver[5] != 4 {
		t.Errorf("the pit drains into %d, want the outlet 4", receiver[5])
	}
}

func TestFloodQueuePopsLowestFirst(t *testing.T) {
	var q floodQueue[string]
	q.push("b", 2)
	q.push("a", 1)
	q.push("c", 2)
	var got []string
	for q.len() > 0 {
		value, _ := q.pop()
		got = append(got, value)
	}
	if want := []string{"a", "b", "c"}; len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("order = %v, want %v", got, want)
	}
}

// neighbors returns the six neighbors of p.
func neighbors(p hexgrid.GridPosition) []hexgrid.GridPosition {
	var result []hexgrid.GridPosition
	for _, d := range []hexgrid.GridPosition{{Q: 1}, {R: 1}, {Q: -1, R: 1}, {Q: -1}, {R: -1}, {Q: 1, R: -1}} {
		result = append(result, p.Add(d))
	}
	return result
}
