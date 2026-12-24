// Package console generates the control console of an imaginary machine on a
// hexagonal lattice. Panels of different sizes hold instruments, such as meters,
// scopes, and radar displays, and ribbons of traces wire the panels to patch
// bays. Everything consists of components and traces.
package console

import (
	"fmt"
	"math"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// These constants are the values of Options.Arrangement.
const (
	// ArrangementAuto lets the seed choose one of the other arrangements.
	ArrangementAuto = "auto"
	// ArrangementMosaic divides the canvas into panels of many sizes.
	ArrangementMosaic = "mosaic"
	// ArrangementHero draws one huge display with small panels beside it.
	ArrangementHero = "hero"
	// ArrangementCore draws a hexagonal display in the middle and fits the other
	// panels around it.
	ArrangementCore = "core"
	// ArrangementCockpit makes the left half a mirror image of the right half.
	ArrangementCockpit = "cockpit"
	// ArrangementRack stacks rows of panels, and all panels of a row hold the
	// same kind of instrument.
	ArrangementRack = "rack"
)

// These constants are the values of Options.Wiring.
const (
	// WiringPatchBays wires the panels only to patch bays, whose cords join them.
	WiringPatchBays = "patch-bays"
	// WiringAll wires every panel to each of its neighbors.
	WiringAll = "all"
	// WiringNone draws no ribbons.
	WiringNone = "none"
)

// These constants are the values of Options.MainDisplay.
const (
	// MainDisplayAuto lets the seed choose one of the other displays.
	MainDisplayAuto = "auto"
	// MainDisplayRadar shows rings with a sweeping beam.
	MainDisplayRadar = "radar"
	// MainDisplayDiagram shows a network of components, part of which has failed.
	MainDisplayDiagram = "diagram"
	// MainDisplayScopes shows several line graphs.
	MainDisplayScopes = "scopes"
)

const (
	// maxWeight is the largest weight of a kind of instrument. The limit keeps
	// the arithmetic with the weights from overflowing.
	maxWeight = 1000
	// maxPanelCount is the largest number of panels to ask for.
	maxPanelCount = 1000
)

// Options contains the settings used to generate a console. All dimensions are
// expressed in inches, unless a field says otherwise.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	// The orientation must be "pointy", because only then do lattice lines run
	// horizontally, as the tops and bottoms of the panels do.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws most
	// panels, and AccentColor draws the panels on alert. Each panel also uses the
	// other color for a few parts.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch. A console has no terminal pads,
	// so NodeRadius and TerminalStyle have no effect.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Arrangement is one of the Arrangement constants. If the canvas has no room
	// for it, the generator uses ArrangementMosaic.
	Arrangement string
	// PanelCount is the approximate number of panels. Small canvases have room
	// for fewer.
	PanelCount int
	// Gap is the distance between neighboring panels, in lattice rows (2-10). The
	// ribbons run through the gaps, and they lose traces if the gaps are narrow.
	Gap int
	// Wiring is one of the Wiring constants. It does not change the arrangement,
	// the colors, or the contents of the panels, except that the patch bays take
	// the place of other instruments.
	Wiring string
	// RibbonLines is the number of traces in each ribbon (1-6). A ribbon has
	// fewer if there is no room for all of them.
	RibbonLines int
	// MainDisplay is one of the MainDisplay constants. It selects what the largest
	// panel shows. ArrangementRack has no main display.
	MainDisplay string

	// MinAccentShare and MaxAccentShare bound the share of the powered area whose
	// panels use AccentColor, from 0 to 1. The seed chooses a share in this range,
	// and the generator gets as close to it as the sizes of the panels allow.
	MinAccentShare float64
	MaxAccentShare float64
	// MinUnpoweredShare and MaxUnpoweredShare bound the share of the panels that
	// have no power, from 0 to 1. The seed chooses a share in this range, and
	// about half of the seeds choose the minimum. These panels have a dim color,
	// no glow, no labels, and no ribbons.
	MinUnpoweredShare float64
	MaxUnpoweredShare float64

	// The following weights set how often each kind of instrument appears,
	// relative to the others. Each weight must be from 0 to 1000, and at least one
	// must be positive. A panel that has no room for any of the chosen kinds shows
	// something small instead. The weights do not affect the main display.
	//
	// ButtonWeight is for large hexagonal buttons, KeypadWeight for grids of keys,
	// LampWeight for rows of lamps, MeterWeight for level meters, BarWeight for
	// horizontal bars, SliderWeight for sliders, ScopeWeight for line graphs,
	// RadarWeight for radar displays, DiagramWeight for networks of components,
	// LogWeight for lines of text, and VentWeight for ventilation slots.
	ButtonWeight  int
	KeypadWeight  int
	LampWeight    int
	MeterWeight   int
	BarWeight     int
	SliderWeight  int
	ScopeWeight   int
	RadarWeight   int
	DiagramWeight int
	LogWeight     int
	VentWeight    int
	// PatchWeight is for patch panels with loose cords. WiringPatchBays ignores
	// it, because it places its own patch bays.
	PatchWeight int

	// Labels gives most of the larger panels a name, such as COOLANT. Each label is best
	// effort: the generator leaves out any label that does not fit.
	Labels bool
	// LabelFont is the font family of the labels. If it is empty, the generator
	// uses "monospace".
	LabelFont string
	// LabelFontSize is the size of the label text, in points (1/72 inch).
	LabelFontSize float64

	// Light sets how bright the parts of the console are in the output of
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
			Orientation: "pointy",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#E8961E",
			AccentColor:          "#FF3B30",
			BaseGlowBlurRadius:   0.02,
			BaseGlowOpacity:      0.4,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.02,
			AccentGlowOpacity:    0.5,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.1,
			ComponentStrokeWidth:        0.012,
			ComponentMiddleHexagonScale: 0.66,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.012,
			TraceSpacing:                0.026,
			NodeRadius:                  0.012,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Arrangement:       ArrangementAuto,
		PanelCount:        22,
		Gap:               4,
		Wiring:            WiringPatchBays,
		RibbonLines:       3,
		MainDisplay:       MainDisplayAuto,
		MinAccentShare:    0.15,
		MaxAccentShare:    0.6,
		MinUnpoweredShare: 0,
		MaxUnpoweredShare: 0.45,
		ButtonWeight:      2,
		KeypadWeight:      3,
		LampWeight:        2,
		MeterWeight:       3,
		BarWeight:         2,
		SliderWeight:      2,
		ScopeWeight:       3,
		RadarWeight:       1,
		DiagramWeight:     2,
		LogWeight:         2,
		VentWeight:        1,
		PatchWeight:       2,
		Labels:            true,
		LabelFont:         "monospace",
		LabelFontSize:     7,
		Light:             DefaultLight(),
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the console.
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
	if o.Orientation != "pointy" {
		return o, fmt.Errorf("a console needs the pointy orientation, because its panels have horizontal edges")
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

	switch o.Arrangement {
	case ArrangementAuto, ArrangementMosaic, ArrangementHero, ArrangementCore, ArrangementCockpit, ArrangementRack:
	default:
		return o, fmt.Errorf("arrangement must be %q, %q, %q, %q, %q, or %q", ArrangementAuto, ArrangementMosaic, ArrangementHero, ArrangementCore, ArrangementCockpit, ArrangementRack)
	}
	switch o.Wiring {
	case WiringPatchBays, WiringAll, WiringNone:
	default:
		return o, fmt.Errorf("wiring must be %q, %q, or %q", WiringPatchBays, WiringAll, WiringNone)
	}
	switch o.MainDisplay {
	case MainDisplayAuto, MainDisplayRadar, MainDisplayDiagram, MainDisplayScopes:
	default:
		return o, fmt.Errorf("main display must be %q, %q, %q, or %q", MainDisplayAuto, MainDisplayRadar, MainDisplayDiagram, MainDisplayScopes)
	}
	for _, item := range []struct {
		name            string
		value, min, max int
	}{
		{"panel count", o.PanelCount, 1, maxPanelCount},
		{"gap", o.Gap, 2, 10},
		{"ribbon lines", o.RibbonLines, 1, 6},
	} {
		if item.value < item.min || item.value > item.max {
			return o, fmt.Errorf("%s must be between %d and %d", item.name, item.min, item.max)
		}
	}
	for _, item := range []struct {
		name     string
		min, max float64
	}{
		{"accent shares", o.MinAccentShare, o.MaxAccentShare},
		{"unpowered shares", o.MinUnpoweredShare, o.MaxUnpoweredShare},
	} {
		// The negated comparison also rejects NaN.
		if !(0 <= item.min && item.min <= item.max && item.max <= 1) {
			return o, fmt.Errorf("%s must satisfy 0 <= minimum <= maximum <= 1", item.name)
		}
	}
	total := 0
	for _, weight := range o.weights() {
		if weight < 0 || weight > maxWeight {
			return o, fmt.Errorf("instrument weights must be between 0 and %d", maxWeight)
		}
		total += weight
	}
	if total == 0 {
		return o, fmt.Errorf("at least one instrument weight must be positive")
	}
	o.LabelFont = strings.TrimSpace(o.LabelFont)
	if o.LabelFont == "" {
		o.LabelFont = "monospace"
	}
	if math.IsNaN(o.LabelFontSize) || math.IsInf(o.LabelFontSize, 0) || o.LabelFontSize <= 0 {
		return o, fmt.Errorf("label font size must be finite and greater than zero")
	}

	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}

	// The widest bundle must fit inside the smallest component that it ends at.
	if halfWidth := o.TraceSpacing + o.TraceStrokeWidth/2; halfWidth >= bundleEnd*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a bundle of 3 traces is too wide for its components at pitch %g; reduce the trace spacing or increase the pitch", o.Pitch)
	}
	return o, nil
}

// weights returns the weight of each kind of instrument.
func (o Options) weights() [kindCount]int {
	return [kindCount]int{
		buttons: o.ButtonWeight,
		keypad:  o.KeypadWeight,
		lamps:   o.LampWeight,
		meter:   o.MeterWeight,
		bars:    o.BarWeight,
		sliders: o.SliderWeight,
		scope:   o.ScopeWeight,
		radar:   o.RadarWeight,
		diagram: o.DiagramWeight,
		textLog: o.LogWeight,
		vent:    o.VentWeight,
		patch:   o.PatchWeight,
	}
}
