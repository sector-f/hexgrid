package pulse

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

const sqrt3 = 1.7320508075688772935

// The radius scales below are fractions of the pitch, because the scene sets
// Options.ComponentRadius to the pitch. Options.JunctionScale sets the radius
// scale of the junctions.
const (
	// maxBaseEmitterScale and maxAccentEmitterScale are the radius scales of
	// the emitter components when the rings are far enough apart.
	maxBaseEmitterScale   = 1.3
	maxAccentEmitterScale = 1.6
)

// junctionOverlapScale is the junction scale at which two junctions in
// neighboring cells touch. Their centers lie one pitch apart, and each
// junction reaches its apothem, scale*sqrt3/2 pitches, toward the other.
const junctionOverlapScale = 1 / sqrt3

// emitterScales returns the radius scales of a base emitter and of the accent
// emitter. An emitter shrinks with the ring spacing, so that it stays clear of
// its first ring and of the junction components on that ring.
func emitterScales(o Options) (base, accent float64) {
	spacing := float64(o.RingSpacing)
	return min(maxBaseEmitterScale, 0.5*spacing), min(maxAccentEmitterScale, 0.6*spacing)
}

// Generate constructs and renders a pulse image, and it returns the SVG.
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
		// Overlapping junctions are the usual reason why the renderer rejects
		// a pulse scene, because the short traces between two neighboring
		// junctions then have no room. The renderer's message names only the
		// trace, so the hint names the option to change.
		if options.JunctionScale > junctionOverlapScale {
			return "", fmt.Errorf("render pulse image: %w (junctions with a scale above %.2f can overlap their neighbors, so try a smaller junction scale)", err, junctionOverlapScale)
		}
		return "", fmt.Errorf("render pulse image: %w", err)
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

	emitters := placeEmitters(o, rand.New(rand.NewSource(seed)))
	w, err := interfere(ctx, o, emitters)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, w.scene(metadata)), frameDesign(o, w.facts())), nil
}

// placeEmitters returns the emitters. The accent emitter comes first, and the
// base emitters follow it. Every emitter keeps 8% of the shorter side of the
// canvas away from the edges of the outline. The emitters also keep a quarter of the shorter
// side of the canvas, and at least 2*RingSpacing+2 steps, away from each
// other, so that each emitter's first ring has room around it. placeEmitters
// returns fewer base emitters if the canvas has no room for more. It always
// places the accent emitter, because the cell at the center of the canvas
// meets every condition, even inside an outline with a narrower top or bottom.
func placeEmitters(o Options, rng *rand.Rand) []emitter {
	margin := 0.08 * min(o.Width, o.Height)
	var candidates []hexgrid.GridPosition
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, margin, o.Outline()) {
		p := hexgrid.GridPosition{Q: c.Q, R: c.R}
		if o.Align && (mod(p.Q, o.RingSpacing) != 0 || mod(p.R, o.RingSpacing) != 0) {
			continue
		}
		candidates = append(candidates, p)
	}
	rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})
	separation := max(2*o.RingSpacing+2, int(min(o.Width, o.Height)/o.Pitch/4))
	var result []emitter
	for _, p := range candidates {
		if len(result) == o.Emitters+1 {
			break
		}
		farEnough := true
		for _, e := range result {
			if p.DistanceTo(e.position) < separation {
				farEnough = false
				break
			}
		}
		if !farEnough {
			continue
		}
		e := emitter{position: p, accent: len(result) == 0, rings: o.AccentRings}
		if !e.accent {
			e.rings = o.MinRings + rng.Intn(o.MaxRings-o.MinRings+1)
		}
		result = append(result, e)
	}
	return result
}

// scene returns the scene that draws the wavefronts, with metadata stored in
// it. The base layer draws the base emitters, their rings, and the junctions
// that only base rings use. The accent layer draws the accent emitter, its
// rings, and every junction that an accent ring uses. The base layer keeps
// those junctions only as hidden anchors for the base rings that end at them.
func (w *wavefronts) scene(metadata string) hexgrid.Scene {
	o := w.o
	base := hexgrid.Layer{
		Name:           "base",
		Color:          o.BaseColor,
		GlowEnabled:    o.BaseGlow,
		GlowBlurRadius: o.BaseGlowBlurRadius,
		GlowOpacity:    o.BaseGlowOpacity,
		GlowStyle:      o.BaseGlowStyle,
	}
	accent := hexgrid.Layer{
		Name:           "accent",
		Color:          o.AccentColor,
		GlowEnabled:    o.AccentGlow,
		GlowBlurRadius: o.AccentGlowBlurRadius,
		GlowOpacity:    o.AccentGlowOpacity,
		GlowStyle:      o.AccentGlowStyle,
	}

	baseScale, accentScale := emitterScales(o)
	for _, e := range w.emitters {
		if e.accent {
			accent.Components = append(accent.Components, hexgrid.GridComponent{Position: e.position, Style: hexgrid.ComponentStyleTriple, RadiusScale: accentScale})
		} else {
			base.Components = append(base.Components, hexgrid.GridComponent{Position: e.position, Style: hexgrid.ComponentStyleDouble, RadiusScale: baseScale})
		}
	}

	// The traces come first, because only the junctions at the ends of the
	// traces that the scene keeps need components.
	usedByBase := make(map[hexgrid.GridPosition]bool)
	usedByAccent := make(map[hexgrid.GridPosition]bool)
	for _, r := range w.rings {
		used := usedByBase
		layer := &base
		if r.accent {
			used = usedByAccent
			layer = &accent
		}
		for _, trace := range r.traces(w.junctions, w.onCanvas) {
			layer.Traces = append(layer.Traces, trace)
			for _, end := range []hexgrid.GridPosition{trace.Start, trace.Path[len(trace.Path)-1]} {
				if w.junctions[end] {
					used[end] = true
				}
			}
		}
	}
	for _, p := range w.junctionOrder {
		component := hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleFilled, RadiusScale: o.JunctionScale}
		switch {
		case usedByAccent[p]:
			accent.Components = append(accent.Components, component)
			if usedByBase[p] {
				component.Hidden = true
				base.Components = append(base.Components, component)
			}
		case usedByBase[p]:
			base.Components = append(base.Components, component)
		}
	}

	scene := hexgrid.Scene{
		Options:  renderOptions(o),
		Layers:   []hexgrid.Layer{base, accent},
		Metadata: metadata,
	}
	if o.ShowsRegions() {
		scene.Regions = w.regions()
	}
	return scene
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

// mod returns the remainder of a divided by b, which is never negative.
func mod(a, b int) int {
	return ((a % b) + b) % b
}
