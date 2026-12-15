package hive

import (
	"cmp"
	"context"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const sqrt3 = 1.7320508075688772935

const (
	// seedCandidates is the number of random cells that placeSeeds compares
	// when it chooses each seed.
	seedCandidates = 12
	// clusterGap is the smallest number of lattice steps between the cells of
	// two different clusters. A gap of 3 leaves at least two empty cells
	// between the clusters, so that a ribbon always has room to run.
	clusterGap = 3
	// growthCandidates is the number of frontier cells that a growing patch
	// compares each time it grows by one cell. The patch takes the candidate
	// with the most neighbors in the patch, which keeps the patch compact.
	growthCandidates = 4
	// maxHoneyPatches is the greatest number of patches in a honey cluster.
	maxHoneyPatches = 3
)

// style selects how the generator draws the cells of a cluster.
type style int

const (
	styleHoney style = iota
	styleHalftone
)

func (s style) String() string {
	return [...]string{"honey", "halftone"}[s]
}

// cluster is one blob of neighboring cells.
type cluster struct {
	style style
	// cells lists the cells of the cluster in the order in which they joined
	// it, so the seed comes first.
	cells []hexgrid.GridPosition
	// target is the number of cells that the cluster grows to if it has room.
	target int
	// frontier lists the cells next to the cluster that it may grow into. It
	// can hold cells that are no longer free, which growOnce skips.
	frontier []hexgrid.GridPosition
	// entries lists the rim cells where a ribbon ends at the cluster.
	entries []hexgrid.GridPosition
}

// hive holds the state of one generation.
type hive struct {
	o   Options
	rng *rand.Rand
	// cells lists the lattice positions on the canvas, ordered by R and then
	// by Q, so that every loop over them is deterministic.
	cells    []hexgrid.GridPosition
	onCanvas map[hexgrid.GridPosition]bool
	clusters []*cluster
	// owner maps each cell of a cluster to the cluster's index in clusters.
	owner map[hexgrid.GridPosition]int
	// cell maps each cell of a cluster to the component that draws it.
	cell map[hexgrid.GridPosition]hexgrid.GridComponent
	// infected holds the cells that the accent layer draws.
	infected map[hexgrid.GridPosition]bool
	// used holds the cells that a trace passes through or ends at.
	used   map[hexgrid.GridPosition]bool
	traces []hexgrid.GridTrace
	// ribbons lists the pairs of clusters, by index, that a ribbon connects.
	ribbons [][2]int
	// pads lists the cell outlines where the loops start and end, and isPad
	// holds their positions.
	pads  []hexgrid.GridComponent
	isPad map[hexgrid.GridPosition]bool
}

// newHive finds the lattice positions on the canvas. Every position keeps a
// margin of one pitch from the canvas edge, so that its hexagon lies inside
// the canvas.
func newHive(o Options, rng *rand.Rand) *hive {
	h := &hive{
		o:        o,
		rng:      rng,
		onCanvas: make(map[hexgrid.GridPosition]bool),
		owner:    make(map[hexgrid.GridPosition]int),
		cell:     make(map[hexgrid.GridPosition]hexgrid.GridComponent),
		infected: make(map[hexgrid.GridPosition]bool),
		used:     make(map[hexgrid.GridPosition]bool),
		isPad:    make(map[hexgrid.GridPosition]bool),
	}
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch) {
		h.cells = append(h.cells, hexgrid.GridPosition{Q: c.Q, R: c.R})
	}
	slices.SortFunc(h.cells, func(a, b hexgrid.GridPosition) int {
		return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
	})
	for _, c := range h.cells {
		h.onCanvas[c] = true
	}
	return h
}

// free reports whether p is on the canvas and holds neither a cluster cell nor
// a trace.
func (h *hive) free(p hexgrid.GridPosition) bool {
	_, owned := h.owner[p]
	return h.onCanvas[p] && !owned && !h.used[p]
}

// inCluster reports whether p belongs to the cluster with the given index.
func (h *hive) inCluster(index int, p hexgrid.GridPosition) bool {
	owner, owned := h.owner[p]
	return owned && owner == index
}

// canJoin reports whether the cluster with the given index can grow into p.
// The cell must be free, and no cell of another cluster may be closer than
// clusterGap steps.
func (h *hive) canJoin(index int, p hexgrid.GridPosition) bool {
	if !h.free(p) {
		return false
	}
	for q := -clusterGap + 1; q < clusterGap; q++ {
		for r := -clusterGap + 1; r < clusterGap; r++ {
			near := p.Add(hexgrid.GridPosition{Q: q, R: r})
			if near.DistanceTo(p) >= clusterGap {
				continue
			}
			if other, owned := h.owner[near]; owned && other != index {
				return false
			}
		}
	}
	return true
}

