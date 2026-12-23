package contour

import (
	"fmt"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/ringtrace"
)

// frameDesign returns what a frame shows about the design, including the facts
// that the generator found out.
func frameDesign(o Options, facts []hexgrid.FrameField) genopts.FrameDesign {
	return genopts.FrameDesign{
		Title:            "CONTOUR",
		Subtitle:         "TOPOGRAPHIC MAP",
		Facts:            facts,
		Color:            o.BaseColor,
		AccentColor:      o.AccentColor,
		Seed:             *o.Seed,
		AlgorithmVersion: AlgorithmVersion,
	}
}

// peakDistance is the number of cells around a peak that must all be lower.
const peakDistance = 4

// facts describes the land and the water of the map.
func (d *drawing) facts() []hexgrid.FrameField {
	l := d.l
	sea, lakes := make(map[hexgrid.GridPosition]bool), make(map[hexgrid.GridPosition]bool)
	highest := l.seaLevel
	for _, p := range l.cells {
		if surface, ok := l.surface[p]; !ok {
			highest = max(highest, l.height[p])
		} else if surface == l.seaLevel {
			sea[p] = true
		} else {
			lakes[p] = true
		}
	}
	// The largest body of water at sea level is the sea, and the others are
	// lakes.
	lakeCount := len(ringtrace.Components(l.cells, lakes)) + max(0, len(ringtrace.Components(l.cells, sea))-1)

	// A peak lies in the upper half of the land.
	peaks := 0
	var nearby []hexgrid.GridPosition
	for q := -peakDistance; q <= peakDistance; q++ {
		for r := max(-peakDistance, -q-peakDistance); r <= min(peakDistance, -q+peakDistance); r++ {
			if q != 0 || r != 0 {
				nearby = append(nearby, hexgrid.GridPosition{Q: q, R: r})
			}
		}
	}
	for _, p := range l.cells {
		if l.wet(p) || l.onEdge(p) || l.height[p] < (highest+l.seaLevel)/2 {
			continue
		}
		if !slices.ContainsFunc(nearby, func(offset hexgrid.GridPosition) bool {
			next := p.Add(offset)
			return l.onCanvas[next] && l.height[next] >= l.height[p]
		}) {
			peaks++
		}
	}

	// length holds the number of river cells from each river cell to the mouth
	// of its river.
	rivers, longest := 0, 0
	length := make(map[hexgrid.GridPosition]int)
	var measure func(p hexgrid.GridPosition) int
	measure = func(p hexgrid.GridPosition) int {
		if n, ok := length[p]; ok {
			return n
		}
		length[p] = 1
		if next, ok := l.downstream[p]; ok && l.river(next) {
			length[p] += measure(next)
		} else {
			rivers++
		}
		return length[p]
	}
	for _, p := range l.cells {
		if l.river(p) {
			longest = max(longest, measure(p))
		}
	}

	facts := []hexgrid.FrameField{
		genopts.Fact("WATER", fmt.Sprintf("%.0f%%", 100*float64(len(sea)+len(lakes))/float64(len(l.cells)))),
		genopts.Fact("LAKES", lakeCount),
		genopts.Fact("PEAKS", peaks),
		genopts.Fact("RIVERS", rivers),
	}
	if longest > 0 {
		facts = append(facts, genopts.Fact("LONGEST RIVER", genopts.Cells(longest)))
	}
	return facts
}
