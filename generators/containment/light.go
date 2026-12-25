package containment

import "github.com/sector-f/hexgrid/internal/genutil"

// Light holds how bright the parts of the picture are. Each value is from 0, for a part
// that gives off no light, to 1, for a part that is fully lit. The machine also becomes
// darker toward the edges of the canvas, but that is part of its colors.
type Light struct {
	// Lines is the brightness of the lines of the machine, including the large, faint
	// hexagons around the middle.
	Lines float64
	// Tips is the brightness of the dots at the inner ends of the lines.
	Tips float64
	// Emitters is the brightness of the hexagons on the lines.
	Emitters float64
	// Magnets is the brightness of the largest hexagons.
	Magnets float64
	// Cables is the brightness of the cables.
	Cables float64
	// Body is the brightness of the body of the specimen and of its joints.
	Body float64
	// Limbs is the brightness of the limbs of the specimen and of the dots at their ends.
	Limbs float64
	// Tiles is the brightness of the tiles behind the specimen. The tiles behind the
	// machine are darker. It has an effect only if BackgroundTiles is
	// BackgroundTilesShield or BackgroundTilesHolo, because the other tiles give off
	// no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of the picture.
func DefaultLight() Light {
	return Light{Lines: 1, Tips: 1, Emitters: 1, Magnets: 1, Cables: 1, Body: 1, Limbs: 1, Tiles: 0.35}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "line", Value: l.Lines},
		{Name: "tip", Value: l.Tips},
		{Name: "emitter", Value: l.Emitters},
		{Name: "magnet", Value: l.Magnets},
		{Name: "cable", Value: l.Cables},
		{Name: "body", Value: l.Body},
		{Name: "limb", Value: l.Limbs},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

// machineTiles is the brightness of the tiles behind the machine, relative to the ones
// behind the specimen.
const machineTiles = 0.4
