package truchet

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// pattern is a generated Truchet pattern before rendering.
type pattern struct {
	// Base holds the curves and components in the base color, and Accent
	// holds the loops in the accent color.
	Base   layer
	Accent layer
	// Curves holds every curve that the pattern draws.
	Curves []curve
	// Regions holds the regions that the background tiles show, if any.
	Regions []hexgrid.Region
	// Facts holds what a frame tells about the design.
	Facts []hexgrid.FrameField
}

// Generate constructs and renders a Truchet pattern, and it returns the SVG.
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
		return "", fmt.Errorf("render Truchet pattern: %w", err)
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

	p, err := buildPattern(ctx, o, rand.New(rand.NewSource(seed)))
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, patternScene(o, p, metadata)), frameDesign(o, p.Facts)), nil
}

// buildPattern lays out the tiles, joins their routes into curves, and
// decorates the curves and the free tile centers.
func buildPattern(ctx context.Context, o Options, rng *rand.Rand) (pattern, error) {
	t := newTiling(o, rng)
	if len(t.cells) == 0 {
		return pattern{}, errors.New("the canvas is too small to hold a lattice position at this pitch")
	}
	if err := genutil.CheckContext(ctx); err != nil {
		return pattern{}, err
	}

	var p pattern
	// accent reports whether each curve of p.Curves has the accent color.
	var accent []bool
	for _, c := range t.findCurves() {
		if !c.closed && len(c.points) < minOpenCurveLength {
			continue
		}
		lines := o.MinLines + rng.Intn(o.MaxLines-o.MinLines+1)
		target := &p.Base
		// Only closed curves, whose traces all run between vias, can use the
		// accent color.
		if c.closed && rng.Float64() < o.AccentLoopProbability {
			target = &p.Accent
		}
		drawCurve(o, rng, c, lines, target)
		p.Curves = append(p.Curves, c)
		accent = append(accent, target == &p.Accent)
	}
	if err := genutil.CheckContext(ctx); err != nil {
		return pattern{}, err
	}

	for _, center := range t.freeCenters {
		roll := rng.Float64()
		if !t.inDomain[center] || roll >= o.CenterProbability {
			continue
		}
		if t.ringIsEmpty(center) {
			p.Base.components = append(p.Base.components, hexgrid.GridComponent{
				Position:    center,
				Style:       hexgrid.ComponentStyleTriple,
				RadiusScale: minChipScale + rng.Float64()*(maxChipScale-minChipScale),
			})
			continue
		}
		style := hexgrid.ComponentStyleSingle
		if rng.Intn(2) == 0 {
			style = hexgrid.ComponentStyleDouble
		}
		p.Base.components = append(p.Base.components, hexgrid.GridComponent{
			Position:    center,
			Style:       style,
			RadiusScale: minCenterScale + rng.Float64()*(maxCenterScale-minCenterScale),
		})
	}
	p.Facts = p.frameFacts(accent)
	if o.ShowsRegions() {
		p.Regions = p.regions(o, accent)
	}
	return p, nil
}

// ringIsEmpty reports whether no route passes through ring 1 of the tile at
// center. A component there can then be as large as the whole ring.
func (t *tiling) ringIsEmpty(center hexgrid.GridPosition) bool {
	for _, d := range latticepath.Directions {
		if len(t.links[center.Add(d)]) > 0 {
			return false
		}
	}
	return true
}

// patternScene returns the scene that draws p, with metadata stored in it.
func patternScene(o Options, p pattern, metadata string) hexgrid.Scene {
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
			Components:     p.Base.components,
			Traces:         p.Base.traces,
		}},
		Regions:  p.Regions,
		Metadata: metadata,
	}
	if len(p.Accent.traces) > 0 {
		scene.Layers = append(scene.Layers, hexgrid.Layer{
			Name:           "accent",
			Color:          o.AccentColor,
			GlowEnabled:    o.AccentGlow,
			GlowBlurRadius: o.AccentGlowBlurRadius,
			GlowOpacity:    o.AccentGlowOpacity,
			GlowStyle:      o.AccentGlowStyle,
			Components:     p.Accent.components,
			Traces:         p.Accent.traces,
		})
	}
	return scene
}
