package vault

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "VAULT",
		Subtitle:         "SECURITY PLAN",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// frameFacts counts the parts of the vaults and measures the longest way in.
func frameFacts(vaults []vault, out outside) []hexgrid.FrameField {
	walls, gates, longest := 0, 0, 0
	for _, v := range vaults {
		walls += len(v.walls)
		for _, g := range v.gates {
			gates += len(g)
		}
	}
	for _, route := range out.intrusions {
		longest = max(longest, len(route.path))
	}
	facts := []hexgrid.FrameField{
		genopts.Fact("VAULTS", len(vaults)),
		genopts.Fact("WALLS", walls),
		genopts.Fact("GATES", gates),
		genopts.Fact("INTRUSIONS", len(out.intrusions)),
	}
	if longest > 0 {
		facts = append(facts, genopts.Fact("LONGEST ROUTE", genopts.Cells(longest)))
	}
	return facts
}
