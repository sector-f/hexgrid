package pcb

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "PCB",
		Subtitle:         "PRINTED CIRCUIT BOARD",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts counts the parts of the board, which has the given number of power
// contacts.
func (p boardPlan) facts(contacts int) []hexgrid.FrameField {
	return []hexgrid.FrameField{
		genopts.Fact("CLUSTERS", len(p.Clusters)),
		genopts.Fact("COMPONENTS", len(p.Components)),
		genopts.Fact("CONTACTS", contacts),
		genopts.Fact("POWER FEEDS", len(p.PowerRoutes)),
		genopts.Fact("LINKS", len(p.InterClusterTraces)),
	}
}
