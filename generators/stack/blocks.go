package stack

import (
	"math/rand"
	"slices"
)

// kind is what a plate shows.
type kind uint8

const (
	processor kind = iota
	memory
	blocks
	heat
	ribbons
	mesh
	routing
	kindCount
)

// raised reports whether blocks stand on a plate of this kind.
func (k kind) raised() bool { return k <= blocks }

// roofKind is what the top of a block shows.
type roofKind uint8

const (
	// hotRoof is a halftone that is brightest in the middle.
	hotRoof roofKind = iota
	// cellRoof is a field of dots, some of which are filled.
	cellRoof
	// ventRoof is a sparse grid of small outlines.
	ventRoof
	roofKindCount
)

// block is a raised part on a plate.
type block struct {
	box
	roof roofKind
}

// outfitter chooses what each plate shows, and it puts the blocks on the plates.
//
// The picture shows a stack that is pulled apart, and it should look as if the
// stack could close again. A plate would then rest on the blocks below it.
// Therefore all blocks of a level that lie below another plate have the same
// height, and every quarter of that plate has a block below it. If a level cannot
// support the plates above it in this way, it has no blocks at all.
type outfitter struct {
	plates  []plate
	weights [kindCount]int
	tallest int
	rng     *rand.Rand
	// bag holds the kinds that have not appeared since it was last full.
	bag []kind
}

// draw removes a random kind that allowed accepts from the bag. It fills the bag
// again if no such kind is in it, and it reports false if there is none at all.
func (f *outfitter) draw(allowed func(kind) bool) (kind, bool) {
	for range 2 {
		total := 0
		for _, k := range f.bag {
			if allowed(k) {
				total += f.weights[k]
			}
		}
		if total > 0 {
			n := f.rng.Intn(total)
			for i, k := range f.bag {
				if !allowed(k) {
					continue
				}
				if n -= f.weights[k]; n < 0 {
					f.bag = slices.Delete(f.bag, i, i+1)
					return k, true
				}
			}
		}
		f.bag = f.bag[:0]
		for k := range kindCount {
			if f.weights[k] > 0 {
				f.bag = append(f.bag, k)
			}
		}
	}
	return 0, false
}

// outfit fills the plates level by level.
func (f *outfitter) outfit() {
	for first := 0; first < len(f.plates); {
		last := first
		for last < len(f.plates) && f.plates[last].level == f.plates[first].level {
			last++
		}
		f.outfitLevel(first, last)
		first = last
	}
}

// above returns the plates that would rest on the plates from first to last if
// the stack closed.
func above(plates []plate, first, last int) []plate {
	var found []plate
	for _, q := range plates {
		for _, p := range plates[first:last] {
			if q.z <= p.z || !q.covers(p.box) {
				continue
			}
			between := slices.ContainsFunc(plates, func(m plate) bool {
				return m.z > p.z && m.z < q.z && m.covers(p.box) && m.covers(q.box)
			})
			if !between {
				found = append(found, q)
				break
			}
		}
	}
	return found
}

// quarters counts the quarters of b that have one of the blocks above or below
// them.
func quarters(b box, blocks []block) int {
	halfX, halfY := b.dx/2, b.dy/2
	n := 0
	for _, q := range []box{
		{x: b.x, y: b.y, dx: halfX, dy: halfY},
		{x: b.x + halfX, y: b.y, dx: b.dx - halfX, dy: halfY},
		{x: b.x, y: b.y + halfY, dx: halfX, dy: b.dy - halfY},
		{x: b.x + halfX, y: b.y + halfY, dx: b.dx - halfX, dy: b.dy - halfY},
	} {
		if slices.ContainsFunc(blocks, func(c block) bool { return c.covers(q) }) {
			n++
		}
	}
	return n
}

// outfitLevel fills the plates from first to last, which form one level.
func (f *outfitter) outfitLevel(first, last int) {
	level := f.plates[first:last]
	rest := above(f.plates, first, last)
	gap := f.tallest
	for _, q := range rest {
		gap = min(gap, q.z-level[0].top()-2)
	}
	// height is the height of the blocks below another plate.
	height := max(2, gap/2+f.rng.Intn(max(1, gap-gap/2+1)))
	flat := func(k kind) bool { return !k.raised() }

	// Choose raised or flat for the whole level by the kind that is drawn first.
	kinds := make([]kind, len(level))
	kinds[0], _ = f.draw(func(kind) bool { return true })
	for i := 1; i < len(level); i++ {
		kinds[i], _ = f.draw(func(k kind) bool { return k.raised() == kinds[0].raised() })
	}
	if kinds[0].raised() {
		for range 60 {
			if f.raise(level, kinds, rest, height) {
				return
			}
		}
		// One block below each quarter of the plates above always supports them.
		if f.brace(level, rest, height) {
			return
		}
		for i := range kinds {
			var ok bool
			if kinds[i], ok = f.draw(flat); !ok {
				kinds[i] = routing
			}
		}
	}
	for i := range level {
		level[i].kind, level[i].blocks = kinds[i], nil
	}
}

