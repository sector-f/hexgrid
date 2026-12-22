// Package vault generates artwork that resembles a netrunner's map of a data
// vault on a hexagonal lattice. Each vault is a core inside concentric
// hexagonal walls, and a maze fills the bands between the walls. The passages
// of the maze are the open space between the walls, and gates are openings in
// the walls. Optional intrusion routes run from the canvas edge through an
// opening in a vault's outer wall and along the passages to the core. Optional
// trunk lines connect several vaults.
package vault

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// Options contains the settings used to generate a vault map. All dimensions
// are expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the
	// vault walls, the maze walls, and the trunk lines, and AccentColor draws
	// the intrusion routes.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid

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
			BaseColor:            "#3DDC97",
			AccentColor:          "#FF2E63",
			BaseGlowBlurRadius:   0.03,
			BaseGlowOpacity:      0.55,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.7,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.16,
			ComponentStrokeWidth:        0.007,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.006,
			TraceSpacing:                0.02,
			NodeRadius:                  0.009,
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
		VaultCount:      1,
		Walls:           4,
		GatesPerWall:    2,
		WallLines:       3,
		CorridorStep:    2,
		Straightness:    0.6,
		IntrusionRoutes: 1,
		TrunksPerVault:  2,
		TrunkLines:      2,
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
	if o.BackgroundGrid, err = o.BackgroundGrid.NormalizeWithRegions(); err != nil {
		return o, err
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
	} {
		if item.value < item.low || item.value > item.high {
			return o, fmt.Errorf("%s must be from %d to %d", item.name, item.low, item.high)
		}
	}

	if !isFinite(o.Straightness) || o.Straightness < 0 || o.Straightness > 1 {
		return o, fmt.Errorf("straightness must be between 0 and 1")
	}

	// The walls and the trunk lines end at the sockets and the posts, so their
	// bundles must fit inside those components. The posts are the smaller of
	// the two.
	widest := max(o.WallLines, o.TrunkLines)
	bundleWidth := float64(widest-1)*o.TraceSpacing + o.TraceStrokeWidth
	if bundleWidth/2 >= postRadiusScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a bundle of %d traces is too wide for the posts at pitch %g; reduce the trace spacing or the line counts, or increase the pitch", widest, o.Pitch)
	}
	// The maze walls are single traces, and they end at the junctions, which are
	// smaller than the posts.
	if o.TraceStrokeWidth/2 >= junctionRadiusScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("the traces are too wide for the junctions of the maze walls at pitch %g; reduce the trace stroke width or increase the pitch", o.Pitch)
	}
	if err := o.CheckHollowPads(); err != nil {
		return o, err
	}
	return o, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
