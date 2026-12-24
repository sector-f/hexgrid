// Package city generates an isometric drawing of a city on a hexagonal lattice.
// Traces along the three lattice directions draw the edges of the buildings, and
// components mark their corners and windows. The drawing has no filled walls: a
// building hides what is behind it because the generator leaves those parts out.
package city

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

const (
	// LayoutPage fills the whole canvas with the city.
	LayoutPage = "page"
	// LayoutBlock draws a square piece of the city that stands on a base in the
	// middle of the canvas.
	LayoutBlock = "block"
)

const (
	// maxWeight is the largest weight of a kind of district. The limit keeps the
	// sum of the weights from overflowing.
	maxWeight = 1000
	// maxHeightLimit is the largest height of a building. A column of the model
	// has 128 cells, which also hold the ground and the parts on the roofs.
	maxHeightLimit = 120
)

// Options contains the settings used to generate a city. All dimensions are
// expressed in inches, except that the sizes of the city's parts are numbers of
// lattice steps.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	// The orientation must be "flat", because only then do lattice lines run
	// vertically.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the
	// buildings, and AccentColor draws the highways and the powered parts of the
	// buildings.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Layout is LayoutPage or LayoutBlock.
	Layout string
	// DistrictCount is the approximate number of districts. With LayoutPage, it
	// is the number of districts that the ground on the canvas would hold if no
	// building hid any of it.
	DistrictCount int

	// DowntownWeight, HousingWeight, IndustrialWeight, DataWeight, and ParkWeight
	// are the relative shares of the ground that the kinds of districts cover.
	// Each weight must be from 0 to maxWeight, and at least one must be positive.
	//
	// Downtown has the tallest towers. Housing has rows of similar blocks with
	// regular windows. An industrial district has low halls, chimneys, and tanks
	// that pipes connect. A data district has rows of identical windowless racks.
	// A park has trees and ponds, and no buildings.
	DowntownWeight   int
	HousingWeight    int
	IndustrialWeight int
	DataWeight       int
	ParkWeight       int

	// MinBuildings and MaxBuildings bound the number of lots into which the
	// generator tries to divide each district. A district gets fewer lots if it
	// has no room for more.
	MinBuildings int
	MaxBuildings int
	// MinHeight and MaxHeight bound the heights of the buildings, in lattice
	// steps. Only downtown uses the whole range. A building is lower if it would
	// not fit on the canvas with LayoutBlock, or if its lot is small.
	MinHeight int
	MaxHeight int
	// StreetWidth is the width of the streets inside the districts, in lattice
	// steps (2-8). The highways between the districts are wider.
	StreetWidth int
	// WindowDensity is how many of the windows exist, from 0 to 1.
	WindowDensity float64
	// OutlineLines is the number of parallel traces along the edges where a
	// building stands in front of something else (1-3).
	OutlineLines int
	// HighwayLines is the number of parallel traces in each highway (0-3). With
	// 0, there are no highways.
	HighwayLines int

	// Light sets how bright the parts of the city are in the output of
	// hexgrid.RenderLight. It has no effect on the output of hexgrid.Render. The
	// zero Light means DefaultLight. Normalization replaces DefaultLight with the
	// zero Light, and JSON leaves that out, so the metadata of an SVG with the
	// default light does not change.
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
			Orientation: "flat",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#2BB3C0",
			AccentColor:          "#FF3FB4",
			BaseGlowBlurRadius:   0.02,
			BaseGlowOpacity:      0.4,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.04,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.15,
			ComponentStrokeWidth:        0.008,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.008,
			TraceSpacing:                0.02,
			NodeRadius:                  0.012,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Layout:           LayoutPage,
		DistrictCount:    8,
		DowntownWeight:   3,
		HousingWeight:    3,
		IndustrialWeight: 2,
		DataWeight:       1,
		ParkWeight:       2,
		MinBuildings:     2,
		MaxBuildings:     6,
		MinHeight:        4,
		MaxHeight:        30,
		StreetWidth:      3,
		WindowDensity:    0.6,
		OutlineLines:     2,
		HighwayLines:     3,
		Light:            DefaultLight(),
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the city.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions normalizes the shared options, as the Normalize method of
// each genopts type describes, and it checks the options of this generator.
func normalizeOptions(o Options) (Options, error) {
	if o.Orientation == "" {
		o.Orientation = "flat"
	}
	var err error
	if o.Canvas, err = o.Canvas.Normalize(); err != nil {
		return o, err
	}
	if o.Orientation != "flat" {
		return o, fmt.Errorf("a city needs the flat orientation, because its walls follow vertical lattice lines")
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

	if o.Layout != LayoutPage && o.Layout != LayoutBlock {
		return o, fmt.Errorf("layout must be %q or %q", LayoutPage, LayoutBlock)
	}
	if o.DistrictCount < 1 {
		return o, fmt.Errorf("district count must be at least 1")
	}
	total := 0
	for _, weight := range o.weights() {
		if weight < 0 || weight > maxWeight {
			return o, fmt.Errorf("district weights must be between 0 and %d", maxWeight)
		}
		total += weight
	}
	if total == 0 {
		return o, fmt.Errorf("at least one district weight must be positive")
	}
	if o.MinBuildings < 1 || o.MinBuildings > o.MaxBuildings {
		return o, fmt.Errorf("buildings must satisfy 1 <= minimum <= maximum")
	}
	if o.MinHeight < 2 || o.MinHeight > o.MaxHeight || o.MaxHeight > maxHeightLimit {
		return o, fmt.Errorf("heights must satisfy 2 <= minimum <= maximum <= %d", maxHeightLimit)
	}
	if o.StreetWidth < 2 || o.StreetWidth > 8 {
		return o, fmt.Errorf("street width must be between 2 and 8")
	}
	if math.IsNaN(o.WindowDensity) || o.WindowDensity < 0 || o.WindowDensity > 1 {
		return o, fmt.Errorf("window density must be between 0 and 1")
	}
	if o.OutlineLines < 1 || o.OutlineLines > 3 {
		return o, fmt.Errorf("outline lines must be between 1 and 3")
	}
	if o.HighwayLines < 0 || o.HighwayLines > 3 {
		return o, fmt.Errorf("highway lines must be between 0 and 3")
	}
	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}

	// The widest bundle must fit inside a corner, which is the smallest component
	// that a bundle ends at.
	if halfWidth := o.TraceSpacing + o.TraceStrokeWidth/2; halfWidth >= cornerScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a bundle of 3 traces is too wide for the corners at pitch %g; reduce the trace spacing or increase the pitch", o.Pitch)
	}
	if err := o.CheckPads(); err != nil {
		return o, err
	}
	return o, nil
}

// weights returns the weight of each kind of district, in the order of the kind
// constants.
func (o Options) weights() [kindCount]int {
	return [kindCount]int{
		downtown:   o.DowntownWeight,
		housing:    o.HousingWeight,
		industrial: o.IndustrialWeight,
		data:       o.DataWeight,
		park:       o.ParkWeight,
	}
}
