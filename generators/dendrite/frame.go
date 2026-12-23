package dendrite

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "DENDRITE",
		Subtitle:         "BRANCHING GROWTH",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// frameFacts counts the parts of the branches and measures the longest one, from
// its root to its tip.
func (n network) frameFacts(l *lattice, t *tree) []hexgrid.FrameField {
	tips, forks, longest := 0, 0, 0
	// distance holds the number of steps between each drawn cell and its root.
	// Every cell of t.order comes after its parent.
	distance := make(map[int]int)
	for _, cell := range t.order {
		if !n.kept[cell] {
			continue
		}
		switch children := len(n.children[cell]); {
		case children == 0:
			tips++
		case children >= 2:
			forks++
		}
		if parent := t.parent[cell]; parent >= 0 {
			distance[cell] = distance[parent] + 1
			longest = max(longest, distance[cell])
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("ROOTS", len(t.roots)),
		genopts.Fact("TIPS", tips),
		genopts.Fact("FORKS", forks),
		genopts.Fact("ORDER", n.maxOrder),
		genopts.Fact("LONGEST BRANCH", genopts.Cells(longest*l.o.GrowthStep+1)),
	}
}
