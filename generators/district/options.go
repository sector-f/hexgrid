// Package district generates a city-map-like illustration on a hexagonal lattice.
// The generator divides the canvas into districts, draws the borders between
// districts as bundles of parallel traces, and fills each district with
// components ("buildings") and traces ("streets") in one of several styles.
package district

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// maxStyleWeight is the largest weight of a district style. The limit keeps
// the sum of the weights from overflowing.
const maxStyleWeight = 1000

// Options contains the settings used to generate a district map. All dimensions
// are expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the
	// buildings and streets inside the districts, and AccentColor draws the
	// district borders and the junctions on those borders.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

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

	// Light sets how bright the parts of the city are in the output of
	// hexgrid.RenderLight. It has no effect on the output of hexgrid.Render. The
	// zero Light means DefaultLight. Normalization replaces DefaultLight with the
	// zero Light, and JSON leaves that out.
	Light Light `json:",omitzero"`

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Canvas: genopts.Canvas{
			Width:       10,
			Height:      8,
			Orientation: "pointy",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#396CF8",
			AccentColor:          "#E0399A",
			BaseGlowBlurRadius:   0.03,
			BaseGlowOpacity:      0.55,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.22,
			ComponentStrokeWidth:        0.008,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.007,
			TraceSpacing:                0.026,
			NodeRadius:                  0.012,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		DistrictCount:    9,
		BorderLines:      2,
		BorderStep:       3,
		GridWeight:       4,
		HubWeight:        2,
		IndustrialWeight: 2,
		ParkWeight:       1,
		BuildingDensity:  0.55,
		MinStreetSpacing: 2,
		MaxStreetSpacing: 4,
		Light:            DefaultLight(),
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the map.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions normalizes the shared options, as the Normalize method of
// each genopts type describes, and it checks the options of this generator.
func normalizeOptions(o Options) (Options, error) {
	var err error
	if o.Canvas, err = o.Canvas.Normalize(); err != nil {
		return o, err
	}
	if o.Palette, err = o.Palette.Normalize(); err != nil {
		return o, err
	}
	if o.Lattice, err = o.Lattice.Normalize(); err != nil {
		return o, err
	}
	if o.BackgroundGrid, err = o.BackgroundGrid.Normalize(); err != nil {
		return o, err
	}
	if o.FrameOptions, err = o.FrameOptions.Normalize(); err != nil {
		return o, err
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

	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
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
	if err := o.CheckPads(); err != nil {
		return o, err
	}
	return o, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
