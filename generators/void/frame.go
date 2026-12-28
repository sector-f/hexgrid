package void

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "VOID",
		Subtitle:         "EXCLUSION ZONE",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the board and the thing in the void.
func (p *picture) facts() []hexgrid.FrameField {
	bundles := map[int]bool{}
	for _, w := range p.wires {
		bundles[w.bundle] = true
	}
	contents := p.thing.kind
	if contents == KindFull {
		contents = "none"
	}
	return []hexgrid.FrameField{
		genopts.Fact("CONTENTS", strings.ToUpper(contents)),
		genopts.Fact("BUNDLES", len(bundles)),
		genopts.Fact("PADS", p.pads),
		genopts.Fact("BREACHES", len(p.breached)),
	}
}
