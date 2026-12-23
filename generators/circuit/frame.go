package circuit

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "CIRCUIT",
		Subtitle:         "SIGNAL ROUTING",
		Facts:            facts,
		Color:            o.Color,
		AccentColor:      o.Color,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts counts the visible components, the connections, and the parallel tracks
// of the connections.
func facts(scene hexgrid.Scene) []hexgrid.FrameField {
	components, connections, tracks := 0, 0, 0
	for _, layer := range scene.Layers {
		for _, c := range layer.Components {
			if !c.Hidden {
				components++
			}
		}
		for _, t := range layer.Traces {
			connections++
			tracks += t.Lines
		}
	}
	return []hexgrid.FrameField{
		genopts.Fact("COMPONENTS", components),
		genopts.Fact("CONNECTIONS", connections),
		genopts.Fact("TRACKS", tracks),
	}
}
