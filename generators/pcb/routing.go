package pcb

import (
	"container/heap"
	"context"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// routeState is a cell of a route, together with the direction of the step that
// reached the cell. The router keeps the direction so that it can refuse sharp
// turns. At the start of a route, direction is the zero position.
type routeState struct {
	position, direction hexgrid.GridPosition
}

type routeQueueItem struct {
	state    routeState
	priority float64
	index    int
}

type routePriorityQueue []*routeQueueItem

func (q routePriorityQueue) Len() int           { return len(q) }
func (q routePriorityQueue) Less(i, j int) bool { return q[i].priority < q[j].priority }
func (q routePriorityQueue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].index = i
	q[j].index = j
}
func (q *routePriorityQueue) Push(value any) {
	item := value.(*routeQueueItem)
	item.index = len(*q)
	*q = append(*q, item)
}
func (q *routePriorityQueue) Pop() any {
	old := *q
	last := old[len(old)-1]
	old[len(old)-1] = nil
	*q = old[:len(old)-1]
	return last
}

func routingCells(o Options) map[hexgrid.GridPosition]bool {
	margin := math.Max(o.ComponentRadius+o.ComponentStrokeWidth/2, o.ConnectorInset)
	cells := gridgeom.Cells(o.Width, o.Height, o.Pitch, "pointy", margin, geometry.Outline{})
	allowed := make(map[hexgrid.GridPosition]bool, len(cells))
	for _, cell := range cells {
		allowed[hexgrid.GridPosition{Q: cell.Q, R: cell.R}] = true
	}
	return allowed
}

func powerSourceRowIDs(topSources, bottomSources []hexgrid.GridPosition) map[int]bool {
	rows := make(map[int]bool, 2)
	if len(topSources) > 0 {
		rows[topSources[0].R] = true
	}
	if len(bottomSources) > 0 {
		rows[bottomSources[0].R] = true
	}
	return rows
}

func routingCellsWithoutPowerSourceRows(o Options, topSources, bottomSources []hexgrid.GridPosition) map[hexgrid.GridPosition]bool {
	allowed := routingCells(o)
	rows := powerSourceRowIDs(topSources, bottomSources)
	for position := range allowed {
		if rows[position.R] {
			delete(allowed, position)
		}
	}
	return allowed
}

func routingCellsWithinPowerSourceCorridor(
	allowed map[hexgrid.GridPosition]bool,
	topSources, bottomSources []hexgrid.GridPosition,
	o Options,
) map[hexgrid.GridPosition]bool {
	topY, bottomY := math.Inf(-1), math.Inf(1)
	if len(topSources) > 0 {
		topY = gridgeom.PositionToPoint(topSources[0].Q, topSources[0].R, o.Width, o.Height, o.Pitch, "pointy").Y
	}
	if len(bottomSources) > 0 {
		bottomY = gridgeom.PositionToPoint(bottomSources[0].Q, bottomSources[0].R, o.Width, o.Height, o.Pitch, "pointy").Y
	}
	filtered := make(map[hexgrid.GridPosition]bool, len(allowed))
	const epsilon = 1e-9
	for position := range allowed {
		y := gridgeom.PositionToPoint(position.Q, position.R, o.Width, o.Height, o.Pitch, "pointy").Y
		if y > topY+epsilon && y < bottomY-epsilon {
			filtered[position] = true
		}
	}
	return filtered
}

func copyAllowedRoutes(allowed map[hexgrid.GridPosition]bool) map[hexgrid.GridPosition]bool {
	copied := make(map[hexgrid.GridPosition]bool, len(allowed))
	for position := range allowed {
		copied[position] = true
	}
	return copied
}

func routingCellsWithinPowerSourceSpan(
	allowed map[hexgrid.GridPosition]bool,
	sources []powerSource,
	o Options,
) map[hexgrid.GridPosition]bool {
	minimumX, maximumX := math.Inf(1), math.Inf(-1)
	for _, source := range sources {
		x := gridgeom.PositionToPoint(source.Position.Q, source.Position.R, o.Width, o.Height, o.Pitch, "pointy").X
		minimumX = math.Min(minimumX, x)
		maximumX = math.Max(maximumX, x)
	}
	filtered := make(map[hexgrid.GridPosition]bool, len(allowed))
	if math.IsInf(minimumX, 0) || math.IsInf(maximumX, 0) {
		return filtered
	}
	const epsilon = 1e-9
	for position := range allowed {
		x := gridgeom.PositionToPoint(position.Q, position.R, o.Width, o.Height, o.Pitch, "pointy").X
		if x >= minimumX-epsilon && x <= maximumX+epsilon {
			filtered[position] = true
		}
	}
	return filtered
}

