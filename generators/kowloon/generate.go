package kowloon

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

const sqrt3 = 1.7320508075688772935

const (
	// beyondEdge is how far the lines run past the edges of the canvas, in pitches,
	// so that the picture has no margin.
	beyondEdge = 2
	// minColumns and minRows are the size of the smallest canvas, in columns and rows
	// of lattice positions.
	minColumns = 24
	minRows    = 24
)

// Generate constructs and renders a neighborhood, and it returns the SVG.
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
		return "", fmt.Errorf("render kowloon: %w", err)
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

	t, err := buildTown(ctx, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, t.scene(metadata)), frameDesign(o, t.facts())), nil
}

// buildTown lays out a neighborhood and draws the parts of it that are visible.
func buildTown(ctx context.Context, o Options) (*town, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	w, h := int(o.Width/(o.Pitch*sqrt3)), int(o.Height/o.Pitch)
	if 2*w < minColumns || h < minRows {
		return nil, errors.New("the canvas is too small for a picture at this pitch")
	}
	var positions []hexgrid.GridPosition
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, -beyondEdge*o.Pitch, o.Outline()) {
		positions = append(positions, hexgrid.GridPosition{Q: c.Q, R: c.R})
	}
	place := o.Place
	if place == PlaceAuto {
		place = places[stageRand(*o.Seed, stagePlace).Intn(len(places))]
	}
	t := newTown(o, place, positions, w, h)
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	t.draw()
	return t, genutil.CheckContext(ctx)
}

// scene returns the scene that shows t, with metadata stored in it.
func (t *town) scene(metadata string) hexgrid.Scene {
	o := t.o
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
		scene.Regions = t.regions()
	}
	// The dots at the ends of the traces are a little wider than the traces.
	end := 0.8 * o.TraceStrokeWidth / o.Pitch
	for i, layer := range t.layers(end, o.Light.orDefault().brightness()) {
		if len(layer.Components) == 0 && len(layer.Traces) == 0 {
			continue
		}
		layer.Name, layer.Color = layerNames[i], o.colors()[i]
		if i == base {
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
