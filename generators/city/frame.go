package city

import (
	"fmt"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "CITY",
		Subtitle:         "ISOMETRIC SURVEY",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts counts the visible parts of the city.
func (d *drawing) facts() []hexgrid.FrameField {
	buildings := make(map[int32]bool)
	tallest := 0
	for _, f := range d.v.facets {
		for _, half := range f {
			if half.depth != 0 && half.building != groundID {
				buildings[half.building] = true
			}
		}
	}
	powered := 0
	for id := range buildings {
		b := d.buildings[id]
		tallest = max(tallest, b.height)
		if b.powered {
			powered++
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("BUILDINGS", len(buildings)),
		genopts.Fact("TALLEST", fmt.Sprintf("%d LEVELS", tallest)),
		genopts.Fact("POWERED", genopts.Share(powered, len(buildings))),
		genopts.Fact("WINDOWS", d.windows),
	}
}
