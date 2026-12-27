package void

import "github.com/sector-f/hexgrid/internal/genutil"

// Light holds how bright the parts of the picture are. Each value is from 0, for a part
// that gives off no light, to 1, for a part that is fully lit.
type Light struct {
	// Traces is the brightness of the traces of the board.
	Traces float64
	// Pads is the brightness of the pads at the ends of those traces.
	Pads float64
	// Object is the brightness of the thing in the void. KindNothing has none.
	Object float64
	// Tiles is the brightness of the tiles around the void. The tiles farther away are
	// darker. It has an effect only if BackgroundTiles is BackgroundTilesShield or
	// BackgroundTilesHolo, because the other tiles give off no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of the picture.
func DefaultLight() Light {
	return Light{Traces: 0.6, Pads: 0.8, Object: 0.8, Tiles: 0.35}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "trace", Value: l.Traces},
		{Name: "pad", Value: l.Pads},
		{Name: "object", Value: l.Object},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

// boardTiles is the brightness of the tiles behind the board, relative to the ones around
// the void.
const boardTiles = 0.4
