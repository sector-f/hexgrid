package vault

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radius scales below are fractions of the pitch, because the generator
// renders with hexgrid.Options.ComponentRadius set to the pitch.
const (
	// gateRadiusScale is the radius scale of the gates.
	gateRadiusScale = 0.42
	// towerRadiusScale is the radius scale of the towers at the corners of
	// the walls. The towers are the smallest components that a wall or a
	// trunk line ends at.
	towerRadiusScale = 0.36
	// junctionRadiusScale is the radius scale of the components where three or
	// more corridors meet.
	junctionRadiusScale = 0.26
	// portRadiusScale is the radius scale of the access port where the
	// intrusion route starts.
	portRadiusScale = 0.5
	// coreRadiusScalePerStep is the radius scale of a core for each lattice
	// step between corridor cells, so that the core grows with the space
	// around it.
	coreRadiusScalePerStep = 0.6
	// maxCoreRadiusScale is the largest radius scale of a core.
	maxCoreRadiusScale = 1.4
)

// layer holds the components and traces that share one color.
type layer struct {
	components []hexgrid.GridComponent
	traces     []hexgrid.GridTrace
	// placed records the positions that hold a component of this layer.
	placed map[hexgrid.GridPosition]bool
}

// addComponent adds a component to l unless l already has a component at its
// position.
func (l *layer) addComponent(position hexgrid.GridPosition, style hexgrid.ComponentStyle, scale float64) {
	if l.placed[position] {
		return
	}
	l.placed[position] = true
	l.components = append(l.components, hexgrid.GridComponent{Position: position, Style: style, RadiusScale: scale})
}

// addTrace adds a trace along path to l. The trace hides its terminal pad if
// the end of path holds a component of l.
func (l *layer) addTrace(path []hexgrid.GridPosition, lines int) {
	l.traces = append(l.traces, hexgrid.GridTrace{
		Start:        path[0],
		Path:         latticepath.CompressPath(path),
		Lines:        lines,
		HideTerminal: l.placed[path[len(path)-1]],
	})
}

// drawing is a vault map before rendering.
type drawing struct {
	// Base holds the walls, the corridors, the trunk lines, and their
	// components. Accent holds the intrusion route and its components.
	Base   layer
	Accent layer
}

// draw converts the vaults, the corridors, and the outside paths into
// components and traces.
func draw(l *lattice, vaults []vault, m maze, out outside) drawing {
	d := drawing{
		Base:   layer{placed: make(map[hexgrid.GridPosition]bool)},
		Accent: layer{placed: make(map[hexgrid.GridPosition]bool)},
	}
	step := l.o.CorridorStep
	coreScale := min(coreRadiusScalePerStep*float64(step), maxCoreRadiusScale)

	// nodes records the corridor cells where a corridor trace starts or ends
	// at a component: the cores, the gates, and the junctions.
	nodes := make(map[hexgrid.GridPosition]bool)
	for _, v := range vaults {
		d.Base.addComponent(v.center, hexgrid.ComponentStyleTriple, coreScale)
		nodes[v.center] = true
		for k, radius := range v.walls {
			splits := make(map[hexgrid.GridPosition]bool)
			for _, g := range v.gates[k] {
				d.Base.addComponent(g.cell, hexgrid.ComponentStyleDouble, gateRadiusScale)
				nodes[g.cell] = true
				splits[g.cell] = true
			}
			for i, cell := range l.ringCells(v.center, radius) {
				if i%radius == 0 {
					d.Base.addComponent(cell, hexgrid.ComponentStyleSingle, towerRadiusScale)
					splits[cell] = true
				}
			}
			drawWall(&d.Base, ring(v.center, radius*step, 1), splits, l.o.WallLines)
		}
	}
	for _, cell := range l.cells {
		if len(m.links[cell]) >= 3 && !nodes[cell] {
			d.Base.addComponent(cell, hexgrid.ComponentStyleSingle, junctionRadiusScale)
			nodes[cell] = true
		}
	}

	onRoute := make(map[[2]hexgrid.GridPosition]bool)
	for i := 1; i < len(out.route); i++ {
		onRoute[[2]hexgrid.GridPosition{out.route[i-1], out.route[i]}] = true
		onRoute[[2]hexgrid.GridPosition{out.route[i], out.route[i-1]}] = true
	}
	// copyToAccent adds to the accent layer the base component at position.
	copyToAccent := func(position hexgrid.GridPosition) {
		for _, c := range d.Base.components {
			if c.Position == position {
				d.Accent.addComponent(c.Position, c.Style, c.RadiusScale)
				return
			}
		}
	}

	for _, path := range corridorPaths(l, m, nodes) {
		target := &d.Base
		if onRoute[[2]hexgrid.GridPosition{path[0], path[1]}] {
			target = &d.Accent
			copyToAccent(path[0])
			copyToAccent(path[len(path)-1])
		}
		target.addTrace(expandCells(path, step), 1)
	}

	if out.entry != nil {
		port := out.entry[len(out.entry)-1]
		copyToAccent(out.entry[0])
		d.Accent.addComponent(port, hexgrid.ComponentStyleTriple, portRadiusScale)
		d.Accent.addTrace(expandCells(out.entry, step), 1)
	}
	for _, trunk := range out.trunks {
		d.Base.addTrace(expandCells(trunk, step), l.o.TrunkLines)
	}
	for _, stub := range out.stubs {
		d.Base.addTrace(expandCells(stub, step), 1)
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

// drawWall adds the traces of a wall to l. The positions of ringPositions run
// around the wall in order, and the wall is split into one trace between each
// pair of consecutive positions that splits holds.
func drawWall(l *layer, ringPositions []hexgrid.GridPosition, splits map[hexgrid.GridPosition]bool, lines int) {
	first := 0
	for !splits[ringPositions[first]] {
		first++
	}
	n := len(ringPositions)
	path := []hexgrid.GridPosition{ringPositions[first]}
	for i := 1; i <= n; i++ {
		position := ringPositions[(first+i)%n]
		path = append(path, position)
		if splits[position] {
			l.addTrace(path, lines)
			path = []hexgrid.GridPosition{position}
		}
	}
}

// corridorPaths divides the corridors into paths that start at a node. Each
// path ends at the next node or at a dead end, and it passes only through
// cells that have exactly two corridors.
func corridorPaths(l *lattice, m maze, nodes map[hexgrid.GridPosition]bool) [][]hexgrid.GridPosition {
	visited := make(map[[2]hexgrid.GridPosition]bool)
	var paths [][]hexgrid.GridPosition
	for _, start := range l.cells {
		if !nodes[start] {
			continue
		}
		for _, first := range m.links[start] {
			if visited[[2]hexgrid.GridPosition{start, first}] {
				continue
			}
			path := []hexgrid.GridPosition{start, first}
			for {
				a, b := path[len(path)-2], path[len(path)-1]
				visited[[2]hexgrid.GridPosition{a, b}] = true
				visited[[2]hexgrid.GridPosition{b, a}] = true
				if nodes[b] || len(m.links[b]) != 2 {
					break
				}
				next := m.links[b][0]
				if next == a {
					next = m.links[b][1]
				}
				path = append(path, next)
			}
			paths = append(paths, path)
		}
	}
	return paths
}

// expandCells returns every lattice position along a path of corridor cells,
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
