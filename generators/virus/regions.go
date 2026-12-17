package virus

const (
	// plazaRadius is the radius of the open area around the core that no
	// subnet claims, in lattice steps.
	plazaRadius = 3
	// seedCandidates is the number of random cells that the generator
	// compares when it places the seed of each subnet.
	seedCandidates = 20
	// minSeedDistance is the smallest distance in lattice steps between two
	// subnet seeds, and between a seed and the core.
	minSeedDistance = 6
	// regionNoise is the largest random extra cost of claiming a cell, which
	// makes the borders between the subnets wander.
	regionNoise = 0.3
	// grownSubnetCells is the average number of cells that a subnet claims
	// if Options.GrowFromCenter is true. It is about the size of a subnet
	// when twelve subnets fill the default canvas, so that the default number
	// of subnets covers about as much of the default canvas in both layouts.
	grownSubnetCells = 240
	// seedJitter is the largest random amount, in lattice steps, that the
	// generator adds to the distance from the core of each candidate seed if
	// Options.GrowFromCenter is true, so that the subnets do not grow around
	// the core in a fixed order.
	seedJitter = 4
)

type regionClaim struct {
	position cell
	subnet   int
}

// partition divides the canvas into subnets. By default, it spreads the
// subnets over the whole canvas with fillCanvas. If Options.GrowFromCenter is
// true, it grows them outward from the core with growFromCenter instead, and
// the cells that no subnet claims stay empty. A gap of one cell separates two
// subnets, and no subnet claims the plaza around the core. Each subnet's hub
// sits at the cell farthest from its edge, and its firewall sits at the edge
// cell nearest to the core that lies next to a gap or to the plaza.
func (n *network) partition() {
	var owner map[cell]int
	var regions int
	if n.o.GrowFromCenter {
		owner, regions = n.growFromCenter()
	} else {
		owner, regions = n.fillCanvas()
	}
	for _, p := range n.cells {
		if _, claimed := owner[p]; !claimed && !inPlaza(p) {
			n.void[p] = true
		}
	}

	// A cell next to a cell of a subnet with a lower index, or next to the
	// plaza, becomes part of the gap. A cell next to the edge of the canvas
	// or next to an empty cell does not, so the subnets reach the edges of
	// the network.
	for _, p := range n.cells {
		s, claimed := owner[p]
		if !claimed {
			continue
		}
		gap := false
		for _, d := range directions {
			next := p.Add(d)
			if !n.onCanvas[next] || n.void[next] {
				continue
			}
			if other, ok := owner[next]; !ok || other < s {
				gap = true
			}
		}
		if !gap {
			n.interior[p] = s
		}
	}
	n.computeEdges()

	// A region that is all gap becomes no subnet, so the subnets are
	// numbered again in the order of their regions.
	number := make([]int, regions)
	for s := range regions {
		number[s] = outside
		sub := subnet{sparseness: 0.15 + 0.4*n.rng.Float64()}
		var gate cell
		hasGate := false
		for _, p := range n.cells {
			if o, inside := n.interior[p]; !inside || o != s {
				continue
			}
			if n.edge[p] > sub.radius {
				sub.center, sub.radius = p, n.edge[p]
			}
			if n.edge[p] == 1 && n.touchesGap(p) && (!hasGate || p.DistanceTo(cell{}) < gate.DistanceTo(cell{})) {
				gate, hasGate = p, true
			}
		}
		if !hasGate {
			continue
		}
		number[s] = len(n.subnets)
		sub.firewall = n.addDevice(gate, firewall, number[s])
		n.subnets = append(n.subnets, sub)
	}
	for p, s := range n.interior {
		n.interior[p] = number[s]
		if number[s] == outside {
			delete(n.interior, p)
			delete(n.edge, p)
		}
	}
	n.subnetCells = make([][]cell, len(n.subnets))
	for _, p := range n.cells {
		if s, inside := n.interior[p]; inside {
			n.subnetCells[s] = append(n.subnetCells[s], p)
		}
	}
}

// inPlaza reports whether p lies in the open area around the core.
func inPlaza(p cell) bool {
	return p.DistanceTo(cell{}) <= plazaRadius
}

// touchesGap reports whether a neighbor of p lies in a gap between the
// subnets or in the plaza, where the backbone can reach it.
func (n *network) touchesGap(p cell) bool {
	for _, d := range directions {
		next := p.Add(d)
		if _, inside := n.interior[next]; n.onCanvas[next] && !inside && !n.void[next] {
			return true
		}
	}
	return false
}

