// Package drainage generates artwork that resembles the channel network of a
// drainage basin on a hexagonal lattice. The generator builds a random terrain,
// lets every part of the canvas drain downhill to a few outlets on the canvas
// edge, and draws the channels that collect the most flow. Each channel's
// number of parallel traces follows its Strahler stream order, so small
// tributaries merge into thicker trunks.
package drainage

import (
	"fmt"
	"math"
	"strings"
)

// The values that Options.OutletEdge accepts.
const (
	OutletEdgeAny    = "any"
	OutletEdgeTop    = "top"
	OutletEdgeBottom = "bottom"
	OutletEdgeLeft   = "left"
	OutletEdgeRight  = "right"
)

// Options contains the settings used to generate a drainage network. All
// dimensions are expressed in inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of most channels and of their components.
	BaseColor string
	// AccentColor is the color of the channels with the highest stream orders.
	AccentColor string
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses BaseColor.
	GridColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the base-color channels and components.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the accent channels.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

	// OutletCount is the number of outlets on the canvas edge (1-12). Every
	// part of the canvas drains to one of them.
	OutletCount int
	// OutletEdge selects the canvas edge that holds the outlets. It is "any",
	// "top", "bottom", "left", or "right".
	OutletEdge string
	// ChannelStep is the number of lattice steps between two places where a
	// channel can turn or branch (1-4).
	ChannelStep int
	// ChannelThreshold is the number of drainage cells that must drain through
	// a cell before the generator draws a channel there (1-1000). A drainage
	// cell is a lattice position whose coordinates are multiples of
	// ChannelStep. A smaller threshold draws more and shorter tributaries.
	ChannelThreshold int
	// Roughness is the weight of the random part of the terrain, from 0 to 1.
	// The rest of the terrain slopes smoothly down to the outlets. Rough
	// terrain makes the channels wind more.
	Roughness float64
	// MaxLines is the number of parallel traces in the channels of the
	// highest stream order (1-3). Each lower order has one trace fewer, down
	// to one trace.
	MaxLines int
	// AccentRivers is the number of basins whose main stem uses AccentColor
	// (0-12). The generator picks the basins that drain the most cells. The
	// main stem of a basin starts at its outlet and follows the tributary that
	// carries the most flow at each confluence, until it reaches a source.
	AccentRivers int

	// Pitch is the center-to-center spacing of neighboring lattice positions.
	// The sizes of the components scale with the pitch.
	Pitch float64
	// ComponentStrokeWidth is the outline width of the components.
	ComponentStrokeWidth float64
	// ComponentMiddleHexagonScale and ComponentInnerHexagonScale set the sizes
	// of the inner outlines relative to each component's outer radius.
	ComponentMiddleHexagonScale float64
	ComponentInnerHexagonScale  float64
	// TraceStrokeWidth is the width of each trace.
	TraceStrokeWidth float64
	// TraceSpacing is the perpendicular distance between the centerlines of
	// parallel traces in a channel.
	TraceSpacing float64
	// NodeRadius is the radius of the hollow terminal pads at the channel
	// sources.
	NodeRadius float64

	// ShowBackgroundGrid draws the background hexagon grid.
	ShowBackgroundGrid bool
	// GridStrokeWidth is the outline width of the background hexagons.
	GridStrokeWidth float64

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Width:                       10,
		Height:                      8,
		Orientation:                 "pointy",
		BaseColor:                   "#4C9BE8",
		AccentColor:                 "#E8E04C",
		Background:                  "none",
		BaseGlowBlurRadius:          0.03,
		BaseGlowOpacity:             0.55,
		AccentGlowBlurRadius:        0.05,
		AccentGlowOpacity:           0.6,
		OutletCount:                 3,
		OutletEdge:                  OutletEdgeAny,
		ChannelStep:                 2,
		ChannelThreshold:            4,
		Roughness:                   0.5,
		MaxLines:                    3,
		AccentRivers:                3,
		Pitch:                       0.16,
		ComponentStrokeWidth:        0.007,
		ComponentMiddleHexagonScale: 0.60,
		ComponentInnerHexagonScale:  0.34,
		TraceStrokeWidth:            0.006,
		TraceSpacing:                0.02,
		NodeRadius:                  0.009,
		GridStrokeWidth:             0.003,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the network.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions trims the color strings, fills in the defaults for empty
