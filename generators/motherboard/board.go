package motherboard

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

type position = hexgrid.GridPosition

const (
	// regionNoise is the largest random extra cost of claiming a cell, which
	// makes the borders between the cluster regions wander.
	regionNoise = 0.6
	// placementCandidates is the number of free cells that the generator
	// compares when it places each component.
	placementCandidates = 12
	// minComponentDistance is the smallest lattice distance between two
	// components, so that at least one empty cell separates them and leaves
	// room for traces.
	minComponentDistance = 2
	// layoutRounds is the number of times that layOut divides the board into
	// regions before it gives up on a seed, and spreadRounds is the number of
	// those rounds that spread every component as widely as possible. The
	// later rounds pack the components that a cluster needs to reach its
	// minimum.
	layoutRounds = 24
	spreadRounds = 8
	// After a round that leaves a cluster too small, layOut multiplies the
	// difference between each cluster's weight and the mean weight by
	// weightSpread, and it raises the weight of a cluster that is too small by
	// up to the share weightGain.
	weightSpread = 0.8
	weightGain   = 0.3
	// outlineGapScale sets the smallest gap between the outlines of two
	// components or contacts, as a multiple of Options.ComponentStrokeWidth.
	outlineGapScale = 3
)

// cluster holds one group of components, the region of the board that the
// group occupies, and the contacts that can power it.
type cluster struct {
	// target is the number of components that the cluster drew. The cluster
	// holds fewer if its region fills up, but never fewer than
	// Options.MinComponentsPerCluster.
	target int
	// weight sets the cluster's share of the board, in proportion to the
	// weights of the other clusters. layOut raises it if the region turns out
	// too small.
	weight float64
	// contacts are the power contacts at the edge of the region. A cluster
	// without contacts grows from seed instead.
	contacts []position
	seed     position
	// cells are the routable cells of the region.
	cells      []position
	components []position
	// color is the color of the cluster's components and signal traces.
	color string
}

// component describes one placed cluster component.
type component struct {
	cluster int
	style   hexgrid.ComponentStyle
}

// edge identifies the step from a cell in one of the six directions.
type edge struct {
	from      position
	direction int
}

// board holds the state of one generation attempt.
type board struct {
	o   Options
	rng *rand.Rand

	// cells lists the cells that components and traces may use, in a fixed
	// order. The rows of power contacts are not part of it.
	cells  []position
	isCell map[position]bool
	// centers holds the centers of the cells, in inches.
	centers map[position]geometry.Point

	top, bottom []position

	owner      map[position]int
	clusters   []cluster
	components map[position]component
	// radius holds the circumradius of every component and contact.
	radius map[position]float64
	// room holds, for every cell, the largest circumradius of a component that
	// fits there beside the components and contacts placed so far, or infinity
	// if every allowed size fits. It is negative if none fits. Only layOut
	// keeps it up to date.
	room map[position]float64
	wire map[position]bool
	// conflicts caches, for each step between two cells, the components and
	// contacts that a trace taking that step would touch.
	conflicts map[edge][]position

	signal []hexgrid.GridTrace
	// signalOwner holds the cluster of each signal trace, and signalDetour
	// reports whether the trace may leave the cluster's region.
	signalOwner  []int
	signalDetour []bool
	// groups records, for the union-find of connectClusters, the component
	// that each component's group joined.
	groups       map[position]position
	power        []hexgrid.GridTrace
	interCluster []hexgrid.GridTrace
	powered      map[position]bool
	linked       map[position]bool

	// filler holds the filler traces, vias holds the vias at their ends, and
	// fillerColor is their color.
	filler      []hexgrid.GridTrace
	vias        []position
	fillerColor string
}

