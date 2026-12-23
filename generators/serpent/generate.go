package serpent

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

// Generate constructs and renders a dragon, and it returns the SVG.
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
		return "", fmt.Errorf("render serpent: %w", err)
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

	d, err := buildSerpent(ctx, o, canvas.LineWeight)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, d.scene(metadata)), frameDesign(o, d.facts())), nil
}

// The stages of the generator draw their random numbers from different sources,
// so that an option that changes one stage does not change the others.
const (
	stageChoices = iota + 1
	stagePath
	stageHead
	stageSkin
	stageClouds
)

func stageRand(seed int64, stage int) *rand.Rand {
	return rand.New(rand.NewSource(genutil.AttemptSeed(seed, stage)))
}

// design is a finished dragon with its clouds.
type design struct {
	*body
	o              Options
	pose, headKind string
	// pearl is the middle of the pearl. It has a meaning only if hasPearl is true.
	pearl    pos
	hasPearl bool
	head     *head
	clouds   [][]pos
}

// buildSerpent looks for a path and draws the dragon and the clouds. The weight is the
// line weight that the finished picture gets.
func buildSerpent(ctx context.Context, o Options, weight float64) (*design, error) {
	if err := genutil.CheckContext(ctx); err != nil {
		return nil, err
	}
	// Every choice uses its random number, even if an option replaces the result, so
	// that the option changes nothing else.
	rng := stageRand(*o.Seed, stageChoices)
	choose := func(option string, values []string) string {
		if value := values[rng.Intn(len(values))]; option == Auto {
			return value
		}
		return option
	}
	kind := choose(o.Head, headKinds)
	skinKind := choose(o.Skin, skins)
	cloudStyle := choose(o.CloudStyle, cloudStyles)
	room := designs[kind].room
	if o.Pearl {
		room.front = max(room.front, designs[kind].pearl+pearlRadius+1)
		room.down = min(room.down, -4-pearlRadius-1)
	}

	var p *path
	err := errTooSmall
	for _, pose := range o.poses(rng) {
		p, err = findPath(ctx, o, pose, room, stageRand(*o.Seed, stagePath))
		if err == nil {
			o.Pose = pose
			break
		}
		if !errors.Is(err, errTooSmall) {
			return nil, err
		}
	}
	if err != nil {
		return nil, err
	}

	b := newBody(newDrawing(o, p.shift, weight), p, o.plane())
	h := newHead(kind, b, stageRand(*o.Seed, stageHead))
	b.drawOutline()
	b.drawEdges()
	b.drawSkin(skinStyles[skinKind], stageRand(*o.Seed, stageSkin))
	h.drawHead()
	d := &design{body: b, o: o, pose: o.Pose, headKind: kind, head: h}
	if o.Pearl {
		d.pearl, d.hasPearl = h.at(h.design.pearl, -4), h.drawPearl()
	}
	viper := kind == HeadViper
	if !viper {
		// The legs leave space for the tuft of the tail.
		tuft := toward(b.corner(0), b.dirs[0]+3, 9)
		b.drawLegs(o.Legs, func(p pos) bool {
			return len(b.cellsAt[p]) == 0 && !b.mask[p] && !b.used[p] && o.inside(p.Add(b.shift), 1.5*o.Pitch) &&
				p.DistanceTo(tuft) > 11 && !(d.hasPearl && p.DistanceTo(d.pearl) < pearlRadius+3)
		})
	}
	b.drawTail(viper)

	busy := make(map[pos]bool, 4*len(b.used))
	for p := range b.used {
		busy[p] = true
	}
	for p, cells := range b.cellsAt {
		for _, c := range cells {
			if w := b.width(c.along); c.row >= -w && c.row <= w {
				busy[p] = true
			}
		}
	}
	for _, p := range h.inner {
		busy[p] = true
	}
	grow(busy, 3)
	if d.hasPearl {
		for _, p := range disc(d.pearl, pearlRadius+3) {
			busy[p] = true
		}
	}
	x0, y0 := o.center(pos{})
	middle := o.plane().nearest(vector{(o.Width/2 - x0) / o.Pitch, (o.Height/2 - y0) / o.Pitch}).Sub(b.shift)
	s := &sky{drawing: b.drawing, rng: stageRand(*o.Seed, stageClouds), busy: busy, drawn: map[pos]bool{}, covered: map[pos]bool{}}
	if err := s.drawClouds(ctx, o, cloudStyle, middle); err != nil {
		return nil, err
	}
	d.clouds = s.clouds
	return d, genutil.CheckContext(ctx)
}

// poses returns the poses to try, in order. With Auto, the shape of the canvas decides
// which pose is likely, and the others follow in case the first has no room.
func (o Options) poses(rng *rand.Rand) []string {
	pick := rng.Float64()
	if o.Pose != Auto {
		return []string{o.Pose}
	}
	first := PoseCoiled
	long := max(o.Width, o.Height) / min(o.Width, o.Height)
	switch {
	case long >= 1.35 && pick < 0.35 && o.Width > o.Height, long >= 2 && pick < 0.35:
		first = PoseWave
	case long >= 1.35 && pick < 0.65 && o.Width > o.Height, long >= 2 && pick < 0.65:
		first = PoseBends
	case long >= 1.35 && o.Width > o.Height, long >= 2, pick < 0.2:
		first = PoseLoop
	}
	return []string{first, PoseBends, PoseWave, PoseCoiled}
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
		switch i {
		case skyLayer:
			layer.Name, layer.Color = "sky", mix(o.BaseColor, o.backdrop(), 0.62)
		case windLayer:
			layer.Name, layer.Color = "wind", mix(o.AccentColor, o.backdrop(), 0.55)
		case dimLayer:
			layer.Name, layer.Color = "dim", mix(o.BaseColor, o.backdrop(), 0.5)
		case baseLayer:
			layer.Name, layer.Color = "base", o.BaseColor
			layer.GlowEnabled, layer.GlowStyle = o.BaseGlow, o.BaseGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.BaseGlowBlurRadius, o.BaseGlowOpacity
		case brightLayer:
			layer.Name, layer.Color = "bright", mix(o.BaseColor, o.contrast(), 0.72)
		case accentLayer:
			layer.Name, layer.Color = "accent", o.AccentColor
			layer.GlowEnabled, layer.GlowStyle = o.AccentGlow, o.AccentGlowStyle
			layer.GlowBlurRadius, layer.GlowOpacity = o.AccentGlowBlurRadius, o.AccentGlowOpacity
		}
		scene.Layers = append(scene.Layers, layer)
	}
	return scene
}

// backdrop returns the color toward which the darker parts move. A transparent
// background counts as nearly black.
func (o Options) backdrop() string {
	if o.Background == "none" || o.Background == "transparent" {
		return "#0b0b16"
	}
	return o.Background
}

// contrast returns white for a dark background and black for a light one.
func (o Options) contrast() string {
	if lightness(o.backdrop()) > 0.5 {
		return "#000000"
	}
	return "#ffffff"
}

// mix returns the color that is a share of the way from a to b. It returns a if one of
// the colors has an unknown form.
func mix(a, b string, share float64) string {
	mixed, err := geometry.MixColors(a, b, share)
	if err != nil {
		return a
	}
	return mixed
}

// lightness returns the lightness of a color, from 0 to 1. A color of an unknown form
// counts as dark.
func lightness(color string) float64 {
	hex, err := geometry.MixColors(color, color, 0)
	if err != nil {
		return 0
	}
	var r, g, b int
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
		return 0
	}
	return (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 255
}
