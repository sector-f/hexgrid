package city

import (
	"math/rand"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// Light holds how bright the parts of a city are. Each value is from 0, for a part
// that gives off no light, to 1, for a part that is fully lit. The buildings also
// differ in brightness, which the seed chooses.
type Light struct {
	// Windows is the brightness of the solid windows, where somebody is at home.
	Windows float64
	// DarkWindows is the brightness of the other windows.
	DarkWindows float64
	// Lamps is the brightness of the small solid hexagons at the ends of the lines
	// on the walls and of the cables.
	Lamps float64
	// PowerLines is the brightness of the lines up the sides of the towers.
	PowerLines float64
	// Highways is the brightness of the highways.
	Highways float64
	// Edges is the brightness of the edges of the buildings.
	Edges float64
	// Details is the brightness of the lines on the walls and of the equipment on
	// the roofs.
	Details float64
	// Ground is the brightness of the cables, pipes, tanks, trees, and ponds.
	Ground float64
	// Tiles is the brightness of the tiles on the buildings and ponds. It has an
	// effect only if BackgroundTiles is BackgroundTilesShield or
	// BackgroundTilesHolo, because the other tiles give off no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of a city.
func DefaultLight() Light {
	return Light{
		Windows: 1, DarkWindows: 0.1, Lamps: 0.6, PowerLines: 1, Highways: 0.9,
		Edges: 0.3, Details: 0.2, Ground: 0.1, Tiles: 0.4,
	}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "window", Value: l.Windows},
		{Name: "dark window", Value: l.DarkWindows},
		{Name: "lamp", Value: l.Lamps},
		{Name: "power line", Value: l.PowerLines},
		{Name: "highway", Value: l.Highways},
		{Name: "edge", Value: l.Edges},
		{Name: "detail", Value: l.Details},
		{Name: "ground", Value: l.Ground},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

const (
	// darkShare is the share of the buildings that are almost dark, as if most of
	// the people were asleep.
	darkShare = 0.15
	// darkLight is the brightness of these buildings.
	darkLight = 0.3
	// minBuildingLight is the brightness of the darkest of the other buildings.
	minBuildingLight = 0.65
	// minWindowLight is the brightness of the darkest solid window, relative to the
	// brightest one in the same building.
	minWindowLight = 0.45
)

// lightBuildings returns how bright each building is, from 0 to 1. The ground has
// no brightness of its own, so its value is 1.
func lightBuildings(count int, rng *rand.Rand) []float64 {
	lights := make([]float64, count)
	for i := range lights {
		// Every building uses two numbers, so that they do not depend on each other.
		light, dark := minBuildingLight+(1-minBuildingLight)*rng.Float64(), rng.Float64() < darkShare
		if dark {
			light = darkLight
		}
		lights[i] = light
	}
	lights[groundID] = 1
	return lights
}

// windowLight returns how bright a window of a building is.
func (d *drawing) windowLight(building int32, lit bool) float64 {
	if !lit {
		return d.light.DarkWindows * d.lights[building]
	}
	return d.light.Windows * d.lights[building] * (minWindowLight + (1-minWindowLight)*d.lightRand.Float64())
}

// owner returns the building that an edge between the facets belongs to. That is
// the nearest one, or the ground if there is no building.
func owner(facets ...facet) int32 {
	best := facet{surface: ground}
	for _, f := range facets {
		if f.depth != 0 && f.building != groundID && f.depth > best.depth {
			best = f
		}
	}
	return best.building
}

// edgeLight returns how bright the edge along a path is. The path runs between two
// corners, so its first step shows which building it belongs to.
func (d *drawing) edgeLight(path []hexgrid.GridPosition) float64 {
	around := d.v.around(path[0])
	for i := range around {
		if path[0].Add(latticepath.Direction(i)) == path[1] {
			return d.light.Edges * d.lights[owner(around[(i+5)%6], around[i])]
		}
	}
	return d.light.Edges
}

// cornerLight returns how bright the corner at p is.
func (d *drawing) cornerLight(p hexgrid.GridPosition) float64 {
	around := d.v.around(p)
	return d.light.Edges * d.lights[owner(around[:]...)]
}