// newBoard finds the cells of the canvas and places the rows of power
// contacts at its top and bottom edges.
func newBoard(o Options, rng *rand.Rand) (*board, error) {
	b := &board{
		o:          o,
		rng:        rng,
		isCell:     map[position]bool{},
		centers:    map[position]geometry.Point{},
		owner:      map[position]int{},
		components: map[position]component{},
		radius:     map[position]float64{},
		room:       map[position]float64{},
		wire:       map[position]bool{},
		conflicts:  map[edge][]position{},
		powered:    map[position]bool{},
		linked:     map[position]bool{},
	}

	// The contacts sit in the outermost rows of the cells that have room for a
	// whole contact, or in rows further in, as contactRow describes.
	contactCells := gridgeom.Cells(o.Width, o.Height, o.Pitch, "pointy", o.powerSourceRadius()+o.ComponentStrokeWidth/2, o.Outline())
	topY, bottomY := math.Inf(-1), math.Inf(1)
	if o.TopPowerSourceCount > 0 || o.BottomPowerSourceCount > 0 {
		rows := map[int][]gridgeom.Cell{}
		for _, c := range contactCells {
			rows[c.R] = append(rows[c.R], c)
		}
		// fromTop lists the rows from the top edge down, each sorted from left
		// to right.
		var fromTop [][]gridgeom.Cell
		for _, row := range rows {
			slices.SortFunc(row, func(a, c gridgeom.Cell) int { return compareFloat(a.Center.X, c.Center.X) })
			fromTop = append(fromTop, row)
		}
		slices.SortFunc(fromTop, func(a, c []gridgeom.Cell) int { return compareFloat(a[0].Center.Y, c[0].Center.Y) })
		fromBottom := slices.Clone(fromTop)
		slices.Reverse(fromBottom)

		step := b.contactStep()
		if o.TopPowerSourceCount > 0 {
			row, count, err := fitContactRow(fromTop, o.TopPowerSourceCount, step, "top", !o.ExactTopPowerSources)
			if err != nil {
				return nil, err
			}
			b.top = centerContacts(row, count, step)
			topY = row[0].Center.Y
		}
		if o.BottomPowerSourceCount > 0 {
			row, count, err := fitContactRow(fromBottom, o.BottomPowerSourceCount, step, "bottom", !o.ExactBottomPowerSources)
			if err != nil {
				return nil, err
			}
			b.bottom = centerContacts(row, count, step)
			bottomY = row[0].Center.Y
		}
		if topY >= bottomY {
			return nil, fmt.Errorf("the canvas is too short for the rows of contacts; enlarge the canvas or reduce the power-source size or the pitch")
		}
	}
	for _, p := range b.contacts() {
		b.radius[p] = o.powerSourceRadius()
	}

	// Components and traces use the cells between the rows of contacts that
	// have room for the largest component.
	margin := o.componentMaxRadius() + o.ComponentStrokeWidth/2
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, "pointy", margin, o.Outline()) {
		if c.Center.Y <= topY+1e-9 || c.Center.Y >= bottomY-1e-9 {
			continue
		}
		p := position{Q: c.Q, R: c.R}
		b.cells = append(b.cells, p)
		b.isCell[p] = true
		b.centers[p] = b.point(p)
	}
	if len(b.cells) == 0 {
		return nil, fmt.Errorf("the canvas has no room for a component; enlarge the canvas or reduce the pitch or the radii")
	}
	return b, nil
}

// contacts returns the contacts of the top row and then those of the bottom
// row.
func (b *board) contacts() []position {
	return append(slices.Clone(b.top), b.bottom...)
}

// contactStep returns the smallest number of cells between two neighboring
// contacts of a row, so that the contacts do not touch.
func (b *board) contactStep() int {
	o := b.o
	step := int(math.Ceil((sqrt3*o.powerSourceRadius() + b.outlineGap()) / o.Pitch))
	if o.SeparatePowerSources {
		step = max(step, 2)
	}
	return max(step, 1)
}

// outlineGap returns the smallest gap between the outlines of two
// components or contacts.
func (b *board) outlineGap() float64 {
	return outlineGapScale * b.o.ComponentStrokeWidth
}

