package hardware

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "HARDWARE",
		Subtitle:         "DISPLAY WALL",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the panels of the wall.
func (p *picture) facts() []hexgrid.FrameField {
	lit, parts := 0, 0
	for _, panel := range p.panels {
		if panel.lit {
			lit++
		}
		if panel.part {
			parts++
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("IMAGE", strings.ToUpper(p.kind)),
		genopts.Fact("PANELS", len(p.panels)),
		genopts.Fact("DISPLAYS", genopts.Share(lit, len(p.panels))),
		genopts.Fact("IMAGE PARTS", parts),
	}
}