// strings, and checks every value.
func normalizeOptions(o Options) (Options, error) {
	o.BaseColor = strings.TrimSpace(o.BaseColor)
	o.AccentColor = strings.TrimSpace(o.AccentColor)
	o.GridColor = strings.TrimSpace(o.GridColor)
	o.Background = strings.TrimSpace(o.Background)
	if o.BaseColor == "" {
		return o, fmt.Errorf("base color cannot be empty")
	}
	if o.AccentColor == "" {
		return o, fmt.Errorf("accent color cannot be empty")
	}
	if o.Background == "" {
		o.Background = "none"
	}
	if o.Orientation == "" {
		o.Orientation = "pointy"
	}
	if o.Orientation != "pointy" && o.Orientation != "flat" {
		return o, fmt.Errorf("orientation must be either %q or %q", "pointy", "flat")
	}
	if o.OutletEdge == "" {
		o.OutletEdge = OutletEdgeAny
	}
	switch o.OutletEdge {
	case OutletEdgeAny, OutletEdgeTop, OutletEdgeBottom, OutletEdgeLeft, OutletEdgeRight:
	default:
		return o, fmt.Errorf("outlet edge must be %q, %q, %q, %q, or %q",
			OutletEdgeAny, OutletEdgeTop, OutletEdgeBottom, OutletEdgeLeft, OutletEdgeRight)
	}

	for _, item := range []struct {
		name  string
		value float64
	}{
		{"width", o.Width},
		{"height", o.Height},
		{"pitch", o.Pitch},
		{"component stroke width", o.ComponentStrokeWidth},
		{"trace stroke width", o.TraceStrokeWidth},
		{"trace spacing", o.TraceSpacing},
		{"node radius", o.NodeRadius},
	} {
		if !isFinite(item.value) || item.value <= 0 {
			return o, fmt.Errorf("%s must be finite and greater than zero", item.name)
		}
	}
	if !isFinite(o.GridStrokeWidth) || o.GridStrokeWidth < 0 {
		return o, fmt.Errorf("grid stroke width must be finite and greater than or equal to zero")
	}
	for _, glow := range []struct {
		name    string
		enabled bool
		radius  float64
		opacity float64
	}{
		{"base", o.BaseGlow, o.BaseGlowBlurRadius, o.BaseGlowOpacity},
		{"accent", o.AccentGlow, o.AccentGlowBlurRadius, o.AccentGlowOpacity},
	} {
		if !isFinite(glow.radius) || glow.radius < 0 {
			return o, fmt.Errorf("%s glow blur radius must be finite and greater than or equal to zero", glow.name)
		}
		if !isFinite(glow.opacity) || glow.opacity < 0 || glow.opacity > 1 {
			return o, fmt.Errorf("%s glow opacity must be between 0 and 1", glow.name)
		}
		if glow.enabled && (glow.radius == 0 || glow.opacity == 0) {
			return o, fmt.Errorf("enabled %s glow requires a positive blur radius and opacity", glow.name)
		}
	}
	if !validScale(o.ComponentMiddleHexagonScale) || !validScale(o.ComponentInnerHexagonScale) ||
		o.ComponentInnerHexagonScale >= o.ComponentMiddleHexagonScale {
		return o, fmt.Errorf("component inner scales must satisfy 0 < inner < middle < 1")
	}

	if o.OutletCount < 1 || o.OutletCount > 12 {
		return o, fmt.Errorf("outlet count must be from 1 to 12")
	}
	if o.ChannelStep < 1 || o.ChannelStep > 4 {
		return o, fmt.Errorf("channel step must be from 1 to 4")
	}
	if o.ChannelThreshold < 1 || o.ChannelThreshold > 1000 {
		return o, fmt.Errorf("channel threshold must be from 1 to 1000")
	}
	if !isFinite(o.Roughness) || o.Roughness < 0 || o.Roughness > 1 {
		return o, fmt.Errorf("roughness must be between 0 and 1")
	}
	if o.MaxLines < 1 || o.MaxLines > 3 {
		return o, fmt.Errorf("maximum line count must be from 1 to 3")
	}
	if o.AccentRivers < 0 || o.AccentRivers > 12 {
		return o, fmt.Errorf("accent river count must be from 0 to 12")
	}

	// The widest bundle must fit inside the components at the confluences, and
	// it must leave a visible gap to a channel on the nearest parallel lattice
	// line, which is ChannelStep lines away.
	bundleWidth := float64(o.MaxLines-1)*o.TraceSpacing + o.TraceStrokeWidth
	if bundleWidth/2 >= confluenceRadiusScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a bundle of %d traces is too wide for the components at pitch %g; reduce the trace spacing or the maximum line count, or increase the pitch", o.MaxLines, o.Pitch)
	}
	if o.NodeRadius+o.TraceStrokeWidth >= o.Pitch/4 {
		return o, fmt.Errorf("node radius must be less than a quarter of the pitch")
	}
	return o, nil
}

func validScale(value float64) bool {
	return isFinite(value) && value > 0 && value < 1
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
