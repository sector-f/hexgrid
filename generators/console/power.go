package console

import (
	"cmp"
	"math"
	"math/rand"
	"slices"
)

// cutPower turns off about the given share of the panels. The power fails far
// from the main display, or from a random panel if there is none.
func cutPower(panels []*panel, share float64, rng *rand.Rand) {
	center := panels[rng.Intn(len(panels))].middle()
	for _, p := range panels {
		if p.main {
			center = p.middle()
		}
	}
	order := slices.Clone(panels)
	slices.SortStableFunc(order, func(a, b *panel) int {
		return cmp.Compare(b.middle().DistanceTo(center), a.middle().DistanceTo(center))
	})
	off := make(map[*panel]bool)
	for _, p := range order {
		if off[p] {
			continue
		}
		group := []*panel{p}
		for _, q := range panels {
			if q.twin == p || p.twin == q {
				group = append(group, q)
			}
		}
		if float64(len(off)+len(group)) > share*float64(len(panels))+0.5 {
			break
		}
		for _, q := range group {
			q.unpowered, off[q] = true, true
		}
	}
	// The console keeps at least one powered panel unless the options say
	// otherwise.
	if len(off) == len(panels) && share < 1 {
		order[len(order)-1].unpowered = false
	}
}

// weight is how much p adds to its color. The main display is mostly empty.
func (p *panel) weight() float64 {
	if p.main {
		return 0.4 * float64(p.size())
	}
	return float64(p.size())
}

// raiseAlert gives about the given share of the powered panels the accent color.
// The panels of a patch bay, the panels of a row in a rack, and two panels that
// mirror each other have the same color.
func raiseAlert(panels []*panel, bayOf []int, share float64, rng *rand.Rand) {
	root := make([]int, len(panels))
	index := make(map[*panel]int)
	for i, p := range panels {
		root[i], index[p] = i, i
	}
	find := func(i int) int {
		for root[i] != i {
			i = root[i]
		}
		return i
	}
	rows := make(map[int]int)
	for i, p := range panels {
		switch {
		case p.row != 0:
			if first, ok := rows[p.row]; ok {
				root[find(i)] = find(first)
			}
			rows[p.row] = i
			continue
		case bayOf[i] >= 0:
			root[find(i)] = find(bayOf[i])
		}
		if p.twin != nil {
			root[find(i)] = find(index[p.twin])
		}
	}
	var groups [][]*panel
	groupOf := make(map[int]int)
	total := 0.0
	for i, p := range panels {
		if p.unpowered {
			continue
		}
		g, ok := groupOf[find(i)]
		if !ok {
			g = len(groups)
			groupOf[find(i)] = g
			groups = append(groups, nil)
		}
		groups[g] = append(groups[g], p)
		total += p.weight()
	}
	if share == 0 {
		return
	}
	order := rng.Perm(len(groups))
	var best []int
	bestError := math.Inf(1)
	if len(groups) == 1 {
		// All panels have one color, and it is the base color for a small share.
		bestError = share
	}
	for range 200 {
		rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		sum := 0.0
		for n, g := range order {
			for _, p := range groups[g] {
				sum += p.weight()
			}
			// Both colors appear unless the options ask for one of them.
			if n+1 == len(order) && share < 1 && len(order) > 1 {
				break
			}
			if miss := math.Abs(sum/total - share); miss < bestError-1e-9 {
				best, bestError = slices.Clone(order[:n+1]), miss
			}
		}
	}
	for _, g := range best {
		for _, p := range groups[g] {
			p.accent = true
		}
	}
}
