package virus

import (
	"fmt"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the outbreak: the size of the
// network, how far the virus got, and the address range where it started.
func frameDesign(n *network, o Options, ob outbreak) genopts.FrameDesign {
	infected := 0
	for _, hit := range ob.infected(o.Steps) {
		if hit {
			infected++
		}
	}
	facts := []hexgrid.FrameField{
		genopts.Fact("HOSTS", len(n.devices)),
		genopts.Fact("INFECTED", fmt.Sprintf("%d (%.0f%%)", infected, 100*float64(infected)/float64(len(n.devices)))),
		genopts.Fact("SUBNETS", len(n.subnets)),
		genopts.Fact("STEP", o.Steps),
	}
	if origin := n.devices[ob.patientZero].subnet; origin != outside && n.subnets[origin].lan.IsValid() {
		facts = append(facts, genopts.Fact("ORIGIN", n.subnets[origin].lan))
	}
	return genopts.FrameDesign{
		Title:            "VIRUS",
		Subtitle:         "NETWORK OUTBREAK",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}
