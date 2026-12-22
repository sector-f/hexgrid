// Package genopts holds the options that most generators share. A generator's
// Options type embeds the types of this package whose fields it uses, so that
// the fields keep the same names, meanings, and checks in every generator.
//
// Go promotes the fields of an embedded struct, so callers read and assign the
// shared fields directly, as in options.Width = 12. A composite literal must
// name the embedded type, as in Options{Canvas: genopts.Canvas{Width: 12}}.
// encoding/json also flattens the fields of an embedded struct into the
// enclosing JSON object, so the JSON form of a generator's options, which the
// generators store in the metadata of their SVGs, uses the same flat field
// names as before the generators shared these types.
//
// Each type has a Normalize method, which trims the color strings, fills in the
// defaults for empty strings, and checks every field. Each generator chooses
// its own default values in its DefaultOptions function.
package genopts

import (
	"fmt"
	"math"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
)

const sqrt3 = 1.7320508075688772935

// The scale and the line weight of a Canvas have these limits.
const (
	minSizeFactor = 0.1
	maxSizeFactor = 20.0
)

// Canvas describes the size, the hexagon orientation, and the background of the
// SVG canvas. All dimensions are in inches.
type Canvas struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons. If it is empty, Normalize sets it to "pointy".
	Orientation string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent. If it is empty, Normalize sets it to "none".
	Background string
	// TopWidth and BottomWidth are the widths of the top and bottom edges of
	// the outline that the design fills, as geometry.Outline describes. A
	// width of zero means the full canvas width. JSON leaves out a zero width,
	// so the metadata of an SVG without an outline does not change.
	TopWidth    float64 `json:",omitempty"`
	BottomWidth float64 `json:",omitempty"`
	// Scale is how large the parts of the design are. The generator designs
	// for a canvas that is smaller by this factor and enlarges the result, so
	// a larger scale gives fewer and larger parts. The canvas size and the
	// outline widths are final sizes, but every other length in the options is
	// a size before the enlargement. Zero means 1.
	Scale float64 `json:",omitempty"`
	// LineWeight multiplies the widths of the lines and the size of the
	// terminal pads. It does not change the layout. A generator uses a smaller
	// factor if the traces would otherwise merge. Zero means 1. Normalize
	// replaces a Scale or a LineWeight of 1 with zero, and JSON leaves out a
	// zero, so the metadata of an SVG without them does not change.
	LineWeight float64 `json:",omitempty"`
}

// Outline returns the outline that TopWidth and BottomWidth describe.
func (c Canvas) Outline() geometry.Outline {
	return geometry.Outline{TopWidth: c.TopWidth, BottomWidth: c.BottomWidth}
}

// Normalize trims Background, fills in the defaults for an empty Background or
// Orientation, and checks every field, including the outline widths.
func (c Canvas) Normalize() (Canvas, error) {
	c.Background = strings.TrimSpace(c.Background)
	if c.Background == "" {
		c.Background = "none"
	}
	if c.Orientation == "" {
		c.Orientation = "pointy"
	}
	if c.Orientation != "pointy" && c.Orientation != "flat" {
		return c, fmt.Errorf("orientation must be either %q or %q", "pointy", "flat")
	}
	if err := checkPositive("width", c.Width); err != nil {
		return c, err
	}
	if err := checkPositive("height", c.Height); err != nil {
		return c, err
	}
	if err := c.Outline().Validate(c.Width); err != nil {
		return c, err
	}
	for _, item := range []struct {
		name  string
		value *float64
	}{
		{"scale", &c.Scale},
		{"line weight", &c.LineWeight},
	} {
		if *item.value == 0 || *item.value == 1 {
			*item.value = 0
			continue
		}
		if !isFinite(*item.value) || *item.value < minSizeFactor || *item.value > maxSizeFactor {
			return c, fmt.Errorf("%s must be from %g to %g", item.name, minSizeFactor, maxSizeFactor)
		}
	}
	return c, nil
}

