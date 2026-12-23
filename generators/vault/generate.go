package vault

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// Generate constructs and renders a vault map, and it returns the SVG.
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
		return "", fmt.Errorf("render vault map: %w", err)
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

	d, err := buildDrawing(ctx, o, rand.New(rand.NewSource(seed)))
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, drawingScene(o, d, metadata)), frameDesign(o, d.Facts)), nil
}

// buildDrawing places the vaults, builds their mazes, plans the paths outside
// the vaults, and converts everything into components and traces.
func buildDrawing(ctx context.Context, o Options, rng *rand.Rand) (drawing, error) {
	l := newLattice(o)
	if len(l.cells) == 0 {
		return drawing{}, errors.New("the canvas is too small to hold a corridor cell at this pitch and corridor step")
	}
	vaults := placeVaults(&l, rng)
	if len(vaults) == 0 {
		return drawing{}, errors.New("the canvas is too small to hold a vault at this pitch and corridor step")
	}
	if err := genutil.CheckContext(ctx); err != nil {
		return drawing{}, err
	}
	m := buildMaze(&l, vaults, rng)
	out := planOutside(&l, vaults, m, rng)
	d := draw(&l, vaults, m, out)
	d.Facts = frameFacts(vaults, out)
	if o.ShowsRegions() {
		d.Regions = regions(&l, vaults, m, out)
	}
	return d, nil
}

// drawingScene returns the scene that draws d, with metadata stored in it.
func drawingScene(o Options, d drawing, metadata string) hexgrid.Scene {
	base := hexgrid.DefaultOptions()
	base.Width = o.Width
	base.Height = o.Height
	base.Orientation = o.Orientation
	base.Color = o.BaseColor
	base.GridColor = o.GridColor
	base.Background = o.Background
	base.Outline = o.Outline()
	base.Grid.Pitch = o.Pitch
	base.Grid.Radius = o.GridRadius(o.Pitch)
	base.Tiles = o.Tiles(o.Pitch, o.Seed)
	base.Grid.StrokeWidth = 0
	if o.ShowBackgroundGrid {
		base.Grid.StrokeWidth = o.GridStrokeWidth
	}
	// Every radius scale in this package is a fraction of the pitch.
	base.ComponentRadius = o.Pitch
	base.ComponentStrokeWidth = o.ComponentStrokeWidth
	base.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	base.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	base.TraceStrokeWidth = o.TraceStrokeWidth
	base.TraceSpacing = o.TraceSpacing
	base.NodeRadius = o.NodeRadius
	base.TerminalStyle = o.TerminalStyle

	scene := hexgrid.Scene{
		Options: base,
		Layers: []hexgrid.Layer{{
			Name:           "base",
			Color:          o.BaseColor,
			GlowEnabled:    o.BaseGlow,
			GlowBlurRadius: o.BaseGlowBlurRadius,
			GlowOpacity:    o.BaseGlowOpacity,
			GlowStyle:      o.BaseGlowStyle,
			Components:     d.Base.components,
			Traces:         d.Base.traces,
		}},
		Regions:  d.Regions,
		Metadata: metadata,
	}
	if len(d.Accent.traces) > 0 {
		scene.Layers = append(scene.Layers, hexgrid.Layer{
			Name:           "intrusion",
			Color:          o.AccentColor,
			GlowEnabled:    o.AccentGlow,
			GlowBlurRadius: o.AccentGlowBlurRadius,
			GlowOpacity:    o.AccentGlowOpacity,
			GlowStyle:      o.AccentGlowStyle,
			Components:     d.Accent.components,
			Traces:         d.Accent.traces,
		})
	}
	return scene
}
