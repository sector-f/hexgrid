package breakout

import (
	"math/rand"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// Light holds how bright the parts of the board are. Each value is from 0, for a part
// that gives off no light, to 1, for a part that is fully lit. The branches, the cells
// of the chips, and the scattered hexagons also differ in brightness, which the seed
// chooses.
type Light struct {
	// Traces is the brightness of the traces in the base color, and Signals is the
	// brightness of the ones in the accent color.
	Traces, Signals float64
	// Pads is the brightness of the pads, the pins, and the junctions.
	Pads float64
	// Chips is the brightness of the outlines of the chips.
	Chips float64
	// Cores is the brightness of the cells in the chips. It has an effect only if
	// FilledChips is true.
	Cores float64
	// Rings is the brightness of the rings around the first chip, and Scatter is the
	// brightness of the scattered hexagons.
	Rings, Scatter float64
	// Tiles is the brightness of the tiles behind the chips. The tiles behind the
	// branches are darker. It has an effect only if BackgroundTiles is
	// BackgroundTilesShield or BackgroundTilesHolo, because the other tiles give off
	// no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of the board.
func DefaultLight() Light {
	return Light{Traces: 0.8, Signals: 1, Pads: 1, Chips: 1, Cores: 0.65, Rings: 0.9, Scatter: 0.8, Tiles: 0.35}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "trace", Value: l.Traces},
		{Name: "signal", Value: l.Signals},
		{Name: "pad", Value: l.Pads},
		{Name: "chip", Value: l.Chips},
		{Name: "core", Value: l.Cores},
		{Name: "ring", Value: l.Rings},
		{Name: "scatter", Value: l.Scatter},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

const (
	// minBranchLight is the brightness of the darkest branch.
	minBranchLight = 0.6
	// minCellLight is the brightness of the darkest cell of a chip, relative to the
	// other cells at its place.
	minCellLight = 0.75
	// minScatterLight is the brightness of the darkest scattered hexagon.
	minScatterLight = 0.35
	// branchTiles is the brightness of the tiles behind the branches, relative to the
	// ones behind the chips.
	branchTiles = 0.4
)

// between returns a random number from least to 1.
func between(rng *rand.Rand, least float64) float64 { return least + (1-least)*rng.Float64() }