// Palette holds the two colors that most generators draw with and the glow
// settings of each color. The base color draws most of the design, and the
// accent color highlights one feature of it. Each generator documents what its
// accent color highlights.
type Palette struct {
	// BaseColor is the color of most of the design. It must not be empty.
	BaseColor string
	// AccentColor is the color of the feature that the generator highlights.
	// It must not be empty.
	AccentColor string

	// BaseGlow adds a neon bloom to the parts that BaseColor draws.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// BaseGlowStyle selects how the base glow looks. It is one of the GlowStyle
	// constants of the hexgrid package, and an empty string means the soft
	// style. JSON leaves out an empty string.
	BaseGlowStyle string `json:",omitempty"`
	// AccentGlow adds a neon bloom to the parts that AccentColor draws.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64
	// AccentGlowStyle selects how the accent glow looks, like BaseGlowStyle.
	AccentGlowStyle string `json:",omitempty"`
}

// Normalize trims the two colors, normalizes the two glow styles with
// NormalizeGlowStyle, and checks every field.
func (p Palette) Normalize() (Palette, error) {
	p.BaseColor = strings.TrimSpace(p.BaseColor)
	p.AccentColor = strings.TrimSpace(p.AccentColor)
	if p.BaseColor == "" {
		return p, fmt.Errorf("base color cannot be empty")
	}
	if p.AccentColor == "" {
		return p, fmt.Errorf("accent color cannot be empty")
	}
	if err := ValidateGlow("base", p.BaseGlow, p.BaseGlowBlurRadius, p.BaseGlowOpacity); err != nil {
		return p, err
	}
	if err := ValidateGlow("accent", p.AccentGlow, p.AccentGlowBlurRadius, p.AccentGlowOpacity); err != nil {
		return p, err
	}
	var err error
	if p.BaseGlowStyle, err = NormalizeGlowStyle("base", p.BaseGlowStyle); err != nil {
		return p, err
	}
	if p.AccentGlowStyle, err = NormalizeGlowStyle("accent", p.AccentGlowStyle); err != nil {
		return p, err
	}
	return p, nil
}

// NormalizeGlowStyle returns an error if style is not a glow style. The error
// starts with the name of the glow. NormalizeGlowStyle replaces the soft style,
// which is the default, with an empty string, which means the same. The JSON
// form of the options leaves out an empty string, so the metadata of an SVG
// with a soft glow is the same as before the styles existed.
func NormalizeGlowStyle(name, style string) (string, error) {
	if err := geometry.ValidateGlowStyle(style); err != nil {
		return style, fmt.Errorf("%s %w", name, err)
	}
	if style == hexgrid.GlowStyleSoft {
		return "", nil
	}
	return style, nil
}

// ValidateGlow checks the settings of one glow. The name identifies the glow in
// the error message, as in "base glow opacity must be between 0 and 1". The blur
// radius and the opacity must be valid even if the glow is disabled, and both
// must be greater than zero if it is enabled.
func ValidateGlow(name string, enabled bool, blurRadius, opacity float64) error {
	if !isFinite(blurRadius) || blurRadius < 0 {
		return fmt.Errorf("%s glow blur radius must be finite and greater than or equal to zero", name)
	}
	if !isFinite(opacity) || opacity < 0 || opacity > 1 {
		return fmt.Errorf("%s glow opacity must be between 0 and 1", name)
	}
	if enabled && (blurRadius == 0 || opacity == 0) {
		return fmt.Errorf("enabled %s glow requires a positive blur radius and opacity", name)
	}
	return nil
}

