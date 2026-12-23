package core

import (
	"cmp"
	"context"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// slot is a place on a ring at which a wire can cross it.
type slot struct{ side, column int }

// stage is a ring that every wire crosses at a slot.
type stage struct {
	// offset is the distance of the ring from the hull of the core.
	offset int
	ring   ring
	// slots are in the order in which they lie on the ring.
	slots []slot
}

// number returns the number on g of slot i of the stage, where g is another ring
// around the same hull. A slot beyond the last one lies on the next lap around the
// ring. A slot keeps its distance from the corner before it on every ring.
func (s *stage) number(g *ring, i int) int {
	n := len(s.slots)
	at := s.slots[wrap(i, n)]
	return g.start[at.side] + at.column + floorDiv(i, n)*g.length()
}

// wire is a line from one stage to another, which may lie several stages farther
// out.
type wire struct {
	path []pos
	// stops holds the indices in path at which the wire crosses a stage. It
	// includes both ends.
	stops []int
	lit   bool
}

// wiring holds the wires around a core.
type wiring struct {
	o     Options
	hull  region
	rng   *rand.Rand
	times int
	// stages lists the rings from the inside out.
	stages []stage
	wires  []wire
}

// newStage returns a ring with slots that are about spacing steps apart, but it has
// at least the given number of slots if there is room for them. The slots avoid the
// columns of the ring before it, so that two wires never share a line.
func (w *wiring) newStage(offset int, spacing float64, least int) stage {
	s := stage{offset: offset, ring: w.hull.grow(offset).ring()}
	// The sides of the rings between two stages are shorter than the sides of the
	// outer stage, so a wire can reach a slot next to a corner only from the last few
	// of these rings, or from none.
	margin := 1
	if len(w.stages) > 0 {
		margin = 3
	}
	place := func(spacing float64) []slot {
		var slots []slot
		for side := range 6 {
			length := s.ring.side(side)
			if length < margin+1 {
				continue
			}
			taken := map[int]bool{}
			if len(w.stages) > 0 {
				for _, t := range w.stages[len(w.stages)-1].slots {
					if t.side == side {
						taken[t.column] = true
					}
				}
			}
			count := int(float64(length-1-margin)/spacing) + 1
			first := (float64(length+1-margin) - spacing*float64(count-1)) / 2
			for i := range count {
				column := int(math.Round(first + float64(i)*spacing))
				for taken[column] {
					column++
				}
				if column <= length-margin {
					taken[column] = true
					slots = append(slots, slot{side, column})
				}
			}
		}
		// A slot that had to move can come after the next one.
		slices.SortStableFunc(slots, func(a, b slot) int { return cmp.Or(cmp.Compare(a.side, b.side), cmp.Compare(a.column, b.column)) })
		return slots
	}
	s.slots = place(spacing)
	for len(s.slots) < least && spacing > 1.5 {
		spacing *= 0.97
		s.slots = place(spacing)
	}
	return s
}

// light returns which of count neighboring slots start a wire in the accent color.
// Lit slots form groups.
func (w *wiring) light(count int) []bool {
	const groupSize = 4
	lit := make([]bool, count)
	state := false
	for i := range lit {
		if i == 0 || w.rng.Intn(groupSize) == 0 {
			state = w.rng.Float64() < w.o.AccentShare
		}
		lit[i] = state
	}
	return lit
}

// plan describes the stages of a wiring.
type plan struct {
	// offsets and spacings have one entry for each stage.
	offsets  []int
	spacings []float64
	// fresh is the share of the free slots of a stage at which new wires start,
	// and ending is the share of the wires that end at a stage before the last one.
	fresh, ending float64
}

// connect routes the wires from stage to stage.
func (w *wiring) connect(ctx context.Context, p plan) error {
	w.stages = append(w.stages, w.newStage(p.offsets[0], p.spacings[0], 0))
	// active holds the wire at each slot of the current stage, -1 if the slot is free,
	// or ended.
	first := &w.stages[0]
	active := make([]int, len(first.slots))
	w.start(first, active, func() bool { return true })
	// How the wires choose their tracks sets the look of the whole design.
	order := trackOrder(w.rng.Intn(int(trackOrderCount)))
	for i := 1; i < len(p.offsets); i++ {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		count := 0
		for _, a := range active {
			if a >= 0 {
				count++
			}
		}
		w.stages = append(w.stages, w.newStage(p.offsets[i], p.spacings[i], count))
		from, to := &w.stages[i-1], &w.stages[i]
		active = w.route(from, to, active, order)
		if i == len(p.offsets)-1 {
			break
		}
		block := len(active) / w.times
		for j := range block {
			if w.rng.Float64() < p.ending {
				for t := range w.times {
					active[j+t*block] = ended
				}
			}
		}
		w.start(to, active, func() bool { return w.rng.Float64() < p.fresh })
	}
	return nil
}

// start adds new wires at the free slots of a stage for which wanted returns true.
// A slot is free if its entry in active is not the number of a wire. The entries of
// the first stage are 0 before the call.
func (w *wiring) start(s *stage, active []int, wanted func() bool) {
	first := len(w.stages) == 1
	block := len(active) / w.times
	lit := w.light(block)
	if first && w.o.AccentShare > 0 && block > 0 && !slices.Contains(lit, true) {
		lit[w.rng.Intn(block)] = true
	}
	for i := range block {
		// A wire that just ended here keeps its slot.
		if !first && (active[i] >= 0 || active[i] == ended) || !wanted() {
			if first {
				active[i] = -1
			}
			continue
		}
		for t := range w.times {
			at := s.slots[i+t*block]
			active[i+t*block] = len(w.wires)
			w.wires = append(w.wires, wire{path: []pos{s.ring.on(at.side, at.column)}, stops: []int{0}, lit: lit[i]})
		}
	}
}

// ended marks a slot at which a wire ends.
const ended = -2

// trackOrder is the order in which the wires choose a ring to run on.
type trackOrder int

const (
	// innerFirst puts the longest runs next to the inner stage.
	innerFirst trackOrder = iota
	// outerFirst puts them next to the outer stage.
	outerFirst
	// scattered spreads the runs over all rings.
	scattered
	trackOrderCount
	// tightest starts with the wires that have the fewest rings to choose from. The
	// router uses it if the other orders leave no room for some wires.
	tightest
)

// run is the part of a wire that follows a ring between two stages.
type run struct {
	from, to int
	track    int
}

// route extends the active wires from one stage to the next. It returns the wires at
// the slots of the next stage.
func (w *wiring) route(from, to *stage, active []int, order trackOrder) []int {
	tracks := make([]ring, to.offset-from.offset-1)
	for i := range tracks {
		tracks[i] = w.hull.grow(from.offset + 1 + i).ring()
	}
	block, blockTo := len(from.slots)/w.times, len(to.slots)/w.times
	next := make([]int, len(to.slots))
	for i := range next {
		next[i] = -1
	}
	if block == 0 || blockTo == 0 {
		return next
	}
	var sources []int
	for i := range block {
		if active[i] >= 0 {
			sources = append(sources, i)
		}
	}

	// The wires run less far around the core with each attempt, until all of them
	// have a track.
	const attempts = 100
	spacing := float64(to.ring.length()) / float64(len(to.slots))
	spread := 0.55 * w.o.Tangle * float64(len(tracks)) * spacing
	shift := (2*w.rng.Float64() - 1) * 0.6 * w.o.Tangle * float64(len(tracks)) * spacing
	var best []run
	for attempt := range attempts {
		runs := w.assign(from, to, sources, spread, shift)
		if attempt == attempts/2 {
			order = tightest
		}
		if missing := w.pickTracks(from, to, tracks, runs, order); missing == 0 || attempt == attempts-1 {
			best = runs
			break
		}
		spread *= 0.95
		shift *= 0.97
	}

	for _, r := range best {
		if r.track < 0 {
			continue
		}
		for t := range w.times {
			i, j := r.from+t*block, r.to+t*blockTo
			g := &tracks[r.track]
			index := active[i]
			wire := &w.wires[index]
			at := from.slots[i]
			// Straight out to the track, along it, and straight out to the next stage.
			for k := range r.track + 1 {
				wire.path = append(wire.path, tracks[k].on(at.side, at.column))
			}
			a, b := from.number(g, i), to.number(g, j)
			for n := a; n != b; {
				n += cmp.Compare(b, n)
				wire.path = append(wire.path, g.at(n))
			}
			at = to.slots[wrap(j, len(to.slots))]
			for k := r.track + 1; k < len(tracks); k++ {
				wire.path = append(wire.path, tracks[k].on(at.side, at.column))
			}
			wire.path = append(wire.path, to.ring.on(at.side, at.column))
			wire.stops = append(wire.stops, len(wire.path)-1)
			next[wrap(j, len(to.slots))] = index
		}
	}
	return next
}

// assign chooses a slot of the next stage for each source, near the place where the
// wire would arrive without a detour, but moved by shift and by a random distance.
func (w *wiring) assign(from, to *stage, sources []int, spread, shift float64) []run {
	block := len(to.slots) / w.times
	period := to.ring.length() / w.times
	used := make([]bool, block)
	runs := make([]run, len(sources))
	for _, k := range w.rng.Perm(len(sources)) {
		at := from.slots[sources[k]]
		share := float64(at.column) / float64(from.ring.side(at.side))
		wanted := float64(to.ring.start[at.side]) + share*float64(to.ring.side(at.side)) + shift + w.rng.NormFloat64()*spread
		// Start at the slot that would be closest if all distances were equal, and
		// look at the slots on both sides of it until none can be closer.
		middle := int(math.Floor(wanted / float64(period) * float64(block)))
		best, bestDistance := 0, math.Inf(1)
		for step := range 2 * block {
			j := middle + (step+1)/2*(1-2*(step%2))
			if used[wrap(j, block)] {
				continue
			}
			distance := math.Abs(float64(to.number(&to.ring, j)) - wanted)
			if distance < bestDistance {
				best, bestDistance = j, distance
			}
			if step > 24 && !math.IsInf(bestDistance, 1) {
				break
			}
		}
		used[wrap(best, block)] = true
		runs[k] = run{sources[k], best, -1}
	}
	return runs
}

// pickTracks chooses a ring for each run, so that runs on the same ring do not touch.
// It returns the number of runs for which there is none.
func (w *wiring) pickTracks(from, to *stage, tracks []ring, runs []run, order trackOrder) int {
	block, blockTo := len(from.slots)/w.times, len(to.slots)/w.times
	busy := make([][]bool, len(tracks))
	for i := range busy {
		busy[i] = make([]bool, tracks[i].length())
	}
	byLength := make([]int, len(runs))
	for i := range byLength {
		byLength[i] = i
	}
	switch order {
	case scattered:
		w.rng.Shuffle(len(byLength), func(i, j int) { byLength[i], byLength[j] = byLength[j], byLength[i] })
	case tightest:
		// The rings on which the slot of the next stage is not beyond a corner.
		beyond := func(i int) int {
			at := to.slots[wrap(runs[i].to, len(to.slots))]
			return at.column - to.ring.side(at.side)
		}
		slices.SortStableFunc(byLength, func(a, b int) int { return cmp.Compare(beyond(b), beyond(a)) })
	default:
		length := func(i int) int {
			d := to.number(&to.ring, runs[i].to) - from.number(&to.ring, runs[i].from)
			return max(d, -d)
		}
		slices.SortStableFunc(byLength, func(a, b int) int { return cmp.Compare(length(b), length(a)) })
	}
	// each calls visit with every number on ring g that the copies of a run cover,
	// with one more at each end, until visit returns false.
	each := func(g *ring, r run, visit func(n int) bool) bool {
		for t := range w.times {
			a, b := from.number(g, r.from+t*block), to.number(g, r.to+t*blockTo)
			if a > b {
				a, b = b, a
			}
			// A longer run would touch its own next copy.
			if b-a+3 > g.length()/w.times {
				return false
			}
			for n := a - 1; n <= b+1; n++ {
				if !visit(wrap(n, g.length())) {
					return false
				}
			}
		}
		return true
	}
	missing := 0
	for _, i := range byLength {
		r := &runs[i]
		column := to.slots[wrap(r.to, len(to.slots))]
		first := 0
		if order == scattered {
			first = w.rng.Intn(len(tracks))
		}
		for k := range tracks {
			track := (first + k) % len(tracks)
			if order == outerFirst {
				track = len(tracks) - 1 - k
			}
			g := &tracks[track]
			// The slot of the next stage can lie beyond the end of a shorter side.
			if column.column >= g.side(column.side) || !each(g, *r, func(n int) bool { return !busy[track][n] }) {
				continue
			}
			each(g, *r, func(n int) bool { busy[track][n] = true; return true })
			r.track = track
			break
		}
		if r.track < 0 {
			missing++
		}
	}
	return missing
}
