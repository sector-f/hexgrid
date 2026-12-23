package console

import (
	"cmp"
	"context"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// port identifies one side of one panel.
type port struct{ panel, side int }

// ribbon joins two sides of neighboring panels.
type ribbon struct {
	a, b port
	// lines is the number of traces to draw, and paths holds the traces.
	lines int
	paths [][]pos
}

// claim fills in the owners of the cells of the board.
func (b *board) claim(panels []*panel) {
	for i, p := range panels {
		for r := p.top; r <= p.bottom; r++ {
			for x := p.leftAt(r); x <= p.rightAt(r); x += 2 {
				if at := b.index(cell(x, r)); at >= 0 {
					b.owner[at] = i + 1
				}
			}
		}
	}
}

// neighbors returns a ribbon for each two sides of different panels that face each
// other across a gap, with at least three cells to spare.
func (b *board) neighbors(panels []*panel, gap int) []ribbon {
	sideOf := make(map[pos]port)
	for i, p := range panels {
		for s, side := range p.sides {
			for _, q := range side.cells {
				sideOf[q] = port{i, s}
			}
		}
	}
	type pair struct{ a, b port }
	facing := make(map[pair]int)
	var pairs []pair
	for i, p := range panels {
		for s, side := range p.sides {
			directions := []int{east}
			if p.sides[s].angle == math.Pi/2 {
				directions = []int{southeast, southwest}
			} else if math.Cos(side.angle) < 0.1 {
				continue // the panel on the other side finds this pair
			}
			for _, from := range side.cells {
				for _, d := range directions {
					for n := 1; n <= 2*gap+4; n++ {
						at := b.index(step(from, d, n))
						if at < 0 {
							break
						}
						if b.owner[at] == 0 {
							continue
						}
						other, ok := sideOf[step(from, d, n)]
						if ok && other.panel != i {
							k := pair{port{i, s}, other}
							if facing[k] == 0 {
								pairs = append(pairs, k)
							}
							facing[k]++
						}
						break
					}
				}
			}
		}
	}
	var ribbons []ribbon
	for _, k := range pairs {
		if facing[k] >= 3 {
			ribbons = append(ribbons, ribbon{a: k.a, b: k.b})
		}
	}
	return ribbons
}

// chooseBays returns, for each panel, the index of the patch bay that it belongs
// to, or -1. A bay belongs to itself, and no two bays are neighbors. It considers
// the panels for which suitable returns true.
func chooseBays(panels []*panel, near [][]int, suitable func(*panel) bool, rng *rand.Rand) []int {
	twinOf := make([]int, len(panels))
	index := make(map[*panel]int)
	for i, p := range panels {
		index[p], twinOf[i] = i, -1
	}
	var fit []int
	mean := 1.0
	for i, p := range panels {
		if p.twin != nil {
			j := index[p.twin]
			twinOf[i], twinOf[j] = j, i
		}
		if suitable(p) {
			fit = append(fit, i)
		}
		mean += float64(p.size()) / float64(len(panels))
	}
	var best []int
	bestScore := math.Inf(-1)
	covered, isBay := make([]bool, len(panels)), make([]bool, len(panels))
	for range 400 {
		rng.Shuffle(len(fit), func(i, j int) { fit[i], fit[j] = fit[j], fit[i] })
		clear(covered)
		clear(isBay)
		var bays []int
		score := 0.0
		for _, i := range fit {
			// The bays of a cockpit are symmetric, like its panels.
			group := []int{i}
			if j := twinOf[i]; j >= 0 {
				if slices.Contains(near[i], j) {
					continue
				}
				group = append(group, j)
			}
			fresh := 0
			for _, j := range near[i] {
				if isBay[j] {
					fresh = -len(panels)
				}
				if !covered[j] {
					fresh++
				}
			}
			if isBay[i] || fresh < 2 {
				continue
			}
			for _, k := range group {
				isBay[k], covered[k] = true, true
				for _, j := range near[k] {
					covered[j] = true
				}
				bays = append(bays, k)
				score -= 1.4 + 0.8*float64(panels[k].size())/mean
			}
		}
		for _, c := range covered {
			if c {
				score += 2
			}
		}
		if score > bestScore {
			best, bestScore = bays, score
		}
	}
	bayOf, load := make([]int, len(panels)), make([]int, len(panels))
	for i := range bayOf {
		bayOf[i] = -1
	}
	for _, h := range best {
		bayOf[h] = h
	}
	for i := range panels {
		if bayOf[i] == i {
			continue
		}
		for _, h := range near[i] {
			if bayOf[h] == h && (bayOf[i] < 0 || load[h] < load[bayOf[i]]) {
				bayOf[i] = h
			}
		}
		if bayOf[i] >= 0 {
			load[bayOf[i]]++
		}
	}
	return bayOf
}

// wirer routes ribbons through the gaps between the panels. The traces of a ribbon
// start in the middle of a side of one panel and end in the middle of a side of
// another one.
type wirer struct {
	board   *board
	panels  []*panel
	ribbons []ribbon
	rng     *rand.Rand
	// walls holds the number of neighbors of each cell that belong to panels, or -1
	// for a cell that no ribbon can use.
	walls []int
	// used holds the index of the ribbon that uses each cell plus one.
	used []int
}

// findWalls fills in w.walls.
func (w *wirer) findWalls() {
	b := w.board
	w.walls = make([]int, len(b.owner))
	for at := range w.walls {
		// A path along the edge of the canvas would zigzag there.
		q := b.position(at)
		if x := xOf(q); b.index(q) != at || b.owner[at] != 0 || max(x, -x) > b.limit(q.R)-2 || q.R <= -b.bottom || q.R >= b.bottom {
			w.walls[at] = -1
			continue
		}
		for _, next := range b.next[at] {
			if next >= 0 && b.owner[next] != 0 {
				w.walls[at]++
			}
		}
	}
}

// wire routes the ribbons, with up to lines traces in each. It gives fewer traces
// to a ribbon that has no room for all of them, and it leaves out the ribbons that
// have no room for two, or for one if lines is 1.
func (w *wirer) wire(ctx context.Context, lines int) ([]ribbon, error) {
	for i := range w.ribbons {
		w.ribbons[i].lines = lines
	}
	w.used = make([]int, len(w.board.owner))
	w.findWalls()
	for {
		routed, err := w.search(ctx)
		if err != nil {
			return nil, err
		}
		complete := true
		w.ribbons = nil
		for _, r := range routed {
			if len(r.paths) < r.lines {
				complete = false
				if r.lines--; r.lines < min(2, lines) {
					continue
				}
			}
			w.ribbons = append(w.ribbons, r)
		}
		if complete {
			return w.ribbons, nil
		}
	}
}

// plan is the order in which to route the ribbons, and how to route each of them.
type plan struct {
	order []int
	// reverse routes the traces of a ribbon from the last one to the first one.
	reverse []bool
	// hug keeps the traces of a ribbon next to each other and to the panels.
	hug []bool
}

func (p plan) clone() plan {
	return plan{slices.Clone(p.order), slices.Clone(p.reverse), slices.Clone(p.hug)}
}

// search tries many plans, and it returns the ribbons with the paths of the best
// one.
func (w *wirer) search(ctx context.Context) ([]ribbon, error) {
	pins := w.pins()
	current := plan{make([]int, len(w.ribbons)), make([]bool, len(w.ribbons)), make([]bool, len(w.ribbons))}
	length := make([]int, len(w.ribbons))
	for i, r := range w.ribbons {
		current.order[i], current.reverse[i], current.hug[i] = i, w.rng.Intn(2) == 0, true
		length[i] = w.center(r.a).DistanceTo(w.center(r.b))
	}
	slices.SortStableFunc(current.order, func(i, j int) int { return cmp.Compare(length[i], length[j]) })
	if len(w.ribbons) == 0 {
		return nil, nil
	}
	best := current
	var bestRibbons []ribbon
	bestScore := math.MaxInt
	// The search ends when it has not found a better plan for a while. A console with
	// many ribbons gets fewer attempts, so that the time stays reasonable.
	idle := 0
	for range max(6, min(60, 3000/len(w.ribbons))) {
		if idle++; idle > 20 {
			break
		}
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, err
		}
		ribbons, score, failed := w.follow(current, pins)
		if score < bestScore {
			idle = 0
		}
		if score <= bestScore {
			best, bestRibbons, bestScore = current, ribbons, score
		}
		current = best.clone()
		for range 1 + w.rng.Intn(3) {
			i, j := w.rng.Intn(len(w.ribbons)), w.rng.Intn(len(w.ribbons))
			switch w.rng.Intn(3) {
			case 0:
				current.order[i], current.order[j] = current.order[j], current.order[i]
			case 1:
				current.reverse[i] = !current.reverse[i]
			default:
				current.hug[i] = !current.hug[i]
			}
		}
		for _, i := range failed {
			if k := slices.Index(current.order, i); w.rng.Intn(2) == 0 {
				current.order = slices.Insert(slices.Delete(current.order, k, k+1), w.rng.Intn(k/2+1), i)
			}
		}
	}
	return bestRibbons, nil
}

