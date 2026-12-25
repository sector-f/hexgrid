package collision

import "github.com/sector-f/hexgrid/internal/genutil"

// Light holds how bright the parts of the picture are. Each value is from 0, for a part
// that gives off no light, to 1, for a part that is fully lit.
type Light struct {
	// Tracks is the brightness of the tracks and of the dots on them.
	Tracks float64
	// HotTracks is the brightness of the tracks that lead to the tallest bars, of the
	// one that curls up, and of the dots on them.
	HotTracks float64
	// Vertex is the brightness of the hexagon in the middle.
	Vertex float64
	// Wall is the brightness of the wall and of the rings inside it.
	Wall float64
	// Bars is the brightness of the bars around the wall.
	Bars float64
	// Chambers is the brightness of the hexagons far away from the wall.
	Chambers float64
	// Tiles is the brightness of the tiles inside the wall. The tiles outside of it are
	// darker. It has an effect only if BackgroundTiles is BackgroundTilesShield or
	// BackgroundTilesHolo, because the other tiles give off no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of the picture.
func DefaultLight() Light {
	return Light{Tracks: 1, HotTracks: 1, Vertex: 1, Wall: 1, Bars: 1, Chambers: 1, Tiles: 0.35}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "track", Value: l.Tracks},
		{Name: "hot track", Value: l.HotTracks},
		{Name: "vertex", Value: l.Vertex},
		{Name: "wall", Value: l.Wall},
		{Name: "bar", Value: l.Bars},
		{Name: "chamber", Value: l.Chambers},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

// outerTiles is the brightness of the tiles outside of the wall, relative to the ones
// inside it.
const outerTiles = 0.4
