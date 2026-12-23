package landscape

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// contextCheckInterval is the number of cells that the generator renders
// between two checks of the context.
const contextCheckInterval = 64

// Generate builds and renders a landscape, and it returns the SVG.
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
		return "", fmt.Errorf("render landscape: %w", err)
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
	recorded := o
	recorded.Seed = &seed
	metadata, err := genutil.EncodeMetadata(generatorName, AlgorithmVersion, seed, recorded)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	canvas := o.Canvas
	o.Canvas = canvas.Design()

	w, err := newWorld(ctx, o, rand.New(rand.NewSource(seed)))
	if err != nil {
		return hexgrid.Scene{}, err
	}
	dots, err := renderDots(ctx, o, w)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return recorded.FrameOptions.Apply(ctx, canvas.Finish(ctx, scene(o, dots, metadata)), frameDesign(recorded, facts(recorded, dots))), nil
}

// dot is the hexagon that the generator draws for one cell.
type dot struct {
	component hexgrid.GridComponent
	surface   surface
	// hazeLevel is the index of the haze color, from 0 for no haze to
	// HazeLevels-1 for the sky color. It is always 0 for the sky and the sun.
	hazeLevel int
}

// renderDots casts the rays through each cell of the canvas and returns the
// dot of each cell. Each cell casts Samples by Samples rays through evenly
// spaced points of a square as wide as the pitch. The cell shows the surface
// that most of its rays meet, and the dot's size grows with the average
// brightness of all of its rays.
func renderDots(ctx context.Context, o Options, w *world) ([]dot, error) {
	cells := gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch, o.Outline())
	if len(cells) == 0 {
		return nil, errors.New("the canvas is too small to hold a lattice cell at this pitch")
	}
	cam := newCamera(o, w)
	light := newLighting(o, w)
	n := o.Samples
	dots := make([]dot, 0, len(cells))
	for i, cell := range cells {
		if i%contextCheckInterval == 0 {
			if err := genutil.CheckContext(ctx); err != nil {
				return nil, err
			}
		}
		var count [surfaceCount]int
		var haze [surfaceCount]float64
		brightness := 0.0
		for row := range n {
			for column := range n {
				x := cell.Center.X + ((float64(column)+0.5)/float64(n)-0.5)*o.Pitch
				y := cell.Center.Y + ((float64(row)+0.5)/float64(n)-0.5)*o.Pitch
				s := light.trace(cam.position, cam.ray(x, y))
				count[s.surface]++
				haze[s.surface] += s.haze
				brightness += s.brightness
			}
		}
		shown := sky
		for s := range surfaceCount {
			if count[s] > count[shown] {
				shown = s
			}
		}
		brightness = min(brightness/float64(n*n), 1)
		hazeLevel := 0
		if shown == land || shown == water {
			hazeLevel = int(math.Round(haze[shown] / float64(count[shown]) * float64(o.HazeLevels-1)))
		}
		dots = append(dots, dot{
			component: hexgrid.GridComponent{
				Position:    hexgrid.GridPosition{Q: cell.Q, R: cell.R},
				Style:       hexgrid.ComponentStyleFilled,
				RadiusScale: o.HalftoneMinScale + (1-o.HalftoneMinScale)*brightness,
			},
			surface:   shown,
			hazeLevel: hazeLevel,
		})
	}
	return dots, nil
}

// scene returns the scene that draws the dots, with metadata stored in it.
// The sky comes first, then the water and the land, and the sun comes last,
// so that the sun's glow lies over the sky. The land and the water have one
// layer for each haze level that a dot uses, and each layer's color lies the
// given share of the way from the land or water color to the sky color.
func scene(o Options, dots []dot, metadata string) hexgrid.Scene {
	options := hexgrid.DefaultOptions()
	options.Width = o.Width
	options.Height = o.Height
	options.Orientation = o.Orientation
	options.Color = o.LandColor
	options.Background = o.Background
	options.Outline = o.Outline()
	// The generator never draws the background grid.
	options.Grid.Pitch = o.Pitch
	options.Grid.Radius = cellRadius(o)
	options.Grid.StrokeWidth = 0
	options.ComponentRadius = cellRadius(o)
	options.ComponentStrokeWidth = o.ComponentStrokeWidth

	type layerKey struct {
		surface   surface
		hazeLevel int
	}
	components := make(map[layerKey][]hexgrid.GridComponent)
	for _, d := range dots {
		key := layerKey{d.surface, d.hazeLevel}
		components[key] = append(components[key], d.component)
	}

	var layers []hexgrid.Layer
	add := func(name, color string, glow bool, key layerKey) {
		if len(components[key]) == 0 {
			return
		}
		layers = append(layers, hexgrid.Layer{
			Name:           name,
			Color:          color,
			GlowEnabled:    glow,
			GlowBlurRadius: o.GlowBlurRadius,
			GlowOpacity:    o.GlowOpacity,
			Components:     components[key],
		})
	}
	add("sky", o.SkyColor, o.SkyGlow, layerKey{sky, 0})
	for _, surface := range []struct {
		surface surface
		name    string
		color   string
		glow    bool
	}{
		{water, "water", o.WaterColor, o.WaterGlow},
		{land, "land", o.LandColor, o.LandGlow},
	} {
		for level := range o.HazeLevels {
			share := float64(level) / float64(o.HazeLevels-1)
			name := surface.name + "-" + strconv.Itoa(level)
			add(name, mixColors(surface.color, o.SkyColor, share), surface.glow, layerKey{surface.surface, level})
		}
	}
	add("sun", o.SunColor, o.SunGlow, layerKey{sun, 0})
	return hexgrid.Scene{Options: options, Layers: layers, Metadata: metadata}
}

// mixColors returns the color that lies the given share of the way from the
// hex color a to the hex color b, as a #RRGGBB hex color.
func mixColors(a, b string, share float64) string {
	ca, cb := parseHexColor(a), parseHexColor(b)
	var mixed [3]int
	for i := range mixed {
		mixed[i] = int(math.Round(float64(ca[i]) + (float64(cb[i])-float64(ca[i]))*share))
	}
	return fmt.Sprintf("#%02X%02X%02X", mixed[0], mixed[1], mixed[2])
}

// parseHexColor returns the red, green, and blue channels of a #RGB or
// #RRGGBB hex color. normalizeOptions has already checked the form of the
// color.
func parseHexColor(color string) [3]uint8 {
	digits := color[1:]
	if len(digits) == 3 {
		digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
	}
	var channels [3]uint8
	for i := range channels {
		value, _ := strconv.ParseUint(digits[2*i:2*i+2], 16, 8)
		channels[i] = uint8(value)
	}
	return channels
}
