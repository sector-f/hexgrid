package city

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// Generate constructs and renders a city, and it returns the SVG.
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
		return "", fmt.Errorf("render city: %w", err)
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

	d, err := buildCity(ctx, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, d.scene(metadata)), frameDesign(o, d.facts())), nil
}

// buildCity lays out a city and draws the parts of it that are visible.
func buildCity(ctx context.Context, o Options) (*drawing, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	cells := gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch/2, o.Outline())
	width := o.Width
	if o.Layout == LayoutBlock {
		// The whole base fits between the slanted sides of an outline.
		width = min(width, cmp.Or(o.TopWidth, width), cmp.Or(o.BottomWidth, width))
	}
	p := newPlan(o, width/(o.Pitch*sqrt3/2), o.Height/o.Pitch)
	if len(cells) == 0 || p == nil {
		return nil, errors.New("the canvas is too small for a city at this pitch")
	}
	if o.Layout == LayoutBlock && len(p.districts) < o.DistrictCount {
		genopts.Notify(ctx, fmt.Sprintf("Only %d of the %d districts fit on the block.", len(p.districts), o.DistrictCount))
	}
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	positions := make([]hexgrid.GridPosition, len(cells))
	for i, c := range cells {
		positions[i] = hexgrid.GridPosition{Q: c.Q, R: c.R}.Sub(p.shift)
	}
	slices.SortFunc(positions, func(a, b hexgrid.GridPosition) int {
		return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
	})
	v := look(p.model, positions)
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	return p.draw(v), nil
}

// scene returns the scene that shows d, with metadata stored in it.
func (d *drawing) scene(metadata string) hexgrid.Scene {
	o := d.o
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

	scene := hexgrid.Scene{Options: base, Metadata: metadata}
	if o.ShowsRegions() {
		scene.Regions = d.regions()
	}
	for _, l := range []struct {
		name   string
		layer  hexgrid.Layer
		accent bool
	}{{"base", d.base, false}, {"accent", d.accent, true}} {
		layer := l.layer
		if len(layer.Components) == 0 && len(layer.Traces) == 0 {
			continue
		}
		layer.Name = l.name
		layer.Color, layer.GlowEnabled, layer.GlowStyle = o.BaseColor, o.BaseGlow, o.BaseGlowStyle
		layer.GlowBlurRadius, layer.GlowOpacity = o.BaseGlowBlurRadius, o.BaseGlowOpacity
		if l.accent {
			layer.Color, layer.GlowEnabled, layer.GlowStyle = o.AccentColor, o.AccentGlow, o.AccentGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.AccentGlowBlurRadius, o.AccentGlowOpacity
		}
		for i := range layer.Components {
			layer.Components[i].Position = layer.Components[i].Position.Add(d.shift)
		}
		for i := range layer.Traces {
			t := &layer.Traces[i]
			t.Start = t.Start.Add(d.shift)
			for j := range t.Path {
				t.Path[j] = t.Path[j].Add(d.shift)
			}
		}
		scene.Layers = append(scene.Layers, layer)
	}
	return scene
}
