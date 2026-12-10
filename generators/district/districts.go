package district

import (
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// seedCandidates is the number of random positions that placeSeeds compares
// when it chooses each district seed.
const seedCandidates = 12

// partition assigns the lattice's faces to districts and finds the borders
// between the districts.
type partition struct {
	// seeds holds the position that defines each district.
	seeds []hexgrid.GridPosition
	// faceDistrict maps each face whose corners are all in the domain to the
	// index of its district.
	faceDistrict map[faceKey]int
	// interior lists, for each district, the positions whose six surrounding
	// faces all belong to that district. Buildings and streets use only these
	// positions, so they never touch a border.
	interior [][]hexgrid.GridPosition
	// borders holds one path of neighboring positions for each border segment.
	// Every path starts and ends at a junction.
	borders [][]hexgrid.GridPosition
	// junctions lists the positions where three or more districts meet, where
	// a border reaches the edge of the domain, and one position on each border
	// that forms a closed loop.
	junctions []hexgrid.GridPosition
}

// newPartition divides the lattice into o.DistrictCount districts.
func newPartition(l lattice, rng *rand.Rand) partition {
	p := partition{seeds: placeSeeds(l, rng, l.o.DistrictCount)}
	p.assignFaces(l, rng)
	p.findInteriors(l)
	p.findBorders(l)
	return p
}

// placeSeeds chooses count well-separated positions with Mitchell's
// best-candidate algorithm. For each seed, it draws seedCandidates random
// positions and keeps the one that is farthest from the seeds chosen so far.
func placeSeeds(l lattice, rng *rand.Rand, count int) []hexgrid.GridPosition {
	count = min(count, len(l.cells))
	seeds := make([]hexgrid.GridPosition, 0, count)
	chosen := make(map[hexgrid.GridPosition]bool, count)
	for len(seeds) < count {
		var best hexgrid.GridPosition
		bestDistance := -1.0
		for range seedCandidates {
			candidate := l.cells[rng.Intn(len(l.cells))]
			if chosen[candidate] {
				continue
			}
			distance := math.Inf(1)
			for _, seed := range seeds {
				distance = min(distance, squaredDistance(l, candidate, seed))
			}
			if distance > bestDistance {
				best, bestDistance = candidate, distance
			}
		}
		// Every candidate was already a seed, which can happen only on a tiny
		// lattice. The next round draws new candidates.
		if bestDistance < 0 {
			continue
		}
		seeds = append(seeds, best)
		chosen[best] = true
	}
	return seeds
}

func squaredDistance(l lattice, a, b hexgrid.GridPosition) float64 {
	pa, pb := l.point(a), l.point(b)
	dx, dy := pa.X-pb.X, pa.Y-pb.Y
	return dx*dx + dy*dy
}

// smoothingPasses is the number of times that smoothCoarseFaces visits every
// coarse face.
const smoothingPasses = 2

// assignFaces assigns each face to a district in two stages. First, it assigns
// each face of a coarse lattice, whose lines are every o.BorderStep lines of the
// fine lattice, to the district whose seed is nearest. Then each fine face takes
// the district of the coarse face that contains it. The borders therefore
// follow the coarse lattice lines, and a border that cannot follow one straight
// line turns at most every o.BorderStep positions.
func (p *partition) assignFaces(l lattice, rng *rand.Rand) {
	step := l.o.BorderStep
	coarseDistrict := make(map[faceKey]int)
	coarseCorners := make(map[faceKey][3]hexgrid.GridPosition)
	var coarseKeys []faceKey

	p.faceDistrict = make(map[faceKey]int)
	var fineKeys []faceKey
	for _, cell := range l.cells {
		for i := range 6 {
			b, c := cell.Add(latticepath.Direction(i)), cell.Add(latticepath.Direction(i+1))
			key := newFaceKey(cell, b, c)
			if _, done := p.faceDistrict[key]; done || !l.inDomain[b] || !l.inDomain[c] {
				continue
			}
			p.faceDistrict[key] = -1
			fineKeys = append(fineKeys, key)
			corners := coarseFaceCorners(key, step)
			coarseKey := newFaceKey(corners[0], corners[1], corners[2])
			if _, seen := coarseCorners[coarseKey]; !seen {
				coarseCorners[coarseKey] = corners
				coarseKeys = append(coarseKeys, coarseKey)
			}
		}
	}

	seedPoints := p.jitteredSeedPoints(rng)
	for _, key := range coarseKeys {
		// The key is the sum of three corners, so key*step/3 is the coarse
		// face's centroid in fine axial coordinates.
		q, r := float64(key.Q*step)/3, float64(key.R*step)/3
		nearest, nearestDistance := 0, math.Inf(1)
		for district, seed := range seedPoints {
			if distance := hexDistance(q-seed.Q, r-seed.R); distance < nearestDistance {
				nearest, nearestDistance = district, distance
			}
		}
		coarseDistrict[key] = nearest
	}
	smoothCoarseFaces(coarseKeys, coarseCorners, coarseDistrict)

	for _, key := range fineKeys {
		corners := coarseFaceCorners(key, step)
		p.faceDistrict[key] = coarseDistrict[newFaceKey(corners[0], corners[1], corners[2])]
	}
}

// fractionalPosition is a point in fine axial coordinates that need not be a
// lattice position.
type fractionalPosition struct{ Q, R float64 }

// jitteredSeedPoints returns the seeds, each moved by a random fraction of a
// step. Without that offset, two seeds on the same lattice line would be
// equally distant from a whole region of faces, and the order of the seeds
// would decide the border's shape there.
func (p *partition) jitteredSeedPoints(rng *rand.Rand) []fractionalPosition {
	points := make([]fractionalPosition, len(p.seeds))
	for i, seed := range p.seeds {
		points[i] = fractionalPosition{float64(seed.Q) + rng.Float64() - 0.5, float64(seed.R) + rng.Float64() - 0.5}
	}
	return points
}

// hexDistance returns the hex distance of an offset in fractional axial
// coordinates. For a whole-number offset, it is the number of steps between
// neighboring positions. Its circles are hexagons whose sides and corners point
// along the lattice lines, so most of the borders between districts follow
// lattice lines. With Euclidean distance, many more borders would zigzag.
func hexDistance(dq, dr float64) float64 {
	return max(math.Abs(dq), math.Abs(dr), math.Abs(dq+dr))
}

// coarseFaceCorners returns the corners of the coarse face that contains the
// centroid of the fine face with the given key. The corners are in coarse
// axial coordinates, so the coarse position (Q, R) is at the fine position
// (step*Q, step*R). A fine face's centroid never lies on a coarse lattice line,
// so exactly one coarse face contains it.
func coarseFaceCorners(key faceKey, step int) [3]hexgrid.GridPosition {
	// The key is three times the fine centroid.
	u := float64(key.Q) / float64(3*step)
	v := float64(key.R) / float64(3*step)
	q, r := math.Floor(u), math.Floor(v)
	a := hexgrid.GridPosition{Q: int(q), R: int(r)}
	east, southeast := a.Add(latticepath.Directions[0]), a.Add(latticepath.Directions[1])
	// The parallelogram from a to a+east+southeast holds two faces, and the
	// line from east to southeast separates them.
	if (u-q)+(v-r) < 1 {
		return [3]hexgrid.GridPosition{a, east, southeast}
	}
	return [3]hexgrid.GridPosition{east, southeast, east.Add(latticepath.Directions[1])}
}

// smoothCoarseFaces removes single-face teeth and zigzags from the borders. A
// face whose neighbors on two of its three sides belong to one other district
// joins that district. The function updates the faces in place and in a fixed
// order, so that a row of faces whose districts alternate becomes one straight
// border instead of swapping districts all at once.
func smoothCoarseFaces(keys []faceKey, corners map[faceKey][3]hexgrid.GridPosition, district map[faceKey]int) {
	for range smoothingPasses {
		for _, key := range keys {
			c := corners[key]
			count := make(map[int]int)
			for i := range 3 {
				a, b, opposite := c[i], c[(i+1)%3], c[(i+2)%3]
				// The neighbor across the side from a to b has the corner that
				// mirrors opposite across that side.
				neighbor := newFaceKey(a, b, a.Add(b).Sub(opposite))
				if neighborDistrict, ok := district[neighbor]; ok && neighborDistrict != district[key] {
					count[neighborDistrict]++
				}
			}
			for other, n := range count {
				if n >= 2 {
					district[key] = other
				}
			}
		}
	}
}

// findInteriors lists the positions that lie strictly inside each district.
func (p *partition) findInteriors(l lattice) {
	p.interior = make([][]hexgrid.GridPosition, len(p.seeds))
	for _, cell := range l.cells {
		if district, ok := p.strictDistrict(cell); ok {
			p.interior[district] = append(p.interior[district], cell)
		}
	}
}

// strictDistrict returns the district of the six faces around position, and
// it reports false if those faces do not all belong to one district.
func (p *partition) strictDistrict(position hexgrid.GridPosition) (int, bool) {
	district := -1
	for _, face := range facesAround(position) {
		faceDistrict, ok := p.faceDistrict[face]
		if !ok || (district >= 0 && faceDistrict != district) {
			return 0, false
		}
		district = faceDistrict
	}
	return district, true
}

// isBorderEdge reports whether the line from a to a+latticepath.Direction(i)
// separates two districts. A line on the edge of the domain has only one face,
// and it is not a border.
func (p *partition) isBorderEdge(a hexgrid.GridPosition, i int) bool {
	left, right := facesBesideEdge(a, i)
	leftDistrict, leftOK := p.faceDistrict[left]
	rightDistrict, rightOK := p.faceDistrict[right]
	return leftOK && rightOK && leftDistrict != rightDistrict
}

// findBorders splits the border lines into paths that run between junctions.
// A junction is a position where the number of border lines is not two.
func (p *partition) findBorders(l lattice) {
	// neighbors lists the border lines at each position as direction indexes.
	neighbors := make(map[hexgrid.GridPosition][]int)
	for _, cell := range l.cells {
		for i := range 6 {
			if p.isBorderEdge(cell, i) {
				neighbors[cell] = append(neighbors[cell], i)
			}
		}
	}

	type edge struct {
		from hexgrid.GridPosition
		i    int
	}
	used := make(map[edge]bool)
	useEdge := func(from hexgrid.GridPosition, i int) {
		used[edge{from, i}] = true
		used[edge{from.Add(latticepath.Direction(i)), (i + 3) % 6}] = true
	}
	isJunction := make(map[hexgrid.GridPosition]bool)

	// walk follows the border from start along direction i until it reaches a
	// junction, and it returns the positions that it visits.
	walk := func(start hexgrid.GridPosition, i int) []hexgrid.GridPosition {
		path := []hexgrid.GridPosition{start}
		position := start
		for {
			useEdge(position, i)
			position = position.Add(latticepath.Direction(i))
			path = append(path, position)
			if isJunction[position] {
				return path
			}
			// A position that is not a junction has exactly two border lines.
			// The walk leaves along the one that it did not arrive on.
			next := neighbors[position]
			if used[edge{position, next[0]}] {
				i = next[1]
			} else {
				i = next[0]
			}
		}
	}

	for _, cell := range l.cells {
		if len(neighbors[cell]) > 0 && len(neighbors[cell]) != 2 {
			isJunction[cell] = true
			p.junctions = append(p.junctions, cell)
		}
	}
	for _, junction := range slices.Clone(p.junctions) {
		for _, i := range neighbors[junction] {
			if !used[edge{junction, i}] {
				p.borders = append(p.borders, walk(junction, i))
			}
		}
	}
	// The border lines that remain form closed loops without a junction. Each
	// loop gets a junction at its first position, so that its trace has a
	// component to start and end at.
	for _, cell := range l.cells {
		for _, i := range neighbors[cell] {
			if used[edge{cell, i}] {
				continue
			}
			isJunction[cell] = true
			p.junctions = append(p.junctions, cell)
			p.borders = append(p.borders, walk(cell, i))
		}
	}
}