// raise puts random blocks on the plates of a level. It reports false if they do
// not support the plates in rest.
func (f *outfitter) raise(level []plate, kinds []kind, rest []plate, height int) bool {
	var all []block
	for i := range level {
		p := &level[i]
		p.kind = kinds[i]
		p.blocks = f.stand(*p, height)
		if quarters(p.box, p.blocks) < 4 {
			return false
		}
		all = append(all, p.blocks...)
	}
	return supports(all, rest)
}

func supports(all []block, rest []plate) bool {
	return !slices.ContainsFunc(rest, func(q plate) bool { return quarters(q.box, all) < 4 })
}

// stand returns random blocks for a plate of a raised kind.
func (f *outfitter) stand(p plate, height int) []block {
	rng := f.rng
	short := min(p.dx, p.dy)
	var found []block
	// put adds a block at (x, y) on the plate.
	put := func(x, y, dx, dy, free int, roof roofKind) {
		b := block{box: box{x: p.x + x, y: p.y + y, z: p.top(), dx: dx, dy: dy, dz: free, accent: roof == hotRoof}, roof: roof}
		if f.below(b.box) {
			b.dz = height
		}
		found = append(found, b)
	}
	switch p.kind {
	case processor:
		side := 2 * max(2, short/5)
		put((p.dx-side)/2, (p.dy-side)/2, side, side, max(3, f.tallest/2), hotRoof)
	case memory:
		width := max(2, short/12)
		length, across := p.dx, p.dy
		alongX := rng.Intn(2) == 0
		if !alongX {
			length, across = across, length
		}
		margin := max(2, short/12)
		count := max(1, (across-2*margin+width+1)/(2*width+1))
		start := (across - count*(2*width+1) + width + 1) / 2
		for i := range count {
			at := start + i*(2*width+1)
			if alongX {
				put(margin, at, length-2*margin, width, max(3, f.tallest*2/3), cellRoof)
			} else {
				put(at, margin, width, length-2*margin, max(3, f.tallest*2/3), cellRoof)
			}
		}
	case blocks:
		small, large := max(3, short/10), max(4, short/4)
		for range 60 {
			dx, dy := small+rng.Intn(large-small+1), small+rng.Intn(large-small+1)
			if dx+4 > p.dx || dy+4 > p.dy {
				continue
			}
			x, y := 2+rng.Intn(p.dx-dx-3), 2+rng.Intn(p.dy-dy-3)
			room := box{x: p.x + x - 2, y: p.y + y - 2, dx: dx + 4, dy: dy + 4}
			if slices.ContainsFunc(found, func(b block) bool { return b.covers(room) }) {
				continue
			}
			put(x, y, dx, dy, 2+rng.Intn(f.tallest-1), roofKind(rng.Intn(int(roofKindCount))))
		}
	}
	return found
}

// below reports whether b lies below one of the plates.
func (f *outfitter) below(b box) bool {
	return slices.ContainsFunc(f.plates, func(q plate) bool { return q.z >= b.z && q.covers(b) })
}

// brace puts one block below each quarter of the plates in rest. It reports false
// if a quarter has no room for a block.
func (f *outfitter) brace(level, rest []plate, height int) bool {
	if len(rest) == 0 || f.weights[blocks] == 0 {
		return false
	}
	for i := range level {
		level[i].kind, level[i].blocks = blocks, nil
	}
	var all []block
	for _, q := range rest {
		for i := range level {
			p := &level[i]
			for _, c := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				// The part of the quarter that lies above the plate, without a margin.
				quarter := box{x: q.x + c[0]*q.dx/2, y: q.y + c[1]*q.dy/2, dx: q.dx / 2, dy: q.dy / 2}
				x0, x1 := max(quarter.x, p.x+1)+1, min(quarter.x+quarter.dx, p.x+p.dx-1)-1
				y0, y1 := max(quarter.y, p.y+1)+1, min(quarter.y+quarter.dy, p.y+p.dy-1)-1
				if x1-x0 < 2 || y1-y0 < 2 {
					continue
				}
				side := max(2, min(x1-x0, y1-y0, max(3, q.dx/5)))
				roof := roofKind(f.rng.Intn(int(roofKindCount)))
				p.blocks = append(p.blocks, block{box: box{
					x: x0 + (x1-x0-side)/2, y: y0 + (y1-y0-side)/2, z: p.top(),
					dx: side, dy: side, dz: height, accent: roof == hotRoof,
				}, roof: roof})
				all = append(all, p.blocks[len(p.blocks)-1])
			}
		}
	}
	return supports(all, rest) && !slices.ContainsFunc(level, func(p plate) bool { return len(p.blocks) == 0 })
}
