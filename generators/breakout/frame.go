package breakout

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "BREAKOUT",
		Subtitle:         "ROUTED BOARD",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts counts the parts of the board.
func (d *design) facts() []hexgrid.FrameField {
	pads, pins := 0, 0
	for _, kind := range d.pads {
		switch kind {
		case dot, part:
			pads++
		case pin:
			pins++
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("CHIPS", len(d.chips)),
		genopts.Fact("PADS", pads),
		genopts.Fact("PINS", pins),
		genopts.Fact("JUNCTIONS", d.junctions),
	}
}
