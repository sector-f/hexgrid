package breakout

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// Generate constructs and renders a board, and it returns the SVG.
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
		return "", fmt.Errorf("render board: %w", err)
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

	d, err := buildBoard(ctx, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, d.scene(metadata)), frameDesign(o, d.facts())), nil
}

// The stages of the generator draw their random numbers from different sources,
// so that an option that changes one stage does not change the others.
const (
	stageGround = iota + 1
	stageConnectors
	stageChips
	stagePads
	stageLight
	stageGlow
	stageScatter
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}

// design is a finished board with its drawing.
type design struct {
	*board
	*drawing
}

// buildBoard lays out a board, routes it, and draws it.
func buildBoard(ctx context.Context, o Options) (*design, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	var b *board
	// On a small board, the connectors can take the room of the only chip, so the
	// second attempt has none.
	for _, connectors := range []bool{true, false} {
		if b = newBoard(o, stageRand(*o.Seed, stageGround)); b == nil {
			break
		}
		if connectors && o.Reach == 0 {
			b.placeConnectors(stageRand(*o.Seed, stageConnectors))
		}
		rng := stageRand(*o.Seed, stageChips)
		b.placeChips(o.MinChips+rng.Intn(o.MaxChips-o.MinChips+1), rng)
		if len(b.chips) > 0 {
			break
		}
	}
	if b == nil || len(b.chips) == 0 {
		return nil, errors.New("the canvas is too small for a chip at this pitch")
	}
	if len(b.chips) < o.MinChips {
		genopts.Notify(ctx, fmt.Sprintf("Only %d of the %d chips fit on the board.", len(b.chips), o.MinChips))
	}
	b.placePads(stageRand(*o.Seed, stagePads))
	if _, err := b.route(ctx); err != nil {
		return nil, err
	}
	b.light(stageRand(*o.Seed, stageLight))
	return &design{b, b.draw(stageRand(*o.Seed, stageGlow), stageRand(*o.Seed, stageScatter))}, genutil.CheckContext(ctx)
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
	for i, layer := range d.layers {
		if len(layer.Traces) == 0 && len(layer.Components) == 0 {
			continue
		}
		// The first layers are the rings.
		switch i -= len(d.layers) - layerCount; {
		case i < 0:
			layer.Name, layer.Color = fmt.Sprintf("ring-%d", i+len(d.layers)-layerCount+1), genutil.Shade(o.AccentColor, o.Background, ringShade)
		case i == scatterLayer:
			layer.Name, layer.Color = "scatter", genutil.Shade(o.AccentColor, o.Background, scatterShade)
		case i == accentLayer:
			layer.Name, layer.Color = "accent", o.AccentColor
			layer.GlowEnabled, layer.GlowStyle = o.AccentGlow, o.AccentGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.AccentGlowBlurRadius, o.AccentGlowOpacity
		default:
			layer.Name, layer.Color = layerNames[i], o.BaseColor
			switch i {
			case coolLayer:
				layer.Color = genutil.Shade(o.BaseColor, o.Background, coolShade)
			case hotLayer:
				layer.Color = genutil.Shade(o.BaseColor, "#ffffff", hotShade)
			}
			layer.GlowEnabled, layer.GlowStyle = o.BaseGlow, o.BaseGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.BaseGlowBlurRadius, o.BaseGlowOpacity
		}
		scene.Layers = append(scene.Layers, layer)
	}
	return scene
}
