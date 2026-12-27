package district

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

// cityMap is a generated map before rendering.
type cityMap struct {
	// Components and Traces are the buildings and streets of every district.
	Components []hexgrid.GridComponent
	Traces     []hexgrid.GridTrace
	// Junctions and Borders are drawn in the accent color.
	Junctions []hexgrid.GridComponent
	Borders   []hexgrid.GridTrace
	// Styles holds the style of each district.
	Styles []style
	// Regions holds the regions that the background tiles show, if any.
	Regions []hexgrid.Region
	// Facts holds what a frame tells about the design.
	Facts []hexgrid.FrameField
}

// Generate constructs and renders a district map, and it returns the SVG.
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
		return "", fmt.Errorf("render district map: %w", err)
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

	lightRNG := rand.New(rand.NewSource(genutil.AttemptSeed(seed, 1)))
	m, err := buildMap(ctx, o, rand.New(rand.NewSource(seed)), lightRNG)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, mapScene(o, m, metadata)), frameDesign(o, m.Facts)), nil
}

// buildMap divides the canvas into districts and fills each district. It uses rng for
// the layout and lightRNG for the brightness of the parts.
func buildMap(ctx context.Context, o Options, rng, lightRNG *rand.Rand) (cityMap, error) {
	l := newLattice(o)
	if len(l.cells) == 0 {
		return cityMap{}, errors.New("the canvas is too small to hold a lattice position at this pitch")
	}
	p := newPartition(l, rng)

	var m cityMap
	lights := newLights(o.Light, lightRNG)
	b := newBuilder(o, rng, lights)
	// The styles are chosen before any district is filled. A change to the
	// options that alters how many random numbers a fill uses then leaves the
	// styles unchanged.
	for range p.seeds {
		m.Styles = append(m.Styles, b.chooseStyle())
	}
	for district, seed := range p.seeds {
		if err := genutil.CheckContext(ctx); err != nil {
			return cityMap{}, err
		}
		lights.startDistrict()
		b.fill(newArea(seed, p.interior[district]), m.Styles[district])
	}
	m.Components = b.components
	m.Traces = b.traces

	for _, junction := range p.junctions {
		m.Junctions = append(m.Junctions, hexgrid.GridComponent{
			Position:    junction,
			Style:       hexgrid.ComponentStyleSingle,
			RadiusScale: junctionRadiusScale,
			Dimming:     1 - lights.Junctions,
		})
	}
	for _, border := range p.borders {
		m.Borders = append(m.Borders, hexgrid.GridTrace{
			Start:        border[0],
			Path:         latticepath.CompressPath(border),
			Lines:        o.BorderLines,
			HideTerminal: true,
			Dimming:      1 - lights.Borders,
		})
	}
	m.Facts = m.frameFacts()
	if o.ShowsRegions() {
		m.Regions = p.regions(l, m.Styles)
	}
	return m, nil
}

// mapScene returns the scene that draws m, with metadata stored in it.
func mapScene(o Options, m cityMap, metadata string) hexgrid.Scene {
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
			Components:     m.Components,
			Traces:         m.Traces,
		}},
		Regions:  m.Regions,
		Metadata: metadata,
	}
	if len(m.Borders) > 0 {
		scene.Layers = append(scene.Layers, hexgrid.Layer{
			Name:           "borders",
			Color:          o.AccentColor,
			GlowEnabled:    o.AccentGlow,
			GlowBlurRadius: o.AccentGlowBlurRadius,
			GlowOpacity:    o.AccentGlowOpacity,
			GlowStyle:      o.AccentGlowStyle,
			Components:     m.Junctions,
			Traces:         m.Borders,
		})
	}
	return scene
}
