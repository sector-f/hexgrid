package dendrite

import (
	"cmp"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radius scales below are fractions of the pitch, because the generator
// renders with hexgrid.Options.ComponentRadius set to the pitch.
const (
	// forkRadiusScale is the radius scale of the components where a branch
	// forks.
	forkRadiusScale = 0.32
	// rootRadiusScalePerStep is the radius scale of a root's component for
	// each lattice step between growth cells. The root then grows with the
	// space around it.
	rootRadiusScalePerStep = 0.4
	// maxRootRadiusScale is the largest radius scale of a root's component.
	// The canvas margin of one pitch leaves room for it.
	maxRootRadiusScale = 0.9
)

// network holds the branches of the trees that the generator draws and their
// Strahler orders.
type network struct {
	// kept reports whether the generator draws each cell. It draws a cell if
	// the cell and the cells beyond it, away from the root, number at least
	// o.BranchThreshold. A parent always has more such cells than its child,
	// so the drawn cells of each tree form a smaller tree with the same root.
	kept []bool
	// children maps each drawn cell to its drawn children, in the order in
	// which they joined the tree.
	children [][]int
	// order maps each drawn cell to its Strahler order. A tip has order 1.
	// Where two or more children have the highest order among a cell's
	// children, the cell's order is one higher. Otherwise, the cell keeps the
	// highest order of its children.
	order []int
	// maxOrder is the highest order of any drawn cell.
	maxOrder int
	// main reports whether each cell is on a main branch that uses the accent
	// color. The main branch of a tree runs from the root to the drawn tip
	// that is the most steps away from the root.
	main []bool
	// reaches lists the stretches of branch between two nodes. A node is a
	// root, a tip, or a fork, where a cell has two or more drawn children.
	reaches []reach
}

// reach is a stretch of branch without a fork. It runs away from the root, so
// that its first cell is the node closer to the root.
type reach struct {
	// cells lists the cells of the reach, from the node closer to the root to
	// the node farther from it.
	cells []int
	// order is the Strahler order of the reach's branch.
	order int
}

// newNetwork prunes the trees, computes the Strahler orders, picks the main
// branches, and divides the drawn cells into reaches.
func newNetwork(l *lattice, t *tree) network {
	cellCount := len(l.cells)
	n := network{
		kept:     make([]bool, cellCount),
		children: make([][]int, cellCount),
		order:    make([]int, cellCount),
		main:     make([]bool, cellCount),
	}

	// The reverse of the joining order visits every cell after its children.
	size := make([]int, cellCount)
	for _, cell := range slices.Backward(t.order) {
		size[cell]++
		if parent := t.parent[cell]; parent >= 0 {
			size[parent] += size[cell]
		}
	}
	for _, cell := range t.order {
		n.kept[cell] = size[cell] >= l.o.BranchThreshold
		if parent := t.parent[cell]; n.kept[cell] && parent >= 0 {
			n.children[parent] = append(n.children[parent], cell)
		}
	}

	for _, cell := range slices.Backward(t.order) {
		if !n.kept[cell] {
			continue
		}
		highest, count := 0, 0
		for _, child := range n.children[cell] {
			switch order := n.order[child]; {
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

	n.markMainBranches(l, t, size)
	for _, root := range t.roots {
		n.collectReaches(root)
	}
	return n
}

// markMainBranches marks the main branches of the o.AccentTrees largest trees.
// A tree's size is its number of cells, and the main branch runs from the root
// to the drawn tip that is the most steps away from the root. Among tips at
// the same depth, the one that joined the tree first wins.
func (n *network) markMainBranches(l *lattice, t *tree, size []int) {
	depth := make([]int, len(l.cells))
	rootOf := make([]int, len(l.cells))
	deepest := make(map[int]int)
	for _, cell := range t.order {
		parent := t.parent[cell]
		if parent < 0 {
			rootOf[cell] = cell
			deepest[cell] = cell
			continue
		}
		depth[cell] = depth[parent] + 1
		rootOf[cell] = rootOf[parent]
		if n.kept[cell] && depth[cell] > depth[deepest[rootOf[cell]]] {
			deepest[rootOf[cell]] = cell
		}
	}

	roots := slices.Clone(t.roots)
	slices.SortStableFunc(roots, func(a, b int) int { return cmp.Compare(size[b], size[a]) })
	for _, root := range roots[:min(l.o.AccentTrees, len(roots))] {
		// A tree whose root has no drawn child has no main branch.
		if len(n.children[root]) == 0 {
			continue
		}
		for cell := deepest[root]; cell >= 0; cell = t.parent[cell] {
			n.main[cell] = true
		}
	}
}

// collectReaches adds the reaches beyond the node at cell, in depth-first
// order.
func (n *network) collectReaches(node int) {
	for _, first := range n.children[node] {
		cells := []int{node, first}
		for len(n.children[cells[len(cells)-1]]) == 1 {
			cells = append(cells, n.children[cells[len(cells)-1]][0])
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

// drawing is a set of trees before rendering.
type drawing struct {
	// Base holds the branches in the base color, and Accent holds the main
	// branches in the accent color.
	Base   layer
	Accent layer
	// Regions holds the regions that the background tiles show, if any.
	Regions []hexgrid.Region
	// Facts holds what a frame tells about the design.
	Facts []hexgrid.FrameField
}

// draw converts the reaches of n into traces and components. Each reach becomes
// one trace that starts at the component of the node closer to the root. A
// trace that reaches a fork ends at the fork's component. A trace that reaches
// a tip ends at a terminal pad, unless it is on a main branch. An accent trace
// must end at a component, so the tip of a main branch holds a small component
// instead of a terminal pad.
func (n network) draw(l *lattice, t *tree) drawing {
	d := drawing{
		Base:   layer{placed: make(map[hexgrid.GridPosition]bool)},
		Accent: layer{placed: make(map[hexgrid.GridPosition]bool)},
	}
	// nodeComponent returns the component that marks a root, a fork, or the
	// tip of a main branch.
	nodeComponent := func(cell int) hexgrid.GridComponent {
		position := l.cells[cell]
		if t.parent[cell] < 0 {
			return hexgrid.GridComponent{
				Position:    position,
				Style:       hexgrid.ComponentStyleTriple,
				RadiusScale: min(rootRadiusScalePerStep*float64(l.o.GrowthStep), maxRootRadiusScale),
			}
		}
		// A fork where the Strahler order increases has a double outline.
		style := hexgrid.ComponentStyleSingle
		if n.ordersIncreaseAt(cell) {
			style = hexgrid.ComponentStyleDouble
		}
		return hexgrid.GridComponent{Position: position, Style: style, RadiusScale: forkRadiusScale}
	}

	for _, r := range n.reaches {
		near, far := r.cells[0], r.cells[len(r.cells)-1]
		accent := n.main[r.cells[1]]
		ly := &d.Base
		if accent {
			ly = &d.Accent
		}
		ly.addComponent(nodeComponent(near))
		isTip := len(n.children[far]) == 0
		hideTerminal := !isTip || accent
		if hideTerminal {
			ly.addComponent(nodeComponent(far))
		}
		path := make([]hexgrid.GridPosition, 0, len(r.cells))
		for _, cell := range r.cells {
			path = append(path, l.cells[cell])
		}
		ly.traces = append(ly.traces, hexgrid.GridTrace{
			Start:        l.cells[near],
			Path:         latticepath.CompressPath(expandCells(path, l.o.GrowthStep)),
			Lines:        n.lineCount(r.order, l.o.MaxLines),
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

// ordersIncreaseAt reports whether the Strahler order at cell is higher than
// the order of each of its children.
func (n network) ordersIncreaseAt(cell int) bool {
	children := n.children[cell]
	if len(children) < 2 {
		return false
	}
	for _, child := range children {
		if n.order[child] >= n.order[cell] {
			return false
		}
	}
	return true
}

// lineCount returns the number of parallel traces for a branch of the given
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

// expandCells returns every lattice position along a path of growth cells,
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
