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
)

// Options contains the settings used to generate a virus image. All
// dimensions are expressed in inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of the network: the devices and the links that
	// the virus has not used.
	BaseColor string
	// AccentColor is the color of the virus. If it is a hex color and Heat is
	// true, the generator also derives a brighter color for recent infections
	// and a darker color for old ones from it.
	AccentColor string
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses BaseColor.
	GridColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the network.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the virus. If Heat is true, recent
	// infections glow more strongly and old infections do not glow.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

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
	// LabelFont is the font family of the labels. The generator asks
	// Fontconfig for the font to measure the labels, and the SVG names the
	// family without embedding the font, so the SVG viewer looks the family
	// up on its own system. The family "monospace" selects a different font
	// on each machine, so name a specific family, such as "DejaVu Sans
	// Mono", to place the labels the same way on every machine. If LabelFont
	// is empty or holds only spaces, the generator uses "monospace".
	LabelFont string
	// LabelFontSize is the size of the label text, in points (1/72 inch).
	LabelFontSize float64

	// Pitch is the center-to-center spacing of neighboring lattice positions.
	// The sizes of the devices scale with the pitch.
	Pitch float64
	// ComponentStrokeWidth is the outline width of the devices.
	ComponentStrokeWidth float64
	// ComponentMiddleHexagonScale and ComponentInnerHexagonScale set the sizes
	// of the inner outlines relative to each device's outer radius.
	ComponentMiddleHexagonScale float64
	ComponentInnerHexagonScale  float64
	// TraceStrokeWidth is the width of each trace.
	TraceStrokeWidth float64
	// TraceSpacing is the perpendicular distance between the centerlines of
	// parallel traces.
	TraceSpacing float64
	// NodeRadius is the radius of the terminal pads at the tips of the
	// packet stubs, which mark the payloads.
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
		BaseColor:                   "#1C71D8",
		AccentColor:                 "#E01B24",
		Background:                  "none",
		BaseGlowBlurRadius:          0.03,
		BaseGlowOpacity:             0.5,
		AccentGlow:                  true,
		AccentGlowBlurRadius:        0.025,
		AccentGlowOpacity:           0.5,
		Subnets:                     12,
		MinDevices:                  30,
		MaxDevices:                  55,
		IoTReduction:                0.7,
		DeviceSpacing:               0.08,
		Steps:                       40,
		Virulence:                   1,
		AgeRings:                    true,
		FlowLines:                   true,
		Packets:                     true,
		Heat:                        true,
		SubnetLabels:                true,
		OriginLabel:                 "ORIGIN",
		LabelFont:                   "monospace",
		LabelFontSize:               5,
		Pitch:                       0.18,
		ComponentStrokeWidth:        0.005,
		ComponentMiddleHexagonScale: 0.60,
		ComponentInnerHexagonScale:  0.34,
		TraceStrokeWidth:            0.004,
		TraceSpacing:                0.014,
		NodeRadius:                  0.018,
		GridStrokeWidth:             0.003,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the image.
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
	o.LabelFont = strings.TrimSpace(o.LabelFont)
	if o.LabelFont == "" {
		o.LabelFont = "monospace"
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
		{"virulence", o.Virulence},
		{"label font size", o.LabelFontSize},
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
	// Every link has at least one trace, and the smallest device must hold it.
	if o.TraceStrokeWidth >= 2*kinds[sensor].scale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a trace of width %g does not fit inside the smallest devices at pitch %g; reduce the trace stroke width or increase the pitch", o.TraceStrokeWidth, o.Pitch)
	}
	return o, nil
}

func validScale(value float64) bool {
	return isFinite(value) && value > 0 && value < 1
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
