package console

import "slices"

// router finds paths between cells of a board. It reuses its memory, because a
// console needs thousands of paths.
type router struct {
	// cost and previous have an entry for each cell and each direction in which a
	// path can enter it. An entry is valid only if its stamp equals round.
	cost, previous []int32
	stamp          []int32
	round          int32
	buckets        [][]int32
}

// pathCost says how expensive a path is.
type pathCost struct {
	// step is the cost of each step, and turn is the added cost of each turn.
	step, turn int
	// limit is the cost at which the search gives up.
	limit int
	// extra returns the added cost of a cell, or a negative number for a cell that
	// the path must not use. The search does not call it for goals. The argument is
	// the index of the cell on the board.
	extra func(at int) int
}

// route returns the cheapest path from a cell to a goal, and its cost. goal gets the
// index of a cell on the board. The path turns by 60 degrees at most. route returns nil if there is no path below the
// limit.
func (b *board) route(from pos, goal func(at int) bool, c pathCost) ([]pos, int) {
	t := &b.router
	if n := 6 * len(b.owner); len(t.cost) != n {
		t.cost, t.previous, t.stamp = make([]int32, n), make([]int32, n), make([]int32, n)
	}
	t.round++
	for len(t.buckets) < c.limit {
		t.buckets = append(t.buckets, nil)
	}
	for i := range c.limit {
		t.buckets[i] = t.buckets[i][:0]
	}
	start := b.index(from)
	if start < 0 {
		return nil, 0
	}
	for d := range 6 {
		state := int32(6*start + d)
		t.cost[state], t.previous[state], t.stamp[state] = 0, -1, t.round
		t.buckets[0] = append(t.buckets[0], state)
	}
	for v := range c.limit {
		for i := 0; i < len(t.buckets[v]); i++ {
			state := t.buckets[v][i]
			if int(t.cost[state]) < v {
				continue
			}
			here := int(state) / 6
			if here != start && goal(here) {
				path := []pos{b.position(here)}
				for state = t.previous[state]; state >= 0; state = t.previous[state] {
					path = append(path, b.position(int(state)/6))
				}
				slices.Reverse(path)
				return path, v
			}
			for turn := -1; turn <= 1; turn++ {
				if here == start && turn != 0 {
					continue
				}
				d := (int(state)%6 + turn + 6) % 6
				at := int(b.next[here][d])
				if at < 0 || at == start {
					continue
				}
				extra := 0
				if !goal(at) {
					if extra = c.extra(at); extra < 0 {
						continue
					}
				}
				next, cost := int32(6*at+d), v+c.step+extra
				if turn != 0 {
					cost += c.turn
				}
				if cost < c.limit && (t.stamp[next] != t.round || int(t.cost[next]) > cost) {
					t.stamp[next], t.cost[next], t.previous[next] = t.round, int32(cost), state
					t.buckets[cost] = append(t.buckets[cost], next)
				}
			}
		}
	}
	return nil, 0
}

// position is the inverse of index.
func (b *board) position(index int) pos {
	r := index/b.width - b.bottom
	x := 2*(index%b.width) - b.width
	// index drops the lowest bit of x + b.width, and x and r are both even or both
	// odd.
	x += (x ^ r) & 1
	return pos{Q: (x - r) / 2, R: r}
}
