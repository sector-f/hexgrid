package console

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "CONSOLE",
		Subtitle:         "OPERATOR STATION",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the console.
func (c *console) facts() []hexgrid.FrameField {
	powered, alert := 0, 0
	for _, p := range c.panels {
		if !p.unpowered {
			powered++
		}
		if p.accent {
			alert++
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("PANELS", len(c.panels)),
		genopts.Fact("POWERED", genopts.Share(powered, len(c.panels))),
		genopts.Fact("ON ALERT", alert),
		genopts.Fact("LAYOUT", strings.ToUpper(c.arrangement)),
	}
}
