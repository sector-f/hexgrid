package deco

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// Generate constructs and renders a wall, and it returns the SVG.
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
		return "", fmt.Errorf("render deco: %w", err)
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
	stageWall = iota + 1
	stageImage
	stageLit
	stagePanels // the first panel, which the others follow
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}

// picture is a finished picture.
type picture struct {
	o     Options
	light Light
	// colors holds the colors of the displays.
	colors [4]string
	// strongest is white on a dark background and black on a light one.
	strongest string
	wall      wall
	// edge is the area of the canvas, with a small margin.
	edge   convex
	panels []*panel
	// kind is the kind of the image, which is not ImageAuto. image is nil for ImageNone.
	kind  string
	image *image
	// pattern is the pattern of the metal, which is not MetalPatternAuto. designs holds the
	// indexes of the metal designs of this wall.
	pattern         string
	designs         []int
	metal, displays hexgrid.Layer
}

// panel is one panel of the wall.
type panel struct {
	slot
	// far is the distance from the focus, as a multiple of the radius of a panel.
	far float64
	lit bool
	// cropped reports whether a panel is dark only because too little of it is on the canvas. It
	// still has a kind, so that the canvas does not change the displays beside it.
	cropped bool
	// part reports whether a lit panel shows a part of the image. If it does not, kind is the index
	// of its display.
	part  bool
	kind  int
	color string
}

func newPicture(ctx context.Context, o Options) (*picture, error) {
	p := &picture{
		o: o, light: o.Light.orDefault(), kind: o.Image, pattern: o.MetalPattern,
		colors: [4]string{o.AccentColor, o.SecondColor, o.ThirdColor, o.FourthColor},
	}
	p.strongest = "#ffffff"
	if isLight(o.Background) {
		p.strongest = "#000000"
	}
	var corners []point
	for _, c := range o.Outline().Polygon(o.Width, o.Height) {
		corners = append(corners, point{X: c.X - o.Width/2, Y: c.Y - o.Height/2})
	}
	p.edge = polygonArea(corners, drawnBeyond)
	canvas := polygonArea(corners, 0)
	p.wall = newWall(o, canvas, stageRand(*o.Seed, stageWall))

	images := stageRand(*o.Seed, stageImage)
	if chosen := []string{ImageNone, ImageSignal, ImageProcessor}[images.Intn(3)]; p.kind == ImageAuto {
		p.kind = chosen
	}
	p.image = p.newImage(p.kind, images)
	p.designs = images.Perm(len(metalDesigns))[:designsPerWall]
	if chosen := metalPatterns[images.Intn(len(metalPatterns))]; p.pattern == MetalPatternAuto {
		p.pattern = chosen
	}
	if p.pattern != MetalPatternRandom {
		separateAlike(p.designs)
	}
	p.choosePanels(canvas, stageRand(*o.Seed, stageLit))

	shown := map[slot]int{} // the kinds of the displays so far
	for i, panel := range p.panels {
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, err
		}
		rng := stageRand(*o.Seed, stagePanels+i)
		if (panel.lit || panel.cropped) && !panel.part {
			var taken []int
			for row := panel.row - 3; row <= panel.row; row++ {
				for column := panel.column - 1; column <= panel.column+1; column++ {
					if kind, ok := shown[slot{row, column}]; ok {
						taken = append(taken, kind)
					}
				}
			}
			p.chooseDisplay(panel, taken, rng)
			shown[panel.slot] = panel.kind
		}
		switch {
		case !panel.lit:
			p.drawMetal(panel, rng)
		case panel.part:
			p.drawPart(panel)
		default:
			p.drawDisplay(panel, rng)
		}
	}
	return p, genutil.CheckContext(ctx)
}

// drawnBeyond is how far the lines run past the edge of the canvas, in inches.
const drawnBeyond = 0.1

// choosePanels chooses which panels are lit and which of them show the image. canvas is the area that
// the design fills.
func (p *picture) choosePanels(canvas convex, rng *rand.Rand) {
	// A display of which only a sliver is on the canvas looks like a mistake. If most of the panels
	// are lit, a dark one at the edge would stand out more, so the limit falls to zero.
	needed := min(0.4, 1-p.o.Lit)
	for _, s := range p.wall.slots(p.o.Width, p.o.Height) {
		panel := &panel{slot: s}
		panel.far = dist(p.wall.center(s), p.wall.center(slot{})) / p.wall.radius
		// A panel uses the same number of random numbers whatever the options are.
		light, share := rng.Float64(), rng.Float64()
		lit, part := p.o.Lit, p.o.ImageShare
		if p.image == nil {
			// The displays are a little denser around the focus.
			lit, part = lit*(0.75+0.75*panel.near()), 0
		} else if panel.far < 2.05 {
			lit, part = 1, 1
		} else if panel.far < 3.4 {
			lit, part = lit+0.42*(1-lit), part+0.7*(1-part)
			if p.o.Lit == 0 {
				lit = 0
			}
			if p.o.ImageShare == 0 {
				part = 0
			}
		}
		panel.lit = light < lit
		panel.part = panel.lit && share < part
		if middle := p.image != nil && panel.far < 2.05; panel.lit && !middle && p.wall.visible(s, canvas) < needed {
			panel.lit, panel.cropped = false, true
		}
		p.panels = append(p.panels, panel)
	}
}

