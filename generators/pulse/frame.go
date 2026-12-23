package pulse

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "PULSE",
		Subtitle:         "WAVE INTERFERENCE",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts counts the emitters, their rings, and the places where rings meet.
func (w *wavefronts) facts() []hexgrid.FrameField {
	return []hexgrid.FrameField{
		genopts.Fact("EMITTERS", len(w.emitters)),
		genopts.Fact("RINGS", len(w.rings)),
		genopts.Fact("JUNCTIONS", len(w.junctionOrder)),
	}
}