func routingCellsWithinPowerSourceTrapezoid(
	allowed map[hexgrid.GridPosition]bool,
	bounds powerSourceTrapezoid,
	o Options,
) map[hexgrid.GridPosition]bool {
	filtered := make(map[hexgrid.GridPosition]bool, len(allowed))
	for position := range allowed {
		if bounds.contains(position, o) {
			filtered[position] = true
		}
	}
	return filtered
}

// findRoute performs A* on the axial lattice. A route reserves every lattice
// vertex it visits, so subsequent power routes cannot share a vertex or cross
// an existing route. The sourceSide argument restricts the first step so a top
// source exits downward and a bottom source exits upward.
func findRoute(
	start, goal hexgrid.GridPosition,
	allowed, blocked, reserved map[hexgrid.GridPosition]bool,
	sourceSide powerSide,
	rng *rand.Rand,
) ([]hexgrid.GridPosition, bool) {
	if start == goal || !allowed[start] || !allowed[goal] {
		return nil, false
	}
	if !blocked[start] || !blocked[goal] {
		return nil, false
	}
	departs := func(direction hexgrid.GridPosition) bool { return allowedPowerDeparture(direction, sourceSide) }
	return searchRoute(start, goal, allowed, blocked, reserved, departs, rng)
}

// searchRoute performs the A* search of findRoute without findRoute's checks of
// the endpoints, so start can be any allowed cell. The route's first step must
// go in a direction for which departs returns true. Like findRoute, the route
// avoids blocked and reserved cells other than start and goal.
//
// A route never turns sharply: each step continues in the direction of the step
// before it or turns 60 degrees from it. The search therefore tracks the
// direction in which it reaches each cell as well as the cell itself. A route
// that cannot turn sharply might have to loop around and cross itself to change
// its direction, so searchRoute fails if the shortest route crosses itself.
func searchRoute(
	start, goal hexgrid.GridPosition,
	allowed, blocked, reserved map[hexgrid.GridPosition]bool,
	departs func(direction hexgrid.GridPosition) bool,
	rng *rand.Rand,
) ([]hexgrid.GridPosition, bool) {
	// A search that fails examines every state that it can reach, and there are
	// six states for each cell. A search over the cells alone is much cheaper,
	// and if it cannot reach the goal, the search over states cannot either.
	if !canReach(start, goal, allowed, blocked, reserved, departs) {
		return nil, false
	}

	origin := routeState{position: start}
	gScore := map[routeState]float64{origin: 0}
	cameFrom := make(map[routeState]routeState)
	closed := make(map[routeState]bool)
	frontier := &routePriorityQueue{}
	heap.Init(frontier)
	heap.Push(frontier, &routeQueueItem{state: origin, priority: float64(start.DistanceTo(goal))})

	for frontier.Len() > 0 {
		current := heap.Pop(frontier).(*routeQueueItem).state
		if closed[current] {
			continue
		}
		if current.position == goal {
			path := reconstructPath(origin, current, cameFrom)
			if hasRepeatedCell(path) {
				return nil, false
			}
			return path, true
		}
		closed[current] = true

		directions := append([]hexgrid.GridPosition(nil), axialDirections[:]...)
		rng.Shuffle(len(directions), func(i, j int) { directions[i], directions[j] = directions[j], directions[i] })
		for _, direction := range directions {
			if current == origin {
				if !departs(direction) {
					continue
				}
			} else if turnsSharply(current.direction, direction) {
				continue
			}
			neighbor := current.position.Add(direction)
			next := routeState{position: neighbor, direction: direction}
			if neighbor == start || !allowed[neighbor] || closed[next] {
				continue
			}
			if neighbor != goal && (blocked[neighbor] || reserved[neighbor]) {
				continue
			}

			stepCost := 1.0 + rng.Float64()*0.035
			candidateScore := gScore[current] + stepCost
			previous, exists := gScore[next]
			if exists && candidateScore >= previous {
				continue
			}
			cameFrom[next] = current
			gScore[next] = candidateScore
			priority := candidateScore + float64(neighbor.DistanceTo(goal))
			heap.Push(frontier, &routeQueueItem{state: next, priority: priority})
		}
	}
	return nil, false
}

