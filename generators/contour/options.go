// Package contour generates artwork that resembles a topographic map. It
// builds a landscape in memory, floods its lowest part with a sea, finds the
// lakes and rivers on it, and then draws the land and the water on the
// hexagonal lattice in one of several styles.
//
// The land is drawn as contour lines, which are closed traces that follow the
// lattice at evenly spaced heights, or as a halftone of filled hexagons whose
// sizes show the height or the shading of the ground. The water is drawn in
// the accent color as depth contours, as rings that follow the shore, or as a
// halftone whose dots grow with the depth. Rivers are rows of accent-colored
// dots that run downhill into the water.
package contour

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// The land styles.
const (
	// LandContours draws the land as contour lines.
	LandContours = "contours"
	// LandHalftone draws the land as filled hexagons that grow with the
	// height of the ground.
	LandHalftone = "halftone"
	// LandHillshade draws the land as filled hexagons that grow with the
	// light that falls on the ground from the northwest.
	LandHillshade = "hillshade"
)

// The water styles.
const (
	// WaterContours draws the water as depth contours.
	WaterContours = "contours"
	// WaterRings draws the water as rings that follow the shore.
	WaterRings = "rings"
	// WaterHalftone draws the water as filled hexagons that grow with the
	// depth.
	WaterHalftone = "halftone"
)

var (
	landStyles  = []string{LandContours, LandHalftone, LandHillshade}
	waterStyles = []string{WaterContours, WaterRings, WaterHalftone}
)

// Options contains the settings used to generate a map. All lengths are
// expressed in inches and all areas in square inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of the land.
	BaseColor string
	// AccentColor is the color of the water and the rivers.
	AccentColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the land.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1. Glow on
	// filled hexagons is much stronger than glow on lines, so the default is
	// lower than in the generators that draw only lines.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the water and the rivers.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

	// FeatureSize is the size of the largest hills and mountain ranges
	// (0.5-100). A larger feature size makes broader landforms.
	FeatureSize float64
	// Mountains is the weight of the mountain ranges against the rolling
	// hills (0-4). A value of 0 leaves only the hills.
	Mountains float64
	// Warp is how far the generator bends the landforms, as a fraction of
	// FeatureSize (0-2). A value of 0 leaves the hills and ranges as round
	// as the noise that forms them.
	Warp float64
	// Erosion is how deeply the rivers cut their valleys into the land
	// (0-10). A value of 0 turns the erosion off.
	Erosion float64

	// WaterFraction is the fraction of the canvas that lies under the sea
	// (0.01-0.9). The sea always covers at least one cell, so the map always
	// shows water.
	WaterFraction float64
	// MinLakeArea is the area of the smallest lake (0-100). The generator
	// fills in each basin without an outlet that is smaller than this. It also
	// turns each hollow below sea level that is smaller than this into land,
	// unless the hollow is the largest body of sea water.
	MinLakeArea float64
	// RiverArea is the area of land that must drain through a cell for a river
	// to run through it (0-1000). A value of 0 turns the rivers off.
	RiverArea float64

	// LandStyle is "contours", "halftone", or "hillshade", and it selects
	// how the generator draws the land.
	LandStyle string
	// WaterStyle is "contours", "rings", or "halftone", and it selects how
	// the generator draws the water.
	WaterStyle string

	// ContourLevels is the number of contour intervals between the sea and
	// the highest point (2-200). The contour lines on land, the depth
	// contours, and the steps of the water halftone use this interval.
	ContourLevels int
	// IndexEvery makes every nth contour line an index line, which has
	// IndexLines lines instead of ContourLines (0-50). The shore is an index
	// line in the water styles that draw lines. A value of 0 draws no index
	// lines.
	IndexEvery int
	// ContourLines is the number of parallel lines in each contour line
	// (1-4).
	ContourLines int
	// IndexLines is the number of parallel lines in each index line (1-4).
	IndexLines int
	// WaterInterval is the interval of the depth contours and of the steps of
	// the water halftone, as a multiple of the contour interval on land
	// (0.1-10).
	WaterInterval float64
	// WaterLines is the greatest number of depth contours or rings in the
	// water, including the shore (1-100).
	WaterLines int
	// HalftoneLevels is the number of dot sizes on land in the halftone
	// style (2-100).
	HalftoneLevels int
	// HalftoneMinScale is the size of the smallest dots of a halftone, as a
	// fraction of the full cell size (0.1-1).
	HalftoneMinScale float64
	// HillshadeRelief is the factor by which the hillshade style exaggerates
	// the slopes of the ground (1-200). A larger value makes deeper shadows.
	HillshadeRelief float64

	// Pitch is the center-to-center spacing of neighboring lattice positions.
	Pitch float64
	// Grout is the width of the dark gap between the hexagons of two
	// neighboring cells of a halftone. The generator sets the radius of the
	// hexagons so that the gap has this width.
	Grout float64
	// ComponentStrokeWidth is the outline width of the hexagons.
	ComponentStrokeWidth float64
	// TraceStrokeWidth is the width of each line of a contour.
	TraceStrokeWidth float64
	// TraceSpacing is the perpendicular distance between the centerlines of
	// the parallel lines of a contour.
	TraceSpacing float64

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Width:                10,
		Height:               8,
		Orientation:          "pointy",
		BaseColor:            "#F2B035",
		AccentColor:          "#3DF2FF",
		Background:           "none",
		BaseGlowBlurRadius:   0.03,
		BaseGlowOpacity:      0.3,
		AccentGlow:           true,
		AccentGlowBlurRadius: 0.04,
		AccentGlowOpacity:    0.35,
		FeatureSize:          4,
		Mountains:            0.9,
		Warp:                 0.4,
		Erosion:              1,
		WaterFraction:        0.2,
		MinLakeArea:          0.1,
		RiverArea:            1.3,
		LandStyle:            LandHillshade,
		WaterStyle:           WaterHalftone,
		ContourLevels:        36,
		IndexEvery:           5,
		ContourLines:         1,
		IndexLines:           2,
		WaterInterval:        1,
		WaterLines:           8,
		HalftoneLevels:       8,
		HalftoneMinScale:     0.3,
		HillshadeRelief:      20,
		Pitch:                0.1,
		Grout:                0.01,
		ComponentStrokeWidth: 0.005,
		TraceStrokeWidth:     0.006,
		TraceSpacing:         0.016,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to build the map.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions trims the color strings, fills in the defaults for empty