// edgeRows is the number of rows, counted from an edge of the canvas, in which a
// default number of contacts must fit. Neighboring rows differ in length by a
// cell, and centering the contacts can take one more row, so three rows give a
// straight board the same contacts as all of its rows would.
const edgeRows = 3

// fitContactRow returns the result of contactRow and the number of contacts to
// place. If count is the default and reduce is true, it keeps the contacts in the
// first edgeRows rows, and it returns the row and the number for as many contacts
// as fit there. Without the limit, the row of a board with a narrow edge would
// move far into the board to find room.
func fitContactRow(rows [][]gridgeom.Cell, count, step int, name string, reduce bool) ([]gridgeom.Cell, int, error) {
	reduce = reduce && count == defaultPowerSourceCount
	if reduce {
		rows = rows[:min(edgeRows, len(rows))]
	}
	row, err := contactRow(rows, count, step, name)
	if err == nil || !reduce {
		return row, count, err
	}
	for fewer := count - 1; fewer > 0; fewer-- {
		if row, fewerErr := contactRow(rows, fewer, step, name); fewerErr == nil {
			return row, fewer, nil
		}
	}
	return nil, 0, err
}

// contactRow returns the row of count contacts, from rows, which run from an
// edge of the canvas inward. It returns the outermost row that holds the
// contacts step cells apart. The contacts can be centered in a row only if
// the cells that they leave free on the left and on the right are equal in
// number. If they cannot be centered in that row, contactRow returns the next
// row inward instead, whose cells sit half a cell to the side, if that row
// holds them and can center them.
func contactRow(rows [][]gridgeom.Cell, count, step int, name string) ([]gridgeom.Cell, error) {
	span := 1 + (count-1)*step
	fits := func(row []gridgeom.Cell) bool { return count <= len(row) && span <= len(row) }
	centered := func(row []gridgeom.Cell) bool { return (len(row)-span)%2 == 0 }
	widest := 0
	for i, row := range rows {
		widest = max(widest, len(row))
		if !fits(row) {
			continue
		}
		if centered(row) {
			return row, nil
		}
		if i+1 < len(rows) && fits(rows[i+1]) && centered(rows[i+1]) {
			return rows[i+1], nil
		}
		return nil, fmt.Errorf("the %s contacts cannot be centered in the rows that hold them; change the %s power-source count by one, or change the power-source size", name, name)
	}
	return nil, fmt.Errorf("the %s row has room for only %d contacts of this size; reduce the %s power-source count or the power-source size", name, (widest-1)/step+1, name)
}

// centerContacts places count contacts step cells apart in the middle of
// row, which runs from left to right and which contactRow chose.
func centerContacts(row []gridgeom.Cell, count, step int) []position {
	start := (len(row) - (1 + (count-1)*step)) / 2
	contacts := make([]position, count)
	for i := range contacts {
		cell := row[start+i*step]
		contacts[i] = position{Q: cell.Q, R: cell.R}
	}
	return contacts
}

