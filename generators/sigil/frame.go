package sigil

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "SIGIL",
		Subtitle:         "SYMMETRIC CIRCUIT",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// frameFacts counts the components and the connections that the sigil draws.
func (b *builder) frameFacts() []hexgrid.FrameField {
	components := 0
	for i, c := range b.components {
		if !b.dropped[c.group] && !b.removed[i] {
			components++
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("SYMMETRY", strings.ToUpper(b.o.Symmetry)),
		genopts.Fact("COMPONENTS", components),
		genopts.Fact("CONNECTIONS", len(b.connections)),
		genopts.Fact("BREACHES", len(b.breaches)),
	}
}
