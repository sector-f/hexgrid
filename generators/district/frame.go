package district

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "DISTRICT",
		Subtitle:         "CITY PLAN",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// frameFacts counts the parts of the city.
func (m cityMap) frameFacts() []hexgrid.FrameField {
	hubs := 0
	for _, s := range m.Styles {
		if s == styleHub {
			hubs++
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("DISTRICTS", len(m.Styles)),
		genopts.Fact("HUBS", hubs),
		genopts.Fact("BUILDINGS", len(m.Components)),
		genopts.Fact("STREETS", len(m.Traces)),
		genopts.Fact("JUNCTIONS", len(m.Junctions)),
	}
}
