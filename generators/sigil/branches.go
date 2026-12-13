package sigil

import (
	"cmp"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// A branch is a trace that leaves a component through the same side as an
// existing trace, which this file calls the branch's trunk. The branch runs
// beside the trunk, as part of one bundle, up to a position of the trunk where
// the branch turns 60 degrees away. It then continues to its own destination,
// which is either a component or a terminal pad. hexgrid orders the lines of
// the shared bundle so that the traces do not cross.
//
// A trace that the renderer has to move to a new place in its bundle moves at a
// turn, or else at a short jog that needs room. A branch turns where it splits,
// so it can always move there. A trunk that ends at a terminal pad never moves.
// A trunk that ends at a component moves at a turn of its own, so a branch may
// split from it only where it turns, or where it runs straight and a mirror
// image of the branch splits from the same position in the other direction.
// In that case, the trunk stays in the middle of the bundle, between the two
// branches, and it never has to move.

const (
	// A pad branch runs straight from its split for 1 to padBranchMaxRun
	// steps. It can then turn 60 degrees and run 1 to padBranchMaxTail more
	// steps. A pad branch without a turn runs at least 2 steps.
	padBranchMaxRun  = 4
	padBranchMaxTail = 3
)

// side identifies the side of the component at the position at through which a
// trace leaves toward the neighboring position toward.
type side struct {
	at, toward hexgrid.GridPosition
}

// startSide returns the side through which a trace with the given path leaves
// its start component.
func startSide(path []hexgrid.GridPosition) side {
	return side{at: path[0], toward: path[1]}
}

// endSide returns the side through which a trace with the given path enters its
// end component.
func endSide(path []hexgrid.GridPosition) side {
	return side{at: path[len(path)-1], toward: path[len(path)-2]}
}

// splitPoint is a place where a branch can split from a trunk.
type splitPoint struct {
	// trunk is the index of the trunk in builder.connections.
	trunk int
	// start is the end of the trunk where the branch starts.
	start hexgrid.GridPosition
	// split is the index, counted from start, of the trunk position where
	// the branch turns away.
	split int
	// direction is the index in latticepath.Directions of the branch's first
	// step after the split.
	direction int
}

// sideLines returns the number of lines that pass through each side of each
// component.
func (b *builder) sideLines() map[side]int {
	lines := make(map[side]int)
	for _, c := range b.connections {
		lines[startSide(c.path)] += c.lines
		if !c.open {
			lines[endSide(c.path)] += c.lines
		}
	}
	return lines
}

// sideCapacity returns the largest number of lines that fit through one side of
// a component with the given radius in pitches. hexgrid centers a bundle on the
// side that it leaves through, and the side of a regular hexagon is as long as
// its circumradius, so the bundle's edges must lie less than half the radius
// from its center. sideCapacity also leaves room for one more line at each edge
// of the bundle, so that the gap between the bundle and each corner of the side
// is as wide as the gap between two of its lines.
func (b *builder) sideCapacity(radius float64) int {
	physical := radius * b.o.Pitch
	lines := 0
	for float64(lines)*b.o.TraceSpacing/2+b.o.TraceSpacing+b.o.TraceStrokeWidth/2 < physical/2 {
		lines++
	}
	return lines
}

// liveComponents returns the index of each component that the drawing shows,
// by its position.
func (b *builder) liveComponents() map[hexgrid.GridPosition]int {
	at := make(map[hexgrid.GridPosition]int)
	for i, c := range b.components {
		if !b.dropped[c.group] && !b.removed[i] {
			at[c.position] = i
		}
	}
	return at
}

// splitPoints lists the places where a branch can split from the connection at
// index i. A branch can start at either end of a trace between two components,
// and at the start of an open trace. It splits outside the footprints of the
// trace's components, and it turns 60 degrees to the left or right of the
// direction in which the trace reaches the split, but it does not leave in the
// direction in which the trace continues.
func (b *builder) splitPoints(i int, at map[hexgrid.GridPosition]int) []splitPoint {
	c := b.connections[i]
	orientations := [][]hexgrid.GridPosition{c.path}
	if !c.open {
		reversed := slices.Clone(c.path)
		slices.Reverse(reversed)
		orientations = append(orientations, reversed)
	}
	var points []splitPoint
	for _, path := range orientations {
		start := at[path[0]]
		for k := 1; k+1 < len(path); k++ {
			if !b.outsideFootprint(path[k], start) {
				continue
			}
			if !c.open && !b.outsideFootprint(path[k], at[path[len(path)-1]]) {
				continue
			}
			in, _ := latticepath.DirectionIndex(path[k].Sub(path[k-1]))
			out, _ := latticepath.DirectionIndex(path[k+1].Sub(path[k]))
			for _, turn := range []int{1, 5} {
				if direction := (in + turn) % 6; direction != out {
					points = append(points, splitPoint{trunk: i, start: path[0], split: k, direction: direction})
				}
			}
		}
	}
	return points
}

// orientedTrunk returns the path of the trunk of point, oriented so that it
// starts where the branch starts. It returns nil if the trunk does not start or
// end at point.start, or if the branch would start at the end of an open trace.
func (b *builder) orientedTrunk(trunk int, start hexgrid.GridPosition) []hexgrid.GridPosition {
	c := b.connections[trunk]
	switch {
	case c.path[0] == start:
		return c.path
	case !c.open && c.path[len(c.path)-1] == start:
		reversed := slices.Clone(c.path)
		slices.Reverse(reversed)
		return reversed
	}
	return nil
}

// addBranchGroups adds up to o.ComponentBranchGroups groups of branches that end
// at components and up to o.PadBranchGroups groups of branches that end at
// terminal pads. The symmetry repeats each branch at every image, like any
// other trace. Placement is best-effort.
func (b *builder) addBranchGroups() {
	// The method draws no random numbers when branches are off, so that the
	// rest of the sigil stays the same as before branches existed.
	if b.o.ComponentBranchGroups == 0 && b.o.PadBranchGroups == 0 {
		return
	}
	at := b.liveComponents()
	// One connection of each orbit is enough, because the symmetry repeats
	// the branch at the other connections of the orbit.
	var points []splitPoint
	seen := make(map[int]bool)
	for i, c := range b.connections {
		if c.split == 0 && !seen[c.orbit] {
			seen[c.orbit] = true
			points = append(points, b.splitPoints(i, at)...)
		}
	}
	b.rng.Shuffle(len(points), func(i, j int) { points[i], points[j] = points[j], points[i] })

	// toPad lists the kinds of branches to add, in a random order.
	var toPad []bool
	for range b.o.ComponentBranchGroups {
		toPad = append(toPad, false)
	}
	for range b.o.PadBranchGroups {
		toPad = append(toPad, true)
	}
	b.rng.Shuffle(len(toPad), func(i, j int) { toPad[i], toPad[j] = toPad[j], toPad[i] })

	// failed records the split points that could not hold a branch of each
	// kind. A split point that fails once fails again later, because accepted
	// branches only claim more positions and fill more of each side.
	failed := map[bool]map[int]bool{false: make(map[int]bool), true: make(map[int]bool)}
	for _, pad := range toPad {
		for p, point := range points {
			if failed[pad][p] {
				continue
			}
			if b.addBranch(point, pad, true, at) {
				break
			}
			failed[pad][p] = true
		}
	}
}

// addOvergrowth gives each trace, with probability o.Overgrowth, one branch
// without symmetry. The branch ends at a component or at a terminal pad, and it
// chooses its color as addBranch describes, so a branch from a breach route
// spreads the breach. Branches do not grow branches of their own.
func (b *builder) addOvergrowth() {
	if b.o.Overgrowth == 0 {
		return
	}
	at := b.liveComponents()
	count := len(b.connections)
	for i := range count {
		roll := b.rng.Float64()
		if b.connections[i].split > 0 || roll >= b.o.Overgrowth {
			continue
		}
		points := b.splitPoints(i, at)
		b.rng.Shuffle(len(points), func(i, j int) { points[i], points[j] = points[j], points[i] })
		pad := b.rng.Intn(2) == 0
		for _, point := range points {
			if b.addBranch(point, pad, false, at) || b.addBranch(point, !pad, false, at) {
				break
			}
		}
	}
}

// branchImage is one image of a branch, together with its trunk.
type branchImage struct {
	path  []hexgrid.GridPosition
	trunk int
	// reverse reports whether the trunk's path must be reversed so that it
	// starts where the branch starts.
	reverse bool
}

// addBranch tries to add a branch at point, and it reports whether it added
// one. If pad is true, the branch ends at a terminal pad, and otherwise at a
// component. If symmetric is true, the symmetry repeats the branch at every
// image, and the branch must avoid the symmetry axes like any other trace.
//
// A branch from a breach route has the breach color. Otherwise, a branch to a
// pad uses the base color, and a branch to a component uses the accent color if
// its trunk does, and otherwise with probability o.AccentProbability.
func (b *builder) addBranch(point splitPoint, pad, symmetric bool, at map[hexgrid.GridPosition]int) bool {
	trunkPath := b.orientedTrunk(point.trunk, point.start)
	if trunkPath == nil {
		return false
	}
	split := trunkPath[point.split]
	var tail []hexgrid.GridPosition
	if pad {
		tail = b.padTail(split, point.direction, !symmetric)
	} else {
		tail = b.componentTail(split, point.direction, trunkPath, !symmetric, at)
	}
	if tail == nil {
		return false
	}
	path := append(slices.Clone(trunkPath[:point.split]), tail...)

	paths := [][]hexgrid.GridPosition{path}
	if symmetric {
		paths = b.branchImages(path)
	}
	images, ok := b.matchTrunks(paths, point.split)
	if !ok || !b.tailsAreClear(images, point.split, pad) || !b.straightSplitsArePaired(images, point.split) {
		return false
	}

	// Every image of the branch has the same number of lines, which must fit
	// through the start side of each trunk together with the lines that
	// already use it.
	sideLines := b.sideLines()
	perSide := make(map[side]int)
	for _, image := range images {
		perSide[startSide(image.path)]++
	}
	lines := b.o.MinLines + b.rng.Intn(b.o.MaxLines-b.o.MinLines+1)
	for s, n := range perSide {
		free := b.sideCapacity(b.components[at[s.at]].radius) - sideLines[s]
		lines = min(lines, free/n)
	}
	if lines < 1 {
		return false
	}

	trunk := b.connections[point.trunk]
	// An accent trace must end at a component, so a branch to a pad uses the
	// base color, unless it grows from a breach route. A branch to a
	// component can use the accent color on its own, which peels an accent
	// trace out of a base bundle.
	accent := !pad && !trunk.breach && (trunk.accent || b.rng.Float64() < b.o.AccentProbability)
	// Two images of a branch can split from the same trunk, which must be
	// reversed only once.
	reversed := make(map[int]bool)
	for _, image := range images {
		if image.reverse && !reversed[image.trunk] {
			reversed[image.trunk] = true
			slices.Reverse(b.connections[image.trunk].path)
		}
		end := len(image.path)
		if !pad {
			end--
		}
		for _, p := range image.path[point.split+1 : end] {
			b.claimed[p] = true
		}
		b.connections = append(b.connections, connection{
			path:   image.path,
			lines:  lines,
			accent: accent,
			breach: trunk.breach,
			open:   pad,
			orbit:  b.orbits,
			split:  point.split,
		})
	}
	b.orbits++
	return true
}

// branchImages returns the distinct images of a branch's path under the
// symmetry group.
func (b *builder) branchImages(path []hexgrid.GridPosition) [][]hexgrid.GridPosition {
	var result [][]hexgrid.GridPosition
	for _, t := range b.group {
		image := make([]hexgrid.GridPosition, len(path))
		for i, p := range path {
			image[i] = t.apply(p)
		}
		if !slices.ContainsFunc(result, func(other []hexgrid.GridPosition) bool { return slices.Equal(other, image) }) {
			result = append(result, image)
		}
	}
	return result
}

// matchTrunks finds the trunk of each path, which is the connection that is not
// a branch and that leaves or enters the path's start component through the
// same side. It reports false if a path has no trunk, if the path does not
// follow its trunk up to the split, if two paths need the trunk in opposite
// directions, or if branches already leave through the trunk's other end.
func (b *builder) matchTrunks(paths [][]hexgrid.GridPosition, split int) ([]branchImage, bool) {
	ends := make(map[side]branchImage)
	for i, c := range b.connections {
		if c.split > 0 {
			continue
		}
		ends[startSide(c.path)] = branchImage{trunk: i}
		if !c.open {
			ends[endSide(c.path)] = branchImage{trunk: i, reverse: true}
		}
	}
	sideLines := b.sideLines()
	reversed := make(map[int]bool)
	var images []branchImage
	for _, path := range paths {
		image, ok := ends[startSide(path)]
		if !ok {
			return nil, false
		}
		trunk := b.connections[image.trunk]
		if r, seen := reversed[image.trunk]; seen && r != image.reverse {
			return nil, false
		}
		reversed[image.trunk] = image.reverse
		other := endSide(trunk.path)
		if image.reverse {
			other = startSide(trunk.path)
		}
		if !trunk.open && sideLines[other] > trunk.lines {
			return nil, false
		}
		trunkPath := b.orientedTrunk(image.trunk, path[0])
		if len(trunkPath) <= split+1 || !slices.Equal(trunkPath[:split+1], path[:split+1]) {
			return nil, false
		}
		image.path = path
		images = append(images, image)
	}
	return images, true
}

// tailsAreClear reports whether the parts of the images after the split use
// distinct positions that no trace claims, and, for pad branches, whether no
// pad lies next to a position that another image claims.
func (b *builder) tailsAreClear(images []branchImage, split int, pad bool) bool {
	owner := make(map[hexgrid.GridPosition]int)
	for i, image := range images {
		end := len(image.path)
		if !pad {
			end--
		}
		for _, p := range image.path[split+1 : end] {
			if _, taken := owner[p]; taken || b.claimed[p] {
				return false
			}
			owner[p] = i
		}
	}
	if pad {
		for i, image := range images {
			last := image.path[len(image.path)-1]
			for _, d := range latticepath.Directions {
				if j, taken := owner[last.Add(d)]; taken && j != i {
					return false
				}
			}
		}
	}
	return true
}

// straightSplitsArePaired reports whether every image that splits from a
// straight run of a trunk that ends at a component has a partner image that
// splits from the same trunk at the same position in another direction. The
// trunk then stays in the middle of its bundle and never needs a jog.
func (b *builder) straightSplitsArePaired(images []branchImage, split int) bool {
	type key struct {
		trunk int
		cell  hexgrid.GridPosition
	}
	count := make(map[key]int)
	for _, image := range images {
		count[key{image.trunk, image.path[split]}]++
	}
	for _, image := range images {
		trunk := b.connections[image.trunk]
		if trunk.open {
			continue
		}
		trunkPath := b.orientedTrunk(image.trunk, image.path[0])
		in := trunkPath[split].Sub(trunkPath[split-1])
		out := trunkPath[split+1].Sub(trunkPath[split])
		if in == out && count[key{image.trunk, image.path[split]}] != 2 {
			return false
		}
	}
	return true
}

// padTail chooses a random short path that leaves split in the given direction
// and ends at a terminal pad. Every position after the split must be free, and
// no other trace may pass next to the pad. The returned path starts at split.
func (b *builder) padTail(split hexgrid.GridPosition, direction int, allowAxis bool) []hexgrid.GridPosition {
	type shape struct {
		run, tail int
		turn      int // The tail turns this many sixths of a full turn, 1 or 5.
	}
	var shapes []shape
	for run := 1; run <= padBranchMaxRun; run++ {
		if run >= 2 {
			shapes = append(shapes, shape{run: run})
		}
		for tail := 1; tail <= padBranchMaxTail; tail++ {
			shapes = append(shapes, shape{run: run, tail: tail, turn: 1}, shape{run: run, tail: tail, turn: 5})
		}
	}
	b.rng.Shuffle(len(shapes), func(i, j int) { shapes[i], shapes[j] = shapes[j], shapes[i] })

	for _, s := range shapes {
		path := []hexgrid.GridPosition{split}
		for range s.run {
			path = append(path, path[len(path)-1].Add(latticepath.Direction(direction)))
		}
		for range s.tail {
			path = append(path, path[len(path)-1].Add(latticepath.Direction(direction+s.turn)))
		}
		if b.padPathIsClear(path, allowAxis) {
			return path
		}
	}
	return nil
}

// padPathIsClear reports whether a pad branch may use path, which starts at its
// split. See padTail.
func (b *builder) padPathIsClear(path []hexgrid.GridPosition, allowAxis bool) bool {
	for _, p := range path[1:] {
		if !b.canPass(p, -1, -1, allowAxis) {
			return false
		}
	}
	end := path[len(path)-1]
	for _, d := range latticepath.Directions {
		neighbor := end.Add(d)
		if b.claimed[neighbor] && !slices.Contains(path, neighbor) {
			return false
		}
	}
	return true
}

// componentTail routes a branch from split, starting in the given direction, to
// one of the maxTargets live components nearest to split, other than the
// trunk's own components. The returned path starts at split and ends at the
// component.
func (b *builder) componentTail(
	split hexgrid.GridPosition,
	direction int,
	trunkPath []hexgrid.GridPosition,
	allowAxis bool,
	at map[hexgrid.GridPosition]int,
) []hexgrid.GridPosition {
	first := split.Add(latticepath.Direction(direction))
	// The first position after the split lies outside every footprint, so
	// that corruption can always keep part of the branch beyond its trunk.
	if _, owned := b.owner[first]; owned || !b.canPass(first, -1, -1, allowAxis) {
		return nil
	}
	var targets []int
	for i, c := range b.components {
		if _, live := at[c.position]; !live || c.group < 0 {
			continue
		}
		if c.position == trunkPath[0] || c.position == trunkPath[len(trunkPath)-1] {
			continue
		}
		targets = append(targets, i)
	}
	slices.SortStableFunc(targets, func(x, y int) int {
		return cmp.Compare(split.DistanceTo(b.components[x].position), split.DistanceTo(b.components[y].position))
	})
	for _, target := range targets[:min(len(targets), maxTargets)] {
		goal := b.components[target].position
		bound := split.DistanceTo(goal) + routeSlack
		canEnter := func(next hexgrid.GridPosition) bool {
			if next.DistanceTo(split) > bound || next == split {
				return false
			}
			return next == goal || b.canPass(next, target, target, allowAxis)
		}
		if path := search(routeState{cell: first, direction: direction}, goal, canEnter); path != nil {
			return append([]hexgrid.GridPosition{split}, path...)
		}
	}
	return nil
}
