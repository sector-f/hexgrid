package collision

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "COLLISION",
		Subtitle:         "EVENT DISPLAY",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the detector and what it saw.
func (p *picture) facts() []hexgrid.FrameField {
	return []hexgrid.FrameField{
		genopts.Fact("JETS", len(p.jets)),
		genopts.Fact("TRACKS", len(p.tracks)),
		genopts.Fact("HITS", len(p.dots)),
		genopts.Fact("LAYERS", len(p.rings)),
	}
}