// planClusters draws the size and the color of every cluster, and it gives
// each cluster a group of neighboring contacts on the top or bottom row. The
// clusters split between the rows in proportion to the number of contacts in
// each row. If there are more clusters than contacts, the remaining clusters
// grow from seeds inside the board and receive no power.
func (b *board) planClusters() error {
	o := b.o
	if o.ClusterCount > len(b.cells) {
		return fmt.Errorf("the board has room for at most %d clusters; reduce the cluster count, enlarge the canvas, or reduce the pitch", len(b.cells))
	}
	if o.MinComponentsPerCluster > len(b.cells)/o.ClusterCount {
		return fmt.Errorf("the board has only %d cells, which cannot hold %d clusters of at least %d components; reduce the cluster count or the minimum components per cluster, or enlarge the canvas", len(b.cells), o.ClusterCount, o.MinComponentsPerCluster)
	}
	b.clusters = make([]cluster, o.ClusterCount)
	for i := range b.clusters {
		// A cluster cannot hold more components than the board has cells.
		target := o.MinComponentsPerCluster + b.rng.Intn(o.MaxComponentsPerCluster-o.MinComponentsPerCluster+1)
		b.clusters[i].target = min(target, len(b.cells))
		b.clusters[i].weight = float64(b.clusters[i].target)
		b.clusters[i].color = rotateHue(o.BaseColor, o.ClusterHueVariation*(2*b.rng.Float64()-1))
	}

	contactCount := len(b.top) + len(b.bottom)
	fed := min(o.ClusterCount, contactCount)
	topClusters := 0
	if contactCount > 0 {
		topClusters = int(math.Round(float64(fed) * float64(len(b.top)) / float64(contactCount)))
	}
	topClusters = min(topClusters, len(b.top))
	bottomClusters := fed - topClusters
	if bottomClusters > len(b.bottom) {
		bottomClusters = len(b.bottom)
		topClusters = fed - bottomClusters
	}
	groups := append(b.splitRow(b.top, topClusters), b.splitRow(b.bottom, bottomClusters)...)
	for i, group := range groups {
		if len(group) < o.MinPowerSourcesPerCluster {
			return fmt.Errorf("a cluster has only %d contacts beside it, which is fewer than the minimum of %d power sources per cluster; add contacts or reduce the cluster count", len(group), o.MinPowerSourcesPerCluster)
		}
		b.clusters[i].contacts = group
	}
	if fed < o.ClusterCount && o.MinPowerSourcesPerCluster > 0 {
		return fmt.Errorf("%d clusters need at least %d contacts; add contacts, reduce the cluster count, or set the minimum power sources per cluster to 0", o.ClusterCount, o.ClusterCount)
	}

	// The clusters without contacts start at the cells that lie farthest from
	// the contacts and from the other seeds.
	taken := b.contacts()
	for i := fed; i < len(b.clusters); i++ {
		best, bestDistance := b.cells[0], math.Inf(-1)
		for range 30 {
			p := b.cells[b.rng.Intn(len(b.cells))]
			distance := math.Inf(1)
			for _, q := range taken {
				distance = min(distance, b.distance(p, q))
			}
			if distance > bestDistance {
				best, bestDistance = p, distance
			}
		}
		b.clusters[i].seed = best
		taken = append(taken, best)
	}
	return nil
}

// splitRow divides the contacts of a row into count groups of neighboring
// contacts. The sizes of the groups differ by at most one.
func (b *board) splitRow(row []position, count int) [][]position {
	if count == 0 {
		return nil
	}
	sizes := make([]int, count)
	for i := range sizes {
		sizes[i] = len(row) / count
	}
	for _, i := range b.rng.Perm(count)[:len(row)%count] {
		sizes[i]++
	}
	groups := make([][]position, count)
	start := 0
	for i, size := range sizes {
		groups[i] = row[start : start+size]
		start += size
	}
	return groups
}

// layOut divides the board into regions and places the components of every
// cluster in its region. The shares of the board start out in proportion to
// the numbers of components that the clusters drew. If a region is too small
// for Options.MinComponentsPerCluster components, layOut gives its cluster a
// larger share, and it lays out the whole board again. From the second round
// on, it also calls rebalance, because the neighbors of a region can box it in
// before it holds its share. It returns a *genutil.RetryableError if a cluster is
// still too small after layoutRounds rounds.
func (b *board) layOut(ctx context.Context) error {
	var err error
	for round := range layoutRounds {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		b.partition()
		if round > 0 {
			b.rebalance()
		}
		b.placeComponents(round >= spreadRounds)
		if err = b.checkClusterSizes(); err == nil {
			return nil
		}
		b.reweigh()
	}
	return err
}

