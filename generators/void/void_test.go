package void

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

// smallOptions returns options for a canvas that keeps the tests short.
func smallOptions() Options {
	o := DefaultOptions()
	o.Width, o.Height = 9, 6
	return o
}

// draw returns the picture of a seed.
func draw(t *testing.T, seed int64, configure func(*Options)) *picture {
	t.Helper()
	o := smallOptions()
	o.Seed = &seed
	configure(&o)
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	p, err := newPicture(t.Context(), o)
	if err != nil {
		t.Fatalf("seed %d: %v", seed, err)
	}
	return p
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
	opts.AccentGlow = true
	opts.Breaches = 3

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
		Generator:        "void",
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
	if _, err := GenerateContext(ctx, smallOptions()); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestValidateRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*Options)
	}{
		{"empty base color", func(o *Options) { o.BaseColor = " " }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"unknown kind", func(o *Options) { o.Kind = "cat" }},
		{"unknown shape", func(o *Options) { o.Shape = "cat" }},
		{"unknown ending", func(o *Options) { o.Ending = "happy" }},
		{"unknown start of the traces", func(o *Options) { o.From = "north" }},
		{"unknown start of the drain", func(o *Options) { o.DrainFrom = "cat" }},
		{"unknown dead color", func(o *Options) { o.DeadColor = "cat" }},
		{"unknown position", func(o *Options) { o.Position = "north" }},
		{"no size", func(o *Options) { o.Size = math.NaN() }},
		{"zero size", func(o *Options) { o.Size = 0 }},
		{"large size", func(o *Options) { o.Size = 1.1 }},
		{"negative breaches", func(o *Options) { o.Breaches = -1 }},
		{"too many breaches", func(o *Options) { o.Breaches = MaxBreaches + 1 }},
		{"negative moat", func(o *Options) { o.Moat = -1 }},
		{"negative spill", func(o *Options) { o.Spill = -1 }},
		{"negative drain", func(o *Options) { o.Drain = -1 }},
		{"infinite drain", func(o *Options) { o.Drain = math.Inf(1) }},
		{"pads too close", func(o *Options) { o.PadSpacing = 1 }},
		{"no bundles", func(o *Options) { o.MaxBundle = 0 }},
		{"negative fill", func(o *Options) { o.Fill = -0.1 }},
		{"overfull board", func(o *Options) { o.Fill = 1.1 }},
		{"fill that is not a number", func(o *Options) { o.Fill = math.NaN() }},
		{"traces from a missing void", func(o *Options) { o.Kind, o.From = KindFull, FromVoid }},
		{"negative wander", func(o *Options) { o.Wander = -1 }},
		{"merged traces", func(o *Options) { o.TraceStrokeWidth = o.TraceSpacing }},
		{"light above one", func(o *Options) { o.Light.Pads = 1.5 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opts := smallOptions()
			test.configure(&opts)
			if err := opts.Validate(); err == nil {
				t.Error("Validate() returned no error")
			}
			if _, err := Generate(opts); err == nil {
				t.Error("Generate() returned no error")
			}
		})
	}
}

// TestUnusualCanvases checks that no canvas makes the generator fail or run forever.
func TestUnusualCanvases(t *testing.T) {
	for _, size := range [][2]float64{{0.5, 0.5}, {1, 1}, {2, 2}, {20, 1}, {1.5, 9}} {
		for _, kind := range []string{KindEclipse, KindRift, KindNothing} {
			for _, orientation := range []string{"pointy", "flat"} {
				o := DefaultOptions()
				o.Width, o.Height, o.Kind, o.Orientation = size[0], size[1], kind, orientation
				o.Seed, o.Breaches = new(int64(5)), MaxBreaches
				if _, err := Generate(o); err != nil {
					t.Errorf("%s, %s, %v: %v", kind, orientation, size, err)
				}
			}
		}
	}
}