func (w *wirer) cells(p port) []pos { return w.panels[p.panel].sides[p.side].cells }

func (w *wirer) center(p port) pos {
	cells := w.cells(p)
	return cells[len(cells)/2]
}

// pins returns the cells where the traces of each ribbon leave its two sides, both
// clockwise. The ribbons of a side leave it around its middle, in the order of
// their directions.
func (w *wirer) pins() [][2][]pos {
	at := make(map[port][]int)
	var ports []port
	for i, r := range w.ribbons {
		for _, p := range []port{r.a, r.b} {
			if at[p] == nil {
				ports = append(ports, p)
			}
			at[p] = append(at[p], i)
		}
	}
	pins := make([][2][]pos, len(w.ribbons))
	for _, p := range ports {
		ribbons, cells, center := at[p], w.cells(p), w.center(p)
		direction := func(i int) float64 {
			other := w.ribbons[i].a
			if other == p {
				other = w.ribbons[i].b
			}
			d := w.center(other).Sub(center)
			angle := math.Atan2(float64(d.R)*sqrt3/2, float64(xOf(d))/2)
			return math.Remainder(angle-w.panels[p.panel].sides[p.side].angle, 2*math.Pi)
		}
		slices.SortStableFunc(ribbons, func(i, j int) int { return cmp.Compare(direction(i), direction(j)) })
		gap, total := 1, 0
		for _, i := range ribbons {
			total += w.ribbons[i].lines
		}
		if total+len(ribbons)-1 > len(cells) {
			gap = 0
		}
		next := (len(cells) - total - gap*(len(ribbons)-1)) / 2
		for _, i := range ribbons {
			end := 0
			if w.ribbons[i].a != p {
				end = 1
			}
			for range w.ribbons[i].lines {
				if next >= 0 && next < len(cells) {
					pins[i][end] = append(pins[i][end], cells[next])
				}
				next++
			}
			next += gap
		}
	}
	return pins
}