// near is 1 for the panel at the focus and falls toward 0 with the distance from it.
func (p *panel) near() float64 { return math.Exp(-math.Pow(p.far/3.4, 2)) }

func (p *picture) metalLook(panel *panel) look {
	return look{
		color: p.shade(p.o.BaseColor, min(1, p.o.Metal*(0.93+0.16*panel.near()))),
		light: min(1, 0.85+0.35*panel.near()),
	}
}

// pen returns a pen for a panel. share is the size of its window as a share of the size of the panel.
func (p *picture) pen(layer *hexgrid.Layer, s slot, share float64) pen {
	window := append(p.wall.panel(p.wall.center(s), share*p.wall.apothem), p.edge...)
	return pen{p: p, layer: layer, window: window, covers: p.wall.covers(s)}
}

// lanes returns the places of the lines that fill the space between two distances.
func (p *picture) lanes(from, to float64) []float64 {
	space := to - from - p.o.TraceStrokeWidth
	if space <= 0 {
		return []float64{(from + to) / 2}
	}
	count := int(math.Round(space / p.o.TraceSpacing))
	lanes := make([]float64, count+1)
	for i := range lanes {
		lanes[i] = from + p.o.TraceStrokeWidth/2 + space*float64(i)/float64(max(1, count))
	}
	return lanes
}

// shade returns a color with the given strength on the background.
func (p *picture) shade(color string, strength float64) string {
	return genutil.Shade(color, p.o.Background, strength)
}

// hot returns a color with a share of white, or of black on a light background.
func (p *picture) hot(color string, share float64) string {
	return genutil.Shade(p.strongest, color, share)
}

// isLight reports whether a background is so light that black stands out more than white.
func isLight(background string) bool {
	code, err := geometry.MixColors(background, background, 0)
	if err != nil {
		return false // The canvas is transparent.
	}
	var r, g, b int
	if _, err := fmt.Sscanf(code, "#%02x%02x%02x", &r, &g, &b); err != nil {
		return false
	}
	return 0.21*float64(r)+0.72*float64(g)+0.07*float64(b) > 0.5*255
}

// place converts inches from the middle of the canvas to the units of the free parts of a layer.
func (p *picture) place(at point) point { return mul(at, 1/p.o.Pitch) }

func (p *picture) trace(points []point, k look) hexgrid.FreeTrace {
	trace := hexgrid.FreeTrace{Color: k.color, Dimming: 1 - k.light}
	if k.width > p.o.TraceStrokeWidth {
		trace.WidthScale = k.width / p.o.TraceStrokeWidth
	}
	for _, at := range points {
		trace.Points = append(trace.Points, p.place(at))
	}
	return trace
}

// component returns a filled hexagon. The renderer draws an outline around it, which is a part of
// its size.
func (p *picture) component(at point, size float64, k look) hexgrid.FreeComponent {
	radius := max(size-p.o.ComponentStrokeWidth/2, size/4)
	return hexgrid.FreeComponent{
		Center: p.place(at), Style: hexgrid.ComponentStyleFilled,
		RadiusScale: radius / p.o.Pitch, Color: k.color, Dimming: 1 - k.light,
	}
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
	scene.Screens = p.screens()
	metal := lit(p.metal, p.light.Metal)
	metal.Name, metal.Color = "metal", o.BaseColor
	metal.GlowEnabled, metal.GlowStyle = o.BaseGlow, o.BaseGlowStyle
	metal.GlowBlurRadius, metal.GlowOpacity = o.BaseGlowBlurRadius, o.BaseGlowOpacity
	displays := lit(p.displays, p.light.Displays)
	displays.Name, displays.Color = "displays", o.AccentColor
	displays.GlowEnabled, displays.GlowStyle = o.AccentGlow, o.AccentGlowStyle
	displays.GlowBlurRadius, displays.GlowOpacity = o.AccentGlowBlurRadius, o.AccentGlowOpacity
	scene.Layers = []hexgrid.Layer{metal, displays}
	return scene
}

// lit returns a layer whose parts have the given share of their light.
func lit(layer hexgrid.Layer, light float64) hexgrid.Layer {
	for i := range layer.FreeTraces {
		d := &layer.FreeTraces[i].Dimming
		*d = 1 - light*(1-*d)
	}
	for i := range layer.FreeComponents {
		d := &layer.FreeComponents[i].Dimming
		*d = 1 - light*(1-*d)
	}
	return layer
}
