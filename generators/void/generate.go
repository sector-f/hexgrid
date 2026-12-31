package void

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

// Generate constructs and renders a void, and it returns the SVG.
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
		return "", fmt.Errorf("render void: %w", err)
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

	p, err := newPicture(ctx, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, p.scene(metadata)), frameDesign(o, p.facts())), nil
}

// The stages of the generator draw their random numbers from different sources,
// so that an option that changes one stage does not change the others.
const (
	stageThing = iota + 1
	stagePads
	stageRoutes
	stageMarks
	stageStrands
	stageDrain
	stageBranches
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}

// picture is a finished picture.
type picture struct {
	o     Options
	board *board
	inks  inks
	thing *thing
	light Light
	wires []wire
	// breached reports which bundles belong to a breach.
	breached map[int]bool
	pads     int
	// places holds the cells where the board has room for pads.
	places   []int
	branches []branch
	object   hexgrid.Layer
	circuits hexgrid.Layer
}

func newPicture(ctx context.Context, o Options) (*picture, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	p := &picture{o: o, light: o.Light.orDefault(), breached: map[int]bool{}}
	var err error
	if p.inks, err = newInks(o); err != nil {
		return nil, err
	}
	p.board = newBoard(o)
	p.thing = p.newThing(stageRand(*o.Seed, stageThing))
	p.board.measure(p.thing)
	p.board.findCorners(p.thing)
	if p.thing.emits {
		p.board.findStartsAtVoid(p.thing)
	}
	if p.thing.kind == KindFull && o.Drain > 0 && o.DrainFrom == DrainFromVoid {
		genopts.Notify(ctx, "There is no void, so the traces keep their power. To let them lose it far from the edge, choose the edge as the start of the power failure.")
	}

	if err := p.route(ctx); err != nil {
		return nil, err
	}
	if len(p.wires) == 0 {
		return nil, errors.New("there is no room for traces around the void; use a smaller size, a smaller moat, or a smaller pitch")
	}
	lines, err := p.layOut(ctx)
	if err != nil {
		return nil, err
	}
	if p.thing.emits && o.Fill > 0 {
		if p.branches, err = p.branchOff(ctx, lines, stageRand(*o.Seed, stageBranches)); err != nil {
			return nil, err
		}
	}
	plugs := p.drawBoard(lines, stageRand(*o.Seed, stageMarks))
	if e := p.thing.eclipse; e != nil {
		p.thing.strands = e.draw(p.inks, plugs, stageRand(*o.Seed, stageStrands))
	}
	for _, s := range p.thing.strands {
		p.drawStrand(s)
	}
	if o.Breaches > 0 && p.thing.emits {
		genopts.Notify(ctx, "The traces already start at the void, so this picture has no breaches.")
	} else if o.Breaches > 0 && p.thing.kind != KindEclipse {
		genopts.Notify(ctx, "Only an eclipse can have breaches, so this picture has none.")
	} else if n := len(p.breached); n < o.Breaches {
		genopts.Notify(ctx, fmt.Sprintf("There is room for only %d of the %d breaches.", n, o.Breaches))
	}
	return p, genutil.CheckContext(ctx)
}

// scene returns the scene that shows p, with metadata stored in it.
func (p *picture) scene(metadata string) hexgrid.Scene {
	o := p.o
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
	// Every radius in this package is a multiple of the pitch.
	options.ComponentRadius = o.Pitch
	options.ComponentStrokeWidth = o.ComponentStrokeWidth
	options.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	options.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	options.TraceStrokeWidth = o.TraceStrokeWidth
	options.TraceSpacing = o.TraceSpacing
	options.NodeRadius = o.NodeRadius

	scene := hexgrid.Scene{Options: options, Metadata: metadata}
	if o.ShowsRegions() {
		scene.Regions = p.regions()
	}
	board := p.circuits
	board.Name, board.Color = "board", o.BaseColor
	board.GlowEnabled, board.GlowStyle = o.BaseGlow, o.BaseGlowStyle
	board.GlowBlurRadius, board.GlowOpacity = o.BaseGlowBlurRadius, o.BaseGlowOpacity
	scene.Layers = []hexgrid.Layer{board}
	if len(p.thing.strands) > 0 {
		object := p.object
		object.Name, object.Color = "object", o.AccentColor
		object.GlowEnabled, object.GlowStyle = o.AccentGlow, o.AccentGlowStyle
		object.GlowBlurRadius, object.GlowOpacity = o.AccentGlowBlurRadius, o.AccentGlowOpacity
		scene.Layers = append(scene.Layers, object)
	}
	return scene
}