// follow routes the ribbons as the plan says. It returns them with their paths, a
// score that is lower for a better result, and the ribbons without any path.
func (w *wirer) follow(p plan, pins [][2][]pos) (ribbons []ribbon, score int, failed []int) {
	b := w.board
	clear(w.used)
	ribbons = slices.Clone(w.ribbons)
	for _, i := range p.order {
		from, to := slices.Clone(pins[i][0]), slices.Clone(pins[i][1])
		// Both sides list their pins clockwise, so the traces would cross without
		// this.
		slices.Reverse(to)
		if p.reverse[i] {
			slices.Reverse(from)
			slices.Reverse(to)
		}
		ribbons[i].paths = nil
		for k := range min(len(from), len(to)) {
			goal := b.index(to[k])
			// A ribbon that makes a long detour around other panels looks lost.
			limit := 60 + 9*from[k].DistanceTo(to[k])
			path, cost := b.route(from[k], func(at int) bool { return at == goal }, pathCost{step: 2, turn: 5, limit: limit, extra: func(at int) int {
				if w.walls[at] < 0 || w.used[at] != 0 {
					return -1
				}
				extra, beside := 0, false
				for _, next := range b.next[at] {
					if next < 0 {
						continue
					}
					if used := w.used[next]; used == i+1 {
						beside = true
					} else if used != 0 {
						extra += 2
					}
				}
				switch {
				case !p.hug[i]:
					extra += w.walls[at]
				case !beside && (k > 0 || w.walls[at] == 0):
					extra += 2
				}
				return min(extra, 6)
			}})
			if path == nil {
				score += 700
				continue
			}
			score += cost
			for _, q := range path {
				w.used[b.index(q)] = i + 1
			}
			ribbons[i].paths = append(ribbons[i].paths, path)
		}
		score += 700 * (ribbons[i].lines - min(len(from), len(to)))
		if len(ribbons[i].paths) == 0 {
			score += 2000
			failed = append(failed, i)
		}
	}
	return ribbons, score, failed
}