// canReach reports whether any route that may turn sharply leads from start to
// goal. It applies the rules of searchRoute other than the ban on sharp turns.
func canReach(
	start, goal hexgrid.GridPosition,
	allowed, blocked, reserved map[hexgrid.GridPosition]bool,
	departs func(direction hexgrid.GridPosition) bool,
) bool {
	visited := map[hexgrid.GridPosition]bool{start: true}
	queue := []hexgrid.GridPosition{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, direction := range axialDirections {
			if current == start && !departs(direction) {
				continue
			}
			neighbor := current.Add(direction)
			if neighbor == goal {
				return true
			}
			if visited[neighbor] || !allowed[neighbor] || blocked[neighbor] || reserved[neighbor] {
				continue
			}
			visited[neighbor] = true
			queue = append(queue, neighbor)
		}
	}
	return false
}

// turnsSharply reports whether a route that steps in direction from and then in
// direction to turns by more than 60 degrees.
func turnsSharply(from, to hexgrid.GridPosition) bool {
	return to != from && to != rotateDirection(from, 1) && to != rotateDirection(from, -1)
}

// hasSharpTurn reports whether a path of neighboring cells turns by more than 60
// degrees anywhere.
func hasSharpTurn(path []hexgrid.GridPosition) bool {
	for i := 2; i < len(path); i++ {
		if turnsSharply(path[i-1].Sub(path[i-2]), path[i].Sub(path[i-1])) {
			return true
		}
	}
	return false
}

// hasRepeatedCell reports whether a path visits any cell more than once.
func hasRepeatedCell(path []hexgrid.GridPosition) bool {
	seen := make(map[hexgrid.GridPosition]bool, len(path))
	for _, cell := range path {
		if seen[cell] {
			return true
		}
		seen[cell] = true
	}
	return false
}

// rotateDirection returns the axial direction that lies turn sixths of a full
// turn clockwise from direction. A negative turn rotates counterclockwise.
func rotateDirection(direction hexgrid.GridPosition, turn int) hexgrid.GridPosition {
	index := slices.Index(axialDirections[:], direction)
	return axialDirections[((index+turn)%6+6)%6]
}

func allowedPowerDeparture(direction hexgrid.GridPosition, side powerSide) bool {
	switch side {
	case powerSideTop:
		// Pointy-top axial coordinates: these are the two southward directions.
		return direction.R == 1 && (direction.Q == 0 || direction.Q == -1)
	case powerSideBottom:
		// These are the two northward directions.
		return direction.R == -1 && (direction.Q == 0 || direction.Q == 1)
	default:
		return true
	}
}

// reconstructPath returns the cells of the route that leads from start to goal
// through the states that cameFrom records.
func reconstructPath(start, goal routeState, cameFrom map[routeState]routeState) []hexgrid.GridPosition {
	path := []hexgrid.GridPosition{goal.position}
	current := goal
	for current != start {
		previous, ok := cameFrom[current]
		if !ok {
			return nil
		}
		current = previous
		path = append(path, current.position)
	}
	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}
	return path
}

// compressPath retains only direction changes, producing the axis-aligned waypoints
// expected by hexgrid.GridTrace while leaving the full cell path available for routing.
func compressPath(path []hexgrid.GridPosition) []hexgrid.GridPosition {
	if len(path) < 2 {
		return nil
	}
	result := make([]hexgrid.GridPosition, 0, len(path)-1)
	previousDirection := hexgrid.GridPosition{
		Q: path[1].Q - path[0].Q,
		R: path[1].R - path[0].R,
	}
	for i := 2; i < len(path); i++ {
		direction := hexgrid.GridPosition{
			Q: path[i].Q - path[i-1].Q,
			R: path[i].R - path[i-1].R,
		}
		if direction != previousDirection {
			result = append(result, path[i-1])
			previousDirection = direction
		}
	}
	result = append(result, path[len(path)-1])
	return result
}

func addExtraSignalConnections(
	ctx context.Context,
	o Options,
	rng *rand.Rand,
	clusters []clusterPlan,
	allowed, blocked, reserved map[hexgrid.GridPosition]bool,
) ([]hexgrid.GridTrace, error) {
	type pair struct {
		a, b hexgrid.GridPosition
	}
	radiusScales := clusterRadiusScales(clusters)
	candidates := make([]pair, 0)
	for _, cluster := range clusters {
		for i := 0; i < len(cluster.Components); i++ {
			for j := i + 1; j < len(cluster.Components); j++ {
				a, b := cluster.Components[i].Position, cluster.Components[j].Position
				if hasTreeEdge(cluster, a, b) {
					continue
				}
				candidates = append(candidates, pair{a: a, b: b})
			}
		}
	}
	rng.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })

	traces := make([]hexgrid.GridTrace, 0, o.Connections)
	for _, candidate := range candidates {
		if len(traces) >= o.Connections {
			break
		}
		maxLines := maxLinesBetween(o,
			componentPhysicalRadius(o, radiusScales[candidate.a]),
			componentPhysicalRadius(o, radiusScales[candidate.b]),
		)
		if maxLines == 0 {
			continue
		}
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, err
		}
		path, ok := findRoute(candidate.a, candidate.b, allowed, blocked, reserved, powerSideAny, rng)
		if !ok || len(path) < 2 {
			continue
		}
		traces = append(traces, hexgrid.GridTrace{
			Start:        candidate.a,
			Path:         compressPath(path),
			Lines:        randomLines(rng, maxLines),
			HideTerminal: true,
		})
		for _, position := range path[1 : len(path)-1] {
			reserved[position] = true
		}
	}
	return traces, nil
}

