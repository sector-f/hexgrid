package hive

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// Generate lays out and renders a hive, and it returns the SVG.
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
		return "", fmt.Errorf("render hive: %w", err)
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

	h, err := buildHive(ctx, o, rand.New(rand.NewSource(seed)))
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, h.scene(metadata)), frameDesign(o, h.facts())), nil
}

// buildHive places and grows the clusters, styles their cells, adds the
// ribbons, spreads the infection, and fills the empty space with loops. The
// loops come last because they fill the space that the earlier steps leave
// empty. The loops make no random choices, so a hive with loops has the same
// clusters, ribbons, and infection as the same hive without loops.
func buildHive(ctx context.Context, o Options, rng *rand.Rand) (*hive, error) {
	h := newHive(o, rng)
	h.placeSeeds()
	if len(h.clusters) == 0 {
		return nil, errors.New("the canvas is too small to hold a cluster at this pitch")
	}
	if err := h.grow(ctx); err != nil {
		return nil, err
	}
	h.styleCells()
	if o.Traces {
		if err := h.addRibbons(ctx); err != nil {
			return nil, err
		}
	}
	h.infect()
	if err := h.addLoops(ctx); err != nil {
		return nil, err
	}
	return h, nil
}

// scene returns the scene that draws the hive, with metadata stored in it. The
// base layer draws the clusters and every trace. The accent layer alone draws
// the infected cells, so that the base glow does not mix with the accent glow
// on them. The base layer keeps those cells only as hidden anchors for the
// traces that end at them.
func (h *hive) scene(metadata string) hexgrid.Scene {
	o := h.o
	options := hexgrid.DefaultOptions()
	options.Width = o.Width
	options.Height = o.Height
	options.Orientation = o.Orientation
	options.Color = o.BaseColor
	options.Background = o.Background
	options.Outline = o.Outline()
	// The generator never draws the background grid. The grid then appears
	// only as the gaps between the cells of the clusters.
	options.Grid.Pitch = o.Pitch
	options.Grid.Radius = cellRadius(o)
	options.Grid.StrokeWidth = 0
	options.Tiles = o.Tiles(o.Pitch, o.Seed)
	options.ComponentRadius = cellRadius(o)
	options.ComponentStrokeWidth = o.ComponentStrokeWidth
	options.TraceStrokeWidth = o.TraceStrokeWidth
	options.TraceSpacing = o.TraceSpacing

	base := hexgrid.Layer{
		Name:           "base",
		Color:          o.BaseColor,
		GlowEnabled:    o.BaseGlow,
		GlowBlurRadius: o.BaseGlowBlurRadius,
		GlowOpacity:    o.BaseGlowOpacity,
		GlowStyle:      o.BaseGlowStyle,
		Traces:         h.traces,
	}
	accent := hexgrid.Layer{
		Name:           "accent",
		Color:          o.AccentColor,
		GlowEnabled:    o.AccentGlow,
		GlowBlurRadius: o.AccentGlowBlurRadius,
		GlowOpacity:    o.AccentGlowOpacity,
		GlowStyle:      o.AccentGlowStyle,
	}
	for _, c := range h.clusters {
		for _, p := range c.cells {
			component := h.cell[p]
			if h.infected[p] {
				accent.Components = append(accent.Components, component)
				component.Hidden = true
			}
			base.Components = append(base.Components, component)
		}
	}

	scene := hexgrid.Scene{Options: options, Layers: []hexgrid.Layer{base}, Metadata: metadata}
	if o.ShowsRegions() {
		scene.Regions = h.regions()
	}
	if len(accent.Components) > 0 {
		scene.Layers = append(scene.Layers, accent)
	}
	return scene
}
