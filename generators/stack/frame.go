package stack

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "STACK",
		Subtitle:         "EXPLODED VIEW",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the stack.
func (s *stack) facts() []hexgrid.FrameField {
	blocks := 0
	for _, p := range s.plates {
		blocks += len(p.blocks)
	}
	return []hexgrid.FrameField{
		genopts.Fact("STRUCTURE", strings.ToUpper(s.structure)),
		genopts.Fact("LAYERS", s.count),
		genopts.Fact("BLOCKS", blocks),
		genopts.Fact("LINKS", s.links),
	}
}
