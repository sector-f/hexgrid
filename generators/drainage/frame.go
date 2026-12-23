package drainage

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "DRAINAGE",
		Subtitle:         "RIVER NETWORK",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// frameFacts counts the parts of the rivers and measures the longest main stem.
func (n network) frameFacts(t terrain) []hexgrid.FrameField {
	outlets, sources, confluences, longest := 0, 0, 0, 0
	for _, outlet := range t.outlets {
		if stem := n.stem(t, outlet); len(stem) > 0 {
			outlets++
			longest = max(longest, (len(stem)-1)*t.o.ChannelStep+1)
		}
	}
	for _, cell := range n.channels {
		switch tributaries := len(n.tributaries[cell]); {
		case tributaries == 0:
			sources++
		case tributaries >= 2:
			confluences++
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("OUTLETS", outlets),
		genopts.Fact("SOURCES", sources),
		genopts.Fact("CONFLUENCES", confluences),
		genopts.Fact("STREAM ORDER", n.maxOrder),
		genopts.Fact("MAIN STEM", genopts.Cells(longest)),
	}
}
