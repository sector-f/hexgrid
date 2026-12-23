package core

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "CORE",
		Subtitle:         "WIRING DIAGRAM",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the core and its wires.
func (d *design) facts() []hexgrid.FrameField {
	live := 0
	for _, w := range d.wires {
		if w.lit {
			live++
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("SHAPE", strings.ToUpper(d.shape)),
		genopts.Fact("WIRES", len(d.wires)),
		genopts.Fact("LIVE", live),
		genopts.Fact("SYMMETRY", d.times),
	}
}