// These constants are the values of BackgroundGrid.BackgroundTiles.
const (
	// BackgroundTilesNone draws no tiles.
	BackgroundTilesNone = "none"
	// BackgroundTilesMosaic fills every cell of the lattice with a tile whose
	// color is a random shade of TileColor.
	BackgroundTilesMosaic = geometry.TileStyleMosaic
	// The following tiles show the regions of a design, such as the subnets of
	// a network.
	//
	// BackgroundTilesRegions is a mosaic that shows the regions in their own
	// colors.
	BackgroundTilesRegions = geometry.TileStyleRegions
	// BackgroundTilesShield gives each region a glowing border that fades
	// inward.
	BackgroundTilesShield = geometry.TileStyleShield
	// BackgroundTilesHolo gives each region a glowing border and scan lines.
	BackgroundTilesHolo = geometry.TileStyleHolo
)

// These constants are the values that the DefaultOptions functions of the
// generators use for the tiles.
const (
	DefaultTileColor     = "#20202a"
	DefaultTileVariation = 0.45
	DefaultTileScale     = 0.95
	DefaultTileOpacity   = 0.6
)

// DefaultTileOptions returns the tile options that the DefaultOptions functions
// of the generators use, which draw no tiles.
func DefaultTileOptions() TileOptions {
	return TileOptions{
		BackgroundTiles: BackgroundTilesNone,
		TileColor:       DefaultTileColor,
		TileVariation:   DefaultTileVariation,
		TileScale:       DefaultTileScale,
		TileOpacity:     DefaultTileOpacity,
	}
}

// BackgroundGrid controls the faint hexagon grid and the tiles that a generator
// can draw behind its design.
type BackgroundGrid struct {
	// ShowBackgroundGrid draws the background hexagon grid.
	ShowBackgroundGrid bool
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses the generator's base color.
	GridColor string
	// GridStrokeWidth is the outline width of the background hexagons, in
	// inches.
	GridStrokeWidth float64
	// GridScale is the size of the background hexagons as a fraction of a full
	// lattice cell. At 1, neighboring hexagons share their edges. A smaller
	// value leaves a gap between them, and a larger one makes them overlap.
	GridScale float64

	// TileOptions controls the tiles behind the design.
	TileOptions
}

// TileOptions controls the tiles that a generator can draw in the cells behind
// its design.
type TileOptions struct {
	// BackgroundTiles selects the tiles behind the design. It is one of the
	// BackgroundTiles constants. If there are no tiles, Normalize clears all the
	// tile options, and JSON leaves them out, so the metadata of an SVG without
	// tiles does not change.
	BackgroundTiles string `json:",omitempty"`
	// TileColor is the color that the shades of the tiles vary around. It is a
	// hex color or a CSS color name. Only BackgroundTilesMosaic and
	// BackgroundTilesRegions use TileColor, TileVariation, and TileScale.
	TileColor string `json:",omitempty"`
	// TileVariation is how far the lightness of the tiles varies. It is greater
	// than 0 and at most 1. The seed selects the shade of each tile.
	TileVariation float64 `json:",omitempty"`
	// TileScale is the size of the tiles as a fraction of a full lattice cell.
	// At 1, neighboring tiles touch. A smaller value leaves a gap, through which
	// the background shows.
	TileScale float64 `json:",omitempty"`
	// TileOpacity is the opacity of BackgroundTilesShield and
	// BackgroundTilesHolo. It is greater than 0 and at most 1. Other tiles
	// ignore it.
	TileOpacity float64 `json:",omitempty"`
	// TileDamage is how much of BackgroundTilesHolo is broken, from 0 to 1. The
	// seed selects the broken cells. Other tiles ignore it.
	TileDamage float64 `json:",omitempty"`
}

// Tiles returns the tiles for a lattice with the given pitch. The seed of the
// design selects their shades and their damage, and a nil seed counts as zero.
// The result draws nothing if there are no tiles.
func (t TileOptions) Tiles(pitch float64, seed *int64) geometry.Tiles {
	if t.BackgroundTiles == "" || t.BackgroundTiles == BackgroundTilesNone {
		return geometry.Tiles{}
	}
	var s int64
	if seed != nil {
		s = *seed
	}
	return geometry.Tiles{
		Style:     t.BackgroundTiles,
		Color:     t.TileColor,
		Variation: t.TileVariation,
		Radius:    t.TileScale * pitch / sqrt3,
		Opacity:   t.TileOpacity,
		Damage:    t.TileDamage,
		Seed:      uint32(s) ^ uint32(s>>32),
	}
}