// addInterClusterConnections opportunistically adds accent-colored routes
// between distinct clusters. It chooses a random number of cluster pairs from
// zero through clusterCount-1, shuffles pair and endpoint order, and skips pairs
// for which no non-crossing route can be found. It returns an error only if ctx
// is done before it finishes.
func addInterClusterConnections(
	ctx context.Context,
	o Options,
	rng *rand.Rand,
	clusters []clusterPlan,
	allowed, blocked, reserved map[hexgrid.GridPosition]bool,
) ([]hexgrid.GridTrace, error) {
	if len(clusters) < 2 {
		return nil, nil
	}

	type clusterPair struct {
		a, b int
	}
	pairs := make([]clusterPair, 0, len(clusters)*(len(clusters)-1)/2)
	for i := 0; i < len(clusters); i++ {
		for j := i + 1; j < len(clusters); j++ {
			pairs = append(pairs, clusterPair{a: i, b: j})
		}
	}
	rng.Shuffle(len(pairs), func(i, j int) { pairs[i], pairs[j] = pairs[j], pairs[i] })

	// A sparse random set of links creates occasional cross-cluster structure
	// without making the board's clusters look like a fully connected mesh.
	targetCount := rng.Intn(len(clusters))
	radiusScales := clusterRadiusScales(clusters)
	traces := make([]hexgrid.GridTrace, 0, targetCount)
	for _, pair := range pairs {
		if len(traces) >= targetCount {
			break
		}
		endpoints := make([][2]hexgrid.GridPosition, 0,
			len(clusters[pair.a].Components)*len(clusters[pair.b].Components))
		for _, a := range clusters[pair.a].Components {
			for _, b := range clusters[pair.b].Components {
				endpoints = append(endpoints, [2]hexgrid.GridPosition{a.Position, b.Position})
			}
		}
		rng.Shuffle(len(endpoints), func(i, j int) { endpoints[i], endpoints[j] = endpoints[j], endpoints[i] })
		for _, endpoint := range endpoints {
			// Inter-cluster traces are drawn between the accent cores of their
			// endpoints, so the bundle must fit inside those cores.
			maxLines := maxLinesBetween(o,
				clusterPowerCorePhysicalRadius(o, radiusScales[endpoint[0]]),
				clusterPowerCorePhysicalRadius(o, radiusScales[endpoint[1]]),
			)
			if maxLines == 0 {
				continue
			}
			if err := genutil.CheckContext(ctx); err != nil {
				return nil, err
			}
			path, ok := findRoute(endpoint[0], endpoint[1], allowed, blocked, reserved, powerSideAny, rng)
			if !ok || len(path) < 2 {
				continue
			}
			traces = append(traces, hexgrid.GridTrace{
				Start:        endpoint[0],
				Path:         compressPath(path),
				Lines:        randomLines(rng, maxLines),
				HideTerminal: true,
			})
			for _, position := range path[1 : len(path)-1] {
				reserved[position] = true
			}
			break
		}
	}
	return traces, nil
}

// clusterRadiusScales maps the position of every cluster component to its radius
// scale. A scale of zero means 1.
func clusterRadiusScales(clusters []clusterPlan) map[hexgrid.GridPosition]float64 {
	scales := make(map[hexgrid.GridPosition]float64)
	for _, cluster := range clusters {
		for _, component := range cluster.Components {
			scale := component.RadiusScale
			if scale == 0 {
				scale = 1
			}
			scales[component.Position] = scale
		}
	}
	return scales
}

func hasTreeEdge(cluster clusterPlan, a, b hexgrid.GridPosition) bool {
	for _, component := range cluster.Components {
		if component.Parent == nil {
			continue
		}
		parent := *component.Parent
		if parent == a && component.Position == b || parent == b && component.Position == a {
			return true
		}
	}
	return false
}
