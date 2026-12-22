// Package virus generates artwork that shows a computer virus spreading
// through a simulated network. The generator divides the canvas into subnets,
// fills each subnet with a hierarchy of devices, and links the subnets to a
// core router with a backbone. It then infects one workstation and simulates
// the spread of the virus for a number of steps. The image shows how long ago
// each device was infected, which links carried the virus, and the payloads
// that are still on their way.
package virus

import (
	"fmt"
	"math"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// Options contains the settings used to generate a virus image. All
// dimensions are expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the
	// network: the devices and the links that the virus has not used.
	// AccentColor draws the virus. If AccentColor is a hex color and Heat is
	// true, the generator also derives a brighter color for recent infections
	// and a darker color for old ones from it.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the devices and traces. The
	// sizes of the devices scale with the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid

	// Subnets is the number of subnets that the generator tries to place. It
	// places fewer if the canvas has no room for more.
	Subnets int
	// GrowFromCenter grows the subnets outward from the core, one after
	// another, instead of spreading them over the whole canvas. Each subnet
	// then claims as much room as its devices need at DeviceSpacing, so fewer
	// subnets or fewer devices leave empty space around the network.
	GrowFromCenter bool
	// MinDevices and MaxDevices bound the number of devices in each subnet,
	// including its firewall and its distribution switch. Each subnet holds a
	// random number of devices in that range, or fewer if its devices do not
	// fit into its room at DeviceSpacing.
	MinDevices int
	MaxDevices int
	// IoTReduction is the fraction, from 0 to 1, of the printers, cameras,
	// and sensors that the generator replaces with workstations, servers, and
	// other devices. These devices are the small filled hexagons. Zero keeps
	// them, and 1 removes them.
	IoTReduction float64
	// DeviceSpacing is the smallest extra clearance between the outlines of
	// any two devices. Zero packs the devices as tightly as their sizes
	// allow. If GrowFromCenter is true, a larger spacing makes each subnet
	// larger, and its devices move farther apart. Otherwise, the canvas fixes
	// the room of each subnet: the devices of a subnet spread out to fill
	// their room, and a spacing that is too large for the room leaves fewer
	// devices. The generator rounds the clearance up to whole lattice steps.
	DeviceSpacing float64

	// Steps is the number of simulation steps since the virus infected its
	// first device. A larger number shows the same outbreak later on.
	Steps int
	// Virulence scales the chance that an infected device infects a neighbor
	// in each step. The generator caps that chance at 1.
	Virulence float64

	// AgeRings draws larger overlays with more rings inside the devices that
	// the virus infected earlier. If it is false, every infected device gets
	// the same overlay.
	AgeRings bool
	// FlowLines draws each link that carried the virus with one to three
	// parallel traces, depending on how many devices the virus infected
	// through it. If it is false, each such link keeps its own number of
	// traces.
	FlowLines bool
	// Packets draws a short stub beside each link that is carrying the virus
	// toward a clean device. The terminal pad at the tip of the stub marks the
	// payload, and the length of the stub shows how far the payload has
	// traveled.
	Packets bool
	// Heat draws recent infections in a brighter color with a stronger glow,
	// and old infections in a darker color without glow, so that the front of
	// the outbreak stands out.
	Heat bool

	// SubnetLabels labels the core with 10.0.0.0/8, each router with the
	// address range that it holds, and each firewall with its subnet's own
	// /24. The ranges follow the backbone: a router that links directly to
	// the core holds the /16 of its branch, such as 10.5.0.0/16, and every
	// other router holds a range inside the range of the router in front of
	// it, such as 10.5.4.0/22. Each label is best effort: the generator
	// leaves out any label that does not fit.
	SubnetLabels bool
	// OriginLabel is the text of the label beside patient zero, the device
	// where the outbreak started. If OriginLabel is empty or holds only
	// spaces, the generator does not label patient zero. The label is best
	// effort, but the generator places it before the subnet labels and the
	// host labels, so it wins where they compete for the same space.
	OriginLabel string
	// HostLabels labels the switches and the databases with host names that
	// follow their subnet's own /24, such as SW-5.4, SW-5.4.1, or DB-5.4.1 in
	// 10.5.4.0/24. Each label is best effort.
	HostLabels bool
	// LabelFont is the font family of the labels. If it is empty, the
	// generator uses "monospace".
	LabelFont string
	// LabelFontSize is the size of the label text, in points (1/72 inch).
	LabelFontSize float64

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
			BaseColor:            "#1C71D8",
			AccentColor:          "#E01B24",
			BaseGlowBlurRadius:   0.03,
			BaseGlowOpacity:      0.5,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlow:           true,
			AccentGlowBlurRadius: 0.025,
			AccentGlowOpacity:    0.5,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.18,
			ComponentStrokeWidth:        0.005,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.004,
			TraceSpacing:                0.014,
			NodeRadius:                  0.018,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			BackgroundTiles: genopts.BackgroundTilesNone,
			TileColor:       genopts.DefaultTileColor,
			TileVariation:   genopts.DefaultTileVariation,
			TileScale:       genopts.DefaultTileScale,
			TileOpacity:     genopts.DefaultTileOpacity,
		},
		Subnets:       12,
		MinDevices:    30,
		MaxDevices:    55,
		IoTReduction:  0.7,
		DeviceSpacing: 0.08,
		Steps:         40,
		Virulence:     1,
		AgeRings:      true,
		FlowLines:     true,
		Packets:       true,
		Heat:          true,
		SubnetLabels:  true,
		OriginLabel:   "ORIGIN",
		LabelFont:     "monospace",
		LabelFontSize: 5,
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
	if o.BackgroundGrid, err = o.BackgroundGrid.NormalizeWithRegions(); err != nil {
		return o, err
	}

	o.LabelFont = strings.TrimSpace(o.LabelFont)
	if o.LabelFont == "" {
		o.LabelFont = "monospace"
	}

	for _, item := range []struct {
		name  string
		value float64
	}{
		{"virulence", o.Virulence},
		{"label font size", o.LabelFontSize},
	} {
		if !isFinite(item.value) || item.value <= 0 {
			return o, fmt.Errorf("%s must be finite and greater than zero", item.name)
		}
	}
	if !isFinite(o.DeviceSpacing) || o.DeviceSpacing < 0 {
		return o, fmt.Errorf("device spacing must be finite and greater than or equal to zero")
	}
	if !isFinite(o.IoTReduction) || o.IoTReduction < 0 || o.IoTReduction > 1 {
		return o, fmt.Errorf("IoT reduction must be between 0 and 1")
	}
	if o.Subnets < 1 {
		return o, fmt.Errorf("subnet count must be at least 1")
	}
	if o.MinDevices < 2 || o.MaxDevices < o.MinDevices {
		return o, fmt.Errorf("devices per subnet must satisfy 2 <= minimum <= maximum, because every subnet has a firewall and a distribution switch")
	}
	if o.Steps < 0 {
		return o, fmt.Errorf("step count must be greater than or equal to zero")
	}
	// Every link has at least one trace, and the smallest device must hold it.
	if o.TraceStrokeWidth >= 2*kinds[sensor].scale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a trace of width %g does not fit inside the smallest devices at pitch %g; reduce the trace stroke width or increase the pitch", o.TraceStrokeWidth, o.Pitch)
	}
	return o, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