// reweigh prepares the next round of layOut after a round that left some
// clusters too small. Every cluster has the same minimum, so reweigh moves all
// the weights toward their mean, and then it favors the clusters that are too
// small.
func (b *board) reweigh() {
	mean := 0.0
	for _, c := range b.clusters {
		mean += c.weight / float64(len(b.clusters))
	}
	minimum := b.o.MinComponentsPerCluster
	for i := range b.clusters {
		c := &b.clusters[i]
		c.weight = mean + weightSpread*(c.weight-mean)
		if missing := minimum - len(c.components); missing > 0 {
			c.weight *= 1 + weightGain*float64(missing)/float64(minimum)
		}
	}
}

// checkClusterSizes returns a *genutil.RetryableError if a cluster has fewer
// than Options.MinComponentsPerCluster components.
func (b *board) checkClusterSizes() error {
	for i, c := range b.clusters {
		if len(c.components) < b.o.MinComponentsPerCluster {
			return &genutil.RetryableError{Err: fmt.Errorf("cluster %d has room for only %d of its at least %d components; reduce the cluster count or the minimum components per cluster, or enlarge the canvas", i+1, len(c.components), b.o.MinComponentsPerCluster)}
		}
	}
	return nil
}

// partition divides the board into one region per cluster. Every cluster
// claims cells outward from its contacts or its seed, and the cheapest claim
// wins each cell, as in a Voronoi diagram with noisy distances. Each cluster
// stops claiming cells when it holds its share of the board, which is in
// proportion to its weight. The cells that remain after that go to the
// neighboring regions without a limit. partition discards the regions of an
// earlier call.
func (b *board) partition() {
	clear(b.owner)
	for i := range b.clusters {
		b.clusters[i].cells = nil
	}
	type claim struct {
		p       position
		cluster int
	}
	noise := map[position]float64{}
	for _, p := range b.cells {
		noise[p] = regionNoise * b.rng.Float64()
	}
	total := 0.0
	for _, c := range b.clusters {
		total += c.weight
	}
	share := make([]int, len(b.clusters))
	for i, c := range b.clusters {
		share[i] = int(math.Ceil(float64(len(b.cells)) * c.weight / total))
	}

	var q queue[claim]
	for i, c := range b.clusters {
		if len(c.contacts) == 0 {
			q.push(0, claim{c.seed, i})
		}
		for _, p := range c.contacts {
			q.push(0, claim{p, i})
		}
	}
	for _, limited := range []bool{true, false} {
		if !limited {
			// The second pass grows every region again from all of its cells.
			for _, p := range b.cells {
				if c, claimed := b.owner[p]; claimed {
					q.push(0, claim{p, c})
					delete(b.owner, p)
				}
			}
			for i := range b.clusters {
				b.clusters[i].cells = nil
			}
		}
		for q.Len() > 0 {
			cost, c := q.pop()
			if _, claimed := b.owner[c.p]; claimed {
				continue
			}
			region := &b.clusters[c.cluster]
			if limited && b.isCell[c.p] && len(region.cells) >= share[c.cluster] {
				continue
			}
			b.owner[c.p] = c.cluster
			if b.isCell[c.p] {
				region.cells = append(region.cells, c.p)
			}
			for _, d := range directions {
				next := c.p.Add(d)
				if _, claimed := b.owner[next]; claimed || !b.isCell[next] {
					continue
				}
				q.push(cost+1+noise[next], claim{next, c.cluster})
			}
		}
	}
}

