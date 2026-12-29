package console

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// Generate builds a console and returns it as an SVG document.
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
		return "", fmt.Errorf("render console: %w", err)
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

	c, err := buildConsole(ctx, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, c.scene(metadata)), frameDesign(o, c.facts())), nil
}

// console is a finished console.
type console struct {
	o           Options
	board       *board
	arrangement string
	panels      []*panel
	ribbons     []ribbon
	drawing     *drawing
}

// These numbers select independent random numbers for the steps of the
// generation, so that, for example, the wiring does not affect the panels.
const (
	arrangeStream = iota + 1
	powerStream
	bayStream
	wiringStream
	nameStream
	// The panels use the numbers from here on.
	panelStream
)

// buildConsole lays out a console and draws it.
func buildConsole(ctx context.Context, o Options) (*console, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	stream := func(number int) *rand.Rand {
		return rand.New(rand.NewSource(genutil.AttemptSeed(*o.Seed, number)))
	}
	c := &console{o: o, board: newBoard(o), drawing: &drawing{sizes: make(map[pos]float64), light: o.Light.orDefault()}}
	if c.board == nil {
		return nil, errTooSmall
	}

	rng := stream(arrangeStream)
	auto := []string{ArrangementMosaic, ArrangementMosaic, ArrangementHero, ArrangementHero, ArrangementCore, ArrangementCockpit, ArrangementCockpit, ArrangementRack}
	c.arrangement = auto[rng.Intn(len(auto))]
	mainDisplay := []kind{radar, diagram, scope}[rng.Intn(3)]
	accent := o.MinAccentShare + (o.MaxAccentShare-o.MinAccentShare)*rng.Float64()
	unpowered := o.MinUnpoweredShare + (o.MaxUnpoweredShare-o.MinUnpoweredShare)*max(0, 2*rng.Float64()-1)
	if o.Arrangement != ArrangementAuto {
		c.arrangement = o.Arrangement
	}
	switch o.MainDisplay {
	case MainDisplayRadar:
		mainDisplay = radar
	case MainDisplayDiagram:
		mainDisplay = diagram
	case MainDisplayScopes:
		mainDisplay = scope
	}

	rowKinds := chooser{weights: o.weights()}
	lastKind := kind(-1)
	hasPatchRow := false
	arrange := func(name string) bool {
		a := newArranger(o, c.board, rng)
		if !a.fits(a.root) {
			return false
		}
		a.choose = func(rows, cells int) kind {
			// A rack has a row of patch panels, because the wiring needs them.
			if o.PatchWeight > 0 && !hasPatchRow && patch.suits(rows, cells) && len(a.panels) > 0 {
				hasPatchRow = true
				lastKind = patch
				return patch
			}
			k := vent
			if kinds := rowKinds.candidates(rows, cells, rng, func(k kind) bool { return k == lastKind }); len(kinds) > 0 {
				k = kinds[0]
			}
			rowKinds.used[k]++
			hasPatchRow = hasPatchRow || k == patch
			lastKind = k
			return k
		}
		ok := a.arrange(name)
		c.panels = a.panels
		return ok
	}
	if !arrange(c.arrangement) {
		wanted := c.arrangement
		c.arrangement = ArrangementMosaic
		if !arrange(c.arrangement) {
			return nil, errTooSmall
		}
		if o.Arrangement != ArrangementAuto {
			genopts.Notify(ctx, fmt.Sprintf("The canvas has no room for the %s arrangement, so the panels form a mosaic.", wanted))
		}
	}
	c.board.claim(c.panels)

	rng = stream(powerStream)
	cutPower(c.panels, unpowered, rng)
	for _, p := range c.panels {
		p.findSides()
		reserveLabel(p, o)
	}
	ribbons := c.board.neighbors(c.panels, o.Gap)
	bayOf := c.findBays(ribbons, stream(bayStream))
	raiseAlert(c.panels, bayOf, accent, rng)
	lightRNG := stream(lightStream)
	lightPanels(c.panels, lightRNG)

	if err := c.wire(ctx, ribbons, bayOf, stream(wiringStream)); err != nil {
		return nil, err
	}
	kinds := chooser{weights: o.weights()}
	names := newNamer(stream(nameStream))
	first, final := make(map[*panel]contents), make(map[*panel]contents)
	for i, p := range c.panels {
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, err
		}
		c.drawing.frame(p)
		rng := stream(panelStream + i)
		preset := kind(-1)
		switch {
		case p.main:
			preset = mainDisplay
		case p.row != 0:
			preset = p.kind
		}
		// Every panel first gets an instrument that does not depend on the wiring.
		var plain contents
		if p.twin != nil {
			plain = first[p.twin].mirrored()
		} else {
			plain = fillPanel(p, &kinds, preset, rng, func(kind) bool { return false })
			if !p.main && p.row == 0 {
				kinds.used[plain.kind]++
			}
		}
		first[p] = plain
		if p.bay {
			in := newInstrument(p, rng)
			in.drawPatchBay(p.feeds)
			plain = contents{in.sketch, patch}
		} else if plain.kind == patch && o.Wiring == WiringPatchBays && p.row == 0 {
			// A patch panel without ribbons would look forgotten.
			if p.twin != nil && !p.twin.bay {
				plain = final[p.twin].mirrored()
			} else {
				plain = fillPanel(p, &kinds, -1, rng, func(k kind) bool { return k == patch })
			}
		}
		final[p] = plain
		p.kind = plain.kind
		if p.labelRows > 0 {
			p.label = names.name(p.kind, labelRoom(p, o))
		}
		if p.label != "" {
			c.drawing.drawLabel(p, o)
		}
		c.drawing.add(p, plain.sketch, lightRNG)
	}
	c.drawing.finish()
	return c, nil
}

