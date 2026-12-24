package stack

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// Generate constructs and renders a stack, and it returns the SVG.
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
		return "", fmt.Errorf("render stack: %w", err)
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

	s, err := buildStack(ctx, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, s.scene(metadata)), frameDesign(o, s.facts())), nil
}

// The stages of the generator draw their random numbers from different sources,
// so that an option that changes one stage does not change the others.
const (
	stageStructure = iota + 1
	stagePlates
	stageDetails
	stageLight
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}

// stack is a finished design.
type stack struct {
	*drawing
	structure string
	// count is the number of layers.
	count int
	// shift is the position on the canvas of the origin of the boxes.
	shift pos
}

// buildStack lays out a stack and draws the parts of it that are visible.
func buildStack(ctx context.Context, o Options) (*stack, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	rng := stageRand(*o.Seed, stageStructure)
	structure := structures[rng.Intn(len(structures))]
	if o.Structure != StructureAuto {
		structure = o.Structure
	}
	v := newVariation(rng)

	// The whole stack fits between the slanted sides of an outline. The margin
	// leaves room for the lines and the glow.
	const margin = 3
	width := min(o.Width, cmp.Or(o.TopWidth, o.Width), cmp.Or(o.BottomWidth, o.Width))
	cols, rows := width/(o.Pitch*sqrt3/2)-margin, o.Height/o.Pitch-margin
	layers := o.LayerCount
	var plates []plate
	for ; layers >= 2 && plates == nil; layers-- {
		plates = v.fit(structure, layers, cols, rows)
	}
	layers++
	if plates == nil {
		return nil, errors.New("the canvas is too small for a stack at this pitch")
	}
	if layers < o.LayerCount {
		genopts.Notify(ctx, fmt.Sprintf("Only %d of the %d layers fit on the canvas.", layers, o.LayerCount))
	}
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}

	size := 0
	for _, p := range plates {
		size = max(size, p.dx, p.dy)
	}
	f := &outfitter{plates: plates, weights: o.weights(), tallest: headroom(size), rng: stageRand(*o.Seed, stagePlates)}
	f.outfit()
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}

	s := &stack{structure: structure, count: layers}
	s.drawing = newDrawing(o, plates, stageRand(*o.Seed, stageDetails), stageRand(*o.Seed, stageLight))
	minCol, maxCol, minRow2, maxRow2 := extent(s.v.boxes)
	q := -floorHalf(minCol + maxCol)
	// Half of q is part of the row.
	s.shift = pos{Q: q, R: -floorHalf(floorHalf(minRow2+maxRow2) + q)}
	return s, genutil.CheckContext(ctx)
}

// floorHalf returns half of n, rounded down.
func floorHalf(n int) int { return n >> 1 }

// scene returns the scene that shows s, with metadata stored in it.
func (s *stack) scene(metadata string) hexgrid.Scene {
	o := s.o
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
		scene.Regions = s.regions()
	}
	for i, layer := range s.drawing.layers {
		for j := range layer.Components {
			layer.Components[j].Position = layer.Components[j].Position.Add(s.shift)
		}
		for j := range layer.Traces {
			t := &layer.Traces[j]
			t.Start = t.Start.Add(s.shift)
			for k := range t.Path {
				t.Path[k] = t.Path[k].Add(s.shift)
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
		case accentLayer, linkLayer:
			layer.Name, layer.Color = "accent", o.AccentColor
			if i == linkLayer {
				layer.Name = "links"
			}
			layer.GlowEnabled, layer.GlowStyle = o.AccentGlow, o.AccentGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.AccentGlowBlurRadius, o.AccentGlowOpacity
		case detailLayer:
			layer.Name, layer.Color = "details", detailColor(o.BaseColor, o.Background)
		}
		scene.Layers = append(scene.Layers, layer)
	}
	return scene
}

// detailColor returns the color of the fine details, which is closer to the
// background than color. A transparent background counts as nearly black.
func detailColor(color, background string) string {
	if background == "none" || background == "transparent" {
		background = "#0b0b16"
	}
	mixed, err := geometry.MixColors(color, background, 0.32)
	if err != nil {
		return color
	}
	return mixed
}
