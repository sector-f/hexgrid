package fault

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "FAULT",
		Subtitle:         "FRACTURE MAP",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts counts the parts of the fractures, and the components of the substrate
// that they destroyed.
func (f *fractures) facts(s *substrate) []hexgrid.FrameField {
	cracked, forks, destroyed := 0, 0, 0
	for p, isCracked := range f.isCracked {
		if !isCracked {
			continue
		}
		cracked++
		if f.isFork(p) {
			forks++
		}
	}
	for _, p := range s.positions {
		if s.isDestroyed(f, p) {
			destroyed++
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("IMPACTS", len(f.impacts)),
		genopts.Fact("FORKS", forks),
		genopts.Fact("CRACKED", genopts.Share(cracked, len(f.domain))),
		genopts.Fact("DESTROYED", genopts.Share(destroyed, len(s.positions))),
	}
}
