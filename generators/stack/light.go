package stack

import (
	"math/rand"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// Light holds how bright the parts of a stack are. Each value is from 0, for a part
// that gives off no light, to 1, for a part that is fully lit. The layers, the
// blocks, and the links also differ in brightness, which the seed chooses.
type Light struct {
	// Links is the brightness of the vertical links between the layers.
	Links float64
	// Hot is the brightness of the tops of the processors and of the hot spots.
	Hot float64
	// Signals is the brightness of the other accent-colored traces and components on
	// the layers.
	Signals float64
	// Lamps is the brightness of the solid hexagons in the base color, such as the
	// full memory cells and the ends of the traces.
	Lamps float64
	// Edges is the brightness of the edges of the layers and blocks.
	Edges float64
	// Details is the brightness of the fine traces, the outlined hexagons, and the
	// small dots on the layers.
	Details float64
	// Tiles is the brightness of the tiles on the layers and blocks. It has an effect
	// only if BackgroundTiles is BackgroundTilesShield or BackgroundTilesHolo, because
	// the other tiles give off no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of a stack.
func DefaultLight() Light {
	return Light{Links: 1, Hot: 0.6, Signals: 0.9, Lamps: 0.6, Edges: 0.5, Details: 0.5, Tiles: 0.4}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "link", Value: l.Links},
		{Name: "hot", Value: l.Hot},
		{Name: "signal", Value: l.Signals},
		{Name: "lamp", Value: l.Lamps},
		{Name: "edge", Value: l.Edges},
		{Name: "detail", Value: l.Details},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

const (
	// weakShare is the share of the layers and blocks that have little power.
	weakShare = 0.14
	// weakLight is the brightness of these layers and blocks.
	weakLight = 0.35
	// minBoxLight is the brightness of the darkest of the others.
	minBoxLight = 0.7
	// minLinkLight is the brightness of the darkest link, relative to the brightest.
	minLinkLight = 0.6
)

// lightBoxes returns how bright each layer and each block is, from 0 to 1.
func lightBoxes(count int, rng *rand.Rand) []float64 {
	lights := make([]float64, count)
	for i := range lights {
		// Every box uses two numbers, so that they do not depend on each other.
		light, weak := minBoxLight+(1-minBoxLight)*rng.Float64(), rng.Float64() < weakShare
		if weak {
			light = weakLight
		}
		lights[i] = light
	}
	return lights
}
