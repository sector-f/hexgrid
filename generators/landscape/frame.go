package landscape

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "LANDSCAPE",
		Subtitle:         "PANORAMA",
		Facts:            facts,
		Color:            o.SkyColor,
		AccentColor:      o.SunColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// facts describes the camera and the world, and it counts the dots that show
// water.
func facts(o Options, dots []dot) []hexgrid.FrameField {
	wet := 0
	for _, d := range dots {
		if d.surface == water {
			wet++
		}
	}
	heading := math.Mod(math.Round(o.CameraHeading)+360, 360)
	return []hexgrid.FrameField{
		genopts.Fact("HEADING", fmt.Sprintf("%03.0f°", heading)),
		genopts.Fact("ALTITUDE", fmt.Sprintf("%.0f M", o.CameraHeight)),
		genopts.Fact("FIELD OF VIEW", fmt.Sprintf("%.0f°", o.FieldOfView)),
		genopts.Fact("SUN", fmt.Sprintf("%.0f°", o.SunElevation)),
		genopts.Fact("RELIEF", fmt.Sprintf("%.0f M", o.Relief)),
		genopts.Fact("WATER", fmt.Sprintf("%.0f%%", 100*float64(wet)/float64(len(dots)))),
	}
}
