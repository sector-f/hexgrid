package core

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// Generate constructs and renders a core, and it returns the SVG.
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
		return "", fmt.Errorf("render core: %w", err)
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

	d, err := buildCore(ctx, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, d.scene(metadata)), frameDesign(o, d.facts())), nil
}

// The stages of the generator draw their random numbers from different sources,
// so that an option that changes one stage does not change the others.
const (
	stageLayout = iota + 1
	stageWiring
	stageCore
	stageStyle
	stageLight
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}

// design is a finished core with its wires.
type design struct {
	*drawing
	*wiring
	*layout
	shape string
	// emblem reports whether the layout is an emblem.
	emblem bool
}

// buildCore lays out a core, routes its wires, and draws both.
func buildCore(ctx context.Context, o Options) (*design, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	// Every choice uses its random number, even if an option replaces the result, so
	// that the option changes nothing else.
	rng := stageRand(*o.Seed, stageLayout)
	choose := func(option string, values []string) string {
		if value := values[rng.Intn(len(values))]; option == Auto {
			return value
		}
		return option
	}
	kind := choose(o.Layout, layouts)
	shapeKind := choose(o.Shape, shapes)
	rim := choose(o.Rim, rims)
	share := o.MinCoreSize + rng.Float64()*(o.MaxCoreSize-o.MinCoreSize)
	s := newShape(shapeKind, stageRand(*o.Seed, stageStyle))
	var l *layout
	if kind == LayoutEmblem {
		l = o.emblem(s, share, rim != RimNone)
	} else {
		l = o.page(s, share, rng)
	}
	if l == nil {
		return nil, errors.New("the canvas is too small for a core at this pitch")
	}

	rng = stageRand(*o.Seed, stageWiring)
	most := symmetry(l.parts)
	w := &wiring{o: o, hull: l.hull, rng: rng, times: 1}
	if kind == LayoutEmblem {
		// About half of the emblems repeat.
		w.times = []int{1, 1, 1, 2, 3, 6}[rng.Intn(6)]
	}
	if o.Symmetry != 0 {
		w.times = o.Symmetry
	}
	for most%w.times != 0 {
		w.times--
	}
	if err := w.connect(ctx, newPlan(o, kind, l.reach, rng)); err != nil {
		return nil, err
	}

	d := &drawing{
		visible: func(p pos) bool { return o.inside(p.Add(l.shift), -o.Pitch) },
		light:   newLights(o.Light, stageRand(*o.Seed, stageLight)),
	}
	rng = stageRand(*o.Seed, stageStyle)
	pins, end, border := rng.Intn(2) == 0, terminals[rng.Intn(len(terminals))], rng.Intn(3) > 0
	if border {
		d.loop(baseLayer, l.hull.grow(1).ring(), d.light.Edges)
	}
	d.drawWires(w.wires, pins, end)
	d.drawCore(o, l.parts, w.times, stageRand(*o.Seed, stageCore))
	if kind == LayoutEmblem {
		outer := l.hull.grow(l.reach + rimOffset)
		switch g := outer.ring(); rim {
		case RimLine:
			d.loop(baseLayer, g, d.light.Edges)
			if rng.Intn(2) == 0 {
				d.loop(baseLayer, outer.grow(1).ring(), d.light.Edges)
			}
		case RimDots:
			for i := 0; i < g.length(); i += 2 {
				d.component(baseLayer, g.at(i), hexgrid.ComponentStyleFilled, rimDot, d.light.Edges)
			}
		}
	}
	return &design{d, w, l, shapeKind, kind == LayoutEmblem}, genutil.CheckContext(ctx)
}

// newPlan chooses the rings at which the wires change their direction.
func newPlan(o Options, layout string, reach int, rng *rand.Rand) plan {
	spacing := float64(o.MinWireSpacing + rng.Intn(o.MaxWireSpacing-o.MinWireSpacing+1))
	p := plan{offsets: []int{pinOffset}, spacings: []float64{spacing}}
	if layout == LayoutEmblem {
		// Each stage has room for at least a few tracks.
		const least = 7
		count := 1 + rng.Intn(3)
		count = max(1, min(count, (reach-pinOffset)/least))
		for i := range count {
			p.offsets = append(p.offsets, pinOffset+(reach-pinOffset)*(i+1)/count)
			// The number of wires stays the same, so the distances grow.
			p.spacings = append(p.spacings, 1000)
		}
		return p
	}
	p.fresh, p.ending = 0.8, 0.12
	for p.offsets[len(p.offsets)-1] <= reach {
		last := len(p.offsets) - 1
		p.offsets = append(p.offsets, p.offsets[last]+10+rng.Intn(12))
		p.spacings = append(p.spacings, spacing+1+float64(min(last, 2)))
	}
	return p
}

// scene returns the scene that shows d, with metadata stored in it.
func (d *design) scene(metadata string) hexgrid.Scene {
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
	for i, layer := range d.drawing.layers {
		for j := range layer.Components {
			layer.Components[j].Position = layer.Components[j].Position.Add(d.shift)
		}
		for j := range layer.Traces {
			t := &layer.Traces[j]
			t.Start = t.Start.Add(d.shift)
			for k := range t.Path {
				t.Path[k] = t.Path[k].Add(d.shift)
			}
		}
		if len(layer.Traces) == 0 && len(layer.Components) == 0 {
			continue
		}
		switch i {
		case baseLayer:
			layer.Name, layer.Color = "base", o.BaseColor
			layer.GlowEnabled, layer.GlowStyle = o.BaseGlow, o.BaseGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.BaseGlowBlurRadius, o.BaseGlowOpacity
		case accentLayer:
			layer.Name, layer.Color = "accent", o.AccentColor
			layer.GlowEnabled, layer.GlowStyle = o.AccentGlow, o.AccentGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.AccentGlowBlurRadius, o.AccentGlowOpacity
		case dimLayer:
			layer.Name, layer.Color = "dim", dimColor(o.BaseColor, o.Background)
		}
		scene.Layers = append(scene.Layers, layer)
	}
	return scene
}

// dimColor returns the color of the parts without a signal, which is closer to
// the background than color. A transparent background counts as nearly black.
func dimColor(color, background string) string {
	if background == "none" || background == "transparent" {
		background = "#0b0b16"
	}
	mixed, err := geometry.MixColors(color, background, 0.5)
	if err != nil {
		return color
	}
	return mixed
}
