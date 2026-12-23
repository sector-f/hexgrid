// Package sigil generates symmetric, emblem-like artwork on a hexagonal
// lattice. The generator places hexagonal components of several sizes around a
// central component and connects them with trace bundles. Every component and
// every trace is repeated by the rotations and mirror images of a symmetry
// group, so the design reads as a seal or a sigil that suits a patch.
package sigil

import (
	"fmt"
	"math"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// Options contains the settings used to generate a sigil. All dimensions are
// expressed in inches, except the component radii, which are multiples of the
// pitch.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws most
	// traces and components, and AccentColor draws the accented traces and the
	// center.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// component radii are multiples of the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// BreachColor is the color of the breach routes and of the components on
	// them, including the central component if a breach reaches it.
	BreachColor string

	// BreachGlow adds a neon bloom to the breach routes.
	BreachGlow bool
	// BreachGlowBlurRadius is the Gaussian blur standard deviation of the
	// breach glow, in inches.
	BreachGlowBlurRadius float64
	// BreachGlowOpacity is the opacity of the breach glow, from 0 to 1.
	BreachGlowOpacity float64
	// BreachGlowStyle selects how the breach glow looks, like the BaseGlowStyle
	// field of genopts.Palette.
	BreachGlowStyle string `json:",omitempty"`

	// Symmetry selects the symmetry of the design: SymmetryD6, SymmetryD3,
	// SymmetryD2, or SymmetryMirror.
	Symmetry string
	// ComponentGroups is the number of groups of symmetric components around
	// the center (1-40). The symmetry repeats each group up to 12 times. The
	// generator places fewer groups if it runs out of room.
	ComponentGroups int
	// CenterRadius is the radius of the central component, as a multiple of
	// the pitch (0-6). Zero omits the central component.
	CenterRadius float64
	// MinComponentRadius and MaxComponentRadius bound the radii of the other
	// components, as multiples of the pitch (0.3-4). The generator places the
	// largest components first.
	MinComponentRadius float64
	MaxComponentRadius float64
	// ExtraConnections is the number of additional groups of traces that
	// form loops after every component is connected (0-20).
	ExtraConnections int
	// MinLines and MaxLines bound the number of parallel traces in each
	// connection (1-3).
	MinLines int
	MaxLines int
	// RayProbability is the probability, from 0 to 1, that a group of
	// components sends a group of short traces outward that end at terminal
	// pads.
	RayProbability float64
	// AccentProbability is the probability, from 0 to 1, that a group of
	// traces between components uses AccentColor. The rays always use
	// BaseColor.
	AccentProbability float64
	// AccentCenter draws the central component in AccentColor.
	AccentCenter bool
	// Corruption is the probability, from 0 to 1, that each component other
	// than the central one is removed, and that each trace between two
	// components is cut. Corruption breaks the symmetry of the design.
	Corruption float64
	// Breaches is the number of breach routes (0-8). A breach has no
	// symmetry: it starts at a port on the rim of the sigil, finds its own way
	// to a component, and follows undamaged traces to the central component,
	// in BreachColor. No two breaches share a trace. A sigil without a
	// central component has no breaches.
	Breaches int
	// ComponentBranchGroups and PadBranchGroups are the best-effort numbers of
	// groups of branches (0-20). A branch leaves a component beside an
	// existing trace, shares its bundle, and turns away from it to end at
	// another component or at a terminal pad. The symmetry repeats each branch
	// like any other trace.
	ComponentBranchGroups int `json:",omitempty"`
	PadBranchGroups       int `json:",omitempty"`
	// Overgrowth is the probability, from 0 to 1, that each trace grows one
	// branch without symmetry after the corruption and the breaches. A branch
	// from a breach route has the breach color.
	Overgrowth float64 `json:",omitempty"`

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Canvas: genopts.Canvas{
			Width:       10,
			Height:      10,
			Orientation: "pointy",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#F2C14E",
			AccentColor:          "#B15EFF",
			BaseGlowBlurRadius:   0.03,
			BaseGlowOpacity:      0.55,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.7,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.18,
			ComponentStrokeWidth:        0.008,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.007,
			TraceSpacing:                0.022,
			NodeRadius:                  0.011,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		BreachColor:          "#FF2E63",
		BreachGlowBlurRadius: 0.05,
		BreachGlowOpacity:    0.7,
		BreachGlowStyle:      hexgrid.GlowStyleSoft,
		Symmetry:             SymmetryD6,
		ComponentGroups:      8,
		CenterRadius:         2.2,
		MinComponentRadius:   0.4,
		MaxComponentRadius:   1.6,
		ExtraConnections:     2,
		MinLines:             1,
		MaxLines:             3,
		RayProbability:       0.4,
		AccentProbability:    0.25,
		AccentCenter:         true,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the sigil.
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

	o.BreachColor = strings.TrimSpace(o.BreachColor)
	if o.BreachColor == "" {
		return o, fmt.Errorf("breach color cannot be empty")
	}
	if o.Symmetry == "" {
		o.Symmetry = SymmetryD6
	}
	switch o.Symmetry {
	case SymmetryD6, SymmetryD3, SymmetryD2, SymmetryMirror:
	default:
		return o, fmt.Errorf("symmetry must be %q, %q, %q, or %q", SymmetryD6, SymmetryD3, SymmetryD2, SymmetryMirror)
	}

	if err := genopts.ValidateGlow("breach", o.BreachGlow, o.BreachGlowBlurRadius, o.BreachGlowOpacity); err != nil {
		return o, err
	}
	breachGlowStyle, err := genopts.NormalizeGlowStyle("breach", o.BreachGlowStyle)
	if err != nil {
		return o, err
	}
	o.BreachGlowStyle = breachGlowStyle

	if o.ComponentGroups < 1 || o.ComponentGroups > 40 {
		return o, fmt.Errorf("component group count must be from 1 to 40")
	}
	if o.Breaches < 0 || o.Breaches > 8 {
		return o, fmt.Errorf("breach count must be from 0 to 8")
	}
	if o.ComponentBranchGroups < 0 || o.ComponentBranchGroups > 20 || o.PadBranchGroups < 0 || o.PadBranchGroups > 20 {
		return o, fmt.Errorf("branch group counts must be from 0 to 20")
	}
	if o.ExtraConnections < 0 || o.ExtraConnections > 20 {
		return o, fmt.Errorf("extra connection count must be from 0 to 20")
	}
	if !isFinite(o.CenterRadius) || o.CenterRadius < 0 || o.CenterRadius > 6 {
		return o, fmt.Errorf("center radius must be from 0 to 6")
	}
	if !isFinite(o.MinComponentRadius) || !isFinite(o.MaxComponentRadius) ||
		o.MinComponentRadius < 0.3 || o.MaxComponentRadius > 4 || o.MinComponentRadius > o.MaxComponentRadius {
		return o, fmt.Errorf("component radii must satisfy 0.3 <= minimum <= maximum <= 4")
	}
	if o.MinLines < 1 || o.MaxLines > 3 || o.MinLines > o.MaxLines {
		return o, fmt.Errorf("line counts must satisfy 1 <= minimum <= maximum <= 3")
	}
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"ray probability", o.RayProbability},
		{"accent probability", o.AccentProbability},
		{"corruption", o.Corruption},
		{"overgrowth", o.Overgrowth},
	} {
		if !isFinite(item.value) || item.value < 0 || item.value > 1 {
			return o, fmt.Errorf("%s must be between 0 and 1", item.name)
		}
	}

	// Two connections can run along neighboring parallel lattice lines. The
	// widest bundle must be at most half as wide as the distance between those
	// lines, so that a visible gap separates them. It must also fit inside the
	// smallest component.
	bundleWidth := float64(o.MaxLines-1)*o.TraceSpacing + o.TraceStrokeWidth
	lineDistance := o.Pitch * sqrt3 / 2
	if bundleWidth > lineDistance/2 {
		return o, fmt.Errorf("a bundle of %d traces is too wide for pitch %g; reduce the trace spacing or the maximum line count, or increase the pitch", o.MaxLines, o.Pitch)
	}
	if bundleWidth/2 >= o.MinComponentRadius*lineDistance {
		return o, fmt.Errorf("a bundle of %d traces is too wide for the smallest components at pitch %g", o.MaxLines, o.Pitch)
	}
	if err := o.CheckHollowPads(); err != nil {
		return o, err
	}
	return o, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
