// Package district generates a city-map-like illustration on a hexagonal lattice.
// The generator divides the canvas into districts, draws the borders between
// districts as bundles of parallel traces, and fills each district with
// components ("buildings") and traces ("streets") in one of several styles.
package district

import (
	"fmt"
	"math"
	"strings"
)

// maxStyleWeight is the largest weight of a district style. The limit keeps
// the sum of the weights from overflowing.
const maxStyleWeight = 1000

// Options contains the settings used to generate a district map. All dimensions
// are expressed in inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of the buildings and streets inside the districts.
	BaseColor string
	// AccentColor is the color of the district borders and of the junctions on
	// those borders.
	AccentColor string
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses BaseColor.
	GridColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the buildings and streets.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the district borders and junctions.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

	// DistrictCount is the number of districts.
	DistrictCount int
	// BorderLines is the number of parallel traces in each district border
	// (1-3).
	BorderLines int
	// BorderStep is the shortest distance, in lattice steps, between two
	// turns of a district border (1-4). Larger values give coarser borders.
	BorderStep int

	// GridWeight, HubWeight, IndustrialWeight, and ParkWeight are the relative
	// probabilities of the four district styles. Each weight must be from 0 to
	// maxStyleWeight, and at least one weight must be positive.
	//
	// A grid district has a regular street grid with buildings in its blocks.
	// A hub district has a large landmark with avenues that radiate from it.
	// An industrial district has a few large buildings that routed bundles of
	// traces connect. A park district has scattered small buildings and a few
	// short trails.
	GridWeight       int
	HubWeight        int
	IndustrialWeight int
	ParkWeight       int

	// BuildingDensity is the probability, from 0 to 1, that a free lattice
	// position in a grid district holds a building. The other district styles
	// scale this value down.
	BuildingDensity float64
	// MinStreetSpacing and MaxStreetSpacing bound the number of lattice steps
	// between neighboring parallel streets in a grid district (2-8).
	MinStreetSpacing int
	MaxStreetSpacing int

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
	// parallel traces in a bundle.
	TraceSpacing float64
	// NodeRadius is the radius of the hollow terminal pads at dead ends.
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
		BaseColor:                   "#396CF8",
		AccentColor:                 "#E0399A",
		Background:                  "none",
		BaseGlowBlurRadius:          0.03,
		BaseGlowOpacity:             0.55,
		AccentGlowBlurRadius:        0.05,
		AccentGlowOpacity:           0.6,
		DistrictCount:               9,
		BorderLines:                 2,
		BorderStep:                  3,
		GridWeight:                  4,
		HubWeight:                   2,
		IndustrialWeight:            2,
		ParkWeight:                  1,
		BuildingDensity:             0.55,
		MinStreetSpacing:            2,
		MaxStreetSpacing:            4,
		Pitch:                       0.22,
		ComponentStrokeWidth:        0.008,
		ComponentMiddleHexagonScale: 0.60,
		ComponentInnerHexagonScale:  0.34,
		TraceStrokeWidth:            0.007,
		TraceSpacing:                0.026,
		NodeRadius:                  0.012,
		GridStrokeWidth:             0.003,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the map.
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

	if o.DistrictCount < 1 {
		return o, fmt.Errorf("district count must be at least 1")
	}
	if o.BorderLines < 1 || o.BorderLines > 3 {
		return o, fmt.Errorf("border lines must be between 1 and 3")
	}
	if o.BorderStep < 1 || o.BorderStep > 4 {
		return o, fmt.Errorf("border step must be between 1 and 4")
	}
	weights := []int{o.GridWeight, o.HubWeight, o.IndustrialWeight, o.ParkWeight}
	totalWeight := 0
	for _, weight := range weights {
		if weight < 0 || weight > maxStyleWeight {
			return o, fmt.Errorf("district style weights must be between 0 and %d", maxStyleWeight)
		}
		totalWeight += weight
	}
	if totalWeight == 0 {
		return o, fmt.Errorf("at least one district style weight must be positive")
	}
	if !isFinite(o.BuildingDensity) || o.BuildingDensity < 0 || o.BuildingDensity > 1 {
		return o, fmt.Errorf("building density must be between 0 and 1")
	}
	if o.MinStreetSpacing < 2 || o.MaxStreetSpacing > 8 || o.MinStreetSpacing > o.MaxStreetSpacing {
		return o, fmt.Errorf("street spacing must satisfy 2 <= minimum <= maximum <= 8")
	}

	// The borders are the widest bundles, and they must fit inside the
	// junctions on the borders.
	borderHalfWidth := float64(o.BorderLines-1)*o.TraceSpacing/2 + o.TraceStrokeWidth/2
	if borderHalfWidth >= junctionRadiusScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a border of %d traces is too wide for the junctions at pitch %g; reduce the trace spacing or increase the pitch", o.BorderLines, o.Pitch)
	}
	// The widest street bundle has three traces, and it must fit inside the
	// smallest component that a street can end at.
	streetHalfWidth := o.TraceSpacing + o.TraceStrokeWidth/2
	if streetHalfWidth >= nodeRadiusScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a bundle of 3 traces is too wide for the street nodes at pitch %g; reduce the trace spacing or increase the pitch", o.Pitch)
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