// rebalance moves cells between neighboring regions until each region holds
// about its share of the cells that have room for a component. In each step,
// the region that lacks the most takes a cell from a neighbor that is better
// off. Such steps pass cells along from region to region, so they also free a
// region that its neighbors box in. A region never loses a cell that holds its
// parts together or that joins its last contact.
func (b *board) rebalance() {
	// Without the components of an earlier round, only the contacts take room.
	b.removeComponents()
	g := b.newRegionGraph()
	for range 2 * len(b.cells) {
		if !g.step(b.rng) {
			break
		}
	}
	for i := range b.clusters {
		b.clusters[i].cells = nil
	}
	for i, p := range b.cells {
		if c := g.owner[i]; c >= 0 {
			b.owner[p] = c
			b.clusters[c].cells = append(b.clusters[c].cells, p)
		}
	}
}

// regionGraph is the state of rebalance. It identifies each cell by its index
// in board.cells, because rebalance examines the cells many times.
type regionGraph struct {
	// neighbors holds the cells next to each cell.
	neighbors [][]int
	// contacts holds the cells next to each contact of each cluster.
	contacts [][][]int
	// needed is the number of contacts that must touch a region that has
	// contacts.
	needed int
	// owner holds the cluster of each cell, or -1.
	owner []int
	// usable holds 1 for each cell that has room for a component, or else 0.
	usable []int
	weight []float64
	// size and count hold the number of usable cells and of all cells of each
	// region.
	size, count []int
	// order holds the clusters. step sorts it.
	order []int
	// seen marks the cells that a search of canLose visited, with the number
	// of that search.
	seen     []int
	searches int
}

func (b *board) newRegionGraph() *regionGraph {
	index := make(map[position]int, len(b.cells))
	for i, p := range b.cells {
		index[p] = i
	}
	around := func(p position) []int {
		var cells []int
		for _, d := range directions {
			if i, ok := index[p.Add(d)]; ok {
				cells = append(cells, i)
			}
		}
		return cells
	}
	g := &regionGraph{
		needed: max(1, b.o.MinPowerSourcesPerCluster),
		size:   make([]int, len(b.clusters)),
		count:  make([]int, len(b.clusters)),
		seen:   make([]int, len(b.cells)),
	}
	for i, c := range b.clusters {
		var contacts [][]int
		for _, p := range c.contacts {
			contacts = append(contacts, around(p))
		}
		g.contacts = append(g.contacts, contacts)
		g.weight = append(g.weight, c.weight)
		g.order = append(g.order, i)
	}
	for _, p := range b.cells {
		usable := 0
		if b.room[p] >= b.o.componentMinRadius() {
			usable = 1
		}
		owner, claimed := b.owner[p]
		if claimed {
			g.size[owner] += usable
			g.count[owner]++
		} else {
			owner = -1
		}
		g.neighbors = append(g.neighbors, around(p))
		g.usable = append(g.usable, usable)
		g.owner = append(g.owner, owner)
	}
	return g
}

// level returns the size of the region of cluster, with extra more usable
// cells, relative to the weight of the cluster.
func (g *regionGraph) level(cluster, extra int) float64 {
	return float64(g.size[cluster]+extra) / g.weight[cluster]
}

// step moves one cell to the region that lacks the most and that can take a
// cell from a neighbor. It reports whether it found such a move.
func (g *regionGraph) step(rng *rand.Rand) bool {
	slices.SortStableFunc(g.order, func(x, y int) int { return compareFloat(g.level(x, 0), g.level(y, 0)) })
	for _, c := range g.order {
		best, bestScore := -1, 0.0
		for i, from := range g.owner {
			if from < 0 || from == c || g.level(c, g.usable[i]) >= g.level(from, 0) {
				continue
			}
			touching := 0
			for _, j := range g.neighbors[i] {
				if g.owner[j] == c {
					touching++
				}
			}
			if touching == 0 && g.count[c] == 0 && g.touchesContact(i, c) {
				touching = 1
			}
			if touching == 0 {
				continue
			}
			// The usable cells come first, and then the cells that keep the
			// region compact.
			score := float64(6*g.usable[i]+touching) + rng.Float64()
			if score > bestScore && g.canLose(i, from) {
				best, bestScore = i, score
			}
		}
		if best < 0 {
			continue
		}
		from := g.owner[best]
		g.owner[best] = c
		g.count[from]--
		g.count[c]++
		g.size[from] -= g.usable[best]
		g.size[c] += g.usable[best]
		return true
	}
	return false
}

