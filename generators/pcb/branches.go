package pcb

import (
	"context"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// A branch trace leaves a cluster component through the same side as an
// existing routed trace, which this file calls the branch's trunk. A trunk is an
// inter-cluster trace or a signal trace that the router found, so every trunk,
// and therefore every branch, starts at a cluster component and never at a
// power-source contact. The branch runs beside the
// trunk, as part of one bundle, until the trunk bends. At that bend, the branch
// turns in a different direction and continues to its own destination, which is
// either a component or a terminal pad on an empty cell. hexgrid orders the lines
// of the shared bundle so that the branch and its trunk do not cross.
//
// Because the branch splits from its trunk at a bend of both traces, each of them
// can move to the center of the lattice line at that bend, and hexgrid never
// needs to add a jog to either of them.

const (
	// maxBranchCount bounds ComponentBranchCount and PadBranchCount.
	maxBranchCount = 1000
	// maxBranchTargets is the number of nearest components that a component
	// branch tries to reach from each branch point.
	maxBranchTargets = 4
	// A pad branch runs straight from its branch point for 1 to padBranchMaxRun
	// cells. It can then turn 60 degrees and run 1 to padBranchMaxTail more
	// cells. A pad branch without a turn runs at least 2 cells.
	padBranchMaxRun  = 4
	padBranchMaxTail = 3
)

// branchLayer identifies the layer of a trunk. A branch belongs to the layer of
// its trunk and has the trunk's color.
type branchLayer uint8

const (
	branchLayerSignal branchLayer = iota
	branchLayerInterCluster
)

// branchTrunk is a routed trace from which branches can split.
type branchTrunk struct {
	layer branchLayer
	// cells holds every cell of the trunk's path, starting at the cluster
	// component where the trunk starts.
	cells []hexgrid.GridPosition
	// cluster is the index of the cluster whose component the trunk starts at.
	cluster int
	// lines counts the lines that leave the trunk's start side, which are the
	// trunk's own lines and the lines of its branches.
	lines int
	// capacity is the largest number of lines that fit through that side.
	capacity int
}

// branchPoint is a place where a branch can split from a trunk. The trunk bends
// at cells[bend], and the branch leaves that cell in direction.
type branchPoint struct {
	trunk     int
	bend      int
	direction hexgrid.GridPosition
}

// branchRecord describes an accepted branch. The generator keeps the records so
// that tests can check the branches.
type branchRecord struct {
	Layer branchLayer
	// TrunkCells holds every cell of the trunk's path, and Bend is the index of
	// the cell where the branch splits from the trunk.
	TrunkCells []hexgrid.GridPosition
	Bend       int
	// Cells holds every cell of the branch's path, starting at the trunk's
	// start component.
	Cells []hexgrid.GridPosition
	ToPad bool
}

// addBranchTraces adds up to o.ComponentBranchCount branches that end at
// components and up to o.PadBranchCount branches that end at terminal pads. It
// appends each branch to the traces of its trunk's layer and records it in
// plan.Branches. An inter-cluster branch that ends at a component adds an
// accent core to that component if the component has no inter-cluster core. Placement is best-effort. addBranchTraces returns an error only if ctx
// is done before it finishes.
//
// A branch may use only cells that allowed holds and that neither blocked nor
// reserved holds, apart from the cells that it shares with its trunk and the
// component at its end. addBranchTraces reserves the cells of each branch that it
// accepts.
func addBranchTraces(
	ctx context.Context,
	o Options,
	rng *rand.Rand,
	plan *boardPlan,
	allowed, blocked, reserved map[hexgrid.GridPosition]bool,
) error {
	radiusScales := clusterRadiusScales(plan.Clusters)
	clusterOf := make(map[hexgrid.GridPosition]int)
	for i, cluster := range plan.Clusters {
		for _, component := range cluster.Components {
			clusterOf[component.Position] = i
		}
	}
	hasCore := make(map[hexgrid.GridPosition]bool)
	for _, core := range plan.InterclusterComponents {
		hasCore[core.Position] = true
	}

	trunks := branchTrunks(o, *plan, radiusScales, clusterOf)
	points := branchPoints(trunks)
	rng.Shuffle(len(points), func(i, j int) { points[i], points[j] = points[j], points[i] })

	// toPad lists the kinds of branches to add, in a random order.
	toPad := make([]bool, 0, o.ComponentBranchCount+o.PadBranchCount)
	for range o.ComponentBranchCount {
		toPad = append(toPad, false)
	}
	for range o.PadBranchCount {
		toPad = append(toPad, true)
	}
	rng.Shuffle(len(toPad), func(i, j int) { toPad[i], toPad[j] = toPad[j], toPad[i] })

	// failed records the branch points that could not hold a branch of each
	// kind. A branch point that fails once fails again later, because accepted
	// branches only reserve more cells and fill more of each side.
	failed := map[bool]map[int]bool{false: make(map[int]bool), true: make(map[int]bool)}
	for _, pad := range toPad {
		for p, point := range points {
			if failed[pad][p] {
				continue
			}
			if err := genutil.CheckContext(ctx); err != nil {
				return err
			}
			trunk := &trunks[point.trunk]
			maxLines := min(o.MaxParallel, trunk.capacity-trunk.lines)
			bend := trunk.cells[point.bend]
			first := bend.Add(point.direction)
			if maxLines < 1 || !allowed[bend] || !allowed[first] || blocked[first] || reserved[first] {
				failed[pad][p] = true
				continue
			}

			var path []hexgrid.GridPosition
			var destination hexgrid.GridPosition
			ok := false
			if pad {
				path, ok = padBranchPath(bend, point.direction, allowed, blocked, reserved, rng)
			} else {
				var destinationLines int
				path, destinationLines, ok = componentBranchPath(o, *trunk, point, clusterOf, radiusScales, allowed, blocked, reserved, rng)
				maxLines = min(maxLines, destinationLines)
				if ok {
					destination = path[len(path)-1]
				}
			}
			if !ok {
				failed[pad][p] = true
				continue
			}

			cells := append(slices.Clone(trunk.cells[:point.bend]), path...)
			trace := hexgrid.GridTrace{
				Start:        cells[0],
				Path:         compressPath(cells),
				Lines:        randomLines(rng, maxLines),
				HideTerminal: !pad,
			}
			trunk.lines += trace.Lines
			for _, cell := range path[1:] {
				if pad || cell != destination {
					reserved[cell] = true
				}
			}
			switch trunk.layer {
			case branchLayerSignal:
				plan.SignalTraces = append(plan.SignalTraces, trace)
			case branchLayerInterCluster:
				plan.InterClusterTraces = append(plan.InterClusterTraces, trace)
				if !pad && !hasCore[destination] {
					hasCore[destination] = true
					plan.InterclusterComponents = append(plan.InterclusterComponents, accentCore(o, destination, radiusScales[destination]))
				}
			}
			plan.Branches = append(plan.Branches, branchRecord{
				Layer:      trunk.layer,
				TrunkCells: trunk.cells,
				Bend:       point.bend,
				Cells:      cells,
				ToPad:      pad,
			})
			break
		}
	}
	return nil
}

// accentCore returns the accent core that an inter-cluster trace ends at inside
// the cluster component at position.
func accentCore(o Options, position hexgrid.GridPosition, radiusScale float64) hexgrid.GridComponent {
	return hexgrid.GridComponent{
		Position:    position,
		Style:       hexgrid.ComponentStyleSingle,
		RadiusScale: clusterPowerCoreRadiusScale(o, radiusScale),
	}
}

// branchTrunks returns the traces of plan that branches can split from: the
// inter-cluster traces and the signal traces that bend at least once. Power feeds
// start at power-source contacts, so they are never trunks.
func branchTrunks(o Options, plan boardPlan, radiusScales map[hexgrid.GridPosition]float64, clusterOf map[hexgrid.GridPosition]int) []branchTrunk {
	var trunks []branchTrunk
	add := func(layer branchLayer, cells []hexgrid.GridPosition, cluster, lines int, startRadius float64) {
		if decorativeTraceBendCount(cells) == 0 {
			return
		}
		trunks = append(trunks, branchTrunk{
			layer:    layer,
			cells:    cells,
			cluster:  cluster,
			lines:    lines,
			capacity: sideCapacity(o, startRadius),
		})
	}
	for _, trace := range plan.InterClusterTraces {
		cells := expandCompressedTrace(trace)
		add(branchLayerInterCluster, cells, clusterOf[cells[0]], trace.Lines,
			clusterPowerCorePhysicalRadius(o, radiusScales[cells[0]]))
	}
	for _, trace := range plan.SignalTraces {
		cells := expandCompressedTrace(trace)
		add(branchLayerSignal, cells, clusterOf[cells[0]], trace.Lines,
			componentPhysicalRadius(o, radiusScales[cells[0]]))
	}
	return trunks
}

// branchPoints lists every place where a branch can split from one of trunks. A
// branch splits at a bend of its trunk. It turns 60 degrees to the left or right
// of the direction in which the trunk reaches the bend, so that the two traces
// form a Y, and it does not leave in the direction in which the trunk leaves.
func branchPoints(trunks []branchTrunk) []branchPoint {
	var points []branchPoint
	for t, trunk := range trunks {
		for bend := 1; bend+1 < len(trunk.cells); bend++ {
			in := trunk.cells[bend].Sub(trunk.cells[bend-1])
			out := trunk.cells[bend+1].Sub(trunk.cells[bend])
			if in == out {
				continue
			}
			for _, turn := range []int{-1, 1} {
				if direction := rotateDirection(in, turn); direction != out {
					points = append(points, branchPoint{trunk: t, bend: bend, direction: direction})
				}
			}
		}
	}
	return points
}

// componentBranchPath routes a branch from point to one of the nearest components
// that the branch may reach. A signal branch may reach the other components of
// its trunk's cluster, and an inter-cluster branch may reach any cluster
// component. The branch cannot end where its trunk starts or ends. The returned
// path starts at the bend and ends at the component, and destinationLines is the
// largest number of lines that fit inside that component or its accent core.
func componentBranchPath(
	o Options,
	trunk branchTrunk,
	point branchPoint,
	clusterOf map[hexgrid.GridPosition]int,
	radiusScales map[hexgrid.GridPosition]float64,
	allowed, blocked, reserved map[hexgrid.GridPosition]bool,
	rng *rand.Rand,
) (path []hexgrid.GridPosition, destinationLines int, ok bool) {
	bend := trunk.cells[point.bend]
	fits := func(position hexgrid.GridPosition) int {
		if trunk.layer == branchLayerSignal {
			radius := componentPhysicalRadius(o, radiusScales[position])
			return maxLinesBetween(o, radius, radius)
		}
		return maxParallelTracksForCore(o, clusterPowerCorePhysicalRadius(o, radiusScales[position]))
	}

	var targets []hexgrid.GridPosition
	for position, cluster := range clusterOf {
		if position == trunk.cells[0] || position == trunk.cells[len(trunk.cells)-1] {
			continue
		}
		if trunk.layer == branchLayerSignal && cluster != trunk.cluster {
			continue
		}
		if fits(position) > 0 {
			targets = append(targets, position)
		}
	}
	// Sort before shuffling, because the order of a map is not reproducible.
	// The stable sort by distance then keeps a random order among components
	// at the same distance.
	slices.SortFunc(targets, func(a, b hexgrid.GridPosition) int {
		if a.Q != b.Q {
			return a.Q - b.Q
		}
		return a.R - b.R
	})
	rng.Shuffle(len(targets), func(i, j int) { targets[i], targets[j] = targets[j], targets[i] })
	slices.SortStableFunc(targets, func(a, b hexgrid.GridPosition) int {
		return bend.DistanceTo(a) - bend.DistanceTo(b)
	})

	departs := func(direction hexgrid.GridPosition) bool { return direction == point.direction }
	for _, target := range targets[:min(len(targets), maxBranchTargets)] {
		path, found := searchRoute(bend, target, allowed, blocked, reserved, departs, rng)
		if found {
			return path, fits(target), true
		}
	}
	return nil, 0, false
}

// padBranchPath chooses a random short path that leaves bend in direction and
// ends at a terminal pad on an empty cell. Every cell of the path after the bend
// must be allowed, unblocked, and unreserved, and no component or other route may
// lie next to the pad. The returned path starts at the bend.
func padBranchPath(
	bend, direction hexgrid.GridPosition,
	allowed, blocked, reserved map[hexgrid.GridPosition]bool,
	rng *rand.Rand,
) ([]hexgrid.GridPosition, bool) {
	type shape struct {
		run, tail int
		turn      int // The tail turns this many sixths of a full turn, -1 or 1.
	}
	var shapes []shape
	for run := 1; run <= padBranchMaxRun; run++ {
		if run >= 2 {
			shapes = append(shapes, shape{run: run})
		}
		for tail := 1; tail <= padBranchMaxTail; tail++ {
			shapes = append(shapes, shape{run: run, tail: tail, turn: -1}, shape{run: run, tail: tail, turn: 1})
		}
	}
	rng.Shuffle(len(shapes), func(i, j int) { shapes[i], shapes[j] = shapes[j], shapes[i] })

	for _, s := range shapes {
		path := []hexgrid.GridPosition{bend}
		for range s.run {
			path = append(path, path[len(path)-1].Add(direction))
		}
		tailDirection := rotateDirection(direction, s.turn)
		for range s.tail {
			path = append(path, path[len(path)-1].Add(tailDirection))
		}
		if padPathIsClear(path, allowed, blocked, reserved) {
			return path, true
		}
	}
	return nil, false
}

// padPathIsClear reports whether a pad branch may use path, which starts at its
// bend. See padBranchPath.
func padPathIsClear(path []hexgrid.GridPosition, allowed, blocked, reserved map[hexgrid.GridPosition]bool) bool {
	onPath := make(map[hexgrid.GridPosition]bool, len(path))
	onPath[path[0]] = true
	for _, cell := range path[1:] {
		if !allowed[cell] || blocked[cell] || reserved[cell] || onPath[cell] {
			return false
		}
		onPath[cell] = true
	}
	end := path[len(path)-1]
	for _, direction := range axialDirections {
		neighbor := end.Add(direction)
		if blocked[neighbor] || reserved[neighbor] && !onPath[neighbor] {
			return false
		}
	}
	return true
}

// sideCapacity returns the largest number of lines that fit through one side of
// a component with the given circumradius. hexgrid centers a bundle on the side
// that it leaves through, and the side of a regular hexagon is as long as its
// circumradius, so the bundle's edges must lie less than half the radius from
// its center. That limit is stricter than the one that hexgrid.Render checks,
// which only keeps the lines inside the hexagon, and a wider bundle would cover
// the corners of the side. sideCapacity also leaves room for one more line at
// each edge of the bundle, so that the gap between the bundle and each corner
// of the side is as wide as the gap between two of its lines.
func sideCapacity(o Options, radius float64) int {
	lines := 0
	// The loop checks whether lines+1 lines fit. Their outermost line lies
	// lines*TraceSpacing/2 from the bundle's center, and the empty slot
	// beyond it lies one more TraceSpacing out.
	for float64(lines)*o.TraceSpacing/2+o.TraceSpacing+o.TraceStrokeWidth/2 < radius/2 {
		lines++
	}
	return lines
}
