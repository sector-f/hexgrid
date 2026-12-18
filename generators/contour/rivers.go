package contour

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// confluenceRadiusScale is the radius of the hidden hexagon at a confluence,
// as a fraction of a full cell. The reaches that meet at a confluence end at
// this hexagon rather than at a terminal pad, and a small radius keeps their
// lines close together where they join.
const confluenceRadiusScale = 0.1

// addRiverTraces draws the rivers as lines in the accent color. It follows the
// water from each river cell to the neighbor that it drains into, divides the
// resulting network into reaches between the sources, the confluences, and the
// mouths, and draws each reach as one trace.
func (d *drawing) addRiverTraces() {
	l := d.l
	river := make(map[hexgrid.GridPosition]bool)
	for _, p := range l.cells {
		if l.river(p) {
			river[p] = true
		}
	}
	if len(river) == 0 {
		return
	}

	// tributaries maps each river cell to the river cells that drain into it.
	// mouths lists the river cells whose water then leaves the rivers, either
	// into the sea or a lake or off the canvas.
	tributaries := make(map[hexgrid.GridPosition][]hexgrid.GridPosition)
	var mouths []hexgrid.GridPosition
	for _, p := range l.cells {
		if !river[p] {
			continue
		}
		if down, ok := l.downstream[p]; ok && river[down] {
			tributaries[down] = append(tributaries[down], p)
		} else {
			mouths = append(mouths, p)
		}
	}

	// A confluence, where two or more rivers meet, holds a small hidden
	// hexagon in the accent layer. The reaches that meet there end at it, so
	// that their lines join at a component instead of at a terminal pad.
	for _, p := range l.cells {
		if len(tributaries[p]) >= 2 {
			d.waterDots = append(d.waterDots, hexgrid.GridComponent{
				Position:    p,
				Style:       hexgrid.ComponentStyleFilled,
				RadiusScale: confluenceRadiusScale,
				Hidden:      true,
			})
		}
	}

	for _, mouth := range mouths {
		d.addReaches(tributaries, mouth)
	}
}

// addReaches draws the reaches upstream of node, which is a mouth or a
// confluence. A reach starts at node and follows one line of river cells
// upstream until it reaches a source or the next confluence. addReaches then
// draws the reaches above that confluence, so that it covers the whole network
// above node.
func (d *drawing) addReaches(tributaries map[hexgrid.GridPosition][]hexgrid.GridPosition, node hexgrid.GridPosition) {
	for _, first := range tributaries[node] {
		cells := []hexgrid.GridPosition{node, first}
		for len(tributaries[cells[len(cells)-1]]) == 1 {
			cells = append(cells, tributaries[cells[len(cells)-1]][0])
		}
		d.addRiverReach(tributaries, cells)
		d.addReaches(tributaries, cells[len(cells)-1])
	}
}

// addRiverReach draws one reach as a trace. The cells run from the downstream
// node, which is the trace's start, to the upstream node. The trace ends at
// the upstream node's hidden hexagon if that node is a confluence, and it ends
// at a terminal pad if that node is a source.
func (d *drawing) addRiverReach(tributaries map[hexgrid.GridPosition][]hexgrid.GridPosition, cells []hexgrid.GridPosition) {
	upstream := cells[len(cells)-1]
	isSource := len(tributaries[upstream]) == 0
	d.waterTraces = append(d.waterTraces, hexgrid.GridTrace{
		Start:        cells[0],
		Path:         latticepath.CompressPath(cells),
		Lines:        1,
		HideTerminal: !isSource,
	})
}
