package deco

import "github.com/sector-f/hexgrid/geometry"

// screens returns the displays, each of which is a screen of its own.
func (p *picture) screens() []geometry.Screen {
	// The scene measures lengths in pitches.
	hexagon := func(middle point, apothem float64) []point {
		corners := p.wall.corners(middle, apothem)[:6]
		for i := range corners {
			corners[i] = mul(corners[i], 1/p.o.Pitch)
		}
		return corners
	}
	screens := []geometry.Screen{}
	for _, panel := range p.panels {
		if !panel.lit {
			continue
		}
		s := geometry.Screen{Outline: hexagon(p.wall.center(panel.slot), glass*p.wall.apothem)}
		for _, middle := range p.wall.inFront(panel.slot) {
			s.Covers = append(s.Covers, hexagon(middle, p.wall.apothem+coverGap*p.wall.unit))
		}
		screens = append(screens, s)
	}
	return screens
}
