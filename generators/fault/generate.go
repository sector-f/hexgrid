package fault

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

var sqrt3 = math.Sqrt(3)

// The radius scales below are fractions of the pitch, because the scene sets
// Options.ComponentRadius to the pitch.
const (
	// substrateScale is the radius scale of an intact substrate component.
	substrateScale = 0.4
	// buckledScale is the radius scale of a substrate component that a
	// fracture passes through.
	buckledScale = 0.75
	// forkScale is the radius scale of the filled component at a fork.
	forkScale = 0.3
	// impactScale is the radius scale of an impact component. An impact
	// component reaches almost to the edge of its crater, and it stays clear of
	// a buckled substrate component just outside the crater.
	impactScale = 1.8
)

// minImpactSeparation is the smallest number of steps between two impact
// points, which keeps their craters and impact components apart.
const minImpactSeparation = 2*craterRadius + 2

// Generate constructs and renders a fault image, and it returns the SVG.
func Generate(options Options) (string, error) {
	return GenerateContext(context.Background(), options)
}

// GenerateContext is like Generate, but it stops if ctx is done, in which case it
// returns an error that wraps ctx.Err().
func GenerateContext(ctx context.Context, options Options) (string, error) {
	scene, err := GenerateScene(ctx, options)
	if err != nil {
		return "", err
	}
	svg, err := hexgrid.Render(scene)
	if err != nil {
		return "", fmt.Errorf("render fault image: %w", err)
	}
	return svg, nil
}

// GenerateScene builds the scene that GenerateContext renders, without
// rendering it. The scene's Metadata holds the options and the seed, as the
// metadata of the SVG does. Like GenerateContext, GenerateScene stops if ctx is
// done, in which case it returns an error that wraps ctx.Err().
func GenerateScene(ctx context.Context, options Options) (hexgrid.Scene, error) {
	o, err := normalizeOptions(options)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	seed := time.Now().UnixNano()
	if o.Seed != nil {
		seed = *o.Seed
	}
	o.Seed = &seed
	metadata, err := genutil.EncodeMetadata(generatorName, AlgorithmVersion, seed, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	canvas := o.Canvas
	o.Canvas = canvas.Design()
	rng := rand.New(rand.NewSource(seed))

	domain, cells := latticeCells(o)
	if len(cells) == 0 {
		return hexgrid.Scene{}, fmt.Errorf("the canvas is too small to hold a lattice position at this pitch")
	}
	s := newSubstrate(o, cells)
	f, err := crack(ctx, o, rng, domain, cells)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	s.applyDamage(o, rng, f)

	scene := hexgrid.Scene{
		Options: renderOptions(o),
		Layers: []hexgrid.Layer{
			{
				Name:           "base",
				Color:          o.BaseColor,
				GlowEnabled:    o.BaseGlow,
				GlowBlurRadius: o.BaseGlowBlurRadius,
				GlowOpacity:    o.BaseGlowOpacity,
				GlowStyle:      o.BaseGlowStyle,
				Components:     s.components(f),
				Traces:         s.traces(f),
			},
			{
				Name:           "accent",
				Color:          o.AccentColor,
				GlowEnabled:    o.AccentGlow,
				GlowBlurRadius: o.AccentGlowBlurRadius,
				GlowOpacity:    o.AccentGlowOpacity,
				GlowStyle:      o.AccentGlowStyle,
				Components:     f.components(),
				Traces:         f.traces(o),
			},
		},
		Metadata: metadata,
	}
	if o.ShowsRegions() {
		scene.Regions = f.regions(o)
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, scene), frameDesign(o, f.facts(s))), nil
}

// latticeCells returns the lattice cells that the image uses, both as a set and
// as a list in a fixed order. The cells keep one pitch away from the edges of
// the canvas, so that the terminal pads and the small components stay inside
// the canvas.
func latticeCells(o Options) (map[hexgrid.GridPosition]bool, []hexgrid.GridPosition) {
	domain := make(map[hexgrid.GridPosition]bool)
	var cells []hexgrid.GridPosition
	for _, cell := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch, o.Outline()) {
		position := hexgrid.GridPosition{Q: cell.Q, R: cell.R}
		domain[position] = true
		cells = append(cells, position)
	}
	return domain, cells
}

// crack places the impact points among cells and grows their fractures within
// domain.
func crack(ctx context.Context, o Options, rng *rand.Rand, domain map[hexgrid.GridPosition]bool, cells []hexgrid.GridPosition) (*fractures, error) {
	f := newFractures(domain)
	for _, impact := range chooseImpacts(o, rng, cells) {
		f.addImpact(o, rng, impact)
	}
	if err := f.grow(ctx, o, rng); err != nil {
		return nil, err
	}
	f.pruneShortBranches()
	return f, nil
}

// renderOptions returns the hexgrid options that draw an image with the
// settings of o.
func renderOptions(o Options) hexgrid.Options {
	r := hexgrid.DefaultOptions()
	r.Width = o.Width
	r.Height = o.Height
	r.Orientation = o.Orientation
	r.Color = o.BaseColor
	r.GridColor = o.GridColor
	r.Background = o.Background
	r.Outline = o.Outline()
	r.Grid.Pitch = o.Pitch
	r.Grid.Radius = o.GridRadius(o.Pitch)
	r.Tiles = o.Tiles(o.Pitch, o.Seed)
	r.Grid.StrokeWidth = 0
	if o.ShowBackgroundGrid {
		r.Grid.StrokeWidth = o.GridStrokeWidth
	}
	// Every radius scale in this package is a fraction of the pitch.
	r.ComponentRadius = o.Pitch
	r.ComponentStrokeWidth = o.ComponentStrokeWidth
	r.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	r.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	r.TraceStrokeWidth = o.TraceStrokeWidth
	r.TraceSpacing = o.TraceSpacing
	r.NodeRadius = o.NodeRadius
	r.TerminalStyle = o.TerminalStyle
	return r
}

// chooseImpacts returns the cells where fractures start, in a random order. The
// impact points keep at least 15% of the shorter side of the canvas, and at
// least six steps, away from the edges of the outline, so that their fractures
// have room to spread. They also keep apart from each other by a quarter of the
// shorter side of the canvas, or by minImpactSeparation steps if that is more.
// chooseImpacts returns fewer than o.Impacts cells if the canvas has no room
// for more.
func chooseImpacts(o Options, rng *rand.Rand, cells []hexgrid.GridPosition) []hexgrid.GridPosition {
	margin := max(6*o.Pitch, 0.15*min(o.Width, o.Height))
	var candidates []hexgrid.GridPosition
	for _, cell := range cells {
		if insideMargin(o, cell, margin) {
			candidates = append(candidates, cell)
		}
	}
	rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})
	separation := max(minImpactSeparation, int(min(o.Width, o.Height)/o.Pitch/4))
	var impacts []hexgrid.GridPosition
	for _, candidate := range candidates {
		if len(impacts) == o.Impacts {
			break
		}
		farEnough := true
		for _, impact := range impacts {
			if candidate.DistanceTo(impact) < separation {
				farEnough = false
				break
			}
		}
		if farEnough {
			impacts = append(impacts, candidate)
		}
	}
	return impacts
}

// insideMargin reports whether the center of the cell at p lies at least margin
// inches inside every edge of the outline.
func insideMargin(o Options, p hexgrid.GridPosition, margin float64) bool {
	point := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Pitch, o.Orientation)
	return o.Outline().Contains(point, o.Width, o.Height, margin)
}

// mod returns the remainder of a divided by b, which is never negative.
func mod(a, b int) int {
	return ((a % b) + b) % b
}
