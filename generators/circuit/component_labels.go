package circuit

import (
	"math/rand"

	"github.com/sector-f/hexgrid"
)

var defaultLabels = []string{
	"VCA", "VCO", "BGA", "PGA", "LGA", "CPU", "CAPACITOR",
	"EG", "ADSR", "RECTIFIER", "LPF", "BPF", "HPF", "CLOCK",
}

const (
	componentLabelPadding   = 0.005
	componentLabelObjectGap = 0.006
)

// componentLabelFontColor returns the explicitly configured label color when
// supplied; otherwise it preserves the generator's existing foreground color.
func componentLabelFontColor(o Options) string {
	if o.FontColorSpecified {
		return o.FontColor
	}
	return o.Color
}

// componentLabelRequests chooses text candidates and side orders without doing any
// physical placement. hexgrid.Render delegates measurement and collision resolution
// to the geometry package after converting the grid scene.
func componentLabelRequests(o Options, scene hexgrid.Scene, seed int64, wordList []string) []hexgrid.GridLabelRequest {
	if !o.ShowLabels || o.LabelProbability <= 0 || len(scene.Components) == 0 || len(wordList) == 0 {
		return nil
	}
	labelRNG := rand.New(rand.NewSource(seed ^ int64(0x4c4142454c)))
	requests := make([]hexgrid.GridLabelRequest, 0, len(scene.Components))

	for _, component := range scene.Components {
		if labelRNG.Float64() >= o.LabelProbability {
			continue
		}
		wordOrder := labelRNG.Perm(len(wordList))
		candidates := make([]hexgrid.GridLabelCandidate, 0, len(wordOrder))
		for _, wordIndex := range wordOrder {
			candidates = append(candidates, hexgrid.GridLabelCandidate{
				Text:      wordList[wordIndex],
				SideOrder: labelRNG.Perm(hexDirectionCount),
			})
		}
		requests = append(requests, hexgrid.GridLabelRequest{
			Component:      component.Position,
			Candidates:     candidates,
			Numbered:       true,
			InsideFallback: o.LabelInsideComponents,
			Gap:            o.LabelDistance,
			Padding:        componentLabelPadding,
			ObjectGap:      componentLabelObjectGap,
		})
	}
	return requests
}
