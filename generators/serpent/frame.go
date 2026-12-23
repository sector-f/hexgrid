package serpent

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "SERPENT",
		Subtitle:         "SPECIMEN DIAGRAM",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the dragon.
func (d *design) facts() []hexgrid.FrameField {
	return []hexgrid.FrameField{
		genopts.Fact("HEAD", strings.ToUpper(d.headKind)),
		genopts.Fact("POSE", strings.ToUpper(d.pose)),
		genopts.Fact("LEGS", d.legs),
		genopts.Fact("CROSSINGS", len(d.crossings)),
	}
}