// TestNothingIsEmpty checks that no trace and no pad lies inside an empty void, and that pads
// or cut traces surround it on all sides.
func TestNothingIsEmpty(t *testing.T) {
	for i, shape := range []string{ShapeRectangle, ShapeSquare, ShapeCircle, ShapeHexagon, ShapeTriangle} {
		for _, ending := range []string{EndingStop, EndingCut} {
			t.Run(shape+" "+ending, func(t *testing.T) {
				t.Parallel()
				p := draw(t, int64(i), func(o *Options) {
					o.Kind, o.Shape, o.Ending = KindNothing, shape, ending
					if i%2 == 1 {
						o.Orientation = "flat"
					}
				})
				if len(p.object.FreeTraces)+len(p.object.FreeComponents) > 0 {
					t.Error("there is something in the void")
				}
				wall := p.thing.walls[0]
				inside := func(q Point) bool {
					return geometry.PointInPolygon(q, wall) && toLine(q, closed(wall)) > 1e-6
				}
				var middle Point
				for _, corner := range wall {
					middle = add(middle, times(corner, 1/float64(len(wall))))
				}
				sides := map[int]bool{}
				for _, trace := range p.circuits.FreeTraces {
					if slices.ContainsFunc(trace.Points, inside) {
						t.Fatalf("a trace passes through the void")
					}
					for _, q := range trace.Points {
						if toLine(q, closed(wall)) < 2 {
							sides[int(math.Floor(angleOf(sub(q, middle))/(math.Pi/4)))] = true
						}
					}
				}
				for _, pad := range p.circuits.FreeComponents {
					if inside(pad.Center) {
						t.Errorf("the pad at %v is in the void", pad.Center)
					}
				}
				if len(sides) < 7 {
					t.Errorf("traces reach the void on %d of 8 sides", len(sides))
				}
			})
		}
	}
}

// TestTracesHaveNoSeams checks that no trace starts where another one ends. The ends of two such
// traces would overlap, which looks like a bright spot on the line.
func TestTracesHaveNoSeams(t *testing.T) {
	for _, kind := range []string{KindEclipse, KindRift, KindNothing} {
		p := draw(t, 1, func(o *Options) { o.Kind, o.Drain = kind, 12 })
		for _, layer := range []hexgrid.Layer{p.circuits, p.object} {
			ends := map[Point]bool{}
			for _, trace := range layer.FreeTraces {
				ends[trace.Points[len(trace.Points)-1]] = true
			}
			for _, trace := range layer.FreeTraces {
				if closed := trace.Points[0] == trace.Points[len(trace.Points)-1]; ends[trace.Points[0]] && !closed {
					t.Errorf("%s: a trace starts at %v, where another one ends", kind, trace.Points[0])
				}
			}
		}
	}
}

// TestBorderHasFewGaps checks that the router connects most pads of the row around an empty void.
func TestBorderHasFewGaps(t *testing.T) {
	t.Parallel()

	placed, connected := 0, 0
	for seed := range int64(6) {
		p := draw(t, seed, func(o *Options) { o.Kind, o.Shape = KindNothing, ShapeAuto })
		for _, pad := range p.board.placePads(p.thing, stageRand(seed, stagePads)) {
			if p.board.steps[pad] == p.thing.moat {
				placed++
			}
		}
		for _, w := range p.wires {
			if p.board.steps[p.board.index[w.end()]] == p.thing.moat {
				connected++
			}
		}
	}
	if share := float64(connected) / float64(placed); share < 0.8 {
		t.Errorf("only %.0f%% of the pads around the void have a trace", 100*share)
	}
}

// TestTracesReachTheEdge checks that every trace starts outside of the canvas, however wide the bundles
// are.
func TestTracesReachTheEdge(t *testing.T) {
	for _, tt := range []struct {
		name      string
		configure func(*Options)
	}{
		{"defaults", func(*Options) {}},
		{"wide spacing", func(o *Options) { o.TraceSpacing = 0.05 }},
		{"wide spacing flat", func(o *Options) { o.TraceSpacing, o.Orientation = 0.05, "flat" }},
		{"wide spacing from the top", func(o *Options) { o.TraceSpacing, o.From = 0.05, "top" }},
		{"large bundles", func(o *Options) { o.MaxBundle, o.TraceSpacing, o.PadSpacing = 40, 0.05, 2 }},
		{"no limit", func(o *Options) { o.MaxBundle = 1000 }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for seed := range int64(3) {
				p := draw(t, seed, tt.configure)
				lines, err := p.layOut(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				for _, wire := range lines {
					for _, line := range wire {
						if p.o.edgeDistance(line[0]) > -drawnBeyond {
							t.Errorf("seed %d: a trace starts at %v, inside of the canvas", seed, line[0])
						}
					}
				}
			}
		})
	}
}

// TestBreachesDoNotDependOnTheLimit checks that breaches reach the eclipse if bundles can be very wide.
func TestBreachesDoNotDependOnTheLimit(t *testing.T) {
	t.Parallel()
	for _, limit := range []int{14, 1000} {
		p := draw(t, 5, func(o *Options) { o.Kind, o.Breaches, o.MaxBundle = KindEclipse, 3, limit })
		if len(p.breached) == 0 || !slices.ContainsFunc(p.wires, func(w wire) bool { return w.breach >= 0 }) {
			t.Errorf("limit %d: no breach reaches the eclipse", limit)
		}
	}
}

