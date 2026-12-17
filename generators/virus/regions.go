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
)

type regionClaim struct {
	position cell
	subnet   int
}

// partition divides the canvas into subnets. It places a seed for each
// subnet, and each seed claims cells outward from itself. The cheapest claim
// wins each cell, as in a Voronoi diagram with noisy distances. A gap of one
// cell separates two subnets, and no subnet claims the plaza around the core.
// Each subnet's hub sits at the cell farthest from its edge, and its firewall
// sits at the edge cell nearest to the core.
func (n *network) partition() {
	seeds := n.placeSeeds()
	noise := map[cell]float64{}
	for _, p := range n.cells {
		noise[p] = regionNoise * n.rng.Float64()
	}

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
			if _, claimed := owner[next]; claimed || !n.onCanvas[next] || next.DistanceTo(cell{}) <= plazaRadius {
				continue
			}
			q.push(cost+1+noise[next], regionClaim{next, c.subnet})
		}
	}

	// A cell next to a cell of a subnet with a lower index, or next to the
	// plaza, becomes part of the gap. A cell next to the edge of the canvas
	// does not, so the subnets reach the edges.
	for _, p := range n.cells {
		s, claimed := owner[p]
		if !claimed {
			continue
		}
		gap := false
		for _, d := range directions {
			next := p.Add(d)
			if !n.onCanvas[next] {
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

	// A seed whose region is all gap becomes no subnet, so the subnets are
	// numbered again in the order of their seeds.
	number := make([]int, len(seeds))
	for s := range seeds {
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
			if n.edge[p] == 1 && (!hasGate || p.DistanceTo(cell{}) < gate.DistanceTo(cell{})) {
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
