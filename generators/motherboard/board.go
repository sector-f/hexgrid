package motherboard

import (
	"fmt"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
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
	// outlineGapScale sets the smallest gap between the outlines of two
	// components or contacts, as a multiple of Options.ComponentStrokeWidth.
	outlineGapScale = 3
)

// cluster holds one group of components, the region of the board that the
// group occupies, and the contacts that can power it.
type cluster struct {
	target int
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

	top, bottom []position

	owner      map[position]int
	clusters   []cluster
	components map[position]component
	// radius holds the circumradius of every component and contact.
	radius map[position]float64
	wire   map[position]bool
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
		owner:      map[position]int{},
		components: map[position]component{},
		radius:     map[position]float64{},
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
			row, err := contactRow(fromTop, o.TopPowerSourceCount, step, "top")
			if err != nil {
				return nil, err
			}
			b.top = spreadContacts(row, o.TopPowerSourceCount)
			topY = row[0].Center.Y
		}
		if o.BottomPowerSourceCount > 0 {
			row, err := contactRow(fromBottom, o.BottomPowerSourceCount, step, "bottom")
			if err != nil {
				return nil, err
			}
			b.bottom = spreadContacts(row, o.BottomPowerSourceCount)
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

// contactRow returns the row of count contacts, from rows, which run from an
// edge of the canvas inward. It returns the outermost row that holds the
// contacts step cells apart. A row with an even number of cells has no cell
// on the vertical center line of the canvas, so it cannot center an odd
// number of contacts. In that case, contactRow returns the next row inward
// instead, whose cells sit half a cell to the side, if that row also holds
// the contacts.
func contactRow(rows [][]gridgeom.Cell, count, step int, name string) ([]gridgeom.Cell, error) {
	fits := func(row []gridgeom.Cell) bool { return count <= len(row) && 1+(count-1)*step <= len(row) }
	widest := 0
	for i, row := range rows {
		widest = max(widest, len(row))
		if !fits(row) {
			continue
		}
		if count%2 == 0 || len(row)%2 == 1 {
			return row, nil
		}
		if i+1 < len(rows) && fits(rows[i+1]) && len(rows[i+1])%2 == 1 {
			return rows[i+1], nil
		}
		return nil, fmt.Errorf("the %s contacts cannot be centered, because the %s row has room for an odd number of contacts only off the center line; change the %s power-source count by one, or change the power-source size", name, name, name)
	}
	return nil, fmt.Errorf("the %s row has room for only %d contacts of this size; reduce the %s power-source count or the power-source size", name, (widest-1)/step+1, name)
}

// spreadContacts places count contacts evenly along row, which runs from left
// to right, from its left end to its right end. The contacts on the right are
// the mirror images of those on the left, so that the row is symmetric about
// its center. Each contact on the left rounds its position toward the left
// end, so that no two contacts lie closer together than an even spread would
// put them, and contactRow has checked that an even spread fits.
func spreadContacts(row []gridgeom.Cell, count int) []position {
	last := len(row) - 1
	contacts := make([]position, count)
	for i := range (count + 1) / 2 {
		index := last / 2
		if count > 1 {
			index = i * last / (count - 1)
		}
		contacts[i] = position{Q: row[index].Q, R: row[index].R}
		contacts[count-1-i] = position{Q: row[last-index].Q, R: row[last-index].R}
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
	b.clusters = make([]cluster, o.ClusterCount)
	for i := range b.clusters {
		// A cluster cannot hold more components than the board has cells.
		target := o.MinComponentsPerCluster + b.rng.Intn(o.MaxComponentsPerCluster-o.MinComponentsPerCluster+1)
		b.clusters[i].target = min(target, len(b.cells))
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

// partition divides the board into one region per cluster. Every cluster
// claims cells outward from its contacts or its seed, and the cheapest claim
// wins each cell, as in a Voronoi diagram with noisy distances. Each cluster
// stops claiming cells when it holds its share of the board, which is in
// proportion to its number of components, so that every region holds its
// components at about the same density. The cells that remain after that go
// to the neighboring regions without a limit.
func (b *board) partition() {
	type claim struct {
		p       position
		cluster int
	}
	noise := map[position]float64{}
	for _, p := range b.cells {
		noise[p] = regionNoise * b.rng.Float64()
	}
	total := 0
	for _, c := range b.clusters {
		total += c.target
	}
	share := make([]int, len(b.clusters))
	for i, c := range b.clusters {
		share[i] = int(math.Ceil(float64(len(b.cells)) * float64(c.target) / float64(total)))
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

// placeComponents places the components of all clusters, one cluster at a
// time in turn, so that every cluster spreads over its whole region. Each
// component draws a random radius, and then it goes to the best of several
// random cells of its region where it fits: the cell that leaves the widest
// gap to the components and contacts that are already on the board, as in
// Mitchell's best-candidate algorithm. A cluster whose region fills up
// receives fewer components than its target.
func (b *board) placeComponents() {
	o := b.o
	for {
		progress := false
		for i := range b.clusters {
			c := &b.clusters[i]
			if len(c.components) >= c.target {
				continue
			}
			radius := o.componentMinRadius() + (o.componentMaxRadius()-o.componentMinRadius())*b.rng.Float64()
			var free []position
			for _, p := range c.cells {
				if b.roomFor(p, radius) {
					free = append(free, p)
				}
			}
			if len(free) == 0 {
				c.target = len(c.components)
				continue
			}
			best, bestGap := free[0], math.Inf(-1)
			for range placementCandidates {
				p := free[b.rng.Intn(len(free))]
				if gap := b.nearestGap(p); gap > bestGap {
					best, bestGap = p, gap
				}
			}
			c.components = append(c.components, best)
			b.components[best] = component{cluster: i, style: randomStyle(b.rng)}
			b.radius[best] = radius
			progress = true
		}
		if !progress {
			return
		}
	}
}

// roomFor reports whether a component with the given radius fits at p, so
// that it lies at least minComponentDistance cells from every component and
// contact, and its outline keeps a gap to theirs.
func (b *board) roomFor(p position, radius float64) bool {
	for q, r := range b.radius {
		if p.DistanceTo(q) < minComponentDistance {
			return false
		}
		if hexagonSeparation(b.point(p), b.point(q)) < (radius+r)*sqrt3/2+b.outlineGap() {
			return false
		}
	}
	return true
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
