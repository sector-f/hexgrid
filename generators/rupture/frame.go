package rupture

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "RUPTURE",
		Subtitle:         "CONTAINMENT LOG",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the ruptures and the lines.
func (p *picture) facts() []hexgrid.FrameField {
	return []hexgrid.FrameField{
		genopts.Fact("KIND", strings.ToUpper(p.kind)),
		genopts.Fact("RUPTURES", p.count),
		genopts.Fact("BROKEN LINES", p.broken),
		genopts.Fact("BENT LINES", p.bent),
	}
}