// placeSeeds chooses up to o.ClusterCount well-separated seed cells. The method
// uses Mitchell's best-candidate algorithm: for each seed, it draws
// seedCandidates random cells and keeps the one that is farthest from the
// seeds chosen so far. The first o.LargeClusters seeds start large clusters.
func (h *hive) placeSeeds() {
	if len(h.cells) == 0 {
		return
	}
	for len(h.clusters) < h.o.ClusterCount {
		best, bestDistance := hexgrid.GridPosition{}, -1
		for range seedCandidates {
			candidate := h.cells[h.rng.Intn(len(h.cells))]
			if !h.canJoin(len(h.clusters), candidate) {
				continue
			}
			distance := math.MaxInt
			for _, c := range h.clusters {
				distance = min(distance, candidate.DistanceTo(c.cells[0]))
			}
			if distance > bestDistance {
				best, bestDistance = candidate, distance
			}
		}
		// No candidate had room for a new cluster, so the canvas is full.
		if bestDistance < 0 {
			return
		}
		h.addSeed(best, len(h.clusters) < h.o.LargeClusters)
	}
}

// addSeed starts a new cluster at p.
func (h *hive) addSeed(p hexgrid.GridPosition, large bool) {
	low, high := h.o.MinClusterCells, h.o.MaxClusterCells
	if large {
		low, high = h.o.MinLargeClusterCells, h.o.MaxLargeClusterCells
	}
	c := &cluster{style: h.chooseStyle(), target: low + h.rng.Intn(high-low+1)}
	h.clusters = append(h.clusters, c)
	h.join(len(h.clusters)-1, p)
}

// chooseStyle picks a cluster style at random in proportion to the weights in
// the options.
func (h *hive) chooseStyle() style {
	weights := []int{h.o.HoneyWeight, h.o.HalftoneWeight}
	total := 0
	for _, weight := range weights {
		total += weight
	}
	roll := h.rng.Intn(total)
	for i, weight := range weights {
		if roll < weight {
			return style(i)
		}
		roll -= weight
	}
	panic("unreachable")
}

// join adds p to the cluster with the given index, and it adds the neighbors
// of p to the cluster's frontier.
func (h *hive) join(index int, p hexgrid.GridPosition) {
	c := h.clusters[index]
	c.cells = append(c.cells, p)
	h.owner[p] = index
	for _, d := range latticepath.Directions {
		c.frontier = append(c.frontier, p.Add(d))
	}
}

// grow adds cells to the clusters by random accretion until each cluster
// reaches its target size or has no room left. The clusters take turns, one
// cell at a time, so that no cluster crowds out the others.
func (h *hive) grow(ctx context.Context) error {
	for {
		grew := false
		for index, c := range h.clusters {
			if len(c.cells) >= c.target {
				continue
			}
			if h.growOnce(index) {
				grew = true
			}
		}
		if !grew {
			return nil
		}
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
	}
}

// growOnce adds one cell to the cluster with the given index, and it reports
// false if the cluster has no room to grow. It draws up to growthCandidates
// cells from the frontier and takes the one with the most neighbors in the
// cluster.
func (h *hive) growOnce(index int) bool {
	c := h.clusters[index]
	best, bestNeighbors := hexgrid.GridPosition{}, -1
	for tries := 0; tries < growthCandidates && len(c.frontier) > 0; {
		i := h.rng.Intn(len(c.frontier))
		candidate := c.frontier[i]
		if !h.canJoin(index, candidate) {
			// The cell can never join the cluster later, so drop it.
			c.frontier[i] = c.frontier[len(c.frontier)-1]
			c.frontier = c.frontier[:len(c.frontier)-1]
			continue
		}
		tries++
		neighbors := 0
		for _, d := range latticepath.Directions {
			if h.inCluster(index, candidate.Add(d)) {
				neighbors++
			}
		}
		if neighbors > bestNeighbors {
			best, bestNeighbors = candidate, neighbors
		}
	}
	if bestNeighbors < 0 {
		return false
	}
	h.join(index, best)
	return true
}

// growPatch grows a compact patch of cells inside the cluster with the given
// index. The patch starts at the cells in starts and grows by random accretion
// until it holds target cells or fills the cluster.
func (h *hive) growPatch(index int, starts []hexgrid.GridPosition, target int) map[hexgrid.GridPosition]bool {
	patch := make(map[hexgrid.GridPosition]bool)
	var frontier []hexgrid.GridPosition
	add := func(p hexgrid.GridPosition) {
		patch[p] = true
		for _, d := range latticepath.Directions {
			frontier = append(frontier, p.Add(d))
		}
	}
	for _, p := range starts {
		add(p)
	}
	for len(patch) < target {
		best, bestNeighbors := hexgrid.GridPosition{}, -1
		for tries := 0; tries < growthCandidates && len(frontier) > 0; {
			i := h.rng.Intn(len(frontier))
			candidate := frontier[i]
			if patch[candidate] || !h.inCluster(index, candidate) {
				frontier[i] = frontier[len(frontier)-1]
				frontier = frontier[:len(frontier)-1]
				continue
			}
			tries++
			neighbors := 0
			for _, d := range latticepath.Directions {
				if patch[candidate.Add(d)] {
					neighbors++
				}
			}
			if neighbors > bestNeighbors {
				best, bestNeighbors = candidate, neighbors
			}
		}
		if bestNeighbors < 0 {
			break
		}
		add(best)
	}
	return patch
}