var errTooSmall = errors.New("the canvas is too small for a console at this pitch and gap")

// findBays returns the patch bay of each panel, or -1. It returns the same bays for
// all kinds of wiring, because the bays also decide which panels share a color.
func (c *console) findBays(ribbons []ribbon, rng *rand.Rand) []int {
	near := make([][]int, len(c.panels))
	for _, r := range ribbons {
		a, b := r.a.panel, r.b.panel
		if !c.panels[a].unpowered && !c.panels[b].unpowered {
			near[a], near[b] = append(near[a], b), append(near[b], a)
		}
	}
	return chooseBays(c.panels, near, func(p *panel) bool {
		if p.row != 0 && c.o.PatchWeight > 0 {
			return p.kind == patch && !p.unpowered
		}
		in := newInstrument(p, rng)
		return !p.main && !p.unpowered && patch.suits(in.rows, in.cells)
	}, rng)
}

// wire draws the ribbons that the options ask for.
func (c *console) wire(ctx context.Context, ribbons []ribbon, bayOf []int, rng *rand.Rand) error {
	if c.o.Wiring == WiringNone {
		return nil
	}
	w := &wirer{board: c.board, panels: c.panels, rng: rng}
	joined := make(map[[2]int]bool)
	if c.o.Wiring == WiringPatchBays {
		// One ribbon joins each panel to its bay, between the sides whose centers are
		// closest.
		distance := func(r ribbon) int { return w.center(r.a).DistanceTo(w.center(r.b)) }
		ribbons = slices.Clone(ribbons)
		slices.SortStableFunc(ribbons, func(a, b ribbon) int { return cmp.Compare(distance(a), distance(b)) })
	}
	for _, r := range ribbons {
		a, b := r.a.panel, r.b.panel
		if c.panels[a].unpowered || c.panels[b].unpowered {
			continue
		}
		if c.o.Wiring == WiringPatchBays {
			if bayOf[a] != b && bayOf[b] != a || joined[[2]int{a, b}] || joined[[2]int{b, a}] {
				continue
			}
			joined[[2]int{a, b}] = true
			c.panels[bayOf[a]].bay = true
		}
		w.ribbons = append(w.ribbons, r)
	}
	var err error
	if c.ribbons, err = w.wire(ctx, c.o.RibbonLines); err != nil {
		return err
	}
	for _, r := range c.ribbons {
		a, b := c.panels[r.a.panel], c.panels[r.b.panel]
		layer := baseLayer
		if a.accent && b.accent {
			layer = accentLayer
		}
		var starts, ends []pos
		for _, path := range r.paths {
			starts, ends = append(starts, path[0]), append(ends, path[len(path)-1])
			c.drawing.trace(layer, path, 1, c.drawing.light.Lines*(a.light+b.light)/2)
		}
		a.feeds, b.feeds = append(a.feeds, starts), append(b.feeds, ends)
	}
	return nil
}

// scene returns the scene that shows c, with metadata stored in it.
func (c *console) scene(metadata string) hexgrid.Scene {
	o := c.o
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
	// Every component size in this package is a fraction of the pitch.
	base.ComponentRadius = o.Pitch
	base.ComponentStrokeWidth = o.ComponentStrokeWidth
	base.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	base.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	base.TraceStrokeWidth = o.TraceStrokeWidth
	base.TraceSpacing = o.TraceSpacing
	base.NodeRadius = o.NodeRadius
	base.TerminalStyle = o.TerminalStyle
	base.LabelFontFamily = o.LabelFont
	base.LabelFontSize = o.LabelFontSize

	scene := hexgrid.Scene{Options: base, Metadata: metadata}
	if o.ShowsRegions() {
		scene.Regions = c.regions()
	}
	scene.Screens = c.screens()
	for i, layer := range c.drawing.layers {
		if len(layer.Components) == 0 && len(layer.Traces) == 0 {
			continue
		}
		switch i {
		case baseLayer:
			layer.Name, layer.Color = "base", o.BaseColor
			layer.GlowEnabled = o.BaseGlow
			layer.GlowStyle = o.BaseGlowStyle
			layer.GlowBlurRadius = o.BaseGlowBlurRadius
			layer.GlowOpacity = o.BaseGlowOpacity
		case accentLayer:
			layer.Name, layer.Color = "accent", o.AccentColor
			layer.GlowEnabled = o.AccentGlow
			layer.GlowStyle = o.AccentGlowStyle
			layer.GlowBlurRadius = o.AccentGlowBlurRadius
			layer.GlowOpacity = o.AccentGlowOpacity
		case unpoweredLayer:
			layer.Name, layer.Color = "unpowered", dimColor(o.BaseColor, o.Background)
		case basePlugLayer:
			layer.Name, layer.Color = "base-plugs", o.BaseColor
		case accentPlugLayer:
			layer.Name, layer.Color = "accent-plugs", o.AccentColor
		}
		scene.Layers = append(scene.Layers, layer)
	}
	return scene
}

// dimColor returns the color of a line that has no power: a grayish shade of color
// that is closer to the background. A transparent background counts as nearly
// black.
func dimColor(color, background string) string {
	const fallback = "#4a4d5c"
	if background == "none" || background == "transparent" {
		background = "#0b0b16"
	}
	gray, err := geometry.MixColors(color, "#808080", 0.55)
	if err != nil {
		return fallback
	}
	dim, err := geometry.MixColors(gray, background, 0.5)
	if err != nil {
		return fallback
	}
	return dim
}
