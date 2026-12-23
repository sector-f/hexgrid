package hive

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "HIVE",
		Subtitle:         "CELL COLONIES",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts counts the clusters, their cells, and the ribbons between them.
func (h *hive) facts() []hexgrid.FrameField {
	return []hexgrid.FrameField{
		genopts.Fact("CLUSTERS", len(h.clusters)),
		genopts.Fact("CELLS", len(h.owner)),
		genopts.Fact("INFECTED", genopts.Share(len(h.infected), len(h.owner))),
		genopts.Fact("RIBBONS", len(h.ribbons)),
	}
}