// ShowsRegions reports whether the tiles show the regions of a design. A
// generator needs to find the regions only in that case.
func (t TileOptions) ShowsRegions() bool {
	switch t.BackgroundTiles {
	case BackgroundTilesRegions, BackgroundTilesShield, BackgroundTilesHolo:
		return true
	}
	return false
}

// GridRadius returns the circumradius of the background hexagons on a lattice
// with the given pitch, in the units of the pitch.
func (g BackgroundGrid) GridRadius(pitch float64) float64 {
	return g.GridScale * pitch / sqrt3
}

// GridScaleForRadius returns the GridScale that gives the background hexagons
// the given circumradius on a lattice with the given pitch.
func GridScaleForRadius(radius, pitch float64) float64 {
	return radius * sqrt3 / pitch
}

// Normalize trims the grid color, and it checks GridStrokeWidth, GridScale, and
// the tile options.
func (g BackgroundGrid) Normalize() (BackgroundGrid, error) {
	g.GridColor = strings.TrimSpace(g.GridColor)
	if !isFinite(g.GridStrokeWidth) || g.GridStrokeWidth < 0 {
		return g, fmt.Errorf("grid stroke width must be finite and greater than or equal to zero")
	}
	if err := checkPositive("grid scale", g.GridScale); err != nil {
		return g, err
	}
	var err error
	g.TileOptions, err = g.TileOptions.Normalize()
	return g, err
}

// Normalize trims the tile color and checks the options that the tiles use. It
// clears the options that they do not use.
func (t TileOptions) Normalize() (TileOptions, error) {
	if t.BackgroundTiles != BackgroundTilesHolo {
		t.TileDamage = 0
	}
	if t.BackgroundTiles != BackgroundTilesShield && t.BackgroundTiles != BackgroundTilesHolo {
		t.TileOpacity = 0
	}
	switch t.BackgroundTiles {
	case "", BackgroundTilesNone:
		t.BackgroundTiles, t.TileColor, t.TileVariation, t.TileScale = "", "", 0, 0
		return t, nil
	case BackgroundTilesShield, BackgroundTilesHolo:
		t.TileColor, t.TileVariation, t.TileScale = "", 0, 0
		return t, t.Tiles(1, nil).Validate()
	case BackgroundTilesMosaic, BackgroundTilesRegions:
	default:
		return t, fmt.Errorf("unknown background tiles %q", t.BackgroundTiles)
	}
	t.TileColor = strings.TrimSpace(t.TileColor)
	if t.TileColor == "" {
		return t, fmt.Errorf("tile color cannot be empty")
	}
	// JSON leaves out a variation of zero, so zero cannot be a valid value.
	if !isFinite(t.TileVariation) || t.TileVariation <= 0 || t.TileVariation > 1 {
		return t, fmt.Errorf("tile variation must be greater than 0 and at most 1")
	}
	if err := checkPositive("tile scale", t.TileScale); err != nil {
		return t, err
	}
	return t, t.Tiles(1, nil).Validate()
}

