package district

import (
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// style selects how the generator fills a district.
type style int

const (
	styleGrid style = iota
	styleHub
	styleIndustrial
	stylePark
)

func (s style) String() string {
	return [...]string{"grid", "hub", "industrial", "park"}[s]
}

// chooseStyle picks a district style at random in proportion to the weights
// in the options.
func (b *builder) chooseStyle() style {
	weights := []int{b.o.GridWeight, b.o.HubWeight, b.o.IndustrialWeight, b.o.ParkWeight}
	total := 0
	for _, weight := range weights {
		total += weight
	}
	roll := b.rng.Intn(total)
	for i, weight := range weights {
		if roll < weight {
			return style(i)
		}
		roll -= weight
	}
	panic("unreachable")
}

// fill places the buildings and streets of one district in the given style.
func (b *builder) fill(a area, s style) {
	switch s {
	case styleGrid:
		b.fillGrid(a)
	case styleHub:
		b.fillHub(a)
	case styleIndustrial:
		b.fillIndustrial(a)
	case stylePark:
		b.fillPark(a)
	}
}

// lineCoordinate returns the coordinate of p that is constant along the
// lattice lines that run in latticepath.Direction(family), for a family from 0
// to 2.
func lineCoordinate(family int, p hexgrid.GridPosition) int {
	switch family {
	case 0:
		return p.R
	case 1:
		return p.Q
	default:
		return p.Q + p.R
	}
}

// fillGrid lays out a regular street grid. The streets follow two or three of
// the lattice's line families, and neighboring parallel streets are a random
// number of steps apart. A street node sits wherever two streets meet, and
// buildings fill the blocks between the streets.
func (b *builder) fillGrid(a area) {
	spacing := b.randomBetween(b.o.MinStreetSpacing, b.o.MaxStreetSpacing)
	families := []int{0, 1, 2}
	b.rng.Shuffle(len(families), func(i, j int) { families[i], families[j] = families[j], families[i] })
	// With three families and a spacing of 2, the streets would cover every
	// position and leave no room for buildings.
	if spacing == 2 || b.rng.Intn(3) > 0 {
		families = families[:2]
	}

	onStreet := func(family int, p hexgrid.GridPosition) bool {
		coordinate := lineCoordinate(family, p.Sub(a.seed))
		return ((coordinate%spacing)+spacing)%spacing == 0
	}
	isNode := func(p hexgrid.GridPosition) bool {
		count := 0
		for _, family := range families {
			if onStreet(family, p) {
				count++
			}
		}
		return count >= 2
	}
	isStreet := func(p hexgrid.GridPosition) bool {
		for _, family := range families {
			if onStreet(family, p) {
				return true
			}
		}
		return false
	}

	// Two streets of different families meet only at a node, so the streets
	// cannot cross each other between nodes.
	for _, p := range a.cells {
		if isNode(p) {
			b.addComponent(p, hexgrid.ComponentStyleSingle, nodeRadiusScale, b.lights.node())
		}
	}
	for _, family := range families {
		for _, p := range a.cells {
			// A run of a street starts at a position whose predecessor along
			// the street is outside the area.
			if !onStreet(family, p) || a.contains[p.Sub(latticepath.Direction(family))] {
				continue
			}
			run := []hexgrid.GridPosition{p}
			for next := p.Add(latticepath.Direction(family)); a.contains[next]; next = next.Add(latticepath.Direction(family)) {
				run = append(run, next)
			}
			lines := 1
			if b.rng.Intn(5) == 0 {
				lines = 2
			}
			b.addStreetRun(run, isNode, lines)
		}
	}

	for _, p := range a.cells {
		if !isStreet(p) && b.rng.Float64() < b.o.BuildingDensity {
			scale := b.randomScale(minBuildingScale, maxBuildingScale)
			style := hexgrid.ComponentStyleSingle
			if b.rng.Intn(10) < 3 {
				style = hexgrid.ComponentStyleDouble
			}
			b.addComponent(p, style, scale, b.lights.building())
		}
	}
}

// addStreetRun draws one straight run of a street. The run is split at its
// nodes, and the parts before the first node and after the last node become dead
// ends with terminal pads. If the run has no nodes, addStreetRun draws it as one
// trace that starts at a free cell, so that the renderer draws a terminal pad at
// each end. A run of a single position has no length, so addStreetRun skips it.
func (b *builder) addStreetRun(run []hexgrid.GridPosition, isNode func(hexgrid.GridPosition) bool, lines int) {
	var nodes []int
	for i, p := range run {
		if isNode(p) {
			nodes = append(nodes, i)
		}
	}
	if len(nodes) == 0 {
		if len(run) >= 2 {
			b.addTrace(run, lines, false)
		}
		return
	}
	first, last := nodes[0], nodes[len(nodes)-1]
	if first > 0 {
		deadEnd := slices.Clone(run[:first+1])
		slices.Reverse(deadEnd)
		b.addTrace(deadEnd, lines, false)
	}
	for i := 1; i < len(nodes); i++ {
		b.addTrace(run[nodes[i-1]:nodes[i]+1], lines, true)
	}
	if last < len(run)-1 {
		b.addTrace(run[last:], lines, false)
	}
}

// fillHub places a large landmark near the district's seed. Avenues of two or
// three parallel traces radiate from the landmark, short side streets branch
// from the avenues, and buildings fill some of the remaining space.
func (b *builder) fillHub(a area) {
	landmarkScale := b.randomScale(0.85, 1.0)
	center, found := b.positionNearSeed(a, landmarkScale)
	if !found {
		b.fillPark(a)
		return
	}
	b.addComponent(center, hexgrid.ComponentStyleTriple, landmarkScale, b.lights.landmark())

	avenueDirections := b.rng.Perm(6)[:b.randomBetween(3, 6)]
	slices.Sort(avenueDirections)
	type branchPoint struct {
		p hexgrid.GridPosition
		d int
	}
	var branchPoints []branchPoint
	for _, d := range avenueDirections {
		// The first step of an avenue crosses the landmark's footprint.
		first := center.Add(latticepath.Direction(d))
		if !a.contains[first] || b.occupied[first] {
			continue
		}
		rest, _ := b.freeRun(a, first, d, math.MaxInt)
		avenue := append([]hexgrid.GridPosition{center, first}, rest...)
		if len(avenue) < 4 {
			continue
		}
		lines := b.randomBetween(2, 3)
		nodeSpacing := b.randomBetween(2, 3)
		start := 0
		for i := 2; i < len(avenue); i++ {
			last := i == len(avenue)-1
			if !last && (i-2)%nodeSpacing != 0 {
				continue
			}
			if last {
				b.addComponent(avenue[i], hexgrid.ComponentStyleDouble, 0.4, b.lights.building())
			} else {
				b.addComponent(avenue[i], hexgrid.ComponentStyleSingle, nodeRadiusScale, b.lights.node())
				branchPoints = append(branchPoints, branchPoint{avenue[i], d})
			}
			b.addTrace(avenue[start:i+1], lines, true)
			start = i
		}
	}

	// Side streets turn 60 degrees from their avenue. A side street that runs
	// into another street stops one position early, so that the two streets do
	// not touch.
	for _, branch := range branchPoints {
		for _, turn := range []int{-1, 1} {
			if b.rng.Intn(10) < 4 {
				continue
			}
			run, blocked := b.freeRun(a, branch.p, branch.d+turn, b.randomBetween(2, 5))
			if blocked && len(run) > 0 {
				run = run[:len(run)-1]
			}
			if len(run) < 2 {
				continue
			}
			path := append([]hexgrid.GridPosition{branch.p}, run...)
			end := path[len(path)-1]
			if b.rng.Intn(2) == 0 {
				b.addComponent(end, hexgrid.ComponentStyleSingle, b.randomScale(minBuildingScale, maxBuildingScale), b.lights.building())
				b.addTrace(path, 1, true)
			} else {
				b.addTrace(path, 1, false)
			}
		}
	}

	b.addBuildings(a, b.o.BuildingDensity*0.5)
}

// positionNearSeed returns the free position closest to the district's seed
// where a component with the given radius scale fits.
func (b *builder) positionNearSeed(a area, scale float64) (hexgrid.GridPosition, bool) {
	var best hexgrid.GridPosition
	bestDistance := math.MaxInt
	for _, p := range a.cells {
		distance := p.DistanceTo(a.seed)
		if distance < bestDistance && b.canPlace(a, p, scale) {
			best, bestDistance = p, distance
		}
	}
	return best, bestDistance < math.MaxInt
}

// fillIndustrial places a few large buildings and connects them with routed
// bundles of one to three traces. The bundles form a spanning tree, plus one
// extra connection when one fits.
func (b *builder) fillIndustrial(a area) {
	target := min(max(len(a.cells)/30, 2), 6)
	var plants []hexgrid.GridPosition
	for _, i := range b.rng.Perm(len(a.cells)) {
		if len(plants) == target {
			break
		}
		p := a.cells[i]
		scale := b.randomScale(0.65, 0.95)
		tooClose := slices.ContainsFunc(plants, func(other hexgrid.GridPosition) bool {
			return p.DistanceTo(other) < 4
		})
		if tooClose || !b.canPlace(a, p, scale) {
			continue
		}
		style := hexgrid.ComponentStyleDouble
		if b.rng.Intn(2) == 0 {
			style = hexgrid.ComponentStyleTriple
		}
		b.addComponent(p, style, scale, b.lights.landmark())
		plants = append(plants, p)
	}

	// Prim's algorithm connects the plants into a tree, and it always adds the
	// shortest connection from the tree to a plant outside it.
	connected := map[hexgrid.GridPosition]bool{}
	if len(plants) > 0 {
		connected[plants[0]] = true
	}
	for len(connected) < len(plants) {
		var from, to hexgrid.GridPosition
		shortest := math.MaxInt
		for _, p := range plants {
			for _, q := range plants {
				if connected[p] && !connected[q] && p.DistanceTo(q) < shortest {
					from, to, shortest = p, q, p.DistanceTo(q)
				}
			}
		}
		connected[to] = true
		if path := b.route(a, from, to); path != nil {
			b.addTrace(path, b.randomBetween(1, 3), true)
		}
	}
	if len(plants) >= 3 && b.rng.Intn(2) == 0 {
		from, to := plants[0], plants[len(plants)-1]
		if path := b.route(a, from, to); path != nil {
			b.addTrace(path, b.randomBetween(1, 2), true)
		}
	}

	b.addBuildings(a, b.o.BuildingDensity*0.3)
}

// fillPark places a plaza near the district's seed, draws a few short winding
// trails, and scatters small buildings. The plaza is a monument inside a
// hexagonal ring path.
func (b *builder) fillPark(a area) {
	b.addPlaza(a)

	trails := 1 + len(a.cells)/50
	for range trails {
		if len(a.cells) == 0 {
			break
		}
		start := a.cells[b.rng.Intn(len(a.cells))]
		if !b.isFree(a, start) {
			continue
		}
		path := []hexgrid.GridPosition{start}
		visited := map[hexgrid.GridPosition]bool{start: true}
		d := b.rng.Intn(6)
		for range b.randomBetween(4, 10) {
			if b.rng.Intn(10) < 3 {
				d += []int{-1, 1}[b.rng.Intn(2)]
			}
			next := path[len(path)-1].Add(latticepath.Direction(d))
			if !b.isFree(a, next) || visited[next] {
				break
			}
			path = append(path, next)
			visited[next] = true
		}
		if len(path) < 4 {
			continue
		}
		b.addComponent(start, hexgrid.ComponentStyleSingle, 0.24, b.lights.node())
		b.addTrace(path, 1, false)
	}

	for _, p := range a.cells {
		if b.rng.Float64() < b.o.BuildingDensity*0.25 && b.isFree(a, p) {
			b.addComponent(p, hexgrid.ComponentStyleSingle, b.randomScale(0.16, 0.26), b.lights.building())
		}
	}
}

// addPlaza places a monument at the free position nearest to the district's
// seed and surrounds it with a closed ring path two or three steps away. The
// ring starts and ends at a small component on the ring. If the ring does not
// fit, addPlaza places nothing.
func (b *builder) addPlaza(a area) {
	monumentScale := b.randomScale(0.7, 0.95)
	center, found := b.positionNearSeed(a, monumentScale)
	if !found {
		return
	}
	radius := b.randomBetween(2, 3)
	ring := hexRing(center, radius)
	for _, p := range ring {
		if !b.isFree(a, p) {
			return
		}
	}
	b.addComponent(center, hexgrid.ComponentStyleTriple, monumentScale, b.lights.landmark())
	b.addComponent(ring[0], hexgrid.ComponentStyleSingle, nodeRadiusScale, b.lights.node())
	b.addTrace(append(ring, ring[0]), 1, true)
}

// hexRing returns the positions at the given distance from center, in order
// around the ring. A ring of radius r has 6*r positions.
func hexRing(center hexgrid.GridPosition, radius int) []hexgrid.GridPosition {
	var ring []hexgrid.GridPosition
	p := center
	for range radius {
		p = p.Add(latticepath.Direction(4))
	}
	for side := range 6 {
		for range radius {
			ring = append(ring, p)
			p = p.Add(latticepath.Direction(side))
		}
	}
	return ring
}
