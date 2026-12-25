package rupture

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

const (
	// beyondEdge is how far the lines run past the edges of the canvas, in pitches,
	// so that the picture has no margin.
	beyondEdge = 2
	// minSide is the shortest side of the smallest canvas, in pitches.
	minSide = 16
)

// Generate constructs and renders a rupture, and it returns the SVG.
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
		return "", fmt.Errorf("render rupture: %w", err)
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

	p, err := newPicture(ctx, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, p.scene(metadata)), frameDesign(o, p.facts())), nil
}

// The stages of the generator draw their random numbers from different sources,
// so that an option that changes one stage does not change the others.
const (
	stageStyle = iota + 1
	stageLayout
	stageLines
	stageSplinters
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}

// picture is a finished picture.
type picture struct {
	o Options
	*field
	groups []*group
	flanks []*flank
	kind   string
	// count is the number of ruptures.
	count int
}

// newPicture lays out the ruptures and draws the lines around them.
func newPicture(ctx context.Context, o Options) (*picture, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	short := min(o.Width, o.Height) / o.Pitch
	if short < minSide {
		return nil, errors.New("the canvas is too small for a picture at this pitch")
	}

	// Every choice uses its random numbers, even if an option replaces the result, so
	// that the option changes nothing else.
	rng := stageRand(*o.Seed, stageStyle)
	v := view{turns: rng.Intn(3)}
	kind := []string{KindCluster, KindTear}[rng.Intn(2)]
	if o.Kind != KindAuto {
		kind = o.Kind
	}
	// Half of the pictures have a single rupture.
	count := []int{1, 1, 1, 2, 3, 4}[rng.Intn(6)]
	if o.Count != 0 {
		count = o.Count
	}
	spacing := o.MinLineSpacing + rng.Intn(o.MaxLineSpacing-o.MinLineSpacing+1)

	unit := o.Size * short / span
	layout := placement{rng: stageRand(*o.Seed, stageLayout), unit: unit, spot: func() pt { return pt{} }}
	layout.spot = func() pt { return o.spot(layout.rng, v, count > 1) }
	groups, placed := layout.groups(kind, count)
	if placed == 0 {
		return nil, errors.New("the canvas has no room for a rupture; reduce the size of the ruptures or the pitch")
	}
	if placed < o.Count {
		genopts.Notify(ctx, fmt.Sprintf("There was room for only %d of the %d ruptures.", placed, o.Count))
	}
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}

	// half is the distance from the middle of the canvas to its corners, in pitches.
	half := math.Hypot(o.Width, o.Height) / o.Pitch / 2
	d := newDrawing(v, o.Light.orDefault(), max(0.25, 0.65*o.TraceStrokeWidth/o.Pitch), func(p hexgrid.GridPosition) bool {
		return o.inside(p, -beyondEdge*o.Pitch)
	})
	f := &field{
		drawing: d, rng: stageRand(*o.Seed, stageLines), spacing: spacing, unit: unit, second: o.SecondShare, tear: kind == KindTear,
		// The lines step aside, so they need a few more columns than the canvas has.
		rows: 2*int(half) + 8, columns: int(half/columnWidth) + 30,
	}
	f.newJogs(groups)
	p := &picture{o: o, field: f, groups: groups, kind: kind, count: placed}
	p.flanks = f.draw(groups)
	if kind == KindCluster {
		for _, g := range groups {
			d.cluster(g.bodies)
		}
	}
	d.splinters(stageRand(*o.Seed, stageSplinters), groups, o.Splinters, unit, f.tear)
	return p, genutil.CheckContext(ctx)
}

// spot returns a random place for the middle of a rupture. Several ruptures can lie
// nearer to the edges than a single one.
func (o Options) spot(rng *rand.Rand, v view, several bool) pt {
	reach := 0.36
	if several {
		reach = 0.8
	}
	var p pt
	for range 50 {
		x, y := within(rng, -reach, reach)*o.Width/2/o.Pitch, within(rng, -reach, reach)*o.Height/2/o.Pitch
		// These are the inverses of the two layouts of gridgeom.PositionToPoint.
		var q, r float64
		if o.Orientation == "flat" {
			q = x / columnWidth
			r = y - q/2
		} else {
			r = y / columnWidth
			q = x - r/2
		}
		cell := hexgrid.GridPosition{Q: int(math.Round(q)), R: int(math.Round(r))}
		p = v.point(cell)
		if o.inside(cell, 0.1*min(o.Width, o.Height)) {
			break
		}
	}
	return p
}

// inside reports whether p lies in the outline of the canvas, at least margin inches
// from its edges.
func (o Options) inside(p hexgrid.GridPosition, margin float64) bool {
	c := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Pitch, o.Orientation)
	return o.Outline().Contains(c, o.Width, o.Height, margin)
}

// scene returns the scene that shows p, with metadata stored in it.
func (p *picture) scene(metadata string) hexgrid.Scene {
	o := p.o
	options := hexgrid.DefaultOptions()
	options.Width = o.Width
	options.Height = o.Height
	options.Orientation = o.Orientation
	options.Color = o.BaseColor
	options.GridColor = o.GridColor
	options.Background = o.Background
	options.Outline = o.Outline()
	options.Grid.Pitch = o.Pitch
	options.Grid.Radius = o.GridRadius(o.Pitch)
	options.Tiles = o.Tiles(o.Pitch, o.Seed)
	options.Grid.StrokeWidth = 0
	if o.ShowBackgroundGrid {
		options.Grid.StrokeWidth = o.GridStrokeWidth
	}
	// Every radius scale in this package is a fraction of the pitch.
	options.ComponentRadius = o.Pitch
	options.ComponentStrokeWidth = o.ComponentStrokeWidth
	options.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	options.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	options.TraceStrokeWidth = o.TraceStrokeWidth
	options.TraceSpacing = o.TraceSpacing
	options.NodeRadius = o.NodeRadius
	options.TerminalStyle = o.TerminalStyle

	scene := hexgrid.Scene{Options: options, Metadata: metadata}
	if o.ShowsRegions() {
		scene.Regions = p.regions()
	}
	for i := range layerCount {
		layer := p.layer(i)
		if len(layer.Components) == 0 && len(layer.Traces) == 0 {
			continue
		}
		switch i {
		case litLayer:
			layer.Color = o.BaseColor
		case secondLayer:
			layer.Color = shade(o.SecondColor, o.Background, secondShade)
		case brightLayer:
			layer.Color = o.SecondColor
		case emberLayer:
			layer.Color = shade(o.AccentColor, o.Background, emberShade)
		case hotLayer, coreLayer:
			layer.Color = o.AccentColor
		default:
			layer.Color = shade(o.BaseColor, o.Background, shades[i-calmLayer])
		}
		if i < emberLayer {
			layer.GlowEnabled, layer.GlowStyle = o.BaseGlow, o.BaseGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.BaseGlowBlurRadius, o.BaseGlowOpacity
		} else {
			layer.GlowEnabled, layer.GlowStyle = o.AccentGlow, o.AccentGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.AccentGlowBlurRadius, o.AccentGlowOpacity
		}
		scene.Layers = append(scene.Layers, layer)
	}
	return scene
}

// shade returns a mix of color and the background with the given share of color. A
// transparent background counts as nearly black.
func shade(color, background string, share float64) string {
	if background == "none" || background == "transparent" {
		background = "#0b0b16"
	}
	mixed, err := geometry.MixColors(color, background, 1-share)
	if err != nil {
		return color
	}
	return mixed
}
