package truchet

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "TRUCHET",
		Subtitle:         "TILED CURVES",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// frameFacts counts the curves and the closed loops among them. accent reports
// whether each curve of p.Curves has the accent color.
func (p pattern) frameFacts(accent []bool) []hexgrid.FrameField {
	loops, accentLoops, longest := 0, 0, 0
	for i, c := range p.Curves {
		if c.closed {
			loops++
		}
		if accent[i] {
			accentLoops++
		}
		longest = max(longest, len(c.points))
	}
	return []hexgrid.FrameField{
		genopts.Fact("CURVES", len(p.Curves)),
		genopts.Fact("LOOPS", loops),
		genopts.Fact("ACCENT LOOPS", accentLoops),
		genopts.Fact("LONGEST CURVE", genopts.Cells(longest)),
	}
}
