package kowloon

import "github.com/sector-f/hexgrid/internal/genutil"

// Light holds how bright the parts of the picture are. Each value is the brightness
// of the brightest part of its kind, from 0, for a part that gives off no light, to
// 1, for a part that is fully lit. The parts of one kind also differ in brightness.
type Light struct {
	// Signs is the brightness of the hanging signs and the signs above the shops.
	Signs float64
	// Windows is the brightness of the lit windows.
	Windows float64
	// Shops is the brightness of the open shops and the doors.
	Shops float64
	// Lamps is the brightness of the lampposts, lanterns, and headlights.
	Lamps float64
	// Scenery is the brightness of what stands in the street: stalls, tables, vans,
	// boats, trains, shacks, the temple, and the gate. It is also the brightness of the
	// furniture in the rooms of PlaceCutaway.
	Scenery float64
	// Edges is the brightness of the edges of the buildings.
	Edges float64
	// Details is the brightness of the pipes, balconies, aerials, and other things
	// on the walls and roofs, and of the dark windows.
	Details float64
	// Ground is the brightness of the paving, the road markings, and the ripples.
	Ground float64
	// Reflections is the brightness of the light of the signs on the ground.
	Reflections float64
	// Tiles is the brightness of the tiles on the buildings and signs. It has an
	// effect only if BackgroundTiles is BackgroundTilesShield or
	// BackgroundTilesHolo, because the other tiles give off no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of the picture.
func DefaultLight() Light {
	return Light{
		Signs: 1, Windows: 0.45, Shops: 0.6, Lamps: 1, Scenery: 1,
		Edges: 0.5, Details: 0.5, Ground: 0.5, Reflections: 0.25, Tiles: 0.35,
	}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "sign", Value: l.Signs},
		{Name: "window", Value: l.Windows},
		{Name: "shop", Value: l.Shops},
		{Name: "lamp", Value: l.Lamps},
		{Name: "scenery", Value: l.Scenery},
		{Name: "edge", Value: l.Edges},
		{Name: "detail", Value: l.Details},
		{Name: "ground", Value: l.Ground},
		{Name: "reflection", Value: l.Reflections},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

// part is the kind of a line or a dot, which has its own field in Light.
type part int

const (
	signs part = iota
	windows
	shops
	lamps
	scenery
	edges
	details
	ground
	reflections
	partCount
)

// of returns the brightness of the brightest mark of each part.
func (l Light) of() [partCount]float64 {
	return [partCount]float64{
		signs: l.Signs, windows: l.Windows, shops: l.Shops, lamps: l.Lamps, scenery: l.Scenery,
		edges: l.Edges, details: l.Details, ground: l.Ground, reflections: l.Reflections,
	}
}

// brightness returns a function that gives the brightness of a mark. The drawing
// code sets the brightness of its marks for the default light, so that the layout
// of the drawing does not depend on the light.
func (l Light) brightness() func(mark) float64 {
	now, usual := l.of(), DefaultLight().of()
	return func(m mark) float64 {
		return min(m.light/usual[m.part], 1) * now[m.part]
	}
}
