package kowloon

import (
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "KOWLOON",
		Subtitle:         "ISOMETRIC STREET VIEW",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the place and counts what is visible.
func (t *town) facts() []hexgrid.FrameField {
	return []hexgrid.FrameField{
		genopts.Fact("PLACE", strings.ToUpper(strings.ReplaceAll(t.place, "-", " "))),
		genopts.Fact("SIGNS", t.signCount),
		genopts.Fact("OPEN SHOPS", t.shopCount),
		genopts.Fact("LIT WINDOWS", t.litWindows),
	}
}