// TestBorderPadsKeepApart checks that the pads of the row do not end up side by side if the traces of
// a bundle are far apart.
func TestBorderPadsKeepApart(t *testing.T) {
	t.Parallel()
	for seed := range int64(6) {
		p := draw(t, seed, func(o *Options) {
			o.Kind, o.Shape, o.TraceSpacing, o.PadSpacing = KindNothing, ShapeHexagon, 0.05, 7
		})
		var row []Point
		for _, part := range breakUpAgain(t, p) {
			if !p.isBorder(part.wire) {
				continue
			}
			at := part.line[len(part.line)-1]
			for _, other := range row {
				if apart(at, other) < 3.4 {
					t.Errorf("seed %d: two pads of the row are only %.2f pitches apart", seed, apart(at, other))
				}
			}
			row = append(row, at)
		}
	}
}

// TestEveryCornerHasAPad checks that a pad stands exactly at each corner of an empty void, and that the
// traces to the corners do not cross the void.
func TestEveryCornerHasAPad(t *testing.T) {
	for shape, corners := range map[string]int{ShapeRectangle: 4, ShapeSquare: 4, ShapeHexagon: 6, ShapeTriangle: 3} {
		for _, orientation := range []string{"pointy", "flat"} {
			for name, configure := range map[string]func(*Options){
				"defaults":       func(*Options) {},
				"wide spacing":   func(o *Options) { o.TraceSpacing = 0.05 },
				"small void":     func(o *Options) { o.Size = 0.1 },
				"single traces":  func(o *Options) { o.MaxBundle = 1 },
				"few other pads": func(o *Options) { o.PadSpacing = 12 },
			} {
				t.Run(fmt.Sprintf("%s %s %s", shape, orientation, name), func(t *testing.T) {
					t.Parallel()
					for seed := range int64(6) {
						p := draw(t, seed, func(o *Options) {
							o.Kind, o.Shape, o.Orientation = KindNothing, shape, orientation
							configure(o)
						})
						if len(p.thing.walls[0]) != corners {
							t.Fatalf("the shape has %d corners, want %d", len(p.thing.walls[0]), corners)
						}
						parts := breakUpAgain(t, p)
						for _, corner := range p.thing.walls[0] {
							if !slices.ContainsFunc(parts, func(q part) bool {
								return q.last.radius > 0 && apart(q.line[len(q.line)-1], corner) < 1e-6 && p.reaches(q.line, corner)
							}) {
								t.Errorf("seed %d: the corner at %v has no pad", seed, corner)
							}
						}
					}
				})
			}
		}
	}
}

// TestBorderPadsLieOnTheEdge checks that the pads around an empty void show its exact shape, and that
// no trace ends there without a pad.
func TestBorderPadsLieOnTheEdge(t *testing.T) {
	for i, shape := range []string{ShapeRectangle, ShapeSquare, ShapeCircle, ShapeHexagon, ShapeTriangle} {
		for _, orientation := range []string{"pointy", "flat"} {
			for _, moat := range []int{0, 5} {
				t.Run(fmt.Sprintf("%s %s moat %d", shape, orientation, moat), func(t *testing.T) {
					t.Parallel()
					p := draw(t, int64(i), func(o *Options) {
						o.Kind, o.Shape, o.Orientation, o.Moat, o.PadSpacing = KindNothing, shape, orientation, moat, 2
					})
					row := 0
					for _, part := range breakUpAgain(t, p) {
						if part.last.radius == 0 || part.brokenFirst && part.first.radius == 0 {
							t.Errorf("the trace that ends at %v has no pad", part.line[len(part.line)-1])
						}
						// The wall is where the row is if the moat is not wider than usual.
						off := p.thing.distance(part.line[len(part.line)-1]) - p.thing.edge()
						if p.isBorder(part.wire) {
							row++
							if math.Abs(off) > 1e-3 {
								t.Errorf("a pad of the row is %g pitches away from the edge", off)
							}
						} else if off > 1e-3 && off < 1.5 {
							t.Errorf("a pad stands %g pitches behind the row", off)
						}
					}
					if row < 20 {
						t.Errorf("the row has only %d pads", row)
					}
				})
			}
		}
	}
}

// TestNothingTouchesTheThing checks that the traces keep their distance from an eclipse and from
// a rift.
func TestNothingTouchesTheThing(t *testing.T) {
	t.Parallel()

	for _, kind := range []string{KindEclipse, KindRift} {
		for seed := range int64(10) {
			p := draw(t, seed, func(o *Options) { o.Kind = kind })
			for _, trace := range p.circuits.FreeTraces {
				for _, q := range trace.Points {
					if d := p.thing.distance(q); d < p.thing.gap()-1.01 {
						t.Fatalf("%s, seed %d: a trace is %.2f pitches from the thing", kind, seed, d)
					}
				}
			}
		}
	}
}

