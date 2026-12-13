// Package vault generates artwork that resembles a netrunner's map of a data
// vault on a hexagonal lattice. Each vault is a core inside concentric
// hexagonal walls, and a maze fills the bands between the walls. The passages
// of the maze are the open space between the walls, and gates are openings in
// the walls. Optional intrusion routes run from the canvas edge through an
// opening in a vault's outer wall and along the passages to the core. Optional
// trunk lines connect several vaults, and optional pad traces run from the
// outer walls to terminal pads on empty cells.
package vault

import (
	"fmt"
	"math"
	"strings"
)

// Options contains the settings used to generate a vault map. All dimensions
// are expressed in inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of the vault walls, the maze walls, and the trunk
	// lines.
	BaseColor string
	// AccentColor is the color of the intrusion routes.
	AccentColor string
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses BaseColor.
	GridColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the base-color walls, trunk lines, and
	// components.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the intrusion routes.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

	// VaultCount is the number of vaults (1-8). The generator places fewer
	// vaults if the canvas has no room for more.
	VaultCount int
	// Walls is the number of concentric walls around each core (1-8). A vault
	// that is too small for this many walls has fewer.
	Walls int
	// GatesPerWall is the number of gates, which are openings, in each wall
	// (1-4). A wall that is too short for this many gates has fewer.
	GatesPerWall int
	// WallLines is the number of parallel traces in each wall (1-3).
	WallLines int
	// CorridorStep is the side length, in lattice steps, of the triangles that
	// form the cells of the maze (2-4). It sets the width of the passages, and
	// the rings of the walls are also CorridorStep steps apart. The minimum is
	// 2, because the intrusion route needs a lattice position between two
	// walls.
	CorridorStep int
	// Straightness is the probability, from 0 to 1, that the maze continues a
	// passage straight ahead where it can. A higher value gives longer
	// straight passages, and a lower value gives more twisting passages.
	Straightness float64

	// IntrusionRoutes is the number of vaults that get an intrusion route
	// (0-8). Each route is drawn in AccentColor. It starts at an access port
	// on the canvas edge, enters a vault through an opening in its outer
	// wall, and follows the passages of the maze to the vault's core. The
	// generator picks the vaults at random. If IntrusionRoutes is at least
	// the number of vaults, every vault gets a route. A vault gets no route
	// if no path from its openings reaches the canvas edge.
	IntrusionRoutes int
	// TrunksPerVault is the best-effort number of trunk lines that end at
	// each vault (0-6). Trunk lines run between sockets in the outer walls of
	// two vaults. If TrunksPerVault is greater than zero, the generator first
	// connects all the vaults, even if that gives a vault more trunk lines
	// than TrunksPerVault. It then adds trunk lines between nearby vaults
	// until each vault has TrunksPerVault of them or no more fit. Two vaults
	// can have several trunk lines between them. TrunksPerVault has no effect
	// if the map has only one vault.
	TrunksPerVault int
	// TrunkLines is the number of parallel traces in each trunk line (1-3).
	TrunkLines int
	// PadTracesPerVault is the best-effort number of pad traces that leave
	// each vault (0-24). A pad trace starts at a socket in a vault's outer
	// wall, runs a short way across the empty cells outside the vault, and
	// ends at a terminal pad.
	PadTracesPerVault int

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
	// parallel traces in a wall or a trunk line.
	TraceSpacing float64
	// NodeRadius is the radius of the hollow terminal pads at the free ends of
	// the maze walls and the pad traces.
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
		BaseColor:                   "#3DDC97",
		AccentColor:                 "#FF2E63",
		Background:                  "none",
		BaseGlowBlurRadius:          0.03,
		BaseGlowOpacity:             0.55,
		AccentGlowBlurRadius:        0.05,
		AccentGlowOpacity:           0.7,
		VaultCount:                  1,
		Walls:                       4,
		GatesPerWall:                2,
		WallLines:                   3,
		CorridorStep:                2,
		Straightness:                0.6,
		IntrusionRoutes:             1,
		TrunksPerVault:              2,
		TrunkLines:                  2,
		PadTracesPerVault:           6,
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

	for _, item := range []struct {
		name      string
		value     int
		low, high int
	}{
		{"vault count", o.VaultCount, 1, 8},
		{"wall count", o.Walls, 1, 8},
		{"gate count", o.GatesPerWall, 1, 4},
		{"wall line count", o.WallLines, 1, 3},
		{"corridor step", o.CorridorStep, 2, 4},
		{"intrusion route count", o.IntrusionRoutes, 0, 8},
		{"trunks per vault", o.TrunksPerVault, 0, 6},
		{"trunk line count", o.TrunkLines, 1, 3},
		{"pad traces per vault", o.PadTracesPerVault, 0, 24},
	} {
		if item.value < item.low || item.value > item.high {
			return o, fmt.Errorf("%s must be from %d to %d", item.name, item.low, item.high)
		}
	}

	if !isFinite(o.Straightness) || o.Straightness < 0 || o.Straightness > 1 {
		return o, fmt.Errorf("straightness must be between 0 and 1")
	}

	// The walls and the trunk lines end at the gates and the towers, so their
	// bundles must fit inside those components. The towers are the smaller of
	// the two.
	widest := max(o.WallLines, o.TrunkLines)
	bundleWidth := float64(widest-1)*o.TraceSpacing + o.TraceStrokeWidth
	if bundleWidth/2 >= towerRadiusScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a bundle of %d traces is too wide for the towers at pitch %g; reduce the trace spacing or the line counts, or increase the pitch", widest, o.Pitch)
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
