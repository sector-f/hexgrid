package hardware

import "github.com/sector-f/hexgrid/internal/genutil"

// Light holds how bright the parts of the picture are. Each value is from 0, for a part
// that gives off no light, to 1, for a part that is fully lit.
type Light struct {
	// Metal is the brightness of the metal. The metal around the middle is a little
	// brighter than the rest.
	Metal float64
	// Displays is the brightness of the displays.
	Displays float64
	// Tiles is the brightness of the tiles behind the displays. It has an effect only if
	// BackgroundTiles is BackgroundTilesShield or BackgroundTilesHolo, because the other
	// tiles give off no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of the picture.
func DefaultLight() Light { return Light{Metal: 0.35, Displays: 0.95, Tiles: 0.3} }

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "metal", Value: l.Metal},
		{Name: "display", Value: l.Displays},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }
