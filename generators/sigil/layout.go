package sigil

import (
	"cmp"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

const sqrt3 = 1.7320508075688772935

const (
	// footprintClearance is the smallest gap, as a multiple of the pitch,
	// between a component's outline and a trace that passes it.
	footprintClearance = 0.3
	// placementAttempts is the number of random positions that
	// placeComponents tries for each group of components.
	placementAttempts = 80
	// axisProbability is the probability that placeComponents draws a
	// position on a symmetry axis. A group on an axis has fewer components,
	// and straight spokes along the axis can connect it to the center.
	axisProbability = 0.35
)

// component is one hexagonal component of the sigil.
type component struct {
	position hexgrid.GridPosition
	// radius is the outer radius as a multiple of the pitch.
	radius float64
	// footprint is the number of lattice steps around position that no
	// other trace may pass through. See footprintRadius.
	footprint int
	// group is the index of the component's group in builder.groups.
	group int
}

// footprintRadius returns the number of steps around a component of the given
// radius that other traces must avoid. A trace that passes through a position d
// steps from the component's center stays at least d*sqrt(3)/2 pitches from
// that center, so the footprint covers every distance d at which that is less
// than the radius plus footprintClearance.
func footprintRadius(radius float64) int {
	return int(math.Floor((radius + footprintClearance) / (sqrt3 / 2)))
}

// style returns the outline style of a component of the given radius. Larger
// components have more outlines.
func style(radius float64) hexgrid.ComponentStyle {
	switch {
	case radius >= 1.2:
		return hexgrid.ComponentStyleTriple
	case radius >= 0.7:
		return hexgrid.ComponentStyleDouble
	default:
		return hexgrid.ComponentStyleSingle
	}
}

// builder lays out a sigil. Every change it makes applies to a whole orbit
// under the symmetry group, so the layout stays symmetric.
type builder struct {
	o     Options
	rng   *rand.Rand
	group []transform
	// cells lists the positions inside the sigil's circle, in a fixed order.
	cells []hexgrid.GridPosition
	// inDomain reports whether a position is in cells.
	inDomain map[hexgrid.GridPosition]bool
	// onAxis records the positions that a transform other than the identity
	// leaves in place, such as the positions on a mirror axis.
	onAxis map[hexgrid.GridPosition]bool
	// rings lists, for each distance from the center, the positions in
	// cells at that distance, in the order of cells.
	rings [][]hexgrid.GridPosition
	// axisRings lists, for each distance from the center, the positions in
	// rings that are also in onAxis.
	axisRings [][]hexgrid.GridPosition

	components []component
	// groups lists the indexes in components of each group's components. The
	// first component of a group is its representative.
	groups [][]int
	// owner maps each position in a footprint to the index of its component.
	owner map[hexgrid.GridPosition]int
	// claimed records the positions that traces use.
	claimed map[hexgrid.GridPosition]bool
	// dropped records the groups that no trace could connect. The drawing
	// omits them, and traces may pass through their footprints.
	dropped map[int]bool
	// removed records the indexes of the components that corruption
	// removed. The drawing omits them.
	removed map[int]bool

	connections []connection
	// orbits counts the groups of connections that addConnection has added.
	// The connections of one group share their orbit number.
	orbits int
	// breaches lists, for each breach, the indexes in connections of its
	// traces, starting with the trace from the port to the first component.
	breaches [][]int
}

// connection is one trace of the sigil.
type connection struct {
	path  []hexgrid.GridPosition
	lines int
	// accent reports whether the trace uses the accent color.
	accent bool
	// breach reports whether the trace belongs to a breach route, which uses
	// the breach color.
	breach bool
	// open reports whether the trace ends at a terminal pad instead of a
	// component. Rays are open, and so are the traces that corruption cuts.
	open bool
	// orbit identifies the group of connections that are images of each other
	// under the symmetry. Only the connections that addConnection adds have
	// meaningful orbits.
	orbit int
	// split is zero, unless the connection is a branch. A branch leaves its
	// start component through the same side as another connection, its trunk,
	// and shares the trunk's positions up to path[split], where it turns away.
	split int
}

// newBuilder finds the positions inside the largest circle around the canvas
// center that keeps one pitch from every edge. The circle is symmetric under
// every rotation and mirror image of the lattice.
func newBuilder(o Options, rng *rand.Rand) *builder {
	b := &builder{
		o:        o,
		rng:      rng,
		group:    symmetryGroup(o.Symmetry, o.Orientation),
		inDomain: make(map[hexgrid.GridPosition]bool),
		onAxis:   make(map[hexgrid.GridPosition]bool),
		owner:    make(map[hexgrid.GridPosition]int),
		claimed:  make(map[hexgrid.GridPosition]bool),
		dropped:  make(map[int]bool),
		removed:  make(map[int]bool),
	}
	radius := (min(o.Width, o.Height)/2 - o.Pitch) / o.Pitch
	for _, cell := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch, geometry.Outline{}) {
		p := hexgrid.GridPosition{Q: cell.Q, R: cell.R}
		// q*q + q*r + r*r is the squared distance from the center in
		// pitches. Integer arithmetic keeps the circle exactly symmetric.
		if float64(p.Q*p.Q+p.Q*p.R+p.R*p.R) <= radius*radius {
			b.cells = append(b.cells, p)
			b.inDomain[p] = true
		}
	}
	slices.SortFunc(b.cells, comparePositions)
	for _, cell := range b.cells {
		distance := cell.DistanceTo(hexgrid.GridPosition{})
		for len(b.rings) <= distance {
			b.rings = append(b.rings, nil)
			b.axisRings = append(b.axisRings, nil)
		}
		b.rings[distance] = append(b.rings[distance], cell)
		for _, t := range b.group[1:] {
			if t.apply(cell) == cell && !b.onAxis[cell] {
				b.onAxis[cell] = true
				b.axisRings[distance] = append(b.axisRings[distance], cell)
			}
		}
	}
	return b
}

// comparePositions orders positions by R and then by Q.
func comparePositions(a, b hexgrid.GridPosition) int {
	return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
}

// fits reports whether a component of the given footprint can sit at p. Its
// footprint must lie inside the circle, and at least one free ring of
// positions must separate it from every other footprint, including the
// footprints in others.
func (b *builder) fits(p hexgrid.GridPosition, footprint int, others []hexgrid.GridPosition) bool {
	for _, q := range ring(p, footprint) {
		if !b.inDomain[q] {
			return false
		}
	}
	for _, c := range b.components {
		if p.DistanceTo(c.position) < footprint+c.footprint+2 {
			return false
		}
	}
	for _, q := range others {
		if q != p && p.DistanceTo(q) < 2*footprint+2 {
			return false
		}
	}
	return true
}

// addGroup adds a component of the given radius at every position of the orbit
// of p.
func (b *builder) addGroup(p hexgrid.GridPosition, radius float64) {
	index := len(b.groups)
	var members []int
	footprint := footprintRadius(radius)
	for _, image := range orbit(b.group, p) {
		members = append(members, len(b.components))
		for _, q := range disk(image, footprint) {
			b.owner[q] = len(b.components)
		}
		b.components = append(b.components, component{position: image, radius: radius, footprint: footprint, group: index})
	}
	b.groups = append(b.groups, members)
}

// placeComponents adds the central component, if any, and then up to
// o.ComponentGroups groups of components with random radii, largest first.
// Each group repeats one component at every image of a random position.
func (b *builder) placeComponents() {
	center := hexgrid.GridPosition{}
	if b.o.CenterRadius > 0 && b.fits(center, footprintRadius(b.o.CenterRadius), nil) {
		b.addGroup(center, b.o.CenterRadius)
	}
	radii := make([]float64, b.o.ComponentGroups)
	for i := range radii {
		radii[i] = b.o.MinComponentRadius + b.rng.Float64()*(b.o.MaxComponentRadius-b.o.MinComponentRadius)
	}
	slices.SortFunc(radii, func(x, y float64) int { return cmp.Compare(y, x) })
	// The circle must hold at least one ring of positions around the center.
	if len(b.rings) < 2 {
		return
	}
	for _, radius := range radii {
		footprint := footprintRadius(radius)
		for range placementAttempts {
			// The distance from the center is uniform, so that the inner
			// rings, which hold fewer positions, receive as many components
			// as the outer rings.
			distance := 1 + b.rng.Intn(len(b.rings)-1)
			candidates := b.rings[distance]
			// The random number is drawn for every attempt, so that the
			// sequence does not depend on whether the ring has axis
			// positions.
			if b.rng.Float64() < axisProbability && len(b.axisRings[distance]) > 0 {
				candidates = b.axisRings[distance]
			}
			p := candidates[b.rng.Intn(len(candidates))]
			images := orbit(b.group, p)
			if !slices.ContainsFunc(images, func(q hexgrid.GridPosition) bool { return !b.fits(q, footprint, images) }) {
				b.addGroup(p, radius)
				break
			}
		}
	}
}

// ring returns the positions exactly distance steps from center. For distance
// zero, it returns center alone.
func ring(center hexgrid.GridPosition, distance int) []hexgrid.GridPosition {
	if distance == 0 {
		return []hexgrid.GridPosition{center}
	}
	var positions []hexgrid.GridPosition
	for q := -distance; q <= distance; q++ {
		for r := max(-distance, -q-distance); r <= min(distance, -q+distance); r++ {
			p := hexgrid.GridPosition{Q: center.Q + q, R: center.R + r}
			if p.DistanceTo(center) == distance {
				positions = append(positions, p)
			}
		}
	}
	return positions
}

// disk returns the positions at most distance steps from center.
func disk(center hexgrid.GridPosition, distance int) []hexgrid.GridPosition {
	var positions []hexgrid.GridPosition
	for d := 0; d <= distance; d++ {
		positions = append(positions, ring(center, d)...)
	}
	return positions
}