// touchesContact reports whether the cell i lies next to a contact of cluster.
func (g *regionGraph) touchesContact(i, cluster int) bool {
	for _, cells := range g.contacts[cluster] {
		if slices.Contains(cells, i) {
			return true
		}
	}
	return false
}

// canLose reports whether the region of cluster can lose its cell i: the rest
// of the region stays connected, and enough contacts still touch it.
func (g *regionGraph) canLose(i, cluster int) bool {
	if g.touchesContact(i, cluster) {
		attached := 0
		for _, cells := range g.contacts[cluster] {
			if slices.ContainsFunc(cells, func(j int) bool { return j != i && g.owner[j] == cluster }) {
				attached++
			}
		}
		if attached < g.needed {
			return false
		}
	}
	// Search the region from one neighbor of the cell until the search has
	// found all the others.
	var around, stack []int
	for _, j := range g.neighbors[i] {
		if g.owner[j] == cluster {
			around = append(around, j)
		}
	}
	if len(around) == 0 {
		return false
	}
	g.searches++
	g.seen[i] = g.searches
	g.seen[around[0]] = g.searches
	stack = append(stack, around[0])
	missing := len(around) - 1
	for len(stack) > 0 && missing > 0 {
		j := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, next := range g.neighbors[j] {
			if g.owner[next] != cluster || g.seen[next] == g.searches {
				continue
			}
			g.seen[next] = g.searches
			stack = append(stack, next)
			if slices.Contains(around, next) {
				missing--
			}
		}
	}
	return missing == 0
}

// removeComponents removes every component from the board, so that only the
// contacts take room.
func (b *board) removeComponents() {
	for p := range b.components {
		delete(b.radius, p)
	}
	clear(b.components)
	for i := range b.clusters {
		b.clusters[i].components = nil
	}
	for _, p := range b.cells {
		b.room[p] = math.Inf(1)
	}
	for _, p := range b.contacts() {
		b.takeRoom(p)
	}
}

// placeComponents places the components of all clusters, one cluster at a
// time in turn, so that every cluster spreads over its whole region. Each
// component draws a random radius, and then it goes to the best of several
// random cells of its region where it fits: the cell that leaves the widest
// gap to the components and contacts that are already on the board, as in
// Mitchell's best-candidate algorithm. A cluster whose region fills up
// receives fewer components than its target.
//
// Until a cluster reaches Options.MinComponentsPerCluster, a component whose
// radius fits nowhere gets the smallest radius instead, and if pack is true,
// a component goes to the cell that leaves the narrowest gap, which fits more
// components into a region. If a cluster cannot reach its minimum, layOut
// discards the round, so placeComponents then places only the components that
// the other clusters need to reach theirs. placeComponents discards the
// components of an earlier call.
func (b *board) placeComponents(pack bool) {
	o := b.o
	b.removeComponents()
	full := make([]bool, len(b.clusters))
	failed := false
	for {
		progress := false
		for i := range b.clusters {
			c := &b.clusters[i]
			if full[i] || len(c.components) >= c.target {
				continue
			}
			required := len(c.components) < o.MinComponentsPerCluster
			if failed && !required {
				continue
			}
			radius := o.componentMinRadius() + (o.componentMaxRadius()-o.componentMinRadius())*b.rng.Float64()
			free := b.freeCells(c.cells, radius)
			if len(free) == 0 && required {
				radius = o.componentMinRadius()
				free = b.freeCells(c.cells, radius)
			}
			if len(free) == 0 {
				full[i] = true
				failed = failed || required
				continue
			}
			best := free[0]
			if pack && required {
				best = b.tightestCell(free)
			} else {
				bestGap := math.Inf(-1)
				for range placementCandidates {
					p := free[b.rng.Intn(len(free))]
					if gap := b.nearestGap(p); gap > bestGap {
						best, bestGap = p, gap
					}
				}
			}
			c.components = append(c.components, best)
			b.components[best] = component{cluster: i, style: randomStyle(b.rng)}
			b.radius[best] = radius
			b.takeRoom(best)
			progress = true
		}
		if !progress {
			return
		}
	}
}