// fillCanvas places a seed for each subnet with placeSeeds, and each seed
// claims cells outward from itself. The cheapest claim wins each cell, as in
// a Voronoi diagram with noisy distances, so the subnets cover the whole
// canvas. It returns the subnet that claimed each cell and the number of
// subnets.
func (n *network) fillCanvas() (map[cell]int, int) {
	seeds := n.placeSeeds()
	noise := n.regionNoise()
	owner := map[cell]int{}
	var q queue[regionClaim]
	for s, p := range seeds {
		q.push(0, regionClaim{p, s})
	}
	for q.Len() > 0 {
		cost, c := q.pop()
		if _, claimed := owner[c.position]; claimed {
			continue
		}
		owner[c.position] = c.subnet
		for _, d := range directions {
			next := c.position.Add(d)
			if _, claimed := owner[next]; claimed || !n.onCanvas[next] || inPlaza(next) {
				continue
			}
			q.push(cost+1+noise[next], regionClaim{next, c.subnet})
		}
	}
	return owner, len(seeds)
}

// growFromCenter grows up to Options.Subnets subnets outward from the core,
// one after another. Each subnet starts at the unclaimed cell next to the
// claimed area, or next to the plaza, that lies nearest to the core after
// a random jitter of up to seedJitter steps. It then claims the cheapest
// cells around its start, with the same noisy costs as fillCanvas, until it
// holds a random number of cells from 70% to 130% of grownSubnetCells, or
// until no unclaimed cell is left within its reach. The network therefore
// forms one organic blob around the core, and the cells beyond it stay empty.
// growFromCenter stops early if no unclaimed cell touches the claimed area.
// It returns the subnet that claimed each cell and the number of subnets.
func (n *network) growFromCenter() (map[cell]int, int) {
	noise := n.regionNoise()
	owner := map[cell]int{}
	claimed := func(p cell) bool {
		_, ok := owner[p]
		return ok || inPlaza(p)
	}
	touchesClaimed := func(p cell) bool {
		for _, d := range directions {
			if claimed(p.Add(d)) {
				return true
			}
		}
		return false
	}

	regions := 0
	for regions < n.o.Subnets {
		var seed cell
		bestScore, found := 0.0, false
		for _, p := range n.cells {
			if claimed(p) || !touchesClaimed(p) {
				continue
			}
			score := float64(p.DistanceTo(cell{})) + seedJitter*n.rng.Float64()
			if !found || score < bestScore {
				seed, bestScore, found = p, score, true
			}
		}
		if !found {
			break
		}

		size := int(grownSubnetCells * (0.7 + 0.6*n.rng.Float64()))
		var q queue[cell]
		q.push(0, seed)
		for claimedCells := 0; q.Len() > 0 && claimedCells < size; {
			cost, p := q.pop()
			if claimed(p) {
				continue
			}
			owner[p] = regions
			claimedCells++
			for _, d := range directions {
				if next := p.Add(d); n.onCanvas[next] && !claimed(next) {
					q.push(cost+1+noise[next], next)
				}
			}
		}
		regions++
	}
	return owner, regions
}

// regionNoise draws the random extra cost of claiming each cell.
func (n *network) regionNoise() map[cell]float64 {
	noise := map[cell]float64{}
	for _, p := range n.cells {
		noise[p] = regionNoise * n.rng.Float64()
	}
	return noise
}

// placeSeeds places up to Options.Subnets seeds with Mitchell's best-candidate
// algorithm. For each seed, it draws seedCandidates random cells and keeps the
// one farthest from the core and from the seeds that it has already placed,
// so that the seeds spread evenly over the canvas. It stops early if the best
// candidate lies closer than minSeedDistance to the core or to another seed.
func (n *network) placeSeeds() []cell {
	var seeds []cell
	for len(seeds) < n.o.Subnets {
		var best cell
		bestDistance := -1
		for range seedCandidates {
			c := n.cells[n.rng.Intn(len(n.cells))]
			distance := c.DistanceTo(cell{})
			for _, s := range seeds {
				distance = min(distance, c.DistanceTo(s))
			}
			if distance > bestDistance {
				best, bestDistance = c, distance
			}
		}
		if bestDistance < minSeedDistance {
			break
		}
		seeds = append(seeds, best)
	}
	return seeds
}

// computeEdges finds the edge distance of every interior cell with a
// breadth-first search that starts at the cells next to the outside of their
// subnets.
func (n *network) computeEdges() {
	n.edge = map[cell]int{}
	var frontier []cell
	for _, p := range n.cells {
		s, inside := n.interior[p]
		if !inside {
			continue
		}
		for _, d := range directions {
			if other, in := n.interior[p.Add(d)]; !in || other != s {
				n.edge[p] = 1
				frontier = append(frontier, p)
				break
			}
		}
	}
	for len(frontier) > 0 {
		var next []cell
		for _, p := range frontier {
			for _, d := range directions {
				q := p.Add(d)
				if s, inside := n.interior[q]; inside && s == n.interior[p] {
					if _, done := n.edge[q]; !done {
						n.edge[q] = n.edge[p] + 1
						next = append(next, q)
					}
				}
			}
		}
		frontier = next
	}
}
