package drainage

import (
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radius scales below are fractions of the pitch, because the generator
// renders with hexgrid.Options.ComponentRadius set to the pitch.
const (
	// confluenceRadiusScale is the radius scale of the components where
	// channels join.
	confluenceRadiusScale = 0.32
	// outletRadiusScalePerStep is the radius scale of an outlet's component
	// for each lattice step between drainage cells. The outlet then grows with
	// the space around it.
	outletRadiusScalePerStep = 0.4
	// maxOutletRadiusScale is the largest radius scale of an outlet's
	// component. The canvas margin of one pitch leaves room for it.
	maxOutletRadiusScale = 0.9
)

// network holds the channels of a terrain and their stream orders.
type network struct {
	// channels lists the cells that hold a channel, in the flood order of the
	// terrain. A cell holds a channel if at least o.ChannelThreshold cells
	// drain through it.
	channels []hexgrid.GridPosition
	// tributaries maps each channel cell to the channel cells that drain into
	// it.
	tributaries map[hexgrid.GridPosition][]hexgrid.GridPosition
	// order maps each channel cell to its Strahler stream order. A source has
	// order 1. Where two or more channels of the highest order among a cell's
	// tributaries meet, the order increases by one. Otherwise, the cell keeps
	// the highest order of its tributaries.
	order map[hexgrid.GridPosition]int
	// maxOrder is the highest order of any channel cell.
	maxOrder int
	// mainStem records the cells on the main stems that use the accent
	// color. The main stem of a basin starts at its outlet and follows the
	// tributary that carries the most flow at each confluence, until it
	// reaches a source.
	mainStem map[hexgrid.GridPosition]bool
	// reaches lists the stretches of channel between two nodes. A node is an
	// outlet, a source, or a confluence, where two or more channels join.
	reaches []reach
}

// reach is a stretch of channel without a confluence. It runs upstream, so
// that its first cell is the node that the reach drains into.
type reach struct {
	// cells lists the drainage cells of the reach, from the downstream node to
	// the upstream node.
	cells []hexgrid.GridPosition
	// order is the Strahler order of the reach's channel.
	order int
}

// newNetwork finds the channels of t and divides them into reaches.
func newNetwork(t terrain) network {
	n := network{
		tributaries: make(map[hexgrid.GridPosition][]hexgrid.GridPosition),
		order:       make(map[hexgrid.GridPosition]int),
		mainStem:    make(map[hexgrid.GridPosition]bool),
	}
	isChannel := func(cell hexgrid.GridPosition) bool {
		return t.flow[cell] >= t.o.ChannelThreshold
	}
	for _, cell := range t.order {
		if !isChannel(cell) {
			continue
		}
		n.channels = append(n.channels, cell)
		for _, source := range t.upstream[cell] {
			if isChannel(source) {
				n.tributaries[cell] = append(n.tributaries[cell], source)
			}
		}
	}

	// The reverse flood order visits every cell after its tributaries.
	for _, cell := range slices.Backward(n.channels) {
		highest, count := 0, 0
		for _, tributary := range n.tributaries[cell] {
			switch order := n.order[tributary]; {
			case order > highest:
				highest, count = order, 1
			case order == highest:
				count++
			}
		}
		switch {
		case highest == 0:
			n.order[cell] = 1
		case count >= 2:
			n.order[cell] = highest + 1
		default:
			n.order[cell] = highest
		}
		n.maxOrder = max(n.maxOrder, n.order[cell])
	}

	for _, outlet := range t.outlets {
		if isChannel(outlet) {
			n.collectReaches(outlet)
		}
	}

	// The largest basins have the accented main stems.
	outlets := slices.Clone(t.outlets)
	slices.SortStableFunc(outlets, func(a, b hexgrid.GridPosition) int { return t.flow[b] - t.flow[a] })
	for _, outlet := range outlets[:min(t.o.AccentRivers, len(outlets))] {
		for _, cell := range n.stem(t, outlet) {
			n.mainStem[cell] = true
		}
	}
	return n
}

// stem returns the cells of the main stem that ends at the outlet, from the
// outlet to the source. It returns nil if the outlet holds no channel.
func (n network) stem(t terrain, outlet hexgrid.GridPosition) []hexgrid.GridPosition {
	if t.flow[outlet] < t.o.ChannelThreshold {
		return nil
	}
	stem := []hexgrid.GridPosition{outlet}
	for {
		tributaries := n.tributaries[stem[len(stem)-1]]
		if len(tributaries) == 0 {
			return stem
		}
		stem = append(stem, slices.MaxFunc(tributaries, func(a, b hexgrid.GridPosition) int { return t.flow[a] - t.flow[b] }))
	}
}

// collectReaches adds the reaches upstream of the node at cell, in depth-first
// order.
func (n *network) collectReaches(node hexgrid.GridPosition) {
	for _, first := range n.tributaries[node] {
		cells := []hexgrid.GridPosition{node, first}
		for len(n.tributaries[cells[len(cells)-1]]) == 1 {
			cells = append(cells, n.tributaries[cells[len(cells)-1]][0])
		}
		n.reaches = append(n.reaches, reach{cells: cells, order: n.order[first]})
		n.collectReaches(cells[len(cells)-1])
	}
}

// layer holds the components and traces that share one color.
type layer struct {
	components []hexgrid.GridComponent
	traces     []hexgrid.GridTrace
	// placed records the positions that hold a component of this layer.
	placed map[hexgrid.GridPosition]bool
}

// drawing is a drainage network before rendering.
type drawing struct {
	// Base holds the channels in the base color, and Accent holds the
	// channels in the accent color.
	Base   layer
	Accent layer
	// Regions holds the land that the channels drain, if the tiles show it.
	Regions []hexgrid.Region
	// Facts holds what a frame tells about the design.
	Facts []hexgrid.FrameField
}

// draw converts the reaches of n into traces and components. Each reach becomes
// one trace that starts at the component of its downstream node. A trace that
// reaches a confluence ends at the confluence's component. A trace that reaches
// a source ends at a terminal pad, unless it is on an accented main stem. An
// accent trace must end at a component, so the source of a main stem holds a
// small component instead of a terminal pad.
func (n network) draw(t terrain) drawing {
	d := drawing{
		Base:   layer{placed: make(map[hexgrid.GridPosition]bool)},
		Accent: layer{placed: make(map[hexgrid.GridPosition]bool)},
	}
	outlets := make(map[hexgrid.GridPosition]bool, len(t.outlets))
	for _, outlet := range t.outlets {
		outlets[outlet] = true
	}
	// nodeComponent returns the component that marks an outlet, a confluence,
	// or the source of a main stem.
	nodeComponent := func(cell hexgrid.GridPosition) hexgrid.GridComponent {
		if outlets[cell] {
			return hexgrid.GridComponent{
				Position:    cell,
				Style:       hexgrid.ComponentStyleTriple,
				RadiusScale: min(outletRadiusScalePerStep*float64(t.o.ChannelStep), maxOutletRadiusScale),
			}
		}
		// A confluence where the stream order increases has a double outline.
		style := hexgrid.ComponentStyleSingle
		if n.ordersIncreaseAt(cell) {
			style = hexgrid.ComponentStyleDouble
		}
		return hexgrid.GridComponent{Position: cell, Style: style, RadiusScale: confluenceRadiusScale}
	}

	for _, r := range n.reaches {
		downstream, upstream := r.cells[0], r.cells[len(r.cells)-1]
		accent := n.mainStem[r.cells[1]]
		l := &d.Base
		if accent {
			l = &d.Accent
		}
		l.addComponent(nodeComponent(downstream))
		isSource := len(n.tributaries[upstream]) == 0
		hideTerminal := !isSource || accent
		if hideTerminal {
			l.addComponent(nodeComponent(upstream))
		}
		path := expandCells(r.cells, t.o.ChannelStep)
		l.traces = append(l.traces, hexgrid.GridTrace{
			Start:        downstream,
			Path:         latticepath.CompressPath(path),
			Lines:        n.lineCount(r.order, t.o.MaxLines),
			HideTerminal: hideTerminal,
		})
	}
	d.hideCoveredComponents()
	return d
}

// hideCoveredComponents turns every base component that the accent layer also
// holds into a hidden anchor. The accent layer then draws the component alone,
// so that the base glow does not mix with the accent glow on it, and the base
// traces still start and end at it.
func (d *drawing) hideCoveredComponents() {
	for i, c := range d.Base.components {
		if d.Accent.placed[c.Position] {
			d.Base.components[i].Hidden = true
		}
	}
}

// ordersIncreaseAt reports whether the stream order of the channel at cell is
// higher than the order of each of its tributaries.
func (n network) ordersIncreaseAt(cell hexgrid.GridPosition) bool {
	tributaries := n.tributaries[cell]
	if len(tributaries) < 2 {
		return false
	}
	for _, tributary := range tributaries {
		if n.order[tributary] >= n.order[cell] {
			return false
		}
	}
	return true
}

// lineCount returns the number of parallel traces for a channel of the given
// order. The highest order of the network has maxLines traces, and each lower
// order has one trace fewer, down to one trace.
func (n network) lineCount(order, maxLines int) int {
	return max(1, maxLines-(n.maxOrder-order))
}

// addComponent adds c to l unless l already has a component at its position.
func (l *layer) addComponent(c hexgrid.GridComponent) {
	if l.placed[c.Position] {
		return
	}
	l.placed[c.Position] = true
	l.components = append(l.components, c)
}

// expandCells returns every lattice position along a path of drainage cells,
// whose neighboring cells are step positions apart along a lattice line.
func expandCells(cells []hexgrid.GridPosition, step int) []hexgrid.GridPosition {
	path := []hexgrid.GridPosition{cells[0]}
	for i := 1; i < len(cells); i++ {
		d := cells[i].Sub(cells[i-1])
		unit := hexgrid.GridPosition{Q: d.Q / step, R: d.R / step}
		for range step {
			path = append(path, path[len(path)-1].Add(unit))
		}
	}
	return path
}
