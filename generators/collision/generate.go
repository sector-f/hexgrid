package collision

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/sixfold"
)

const (
	// beyondEdge is how far the drawing runs past the edges of the canvas, in pitches,
	// so that the picture has no margin.
	beyondEdge = 2
	// minWall is the smallest radius of the wall, in pitches.
	minWall = 14
	// span is the length of the shorter side of the canvas, in pitches, at which the
	// parts that scale with the canvas have their usual sizes.
	span = 120
)

// Generate constructs and renders a collision, and it returns the SVG.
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
		return "", fmt.Errorf("render collision: %w", err)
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
	stageBars
	stageTracks
	stageCurl
	stageChambers
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}

// within returns a random number between low and high.
func within(rng *rand.Rand, low, high float64) float64 { return low + (high-low)*rng.Float64() }

// The colors of the picture, which are the values of sixfold.Ink.Color.
const (
	baseColor = iota
	secondColor
	accentColor
	// blendColor is halfway between the base color and the second one.
	blendColor
)

// The depths of the parts of the picture, from back to front.
const (
	ringDepth = iota
	partDepth
	trackDepth
	hotDepth
	dotDepth
)

// inside reports whether p lies in the outline of the canvas, at least margin inches
// from its edges.
func (o Options) inside(p sixfold.Point, margin float64) bool {
	at := p.Position()
	c := gridgeom.PositionToPoint(at.Q, at.R, o.Width, o.Height, o.Pitch, o.Orientation)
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
	// The tracks run exactly to the points where they meet.
	options.TerminalStyle = hexgrid.TerminalStyleNone

	scene := hexgrid.Scene{Options: options, Metadata: metadata}
	if o.ShowsRegions() {
		scene.Regions = p.regions()
	}
	blend, err := geometry.MixColors(o.BaseColor, o.SecondColor, 0.5)
	if err != nil {
		blend = o.SecondColor
	}
	scene.Layers = p.Layers([]string{baseColor: o.BaseColor, secondColor: o.SecondColor, accentColor: o.AccentColor, blendColor: blend}, o.Background, func(layer *hexgrid.Layer, color int) {
		layer.GlowEnabled, layer.GlowStyle = o.BaseGlow, o.BaseGlowStyle
		layer.GlowBlurRadius, layer.GlowOpacity = o.BaseGlowBlurRadius, o.BaseGlowOpacity
		if color == accentColor {
			layer.GlowEnabled, layer.GlowStyle = o.AccentGlow, o.AccentGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.AccentGlowBlurRadius, o.AccentGlowOpacity
		}
	})
	return scene
}