// strings, and checks every value.
func normalizeOptions(o Options) (Options, error) {
	o.BaseColor = strings.TrimSpace(o.BaseColor)
	o.AccentColor = strings.TrimSpace(o.AccentColor)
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
	if !slices.Contains(landStyles, o.LandStyle) {
		return o, fmt.Errorf("land style must be %q, %q, or %q", LandContours, LandHalftone, LandHillshade)
	}
	if !slices.Contains(waterStyles, o.WaterStyle) {
		return o, fmt.Errorf("water style must be %q, %q, or %q", WaterContours, WaterRings, WaterHalftone)
	}

	for _, item := range []struct {
		name  string
		value float64
	}{
		{"width", o.Width},
		{"height", o.Height},
		{"pitch", o.Pitch},
		{"grout", o.Grout},
		{"component stroke width", o.ComponentStrokeWidth},
		{"trace stroke width", o.TraceStrokeWidth},
		{"trace spacing", o.TraceSpacing},
	} {
		if !isFinite(item.value) || item.value <= 0 {
			return o, fmt.Errorf("%s must be finite and greater than zero", item.name)
		}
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

	for _, item := range []struct {
		name      string
		value     float64
		low, high float64
	}{
		{"feature size", o.FeatureSize, 0.5, 100},
		{"mountains", o.Mountains, 0, 4},
		{"warp", o.Warp, 0, 2},
		{"erosion", o.Erosion, 0, 10},
		{"water fraction", o.WaterFraction, 0.01, 0.9},
		{"minimum lake area", o.MinLakeArea, 0, 100},
		{"river area", o.RiverArea, 0, 1000},
		{"water interval", o.WaterInterval, 0.1, 10},
		{"halftone minimum scale", o.HalftoneMinScale, 0.1, 1},
		{"hillshade relief", o.HillshadeRelief, 1, 200},
	} {
		if !isFinite(item.value) || item.value < item.low || item.value > item.high {
			return o, fmt.Errorf("%s must be from %g to %g", item.name, item.low, item.high)
		}
	}
	for _, item := range []struct {
		name      string
		value     int
		low, high int
	}{
		{"contour level count", o.ContourLevels, 2, 200},
		{"index line interval", o.IndexEvery, 0, 50},
		{"contour line count", o.ContourLines, 1, 4},
		{"index line count", o.IndexLines, 1, 4},
		{"water line count", o.WaterLines, 1, 100},
		{"halftone level count", o.HalftoneLevels, 2, 100},
	} {
		if item.value < item.low || item.value > item.high {
			return o, fmt.Errorf("%s must be from %d to %d", item.name, item.low, item.high)
		}
	}

	if cellRadius(o) <= 0 {
		return o, fmt.Errorf("grout and component stroke width must together be less than the pitch")
	}
	// Neighboring contour lines run one pitch apart, and a contour line can
	// end at a river cell, so the lines of a contour must fit inside one cell
	// of full size. The check applies only if the map draws lines, so that
	// the default line counts do not reject options that never draw one.
	drawsLines := o.LandStyle == LandContours || o.WaterStyle == WaterContours || o.WaterStyle == WaterRings
	if drawsLines && bundleHalfWidth(o, widestContour(o)) >= bundleFitScale*cellApothem(o) {
		return o, fmt.Errorf("a contour of %d lines is too wide for the cells at pitch %g; reduce the trace spacing or the line counts, or increase the pitch", widestContour(o), o.Pitch)
	}
	return o, nil
}

// bundleFitScale is the largest fraction of a cell's apothem that half of a
// contour's lines may take up.
const bundleFitScale = 0.8

const sqrt3 = 1.7320508075688772935

// widestContour returns the greatest number of lines in a contour.
func widestContour(o Options) int {
	if o.IndexEvery > 0 {
		return max(o.ContourLines, o.IndexLines)
	}
	return o.ContourLines
}

// cellRadius returns the outer radius of a hexagon of full size. Two
// neighboring hexagons face each other with parallel sides, and the outer
// edges of their outlines are Grout apart.
func cellRadius(o Options) float64 {
	return (o.Pitch - o.Grout - o.ComponentStrokeWidth) / sqrt3
}

// cellApothem returns the distance from the center of a hexagon of full size
// to the middle of one of its sides.
func cellApothem(o Options) float64 {
	return cellRadius(o) * sqrt3 / 2
}

// bundleHalfWidth returns half the width of a contour of the given number of
// lines, measured from its centerline to the outer edge of its outer lines.
func bundleHalfWidth(o Options, lines int) float64 {
	return float64(lines-1)*o.TraceSpacing/2 + o.TraceStrokeWidth/2
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