// isRim reports whether the cluster cell p has a neighbor outside its cluster.
func (h *hive) isRim(p hexgrid.GridPosition) bool {
	for _, d := range latticepath.Directions {
		if !h.inCluster(h.owner[p], p.Add(d)) {
			return true
		}
	}
	return false
}

// depths returns, for each cell of the cluster with the given index, the
// number of steps to the nearest rim cell. A rim cell has a depth of 0.
func (h *hive) depths(index int) map[hexgrid.GridPosition]int {
	depth := make(map[hexgrid.GridPosition]int)
	var queue []hexgrid.GridPosition
	for _, p := range h.clusters[index].cells {
		if h.isRim(p) {
			depth[p] = 0
			queue = append(queue, p)
		}
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range latticepath.Directions {
			next := p.Add(d)
			if _, seen := depth[next]; seen || !h.inCluster(index, next) {
				continue
			}
			depth[next] = depth[p] + 1
			queue = append(queue, next)
		}
	}
	return depth
}

// center returns the cell of the cluster with the given index that is nearest
// to the cluster's centroid.
func (h *hive) center(index int) hexgrid.GridPosition {
	o := h.o
	point := func(p hexgrid.GridPosition) geometry.Point {
		return gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Pitch, o.Orientation)
	}
	cells := h.clusters[index].cells
	var centroid geometry.Point
	for _, p := range cells {
		centroid.X += point(p).X / float64(len(cells))
		centroid.Y += point(p).Y / float64(len(cells))
	}
	return slices.MinFunc(cells, func(a, b hexgrid.GridPosition) int {
		pa, pb := point(a), point(b)
		return cmp.Compare(math.Hypot(pa.X-centroid.X, pa.Y-centroid.Y), math.Hypot(pb.X-centroid.X, pb.Y-centroid.Y))
	})
}

// styleCells chooses the component that draws each cell, according to the
// style of the cell's cluster. A honey cluster also gets a fringe.
func (h *hive) styleCells() {
	for index, c := range h.clusters {
		depth := h.depths(index)
		center := h.center(index)
		farthest := 0
		for _, p := range c.cells {
			farthest = max(farthest, p.DistanceTo(center))
		}
		var honey map[hexgrid.GridPosition]bool
		if c.style == styleHoney {
			honey = h.honeyCells(index)
		}
		for _, p := range c.cells {
			component := hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleFilled, RadiusScale: 1}
			switch c.style {
			case styleHoney:
				if !honey[p] {
					component.Style = hexgrid.ComponentStyleSingle
				}
				if depth[p] < h.o.FringeRings {
					// The rim cells are the smallest, and each ring inward is
					// larger, up to the full size inside the fringe.
					fraction := float64(depth[p]+1) / float64(h.o.FringeRings+1)
					component.RadiusScale = h.o.HalftoneMinScale + fraction*(1-h.o.HalftoneMinScale)
				}
			case styleHalftone:
				if farthest > 0 {
					fraction := float64(p.DistanceTo(center)) / float64(farthest)
					component.RadiusScale = 1 - fraction*(1-h.o.HalftoneMinScale)
				}
			}
			h.cell[p] = component
		}
	}
}

// honeyCells returns the filled cells of the honey cluster with the given
// index. They form one to maxHoneyPatches compact patches that together hold
// o.HoneyFill of the cluster's cells.
func (h *hive) honeyCells(index int) map[hexgrid.GridPosition]bool {
	cells := h.clusters[index].cells
	starts := make([]hexgrid.GridPosition, 0, maxHoneyPatches)
	for _, i := range h.rng.Perm(len(cells))[:min(1+h.rng.Intn(maxHoneyPatches), len(cells))] {
		starts = append(starts, cells[i])
	}
	target := int(math.Round(h.o.HoneyFill * float64(len(cells))))
	if target == 0 {
		return nil
	}
	return h.growPatch(index, starts, target)
}

// infect spreads an infection into o.InfectedClusters clusters. The clusters
// where a ribbon ends come first, in random order, and the infection starts at
// a cell where a ribbon ends. In a cluster without a ribbon, the infection
// starts at a random rim cell.
func (h *hive) infect() {
	// withoutRibbon is 0 for a cluster where a ribbon ends and 1 for the
	// others, so that sorting by it puts the clusters with ribbons first.
	withoutRibbon := func(index int) int {
		if len(h.clusters[index].entries) > 0 {
			return 0
		}
		return 1
	}
	order := h.rng.Perm(len(h.clusters))
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(withoutRibbon(a), withoutRibbon(b))
	})
	for _, index := range order[:min(h.o.InfectedClusters, len(order))] {
		c := h.clusters[index]
		start := c.entries
		if len(start) == 0 {
			var rim []hexgrid.GridPosition
			for _, p := range c.cells {
				if h.isRim(p) {
					rim = append(rim, p)
				}
			}
			start = []hexgrid.GridPosition{rim[h.rng.Intn(len(rim))]}
		}
		target := int(math.Round(h.o.InfectionFraction * float64(len(c.cells))))
		if target == 0 {
			continue
		}
		for p := range h.growPatch(index, start, max(target, len(start))) {
			h.infected[p] = true
		}
	}
}
