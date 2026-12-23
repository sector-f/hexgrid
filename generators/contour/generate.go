package contour

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/terrain"
)

const (
	// pixelsPerInch is the resolution of the heightmap. It does not depend on
	// the pitch, so the same seed gives the same landscape at every pitch.
	pixelsPerInch = 20
	// shallowFraction is the size of the dots of the shallowest water in the
	// halftone water style, as a fraction of the range from the smallest dot
	// to a full cell. It keeps the shallow water visible.
	shallowFraction = 0.15
	// riverFraction is the size of the dots at the source of a river, as a
	// fraction of the range from the smallest dot to a full cell.
	riverFraction = 0.4
	// riverGrowth is the factor by which the drained area of a river grows
	// from its source to the place where its dots reach full size.
	riverGrowth = 40
)

// Generate builds and renders a map, and it returns the SVG.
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
		return "", fmt.Errorf("render contour map: %w", err)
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

	d, err := buildMap(ctx, o, rand.New(rand.NewSource(seed)))
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, d.scene(metadata)), frameDesign(o, d.facts())), nil
}

// buildMap builds the terrain, finds the water on it, and draws the land and
// the water in the styles that o selects. It draws the rivers and the dots
// first, because the contour lines must pass around the dots, and it draws the
// lines in the water before the contour lines on land.
func buildMap(ctx context.Context, o Options, rng *rand.Rand) (*drawing, error) {
	ground, err := terrain.New(ctx, terrain.Options{
		Width:         o.Width,
		Height:        o.Height,
		Resolution:    pixelsPerInch,
		FeatureSize:   o.FeatureSize,
		Mountains:     o.Mountains,
		Warp:          o.Warp,
		Erosion:       o.Erosion,
		WaterFraction: o.WaterFraction,
	}, rng)
	if err != nil {
		return nil, err
	}
	l := newLandscape(o, ground)
	if len(l.cells) == 0 {
		return nil, errors.New("the canvas is too small to hold a lattice cell at this pitch")
	}
	d := newDrawing(l)
	if o.RiverStyle == RiverTraces {
		d.addRiverTraces()
	} else {
		d.addRivers()
	}
	if o.WaterStyle == WaterHalftone {
		d.addWaterDots()
	}
	if o.LandStyle == LandHalftone || o.LandStyle == LandHillshade {
		d.addLandDots()
	}
	if o.WaterStyle == WaterContours || o.WaterStyle == WaterRings {
		if err := d.addWaterLines(ctx); err != nil {
			return nil, err
		}
	}
	if o.LandStyle == LandContours {
		if err := d.addLandContours(ctx); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// interval returns the height between neighboring contour levels on land. It
// returns 0 if the land is flat.
func (l *landscape) interval() float64 {
	top := l.seaLevel
	for _, p := range l.cells {
		top = max(top, l.height[p])
	}
	return (top - l.seaLevel) / float64(l.o.ContourLevels)
}

// waterStep returns the depth between neighboring depth contours, which is
// also the depth between the steps of the water halftone.
func (l *landscape) waterStep() float64 {
	return l.o.WaterInterval * l.interval()
}

// dot returns a filled hexagon at p whose size is fraction of the way from
// the smallest halftone dot to a full cell, and it blocks the traces from p.
func (d *drawing) dot(p hexgrid.GridPosition, fraction float64) hexgrid.GridComponent {
	fraction = min(max(fraction, 0), 1)
	d.blocked[p] = true
	minScale := d.l.o.HalftoneMinScale
	return hexgrid.GridComponent{
		Position:    p,
		Style:       hexgrid.ComponentStyleFilled,
		RadiusScale: minScale + fraction*(1-minScale),
	}
}

// addRivers draws each cell of a river as an accent dot. A river's dots grow
// with the area that drains through it.
func (d *drawing) addRivers() {
	l := d.l
	for _, p := range l.cells {
		if !l.river(p) {
			continue
		}
		drained := float64(l.flow[p]) * l.cellArea() / l.o.RiverArea
		growth := math.Log(drained) / math.Log(riverGrowth)
		d.waterDots = append(d.waterDots, d.dot(p, riverFraction+(1-riverFraction)*growth))
	}
}

// addWaterDots draws each cell under water as an accent dot whose size grows
// with the depth, in steps of the depth interval, so that the dots form bands
// like depth contours.
func (d *drawing) addWaterDots() {
	l := d.l
	maxDepth := 0.0
	for _, p := range l.cells {
		maxDepth = max(maxDepth, l.depth(p))
	}
	step := l.waterStep()
	for _, p := range l.cells {
		if !l.wet(p) {
			continue
		}
		depth := l.depth(p)
		if step > 0 {
			depth = math.Floor(depth/step) * step
		}
		fraction := 0.0
		if maxDepth > 0 {
			fraction = depth / maxDepth
		}
		d.waterDots = append(d.waterDots, d.dot(p, shallowFraction+(1-shallowFraction)*fraction))
	}
}

// addLandDots draws each cell of dry land that holds no river as a dot of the
// base color. In the halftone style, the dots grow with the height in
// HalftoneLevels steps. In the hillshade style, they grow with the brightness
// of the ground under a light from the northwest.
func (d *drawing) addLandDots() {
	l := d.l
	o := l.o
	top := l.seaLevel + l.interval()*float64(o.ContourLevels)
	for _, p := range l.cells {
		if l.wet(p) || l.river(p) {
			continue
		}
		var fraction float64
		switch o.LandStyle {
		case LandHalftone:
			if top > l.seaLevel {
				levels := float64(o.HalftoneLevels)
				band := min(math.Floor((l.height[p]-l.seaLevel)/(top-l.seaLevel)*levels), levels-1)
				fraction = band / (levels - 1)
			}
		case LandHillshade:
			c := l.center[p]
			fraction = l.terrain.Shade(c[0], c[1], o.HillshadeRelief)
		}
		d.landDots = append(d.landDots, d.dot(p, fraction))
	}
}

// lines returns the number of lines in a contour line of the given level.
func (d *drawing) lines(level int) int {
	o := d.l.o
	if o.IndexEvery > 0 && level%o.IndexEvery == 0 {
		return o.IndexLines
	}
	return o.ContourLines
}

// addWaterLines draws the water as accent lines. The first line runs along
// the shore inside the water. In the contours style, each later line runs
// where the water is one depth interval deeper. In the rings style, each later
// line runs one step inside the line before it.
func (d *drawing) addWaterLines(ctx context.Context) error {
	l := d.l
	start := make(map[hexgrid.GridPosition]bool)
	for _, p := range l.cells {
		if l.wet(p) {
			start[p] = true
		}
	}
	step := l.waterStep()
	inBand := func(p hexgrid.GridPosition, level int) bool {
		if l.o.WaterStyle == WaterRings {
			return l.wet(p)
		}
		return l.wet(p) && l.depth(p) >= float64(level)*step
	}
	paths, err := d.peel(ctx, start, inBand, nil, nil, 0, l.o.WaterLines-1)
	if err != nil {
		return err
	}
	for _, path := range paths {
		d.addLine(&d.waterTraces, path.Path, d.lines(path.level), false)
	}
	return nil
}

// addLandContours draws the land as contour lines. The line of level k runs
// around the land that lies more than k contour intervals above the sea. A
// contour line that reaches a river or a dot of the water halftone ends at it.
// The base layer holds a hidden full-size hexagon at each of those cells, so
// that the renderer stops the line at its outline.
func (d *drawing) addLandContours(ctx context.Context) error {
	l := d.l
	// The cells where a contour line ends are the dots of the accent layer
	// and, when the rivers are drawn as traces rather than dots, every river
	// cell as well.
	anchor := make(map[hexgrid.GridPosition]bool)
	for _, c := range d.waterDots {
		anchor[c.Position] = true
	}
	if l.o.RiverStyle == RiverTraces {
		for _, p := range l.cells {
			if l.river(p) {
				anchor[p] = true
			}
		}
	}
	for _, p := range l.cells {
		if !anchor[p] {
			continue
		}
		d.anchors[p] = true
		d.blocked[p] = true
		d.landDots = append(d.landDots, hexgrid.GridComponent{
			Position:    p,
			Style:       hexgrid.ComponentStyleFilled,
			RadiusScale: 1,
			Hidden:      true,
		})
	}
	start := make(map[hexgrid.GridPosition]bool)
	lakes := make(map[hexgrid.GridPosition]bool)
	rivers := make(map[hexgrid.GridPosition]bool)
	for _, p := range l.cells {
		start[p] = true
		if l.wet(p) {
			lakes[p] = true
			d.blocked[p] = true
		}
		if l.river(p) {
			rivers[p] = true
		}
	}
	interval := l.interval()
	if interval <= 0 {
		return nil
	}
	inBand := func(p hexgrid.GridPosition, level int) bool {
		return l.surfaceHeight(p) > l.seaLevel+float64(level)*interval
	}
	paths, err := d.peel(ctx, start, inBand, lakes, rivers, 1, l.o.ContourLevels-1)
	if err != nil {
		return err
	}
	for _, path := range paths {
		d.addLine(&d.landTraces, path.Path, d.lines(path.level), true)
	}
	return nil
}

// scene returns the scene that draws the map, with metadata stored in it. The
// base layer draws the land, and the accent layer draws the water and the
// rivers. The generator leaves out a layer that draws nothing.
func (d *drawing) scene(metadata string) hexgrid.Scene {
	o := d.l.o
	options := hexgrid.DefaultOptions()
	options.Width = o.Width
	options.Height = o.Height
	options.Orientation = o.Orientation
	options.Color = o.BaseColor
	options.Background = o.Background
	options.Outline = o.Outline()
	// The generator never draws the background grid.
	options.Grid.Pitch = o.Pitch
	options.Grid.Radius = cellRadius(o)
	options.Grid.StrokeWidth = 0
	options.Tiles = o.Tiles(o.Pitch, o.Seed)
	options.ComponentRadius = cellRadius(o)
	options.ComponentStrokeWidth = o.ComponentStrokeWidth
	options.TraceStrokeWidth = o.TraceStrokeWidth
	options.TraceSpacing = o.TraceSpacing

	layers := []hexgrid.Layer{
		{
			Name:           "base",
			Color:          o.BaseColor,
			GlowEnabled:    o.BaseGlow,
			GlowBlurRadius: o.BaseGlowBlurRadius,
			GlowOpacity:    o.BaseGlowOpacity,
			GlowStyle:      o.BaseGlowStyle,
			Components:     d.landDots,
			Traces:         d.landTraces,
		},
		{
			Name:           "accent",
			Color:          o.AccentColor,
			GlowEnabled:    o.AccentGlow,
			GlowBlurRadius: o.AccentGlowBlurRadius,
			GlowOpacity:    o.AccentGlowOpacity,
			GlowStyle:      o.AccentGlowStyle,
			Components:     d.waterDots,
			Traces:         d.waterTraces,
		},
	}
	layers = slices.DeleteFunc(layers, func(layer hexgrid.Layer) bool {
		return len(layer.Components) == 0 && len(layer.Traces) == 0
	})
	scene := hexgrid.Scene{Options: options, Layers: layers, Metadata: metadata}
	if o.ShowsRegions() {
		scene.Regions = d.l.regions()
	}
	return scene
}
