package motherboard

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "MOTHERBOARD",
		Subtitle:         "CIRCUIT BOARD",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts counts the parts of the board.
func (b *board) facts() []hexgrid.FrameField {
	return []hexgrid.FrameField{
		genopts.Fact("CLUSTERS", len(b.clusters)),
		genopts.Fact("COMPONENTS", len(b.components)),
		genopts.Fact("CONTACTS", len(b.top)+len(b.bottom)),
		genopts.Fact("POWER FEEDS", len(b.power)),
		genopts.Fact("LINKS", len(b.interCluster)),
	}
}
