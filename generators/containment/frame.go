package containment

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "CONTAINMENT",
		Subtitle:         "HOLDING CHAMBER",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the machine and the specimen.
func (p *picture) facts() []hexgrid.FrameField {
	return []hexgrid.FrameField{
		genopts.Fact("SPECIMEN", strings.ToUpper(p.specimen)),
		genopts.Fact("EMITTERS", p.emitters),
		genopts.Fact("MAGNETS", len(p.magnets)),
		genopts.Fact("DAMAGED SECTIONS", p.damagedCount()),
	}
}