// TestLinesOfTheEclipseDoNotCross checks the rings together with the lines of the breaches.
func TestLinesOfTheEclipseDoNotCross(t *testing.T) {
	t.Parallel()

	for seed := range int64(12) {
		breaches := int(seed) % (MaxBreaches + 1)
		p := draw(t, seed, func(o *Options) {
			o.Breaches = breaches
			if seed%2 == 1 {
				o.Orientation = "flat"
			}
		})
		if n := len(p.breached); n > breaches || breaches > 0 && n == 0 {
			t.Errorf("seed %d: the eclipse has %d breaches, want %d", seed, n, breaches)
		}
		strands := p.thing.strands
		for i, a := range strands {
			for _, b := range strands[:i] {
				if !stayApart(a.points, b.points, 0.1) {
					t.Fatalf("seed %d: two lines of the eclipse touch", seed)
				}
			}
		}
	}
}

// TestRiftStaysOpen checks that the two sides of a rift do not meet.
func TestRiftStaysOpen(t *testing.T) {
	for seed := range int64(20) {
		p := draw(t, seed, func(o *Options) {
			o.Kind = KindRift
			if seed%2 == 1 {
				o.Width, o.Height = o.Height, o.Width
			}
		})
		for i, a := range p.thing.strands {
			for _, b := range p.thing.strands[:i] {
				if a.strength == b.strength && a.cools && b.cools && !stayApart(a.points, b.points, 0.3) {
					t.Errorf("seed %d: the two sides of the rift touch", seed)
				}
			}
		}
	}
}

func TestPositions(t *testing.T) {
	for position, want := range map[string]Point{PositionCenter: {}, PositionLeft: {X: -1}, PositionRight: {X: 1}, PositionTop: {Y: -1}, PositionBottom: {Y: 1}} {
		p := draw(t, 3, func(o *Options) { o.Position, o.Size = position, 0.3 })
		center := p.thing.eclipse.center
		sign := func(v float64) float64 {
			switch {
			case v < -1e-9:
				return -1
			case v > 1e-9:
				return 1
			}
			return 0
		}
		if got := (Point{X: sign(center.X), Y: sign(center.Y)}); got != want {
			t.Errorf("%s: the eclipse is at %v", position, center)
		}
	}
}

// TestSeedsVary checks that the seed chooses among all kinds and shapes.
func TestSeedsVary(t *testing.T) {
	seen := map[string]bool{}
	for seed := range int64(60) {
		o := smallOptions()
		o.Seed, o.Kind, o.Shape = &seed, KindAuto, ShapeAuto
		p := &picture{o: o, board: newBoard(o)}
		thing := p.newThing(stageRand(seed, stageThing))
		seen[thing.kind+thing.shape] = true
	}
	if len(seen) != 7 {
		t.Errorf("60 seeds give %v, want an eclipse, a rift, and five shapes of nothing", seen)
	}
}

// TestNotices checks that the generator says why a picture has fewer breaches than requested.
func TestNotices(t *testing.T) {
	for kind, want := range map[string]int{KindEclipse: 0, KindRift: 1, KindNothing: 1} {
		var notices []string
		o := smallOptions()
		o.Kind, o.Breaches, o.Seed = kind, 1, new(int64(2))
		if _, err := GenerateScene(genopts.WithNotices(t.Context(), func(n string) { notices = append(notices, n) }), o); err != nil {
			t.Fatal(err)
		}
		if len(notices) != want {
			t.Errorf("%s: the notices are %q, want %d", kind, notices, want)
		}
	}
}

// TestColorsOnPaper checks that the picture keeps the user's colors on a light background.
func TestColorsOnPaper(t *testing.T) {
	o := smallOptions()
	o.Background, o.BaseColor, o.AccentColor = "#f2ead8", "#16213f", "#cf2f1f"
	c, err := newInks(o)
	if err != nil {
		t.Fatal(err)
	}
	for _, strength := range []float64{1, 1.6} {
		if got := c.blend(strength, 0); !strings.EqualFold(got, o.BaseColor) {
			t.Errorf("a trace with the strength %g is %s, want %s", strength, got, o.BaseColor)
		}
	}
	if got := fmt.Sprint(c.hot(1)); got != "#000000" {
		t.Errorf("the strongest color is %s, want black", got)
	}
}