// freeCells returns the cells where a component with the given radius fits.
func (b *board) freeCells(cells []position, radius float64) []position {
	var free []position
	for _, p := range cells {
		if b.room[p] >= radius {
			free = append(free, p)
		}
	}
	return free
}

// tightestCell returns the cell of free where a component takes the fewest
// cells away from later components: the cell with the fewest neighbors that
// still have room for a component. It chooses at random among equal cells.
func (b *board) tightestCell(free []position) position {
	best, fewest := free[0], math.MaxInt
	for _, i := range b.rng.Perm(len(free)) {
		open := 0
		for _, d := range directions {
			if room, ok := b.room[free[i].Add(d)]; ok && room >= b.o.componentMinRadius() {
				open++
			}
		}
		if open < fewest {
			best, fewest = free[i], open
		}
	}
	return best
}

// takeRoom updates b.room for the component or contact at q, so that a later
// component lies at least minComponentDistance cells from it, and the outlines
// of the two keep a gap.
func (b *board) takeRoom(q position) {
	center, radius := b.point(q), b.radius[q]
	// The separation of two cells is at least 3/4 of the pitch for each step
	// between them, so even the largest component fits beyond reach steps.
	reach := ((b.o.componentMaxRadius()+radius)*sqrt3/2 + b.outlineGap()) / (0.75 * b.o.Pitch)
	for _, p := range b.cells {
		distance := p.DistanceTo(q)
		if distance < minComponentDistance {
			b.room[p] = -1
			continue
		}
		if float64(distance) > reach+1 {
			continue
		}
		separation := hexagonSeparation(b.centers[p], center)
		b.room[p] = min(b.room[p], (separation-b.outlineGap())*2/sqrt3-radius)
	}
}

// nearestGap returns roughly the distance from the center of p to the
// nearest outline of a component or contact.
func (b *board) nearestGap(p position) float64 {
	gap := math.Inf(1)
	for q, r := range b.radius {
		gap = min(gap, b.distance(p, q)-r)
	}
	return gap
}

// hexagonSeparation returns the distance between the centers a and c,
// measured along the normal of the pointy hexagon side that faces from one
// to the other. Two pointy hexagons with apothems a1 and a2 do not overlap if
// and only if this separation is at least a1 + a2.
func hexagonSeparation(a, c geometry.Point) float64 {
	dx, dy := c.X-a.X, c.Y-a.Y
	separation := 0.0
	for _, angle := range []float64{0, math.Pi / 3, 2 * math.Pi / 3} {
		separation = max(separation, math.Abs(dx*math.Cos(angle)+dy*math.Sin(angle)))
	}
	return separation
}

// point returns the center of p in inches.
func (b *board) point(p position) geometry.Point {
	return gridgeom.PositionToPoint(p.Q, p.R, b.o.Width, b.o.Height, b.o.Pitch, "pointy")
}

// distance returns the distance in inches between the centers of p and q.
func (b *board) distance(p, q position) float64 {
	a, c := b.point(p), b.point(q)
	return math.Hypot(a.X-c.X, a.Y-c.Y)
}

func randomStyle(rng *rand.Rand) hexgrid.ComponentStyle {
	switch roll := rng.Intn(100); {
	case roll < 40:
		return hexgrid.ComponentStyleSingle
	case roll < 75:
		return hexgrid.ComponentStyleDouble
	default:
		return hexgrid.ComponentStyleTriple
	}
}

func compareFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
