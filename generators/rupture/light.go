package rupture

import (
	"math/rand"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// Light holds how bright the parts of the picture are. Each value is from 0, for a
// part that gives off no light, to 1, for a part that is fully lit. The lines and the
// splinters also differ in brightness, which the seed chooses.
type Light struct {
	// Lines is the brightness of the calm lines.
	Lines float64
	// HotLines is the brightness of the parts of the lines near a rupture.
	HotLines float64
	// Ends is the brightness of the dots at the broken ends of the lines.
	Ends float64
	// Bodies is the brightness of the outlines of the hexagons of a cluster.
	Bodies float64
	// Cores is the brightness of what these hexagons have inside.
	Cores float64
	// Splinters is the brightness of the small hexagons around a rupture.
	Splinters float64
	// Tiles is the brightness of the tiles behind the ruptures. The tiles behind the
	// lines are darker. It has an effect only if BackgroundTiles is
	// BackgroundTilesShield or BackgroundTilesHolo, because the other tiles give off
	// no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of the picture. The cores
// of a cluster are large, so they would look white if they were fully lit.
func DefaultLight() Light {
	return Light{Lines: 1, HotLines: 1, Ends: 1, Bodies: 1, Cores: 0.6, Splinters: 0.85, Tiles: 0.35}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "line", Value: l.Lines},
		{Name: "hot line", Value: l.HotLines},
		{Name: "end", Value: l.Ends},
		{Name: "body", Value: l.Bodies},
		{Name: "core", Value: l.Cores},
		{Name: "splinter", Value: l.Splinters},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

const (
	// minBundleLight is the brightness of the darkest bundle of calm lines.
	minBundleLight = 0.7
	// minHotLight is the brightness of a bent line that has only just lit up.
	minHotLight = 0.6
	// minSplinterLight is the brightness of the darkest splinter.
	minSplinterLight = 0.4
	// calmTiles is the brightness of the tiles behind the lines, relative to the ones
	// behind the ruptures.
	calmTiles = 0.3
)

// between returns a random number from least to 1.
func between(rng *rand.Rand, least float64) float64 { return least + (1-least)*rng.Float64() }
