// Package pulse generates artwork in which hexagonal wavefronts from several
// emitters interfere. Each emitter sends out concentric hexagonal rings. Where
// two rings meet in phase, the generator places a junction component and
// merges the rings into one bundle wherever they run along the same cells.
// Where two rings meet out of phase, the generator breaks the weaker ring and
// leaves terminal pads at the gap.
package pulse

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// Options contains the settings used to generate a pulse image. All dimensions
// are expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the
	// base emitters and their rings, and AccentColor draws the accent emitter
	// and its rings.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Emitters is the number of base emitters (0-12). The generator also
	// places one accent emitter. It places fewer base emitters if the canvas
	// has no room for more.
	Emitters int
	// RingSpacing is the number of lattice steps (2-6) between neighboring
	// rings of one emitter.
	RingSpacing int
	// MinRings and MaxRings bound the number of rings (1-40) of each base
	// emitter. Each base emitter has a random number of rings in that range.
	MinRings int
	MaxRings int
	// AccentRings is the number of rings (1-40) of the accent emitter.
	AccentRings int
	// BaseLines and AccentLines are the numbers of parallel traces (1-3) in
	// each ring of a base emitter and in each ring of the accent emitter.
	BaseLines   int
	AccentLines int
	// GapMargin is the number of cells (0-3) that a broken ring also gives up
	// on each side of the cells where it meets a stronger ring out of phase.
	GapMargin int
	// Align places every emitter at a position whose axial coordinates are
	// both multiples of RingSpacing. The sides of all the rings then lie on
	// shared lattice lines, so rings of different emitters run together over
	// long stretches instead of only crossing at single cells.
	Align bool

	// JunctionScale is the radius of the filled junction components, as a
	// fraction of the pitch. A smaller junction holds fewer parallel traces,
	// so more of the weaker in-phase rings break where several rings meet.
	// Junctions larger than about 0.58 overlap the junctions in neighboring
	// cells.
	JunctionScale float64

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
			BaseColor:            "#2B7A8C",
			AccentColor:          "#FF4D6D",
			BaseGlowBlurRadius:   0.03,
			BaseGlowOpacity:      0.55,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlow:           true,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.12,
			ComponentStrokeWidth:        0.006,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.005,
			TraceSpacing:                0.016,
			NodeRadius:                  0.011,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Emitters:      4,
		RingSpacing:   3,
		MinRings:      5,
		MaxRings:      10,
		AccentRings:   12,
		BaseLines:     1,
		AccentLines:   2,
		GapMargin:     1,
		JunctionScale: 0.3,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the image.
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

	for _, item := range []struct {
		name     string
		value    int
		min, max int
	}{
		{"base emitter count", o.Emitters, 0, 12},
		{"ring spacing", o.RingSpacing, 2, 6},
		{"accent ring count", o.AccentRings, 1, 40},
		{"base line count", o.BaseLines, 1, 3},
		{"accent line count", o.AccentLines, 1, 3},
		{"gap margin", o.GapMargin, 0, 3},
	} {
		if item.value < item.min || item.value > item.max {
			return o, fmt.Errorf("%s must be between %d and %d", item.name, item.min, item.max)
		}
	}
	if o.MinRings < 1 || o.MaxRings > 40 || o.MinRings > o.MaxRings {
		return o, fmt.Errorf("ring counts must satisfy 1 <= minimum <= maximum <= 40")
	}

	if !isFinite(o.JunctionScale) || o.JunctionScale <= 0 {
		return o, fmt.Errorf("junction scale must be finite and greater than zero")
	}

	// Where two rings run along the same cells, their traces form one bundle,
	// and that bundle must fit inside the junction components at its ends.
	// The generator breaks a third ring that does not fit.
	if junctionLines(o) < 2*max(o.BaseLines, o.AccentLines) {
		return o, fmt.Errorf("two rings of %d traces are too wide for the junction components at pitch %g and junction scale %g; reduce the trace spacing or the line counts, or increase the junction scale or the pitch", max(o.BaseLines, o.AccentLines), o.Pitch, o.JunctionScale)
	}
	if err := o.CheckPads(); err != nil {
		return o, err
	}
	return o, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