// Lattice holds the spacing of the lattice and the sizes of the components,
// traces, and terminal pads that a generator draws on it. All dimensions are in
// inches, and the hexagon scales are unitless.
type Lattice struct {
	// Pitch is the center-to-center spacing of neighboring lattice positions.
	Pitch float64
	// ComponentStrokeWidth is the outline width of the components.
	ComponentStrokeWidth float64
	// ComponentMiddleHexagonScale and ComponentInnerHexagonScale set the sizes
	// of the inner outlines of double and triple components, relative to each
	// component's outer radius. They must satisfy 0 < inner < middle < 1.
	ComponentMiddleHexagonScale float64
	ComponentInnerHexagonScale  float64
	// TraceStrokeWidth is the width of each trace.
	TraceStrokeWidth float64
	// TraceSpacing is the perpendicular distance between the centerlines of
	// the parallel traces in a bundle.
	TraceSpacing float64
	// NodeRadius is the radius of the terminal pads where traces end. A pad is
	// hollow, unless NodeRadius is at most half of TraceStrokeWidth, which leaves
	// no room for a hole.
	NodeRadius float64
	// TerminalStyle selects how the terminal pads look. It is one of the
	// TerminalStyle constants of the hexgrid package. The style does not affect
	// where a generator puts its traces and components.
	TerminalStyle string
}

// Normalize fills in the default for an empty TerminalStyle and checks every
// field. It checks each field on its own and the order of the two hexagon
// scales. A generator checks the combinations that depend on how it uses the
// lattice, such as whether its widest bundle fits inside its components.
func (l Lattice) Normalize() (Lattice, error) {
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"pitch", l.Pitch},
		{"component stroke width", l.ComponentStrokeWidth},
		{"trace stroke width", l.TraceStrokeWidth},
		{"trace spacing", l.TraceSpacing},
		{"node radius", l.NodeRadius},
	} {
		if err := checkPositive(item.name, item.value); err != nil {
			return l, err
		}
	}
	if !isScale(l.ComponentMiddleHexagonScale) || !isScale(l.ComponentInnerHexagonScale) ||
		l.ComponentInnerHexagonScale >= l.ComponentMiddleHexagonScale {
		return l, fmt.Errorf("component inner scales must satisfy 0 < inner < middle < 1")
	}
	var err error
	l.TerminalStyle, err = hexgrid.NormalizeTerminalStyle(l.TerminalStyle)
	return l, err
}

// CheckPads returns an error if the terminal pads are too large for the pitch.
// NodeRadius and TraceStrokeWidth together must be less than a quarter of the
// pitch, which also limits the width of the traces. If the terminal style draws
// no pads, the limit applies to TraceStrokeWidth alone.
func (l Lattice) CheckPads() error {
	if l.TerminalStyle == hexgrid.TerminalStyleNone {
		if l.TraceStrokeWidth >= l.Pitch/4 {
			return fmt.Errorf("trace stroke width must be less than a quarter of the pitch, but %g is not less than %g / 4", l.TraceStrokeWidth, l.Pitch)
		}
		return nil
	}
	if l.NodeRadius+l.TraceStrokeWidth >= l.Pitch/4 {
		return fmt.Errorf("node radius plus trace stroke width must be less than a quarter of the pitch, but %g + %g is not less than %g / 4", l.NodeRadius, l.TraceStrokeWidth, l.Pitch)
	}
	return nil
}

// CheckHollowPads is like CheckPads, but it accepts every pad that is too small
// for a hole, and it accepts every width if the terminal style draws no pads.
// Such a small pad reaches at most half the trace stroke width past each side
// of its line, whichever style draws it, so a generator that limits the width
// of its traces in another way can use CheckHollowPads to allow wider traces.
func (l Lattice) CheckHollowPads() error {
	if l.TerminalStyle == hexgrid.TerminalStyleNone || l.NodeRadius <= l.TraceStrokeWidth/2 {
		return nil
	}
	if err := l.CheckPads(); err != nil {
		return fmt.Errorf("%w; for wide traces, use a node radius of at most half the trace stroke width, or no terminal pads", err)
	}
	return nil
}

// checkPositive returns an error that names the value if the value is not
// finite or not greater than zero.
func checkPositive(name string, value float64) error {
	if !isFinite(value) || value <= 0 {
		return fmt.Errorf("%s must be finite and greater than zero", name)
	}
	return nil
}

// isScale reports whether value is finite and lies strictly between 0 and 1.
func isScale(value float64) bool {
	return isFinite(value) && value > 0 && value < 1
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
