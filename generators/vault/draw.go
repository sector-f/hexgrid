package vault

import (
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radius scales below are fractions of the pitch, because the generator
// renders with hexgrid.Options.ComponentRadius set to the pitch.
const (
	// gateRadiusScale is the radius scale of the sockets where the trunk
	// lines and the pad traces meet the outer walls.
	gateRadiusScale = 0.42
	// towerRadiusScale is the radius scale of the towers at the corners of
	// the walls. The towers are the smallest components that a wall or a
	// trunk line ends at.
	towerRadiusScale = 0.36
	// postRadiusScale is the radius scale of the posts at the ends of an
	// opening in a wall.
	postRadiusScale = towerRadiusScale
	// anchorRadiusScale is the radius scale of the hidden components at the
	// ends of the maze walls that no visible component marks, such as the
	// cells where a maze wall meets a vault wall.
	anchorRadiusScale = 0.06
	// junctionRadiusScale is the radius scale of the components where three or
	// more maze walls meet.
	junctionRadiusScale = 0.26
	// portRadiusScale is the radius scale of the access port on the canvas
	// edge where an intrusion route enters the map.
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

// addAnchor adds a hidden component at position unless l already has a
// component there. A trace can start and end at the anchor, and the anchor is
// small enough that the trace reaches the wall that it meets.
func (l *layer) addAnchor(position hexgrid.GridPosition) {
	if l.placed[position] {
		return
	}
	l.placed[position] = true
	l.components = append(l.components, hexgrid.GridComponent{Position: position, Style: hexgrid.ComponentStyleSingle, RadiusScale: anchorRadiusScale, Hidden: true})
}

// addTrace adds a trace along path to l. The trace hides its terminal pad if
// hide is true or if the end of path holds a component of l.
func (l *layer) addTrace(path []hexgrid.GridPosition, lines int, hide bool) {
	l.traces = append(l.traces, hexgrid.GridTrace{
		Start:        path[0],
		Path:         latticepath.CompressPath(path),
		Lines:        lines,
		HideTerminal: hide || l.placed[path[len(path)-1]],
	})
}

// drawing is a vault map before rendering.
type drawing struct {
	// Base holds the walls, the trunk lines, the pad traces, and their
	// components. Accent holds the intrusion routes and their components.
	Base   layer
	Accent layer
}

// draw converts the vaults, the maze, and the outside paths into components
// and traces.
func draw(l *lattice, vaults []vault, m maze, out outside) drawing {
	d := drawing{
		Base:   layer{placed: make(map[hexgrid.GridPosition]bool)},
		Accent: layer{placed: make(map[hexgrid.GridPosition]bool)},
	}
	step := l.o.CorridorStep
	coreScale := min(coreRadiusScalePerStep*float64(step), maxCoreRadiusScale)

	// onWall records the corridor cells on the vault walls, where the maze
	// walls can end.
	onWall := make(map[hexgrid.GridPosition]bool)
	for _, v := range vaults {
		d.Base.addComponent(v.center, hexgrid.ComponentStyleTriple, coreScale)
		for k, radius := range v.walls {
			cells := l.ringCells(v.center, radius)
			splits := make(map[hexgrid.GridPosition]bool)
			for i, cell := range cells {
				onWall[cell] = true
				if out.sockets[cell] {
					d.Base.addComponent(cell, hexgrid.ComponentStyleDouble, gateRadiusScale)
					splits[cell] = true
				}
				if i%radius == 0 {
					d.Base.addComponent(cell, hexgrid.ComponentStyleSingle, towerRadiusScale)
					splits[cell] = true
				}
			}
			for _, g := range v.gates[k] {
				for _, post := range []hexgrid.GridPosition{g.a, g.b} {
					d.Base.addComponent(post, hexgrid.ComponentStyleSingle, postRadiusScale)
					splits[post] = true
				}
			}
			drawWall(&d.Base, cells, step, splits, m.open, l.o.WallLines)
		}
	}

	drawMazeWalls(&d.Base, m.walls(), onWall, step)

	for _, trunk := range out.trunks {
		d.Base.addTrace(expandCells(trunk, step), l.o.TrunkLines, false)
	}
	for _, pad := range out.pads {
		d.Base.addTrace(expandCells(pad, step), 1, false)
	}

	for _, route := range out.intrusions {
		core := vaults[route.target].center
		port := route.path[len(route.path)-1]
		d.Accent.addComponent(core, hexgrid.ComponentStyleTriple, coreScale)
		d.Accent.addComponent(port, hexgrid.ComponentStyleTriple, portRadiusScale)
		d.Accent.addTrace(route.path, 1, false)
	}
	d.hideCoveredComponents()
	return d
}

// hideCoveredComponents turns every base component that the accent layer also
// holds into a hidden anchor. The accent layer then draws the component alone,
// so that the base glow does not mix with the accent glow on it.
func (d *drawing) hideCoveredComponents() {
	for i, c := range d.Base.components {
		if d.Accent.placed[c.Position] {
			d.Base.components[i].Hidden = true
		}
	}
}

// drawWall adds the traces of a vault wall to l. The corridor cells of cells
// run around the wall in order. drawWall splits the wall into one trace
// between each pair of consecutive cells that splits holds, and it leaves out
// the ring edges that open holds.
func drawWall(l *layer, cells []hexgrid.GridPosition, step int, splits map[hexgrid.GridPosition]bool, open map[edge]bool, lines int) {
	first := 0
	for !splits[cells[first]] {
		first++
	}
	n := len(cells)
	path := []hexgrid.GridPosition{cells[first]}
	for i := 1; i <= n; i++ {
		previous, cell := cells[(first+i-1)%n], cells[(first+i)%n]
		if open[makeEdge(previous, cell)] {
			// Both ends of an opening are splits, so the path holds only
			// the previous cell here.
			path = []hexgrid.GridPosition{cell}
			continue
		}
		path = append(path, cell)
		if splits[cell] {
			l.addTrace(expandCells(path, step), lines, false)
			path = []hexgrid.GridPosition{cell}
		}
	}
}

// drawMazeWalls adds the walls of the maze to l as single traces. Each trace
// runs between two nodes, which are the cells on a vault wall, the cells where
// three or more maze walls meet, and the free ends of the maze walls. A small
// component marks each cell where three or more maze walls meet, and a
// terminal pad marks each free end.
func drawMazeWalls(l *layer, walls []edge, onWall map[hexgrid.GridPosition]bool, step int) {
	links := make(map[hexgrid.GridPosition][]hexgrid.GridPosition)
	var cells []hexgrid.GridPosition
	for _, e := range walls {
		for _, cell := range e {
			if len(links[cell]) == 0 {
				cells = append(cells, cell)
			}
		}
		links[e[0]] = append(links[e[0]], e[1])
		links[e[1]] = append(links[e[1]], e[0])
	}
	isNode := func(cell hexgrid.GridPosition) bool { return onWall[cell] || len(links[cell]) != 2 }
	isFreeEnd := func(cell hexgrid.GridPosition) bool { return !onWall[cell] && len(links[cell]) == 1 }
	for _, cell := range cells {
		if !onWall[cell] && len(links[cell]) >= 3 {
			l.addComponent(cell, hexgrid.ComponentStyleSingle, junctionRadiusScale)
		}
	}

	visited := make(map[edge]bool)
	for _, start := range cells {
		if !isNode(start) {
			continue
		}
		for _, first := range links[start] {
			if visited[makeEdge(start, first)] {
				continue
			}
			path := []hexgrid.GridPosition{start, first}
			for {
				a, b := path[len(path)-2], path[len(path)-1]
				visited[makeEdge(a, b)] = true
				if isNode(b) {
					break
				}
				next := links[b][0]
				if next == a {
					next = links[b][1]
				}
				path = append(path, next)
			}
			// The terminal pad goes on a free end.
			if isFreeEnd(path[0]) && !isFreeEnd(path[len(path)-1]) {
				slices.Reverse(path)
			}
			end := path[len(path)-1]
			l.addAnchor(path[0])
			if !isFreeEnd(end) {
				l.addAnchor(end)
			}
			l.addTrace(expandCells(path, step), 1, !isFreeEnd(end))
		}
	}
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
