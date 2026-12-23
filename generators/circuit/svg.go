package circuit

import (
	"container/heap"
	"context"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"sort"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

const (
	sqrt3             = 1.7320508075688772935
	epsilon           = 1e-9
	vectorEpsilon     = 1e-12
	hexDirectionCount = 6
	degreesPerHexStep = 60.0
	radiansPerHexStep = math.Pi / 3.0

	// The route search charges routeStepCost for each move, adds routeTurnPenalty
	// when a move changes direction, and adds random jitter below routeCostJitter
	// to each move. It also breaks queue ties randomly.
	routeStepCost           = 1.0
	routeTurnPenalty        = 0.18
	routeCostJitter         = 0.025
	routeQueueTieBreakRange = 0.001
	minLatticeMoves         = 3 // Three lattice moves are required for a valid connection.

	// These margins keep route geometry away from the canvas boundary and other
	// traces by enough room for the rendered stroke width.
	routeCanvasInset             = 0.02
	routeCanvasSafetyMargin      = 0.002
	parallelTrackCollisionFactor = 0.8

	// Component placement and randomized detail selection are generation policy.
	componentsPerClusterAnchor  = 5
	maximumClusterCount         = 4
	minimumComponentSeparation  = 2
	minimumLocalParentDistance  = 2
	maximumLocalParentDistance  = 5
	minimumInterclusterDistance = 2
	maximumInterclusterDistance = 10
	minimumFallbackEdgeDistance = 2
	maximumFallbackEdgeDistance = 6

	// Component-detail selection is generation policy, not renderer behavior.
	componentDetailScale = 0.65
	hubDetailScale       = 1.5
	minimumDetailRadius  = 0.72

	hubRadiusMinimumScale = 0.88
	hubRadiusScaleRange   = 0.12
	hubRadiusThreshold    = 0.86

	smallComponentRadiusWeight       = 18.0
	mediumSmallComponentRadiusWeight = 28.0
	mediumComponentRadiusWeight      = 28.0
	mediumLargeComponentRadiusWeight = 18.0
	fullComponentRadiusWeight        = 8.0

	smallComponentRadiusScale       = 0.42
	mediumSmallComponentRadiusScale = 0.55
	mediumComponentRadiusScale      = 0.70
	mediumLargeComponentRadiusScale = 0.86
	fullComponentRadiusScale        = 1.0
)

// axialSteps lists the six legal moves for pointy-top axial coordinates. The order
// starts at -60 degrees and proceeds clockwise in 60-degree increments. Flat-top
// layouts use flatAxialSteps to keep those same direction indices aligned with the
// corresponding physical hexagon sides.
var axialSteps = [...]hexgrid.GridPosition{
	{Q: 1, R: -1}, {Q: 1, R: 0}, {Q: 0, R: 1},
	{Q: -1, R: 1}, {Q: -1, R: 0}, {Q: 0, R: -1},
}

var flatAxialSteps = [...]hexgrid.GridPosition{
	{Q: 1, R: 0}, {Q: 0, R: 1}, {Q: -1, R: 1},
	{Q: -1, R: 0}, {Q: 0, R: -1}, {Q: 1, R: -1},
}

func axialStepsForOrientation(orientation string) [hexDirectionCount]hexgrid.GridPosition {
	if orientation == "flat" {
		return flatAxialSteps
	}
	return axialSteps
}

// hexComponent is the circuit router's local physical geometry for a component.
type hexComponent struct {
	Index  int
	X, Y   float64
	Radius float64
}

// placedComponent is a hexagonal circuit component placed at one lattice coordinate.
// The embedded geometry is used by the router for collision checks; final rendering
// uses Q/R and RadiusScale to construct a hexgrid.GridComponent.
type placedComponent struct {
	hexComponent
	Q, R        int
	Cluster     int
	Hub         bool
	RadiusScale float64
}

// Coord returns the component's lattice coordinate, independent of its pixel position.
func (c placedComponent) Coord() hexgrid.GridPosition { return hexgrid.GridPosition{Q: c.Q, R: c.R} }

// acceptedConnection stores one successful component-to-component route. Path and
// Lines are the high-level grid representation; Tracks and Endpoints are retained as
// router geometry for collision checks while later connections are being accepted.
type acceptedConnection struct {
	Source, Target         int
	SourceSide, TargetSide int
	// Path contains the axial route from source component through destination.
	// Rendering converts it into a hexgrid.GridTrace; Tracks and Endpoints are
	// retained for collision checks while the router is accepting connections.
	Path      []hexgrid.GridPosition
	Lines     int
	Tracks    [][]geometry.Point
	Endpoints []geometry.Point
}

// selectedComponent is the placement-time form of a component. Parent records the
// earlier component this one was added near, which becomes a preferred network edge.
type selectedComponent struct {
	coord     hexgrid.GridPosition
	cluster   int
	parent    hexgrid.GridPosition
	hasParent bool
}

// routeState includes heading and whether the path has turned, because both affect
// which continuations are valid and whether the destination is acceptable.
type routeState struct {
	Q, R    int
	LastDir int
	Turned  bool
}

// routeItem is a queued route state, ordered by estimated route cost and tie-breakers.
type routeItem struct {
	state    routeState
	priority float64 // Cost so far plus the axial-distance heuristic.
	tie      float64 // Randomized tie-breaker; it does not affect path cost.
	serial   int
}

// routeQueue implements heap.Interface so the route search can explore the most
// promising path state first.
type routeQueue []routeItem

func (q routeQueue) Len() int { return len(q) }

// Less orders states by estimated cost, then randomized tie-break, then insertion order.
func (q routeQueue) Less(i, j int) bool {
	if q[i].priority == q[j].priority {
		if q[i].tie == q[j].tie {
			return q[i].serial < q[j].serial
		}
		return q[i].tie < q[j].tie
	}
	return q[i].priority < q[j].priority
}

func (q routeQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }

func (q *routeQueue) Push(x any) { *q = append(*q, x.(routeItem)) }

func (q *routeQueue) Pop() any {
	old := *q
	n := len(old)
	x := old[n-1]
	*q = old[:n-1]
	return x
}

// Generate creates an SVG document using opts. It returns the SVG text, the
// number of accepted trace bundles, the number of candidate connections attempted,
// and an error. It does not write files or print output, making it suitable for a
// future library package.
func Generate(options Options) (string, int, int, error) {
	return GenerateContext(context.Background(), options)
}

// GenerateContext is like Generate, but it stops if ctx is done, in which case it
// returns an error that wraps ctx.Err().
func GenerateContext(ctx context.Context, options Options) (string, int, int, error) {
	scene, accepted, attempts, err := GenerateScene(ctx, options)
	if err != nil {
		return "", 0, 0, err
	}
	svg, err := hexgrid.Render(scene)
	if err != nil {
		return "", 0, 0, err
	}
	return svg, accepted, attempts, nil
}

// GenerateScene builds the scene that GenerateContext renders, without
// rendering it. It returns the same counts as Generate. The scene's Metadata
// holds the options and the seed, as the metadata of the SVG does, and the
// scene's Labels hold the label requests that hexgrid.Render places. Like
// GenerateContext, GenerateScene stops if ctx is done, in which case it returns
// an error that wraps ctx.Err().
func GenerateScene(ctx context.Context, options Options) (hexgrid.Scene, int, int, error) {
	// Validate the caller's configuration first. The returned copy may contain an
	// automatically increased RoutingPitch if the caller did not explicitly set it.
	opts, err := normalizeOptions(options)
	if err != nil {
		return hexgrid.Scene{}, 0, 0, err
	}

	// A fixed seed makes the same options reproducible. Otherwise choose a fresh master
	// seed once, then derive every fallback seed from it.
	masterSeed := time.Now().UnixNano()
	if opts.Seed != nil {
		masterSeed = *opts.Seed
	}

	// The metadata records the master seed, because every attempt seed derives
	// from it.
	opts.Seed = &masterSeed
	metadata, err := genutil.EncodeMetadata(generatorName, AlgorithmVersion, masterSeed, opts)
	if err != nil {
		return hexgrid.Scene{}, 0, 0, err
	}
	canvas := opts.Canvas
	opts.Canvas = canvas.Design()

	// All routing directions use the same six 60-degree increments as the hexagonal
	// lattice, starting from the outward normal of side 0.
	baseAngle := geometry.OrientationBaseAngle(opts.Orientation)

	type result struct {
		scene              hexgrid.Scene
		accepted, attempts int
	}
	r, err := genutil.WithSeedAttempts(ctx, opts.GenerationAttempts, masterSeed, func(seed int64) (result, error) {
		scene, accepted, attempts, err := generateAttempt(ctx, opts, seed, baseAngle, metadata)
		return result{scene, accepted, attempts}, err
	})
	if err != nil {
		return r.scene, r.accepted, r.attempts, err
	}
	return opts.FrameOptions.Apply(ctx, canvas.Finish(ctx, r.scene), frameDesign(opts, facts(r.scene))), r.accepted, r.attempts, nil
}

// generateAttempt builds the scene of one complete layout from a single RNG
// seed. It stores metadata in the scene.
func generateAttempt(ctx context.Context, opts Options, seed int64, baseAngle float64, metadata string) (hexgrid.Scene, int, int, error) {
	rng := rand.New(rand.NewSource(seed))
	components, baseEdges, err := chooseComponents(ctx, opts, rng)
	if err != nil {
		return hexgrid.Scene{}, 0, 0, err
	}

	rt := newRouter(opts, components, baseEdges, baseAngle, rng)
	accepted, attempts, err := rt.route(ctx)
	if err != nil {
		return hexgrid.Scene{}, 0, 0, err
	}

	scene, err := completeSceneForRender(opts, components, accepted, seed)
	if err != nil {
		return hexgrid.Scene{}, 0, 0, err
	}
	scene.Metadata = metadata
	return scene, len(accepted), attempts, nil
}

// faceKey tracks which side of each component is already used by a connection.
type faceKey struct{ Component, Side int }

// router owns the mutable state needed to route connections without colliding with
// connections accepted earlier in the same generation run.
type router struct {
	options        Options
	components     []placedComponent
	preferredEdges [][2]int
	baseAngle      float64
	axialSteps     [hexDirectionCount]hexgrid.GridPosition
	rng            *rand.Rand

	acceptedTracks [][]geometry.Point
	occupiedFaces  map[faceKey]bool
	endpointPoints []geometry.Point
}

func newRouter(options Options, components []placedComponent, preferredEdges [][2]int, baseAngle float64, rng *rand.Rand) *router {
	return &router{
		options:        options,
		components:     components,
		preferredEdges: preferredEdges,
		baseAngle:      baseAngle,
		axialSteps:     axialStepsForOrientation(options.Orientation),
		rng:            rng,
		acceptedTracks: make([][]geometry.Point, 0),
		occupiedFaces:  make(map[faceKey]bool),
		endpointPoints: make([]geometry.Point, 0),
	}
}

// route generates candidate pairs and tries them in order. Attempts counts failed and
// successful pairs, stopping when the requested number of connections is accepted or candidates run out.
// It returns an error if ctx is done before it finishes.
func (rt *router) route(ctx context.Context) ([]acceptedConnection, int, error) {
	// Candidate generation uses the same RNG as placement and route search. Keep it
	// first so seeded output consumes random values in the same order as before.
	candidateEdges := rt.edgeCandidates()
	limit := rt.options.Connections
	accepted := make([]acceptedConnection, 0, limit)
	attempts := 0
	for _, edge := range candidateEdges {
		if len(accepted) >= limit {
			break
		}
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, 0, err
		}
		attempts++
		connection := rt.tryEdge(edge[0], edge[1])
		if connection == nil {
			continue
		}
		accepted = append(accepted, *connection)
		rt.accept(connection)
	}
	return accepted, attempts, nil
}

func (rt *router) accept(connection *acceptedConnection) {
	rt.acceptedTracks = append(rt.acceptedTracks, connection.Tracks...)
	rt.endpointPoints = append(rt.endpointPoints, connection.Endpoints...)
	rt.occupiedFaces[faceKey{Component: connection.Source, Side: connection.SourceSide}] = true
	rt.occupiedFaces[faceKey{Component: connection.Target, Side: connection.TargetSide}] = true
}

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func degreesToRadians(degrees float64) float64 { return degrees * math.Pi / 180.0 }

// isAxisAligned reports whether the cells lie on one of the six principal lattice axes.
func isAxisAligned(a, b hexgrid.GridPosition) bool {
	dq, dr := b.Q-a.Q, b.R-a.R
	return dq == 0 || dr == 0 || dq+dr == 0
}

func add(a, b geometry.Point) geometry.Point { return geometry.Point{X: a.X + b.X, Y: a.Y + b.Y} }

func sub(a, b geometry.Point) geometry.Point { return geometry.Point{X: a.X - b.X, Y: a.Y - b.Y} }

func mul(a geometry.Point, scalar float64) geometry.Point {
	return geometry.Point{X: a.X * scalar, Y: a.Y * scalar}
}

func dot(a, b geometry.Point) float64 { return a.X*b.X + a.Y*b.Y }

func distance(a, b geometry.Point) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// directionAngle maps a lattice direction index to its angle in drawing coordinates.
func directionAngle(baseAngle float64, index int) float64 {
	return baseAngle + degreesToRadians(degreesPerHexStep*float64(index))
}

// faceMidpoint offsets the center along a side's outward normal by the apothem,
// radius*sqrt(3)/2 for a regular hexagon.
func faceMidpoint(component placedComponent, side int, baseAngle float64) geometry.Point {
	apothem := component.Radius * sqrt3 / 2.0
	theta := directionAngle(baseAngle, side)
	return geometry.Point{X: component.X + apothem*math.Cos(theta), Y: component.Y + apothem*math.Sin(theta)}
}

// chooseComponents places the circuit's hexagonal components and returns preferred
// connections between them. Placement is split into anchor selection, cluster growth,
// and component/edge construction so each stage can be understood independently.
// It returns an error if ctx is done before every component is placed.
func chooseComponents(ctx context.Context, o Options, rng *rand.Rand) ([]placedComponent, [][2]int, error) {
	margin := o.ComponentRadius + o.TraceWidth + o.NodeRadius
	candidates := gridgeom.Cells(o.Width, o.Height, o.RoutingPitch, o.Orientation, margin, o.Outline())
	if len(candidates) < o.ComponentCount {
		return nil, nil, fmt.Errorf("only %d candidate positions fit within the canvas for %d requested components; increase the canvas dimensions, reduce the component count, or reduce the routing pitch", len(candidates), o.ComponentCount)
	}

	candidateMap := make(map[hexgrid.GridPosition]geometry.Point, len(candidates))
	coords := make([]hexgrid.GridPosition, 0, len(candidates))
	for _, cell := range candidates {
		coord := hexgrid.GridPosition{Q: cell.Q, R: cell.R}
		candidateMap[coord] = cell.Center
		coords = append(coords, coord)
	}
	// Keep candidate ordering deterministic for a fixed seed. Later stages use this
	// shuffled order when choosing among equally suitable positions.
	rng.Shuffle(len(coords), func(i, j int) { coords[i], coords[j] = coords[j], coords[i] })

	clusterCount := min(maximumClusterCount, max(1, int(math.Ceil(float64(o.ComponentCount)/float64(componentsPerClusterAnchor)))))
	anchors := chooseClusterAnchors(coords, candidateMap, clusterCount)
	selected, err := growClusters(ctx, coords, anchors, o.ComponentCount, rng)
	if err != nil {
		return nil, nil, err
	}
	components, preferredEdges := buildComponentsAndEdges(selected, candidateMap, o, clusterCount, rng)
	return components, preferredEdges, nil
}

// chooseClusterAnchors selects cluster centers using farthest-point sampling. Starting
// with the first shuffled candidate makes the result seeded while spreading later
// anchors as far apart as possible from the anchors already chosen.
func chooseClusterAnchors(coords []hexgrid.GridPosition, candidateMap map[hexgrid.GridPosition]geometry.Point, clusterCount int) []hexgrid.GridPosition {
	anchors := []hexgrid.GridPosition{coords[0]}
	for len(anchors) < clusterCount {
		best := hexgrid.GridPosition{}
		bestScore := -1.0
		for _, candidate := range coords {
			isAnchor := false
			for _, anchor := range anchors {
				if candidate == anchor {
					isAnchor = true
					break
				}
			}
			if isAnchor {
				continue
			}
			minDistance := math.Inf(1)
			for _, anchor := range anchors {
				d := distance(candidateMap[candidate], candidateMap[anchor])
				if d < minDistance {
					minDistance = d
				}
			}
			// Several candidates can be equally far from the anchors. Keep the first one
			// in shuffled order, so that rounding noise does not decide between them.
			if minDistance > bestScore+epsilon {
				bestScore, best = minDistance, candidate
			}
		}
		anchors = append(anchors, best)
	}
	return anchors
}

// growClusters places non-anchor components near members of the least-populated
// clusters. It records each component's parent coordinate so construction can turn
// those relationships into preferred routing edges later.
func growClusters(ctx context.Context, coords, anchors []hexgrid.GridPosition, componentCount int, rng *rand.Rand) ([]selectedComponent, error) {
	clusterCount := len(anchors)
	selected := make([]selectedComponent, 0, componentCount)
	for clusterID, coord := range anchors {
		selected = append(selected, selectedComponent{coord: coord, cluster: clusterID})
	}
	clusterSizes := make([]int, clusterCount)
	for i := range clusterSizes {
		clusterSizes[i] = 1
	}

	for len(selected) < componentCount {
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, err
		}
		selectedCoords := make([]hexgrid.GridPosition, len(selected))
		for i, item := range selected {
			selectedCoords[i] = item.coord
		}

		// Only consider unused cells at least minimumComponentSeparation lattice
		// moves away from every component already placed.
		eligible := make([]hexgrid.GridPosition, 0)
		for _, candidate := range coords {
			used := false
			for _, current := range selectedCoords {
				if current == candidate {
					used = true
					break
				}
			}
			if used {
				continue
			}
			farEnough := true
			for _, current := range selectedCoords {
				if candidate.DistanceTo(current) < minimumComponentSeparation {
					farEnough = false
					break
				}
			}
			if farEnough {
				eligible = append(eligible, candidate)
			}
		}
		if len(eligible) == 0 {
			return nil, &genutil.RetryableError{Err: fmt.Errorf("could not place %d components within the canvas while maintaining the minimum separation; increase the canvas dimensions or reduce the component count", componentCount)}
		}

		clusterOrder := make([]int, clusterCount)
		for i := range clusterOrder {
			clusterOrder[i] = i
		}
		sort.SliceStable(clusterOrder, func(i, j int) bool { return clusterSizes[clusterOrder[i]] < clusterSizes[clusterOrder[j]] })

		var chosen selectedComponent
		found := false
		for _, clusterID := range clusterOrder {
			clusterNodes := make([]hexgrid.GridPosition, 0)
			for _, item := range selected {
				if item.cluster == clusterID {
					clusterNodes = append(clusterNodes, item.coord)
				}
			}
			type localCandidate struct {
				coord, parent hexgrid.GridPosition
				d             int
			}
			local := make([]localCandidate, 0)
			for _, candidate := range eligible {
				var bestParent hexgrid.GridPosition
				bestD := math.MaxInt
				for _, node := range clusterNodes {
					d := candidate.DistanceTo(node)
					if d >= minimumLocalParentDistance && d <= maximumLocalParentDistance && !isAxisAligned(candidate, node) && d < bestD {
						bestD, bestParent = d, node
					}
				}
				if bestD != math.MaxInt {
					local = append(local, localCandidate{coord: candidate, parent: bestParent, d: bestD})
				}
			}
			if len(local) > 0 {
				pick := local[rng.Intn(len(local))]
				chosen = selectedComponent{coord: pick.coord, cluster: clusterID, parent: pick.parent, hasParent: true}
				found = true
				break
			}
		}
		if !found {
			coord := eligible[rng.Intn(len(eligible))]
			parentItem := selected[0]
			bestD := coord.DistanceTo(parentItem.coord)
			for _, item := range selected[1:] {
				d := coord.DistanceTo(item.coord)
				if d < bestD {
					parentItem, bestD = item, d
				}
			}
			chosen = selectedComponent{coord: coord, cluster: parentItem.cluster, parent: parentItem.coord, hasParent: true}
		}

		selected = append(selected, chosen)
		clusterSizes[chosen.cluster]++
	}
	return selected, nil
}

// buildComponentsAndEdges assigns component sizes and roles, then converts the parent
// links recorded during cluster growth into preferred edges. Finally it adds a short
// chain of inter-cluster edges to help the generated network read as one composition.
func buildComponentsAndEdges(
	selected []selectedComponent,
	candidateMap map[hexgrid.GridPosition]geometry.Point,
	o Options,
	clusterCount int,
	rng *rand.Rand,
) ([]placedComponent, [][2]int) {
	radiusWeights := [...]float64{
		smallComponentRadiusWeight,
		mediumSmallComponentRadiusWeight,
		mediumComponentRadiusWeight,
		mediumLargeComponentRadiusWeight,
		fullComponentRadiusWeight,
	}
	radiusScales := [...]float64{
		smallComponentRadiusScale,
		mediumSmallComponentRadiusScale,
		mediumComponentRadiusScale,
		mediumLargeComponentRadiusScale,
		fullComponentRadiusScale,
	}
	components := make([]placedComponent, 0, len(selected))
	preferredEdges := make([][2]int, 0, len(selected))
	for index, item := range selected {
		// Cluster anchors become larger hubs. Other components use a weighted size
		// distribution, so the image has a mix of small details and medium-sized nodes.
		var radius float64
		var radiusScale float64
		var hub bool
		if index < clusterCount {
			radiusScale = hubRadiusMinimumScale + hubRadiusScaleRange*rng.Float64()
			radius = o.ComponentRadius * radiusScale
			hub = true
		} else {
			// Radius scales are fractions of the configured maximum. The 0.55 and 0.70
			// scales are most common, while full-size components are deliberately rare.
			radiusScale = radiusScales[weightedChoice(rng, radiusWeights[:])]
			radius = o.ComponentRadius * radiusScale
			hub = radiusScale >= hubRadiusThreshold
		}
		p := candidateMap[item.coord]
		components = append(
			components,
			placedComponent{
				hexComponent: hexComponent{
					Index:  index,
					X:      p.X,
					Y:      p.Y,
					Radius: radius,
				},
				Q:           item.coord.Q,
				R:           item.coord.R,
				Cluster:     item.cluster,
				Hub:         hub,
				RadiusScale: radiusScale,
			},
		)
		if item.hasParent {
			parentIndex := -1
			for previous := 0; previous < index; previous++ {
				if selected[previous].coord == item.parent {
					parentIndex = previous
					break
				}
			}
			if parentIndex >= 0 {
				preferredEdges = append(preferredEdges, [2]int{index, parentIndex})
			}
		}
	}

	for clusterID := 0; clusterID < clusterCount-1; clusterID++ {
		bestA, bestB, bestDistance := -1, -1, math.MaxInt
		for _, a := range components {
			if a.Cluster != clusterID {
				continue
			}
			for _, b := range components {
				if b.Cluster != clusterID+1 {
					continue
				}
				d := a.Coord().DistanceTo(b.Coord())
				if d >= minimumInterclusterDistance && d <= maximumInterclusterDistance && !isAxisAligned(a.Coord(), b.Coord()) && d < bestDistance {
					bestA, bestB, bestDistance = a.Index, b.Index, d
				}
			}
		}
		if bestA >= 0 {
			preferredEdges = append(preferredEdges, [2]int{bestA, bestB})
		}
	}
	return components, preferredEdges
}

// weightedChoice returns an index selected with probability proportional to its
// weight. The weights must be non-empty, non-negative, and have a positive sum.
func weightedChoice(rng *rand.Rand, weights []float64) int {
	total := 0.0
	for _, weight := range weights {
		total += weight
	}
	pick := rng.Float64() * total
	for i, weight := range weights {
		pick -= weight
		if pick < 0 {
			return i
		}
	}
	return len(weights) - 1
}

// pointSegmentDistance returns the shortest distance from point p to the finite segment
// from a to b, clamping the projection so it cannot land beyond either endpoint.
func pointSegmentDistance(p, a, b geometry.Point) float64 {
	ab := sub(b, a)
	denominator := dot(ab, ab)
	if denominator < vectorEpsilon {
		return distance(p, a)
	}
	t := math.Max(0, math.Min(1, dot(sub(p, a), ab)/denominator))
	return distance(p, add(a, mul(ab, t)))
}

// segmentSegmentDistance returns zero for intersecting segments; otherwise it returns
// the minimum distance between an endpoint of either segment and the other segment.
func segmentSegmentDistance(a, b, c, d geometry.Point) float64 {
	if geometry.SegmentsIntersect(a, b, c, d) {
		return 0
	}
	return math.Min(math.Min(pointSegmentDistance(a, c, d), pointSegmentDistance(b, c, d)), math.Min(pointSegmentDistance(c, a, b), pointSegmentDistance(d, a, b)))
}

// routeHitsComponent rejects a track that enters a component polygon or comes within
// clearance of any of its edges.
func routeHitsComponent(track []geometry.Point, component placedComponent, orientation string, clearance float64) bool {
	polygon := geometry.HexVertices(component.X, component.Y, component.Radius, orientation)
	for _, pair := range segmentPairs(track) {
		a, b := pair[0], pair[1]
		if geometry.PointInPolygon(a, polygon) || geometry.PointInPolygon(b, polygon) {
			return true
		}
		for i := 0; i < len(polygon); i++ {
			c, d := polygon[i], polygon[(i+1)%len(polygon)]
			if segmentSegmentDistance(a, b, c, d) < clearance {
				return true
			}
		}
	}
	return false
}

func segmentPairs(points []geometry.Point) [][2]geometry.Point {
	pairs := make([][2]geometry.Point, 0, max(0, len(points)-1))
	for i := 0; i+1 < len(points); i++ {
		pairs = append(pairs, [2]geometry.Point{points[i], points[i+1]})
	}
	return pairs
}

// tracksCollide rejects intersections and close passes. New tracks use the full
// clearance against accepted tracks; tracks within one bundle use a reduced threshold
// because they are deliberately parallel and closely spaced.
func tracksCollide(candidateTracks, existingTracks [][]geometry.Point, clearance float64) bool {
	// First compare every new route against all routes accepted on earlier iterations.
	for _, candidate := range candidateTracks {
		for _, existing := range existingTracks {
			for _, a := range segmentPairs(candidate) {
				for _, b := range segmentPairs(existing) {
					if segmentSegmentDistance(a[0], a[1], b[0], b[1]) < clearance {
						return true
					}
				}
			}
		}
	}
	// Then check the new bundle internally, allowing a slightly smaller threshold so
	// a valid closely packed parallel bundle is not rejected unnecessarily.
	for i, first := range candidateTracks {
		for _, second := range candidateTracks[i+1:] {
			for _, a := range segmentPairs(first) {
				for _, b := range segmentPairs(second) {
					if segmentSegmentDistance(a[0], a[1], b[0], b[1]) < clearance*parallelTrackCollisionFactor {
						return true
					}
				}
			}
		}
	}
	return false
}

// trackInsideOutline reports whether every vertex of track lies at least margin
// inside every edge of the outline. The outline is convex, so the whole track
// then lies inside the outline.
func trackInsideOutline(o Options, track []geometry.Point, margin float64) bool {
	outline := o.Outline()
	for _, point := range track {
		if !outline.Contains(point, o.Width, o.Height, margin) {
			return false
		}
	}
	return true
}

// buildConnection turns a lattice route into a visible bundle of parallel SVG tracks.
// It returns nil if the route is invalid, if the tracks or their terminal pads do
// not fit, or if the bundle collides with the artwork that is already placed.
func (rt *router) buildConnection(src, dst placedComponent, path []hexgrid.GridPosition, side int) *acceptedConnection {
	if rt.occupiedFaces[faceKey{Component: src.Index, Side: side}] {
		return nil
	}
	targetSide, ok := rt.validateRoute(path, dst.Coord(), side)
	if !ok || rt.occupiedFaces[faceKey{Component: dst.Index, Side: targetSide}] {
		return nil
	}

	trackCount := chooseTrackCount(rt.rng, rt.feasibleTrackCounts(src, dst), rt.options.TrackCountWeights)
	tracks := rt.buildTracks(src, path, side, trackCount)
	if !rt.tracksInsideCanvas(tracks) {
		return nil
	}
	endpoints, ok := rt.trackEndpoints(dst, tracks)
	if !ok || rt.connectionCollides(src, dst, tracks) {
		return nil
	}
	return &acceptedConnection{
		Source: src.Index, Target: dst.Index,
		SourceSide: side, TargetSide: targetSide,
		Path: append([]hexgrid.GridPosition(nil), path...), Lines: trackCount,
		Tracks: tracks, Endpoints: endpoints,
	}
}

// validateRoute reports whether path is a legal route to destination that leaves
// its source through side. A legal route contains at least minLatticeMoves moves,
// visits each cell only once, turns at least once, and turns by at most 60 degrees
// at a time. For a legal route, validateRoute also returns the side of the
// destination component through which the route enters.
func (rt *router) validateRoute(path []hexgrid.GridPosition, destination hexgrid.GridPosition, side int) (targetSide int, ok bool) {
	if len(path) < minLatticeMoves+1 || path[len(path)-1] != destination {
		return 0, false
	}
	// A route that returns to a cell would cross itself. tracksCollide only compares
	// the tracks of a bundle with each other, so it does not catch a single track.
	visited := make(map[hexgrid.GridPosition]bool, len(path))
	for _, coord := range path {
		if visited[coord] {
			return 0, false
		}
		visited[coord] = true
	}
	directions := make([]int, 0, len(path)-1)
	for i := 0; i+1 < len(path); i++ {
		direction := slices.Index(rt.axialSteps[:], path[i+1].Sub(path[i]))
		if direction < 0 {
			return 0, false
		}
		directions = append(directions, direction)
	}
	if directions[0] != side {
		return 0, false
	}
	hasBend := false
	for i := 0; i+1 < len(directions); i++ {
		// A change of one direction index is a 60-degree turn, which gives a
		// 120-degree interior angle at the corner.
		turn := (directions[i+1] - directions[i] + hexDirectionCount) % hexDirectionCount
		if turn != 0 && turn != 1 && turn != hexDirectionCount-1 {
			return 0, false
		}
		hasBend = hasBend || turn != 0
	}
	if !hasBend {
		return 0, false
	}
	return (directions[len(directions)-1] + hexDirectionCount/2) % hexDirectionCount, true
}

// feasibleTrackCounts returns, in ascending order, the bundle sizes whose outer
// tracks and terminal pads fit inside both endpoint hexagons. If no size fits, it
// returns a size of one, and the later checks decide whether that track fits.
func (rt *router) feasibleTrackCounts(src, dst placedComponent) []int {
	o := rt.options
	counts := make([]int, 0)
	for count := 1; count <= o.MaxParallel; count++ {
		maxOffset := float64(count-1) * o.ParallelSpacing / 2.0
		sourceRoom := maxOffset+o.TraceWidth/2.0 <= src.Radius/2.0
		targetRoom := maxOffset+o.NodeRadius+o.TraceWidth/2.0 <= dst.Radius*sqrt3/2.0
		if sourceRoom && targetRoom {
			counts = append(counts, count)
		}
	}
	if len(counts) == 0 {
		return []int{1}
	}
	return counts
}

// buildTracks returns the polylines of a bundle with count tracks. The shared
// centerline starts at the midpoint of the source side and then follows the cell
// centers of path. Each track is an offset of that centerline.
func (rt *router) buildTracks(src placedComponent, path []hexgrid.GridPosition, side, count int) [][]geometry.Point {
	o := rt.options
	centerline := []geometry.Point{faceMidpoint(src, side, rt.baseAngle)}
	for _, coord := range path[1:] {
		centerline = append(centerline, gridgeom.PositionToPoint(coord.Q, coord.R, o.Width, o.Height, o.RoutingPitch, o.Orientation))
	}
	tracks := make([][]geometry.Point, count)
	for i := range tracks {
		offset := (float64(i) - float64(count-1)/2.0) * o.ParallelSpacing
		tracks[i] = geometry.OffsetPolyline(centerline, offset)
	}
	return tracks
}

// tracksInsideCanvas reports whether every track stays far enough from the edge
// of the outline for its whole stroke to be visible.
func (rt *router) tracksInsideCanvas(tracks [][]geometry.Point) bool {
	o := rt.options
	margin := o.TraceWidth/2.0 + routeCanvasSafetyMargin
	for _, track := range tracks {
		if !trackInsideOutline(o, track, margin) {
			return false
		}
	}
	return true
}

// trackEndpoints returns the last point of each track, where its terminal pad is
// drawn. It reports false if any pad, including its stroke, does not fit inside
// the destination hexagon.
func (rt *router) trackEndpoints(dst placedComponent, tracks [][]geometry.Point) ([]geometry.Point, bool) {
	o := rt.options
	endpoints := make([]geometry.Point, 0, len(tracks))
	for _, track := range tracks {
		endpoint := track[len(track)-1]
		if !geometry.PointInsideHexWithMargin(
			endpoint,
			geometry.Point{X: dst.X, Y: dst.Y},
			dst.Radius,
			rt.baseAngle,
			o.NodeRadius+o.TraceWidth/2.0,
		) {
			return nil, false
		}
		endpoints = append(endpoints, endpoint)
	}
	return endpoints, true
}

// connectionCollides reports whether a new bundle from src to dst runs too close
// to another component, an existing terminal pad, an accepted track, or itself.
// The bundle may touch src and dst.
func (rt *router) connectionCollides(src, dst placedComponent, tracks [][]geometry.Point) bool {
	o := rt.options
	for _, track := range tracks {
		for _, component := range rt.components {
			if component.Index == src.Index || component.Index == dst.Index {
				continue
			}
			if routeHitsComponent(track, component, o.Orientation, o.TraceClearance+o.TraceWidth/2.0) {
				return true
			}
		}
		for _, endpoint := range rt.endpointPoints {
			for _, segment := range segmentPairs(track) {
				if pointSegmentDistance(endpoint, segment[0], segment[1]) < o.NodeRadius+o.TraceClearance {
					return true
				}
			}
		}
	}
	return tracksCollide(tracks, rt.acceptedTracks, o.TraceClearance+o.TraceWidth)
}

// chooseTrackCount picks one of the feasible bundle sizes. weights[n-1] is the
// weight of a bundle with n tracks. If every feasible size has a weight of zero,
// chooseTrackCount returns the smallest feasible size. feasibleCounts must be
// non-empty and in ascending order.
func chooseTrackCount(rng *rand.Rand, feasibleCounts []int, weights []float64) int {
	feasibleWeights := make([]float64, len(feasibleCounts))
	total := 0.0
	for i, count := range feasibleCounts {
		feasibleWeights[i] = weights[count-1]
		total += feasibleWeights[i]
	}
	if total == 0 {
		return feasibleCounts[0]
	}
	return feasibleCounts[weightedChoice(rng, feasibleWeights)]
}

// tryEdge tries both source/target directions and starting sides in proximity order.
// It returns the first route that passes path validation and all collision checks.
func (rt *router) tryEdge(aIndex, bIndex int) *acceptedConnection {
	directions := [][2]int{{aIndex, bIndex}, {bIndex, aIndex}}
	rt.rng.Shuffle(len(directions), func(i, j int) { directions[i], directions[j] = directions[j], directions[i] })
	for _, pair := range directions {
		src, dst := rt.components[pair[0]], rt.components[pair[1]]
		targetAngle := math.Atan2(dst.Y-src.Y, dst.X-src.X)
		// A target can lie exactly halfway between two sides. Round such an angle down,
		// so that the last bit of the floating-point result does not decide the side.
		// The other tied side is then the second entry in sides.
		approxSide := int(math.Ceil((targetAngle-rt.baseAngle)/radiansPerHexStep-0.5-epsilon)) % hexDirectionCount
		if approxSide < 0 {
			approxSide += hexDirectionCount
		}
		sides := []int{
			approxSide,
			(approxSide + 1) % hexDirectionCount,
			(approxSide + hexDirectionCount - 1) % hexDirectionCount,
			(approxSide + 2) % hexDirectionCount,
			(approxSide + hexDirectionCount - 2) % hexDirectionCount,
			(approxSide + hexDirectionCount/2) % hexDirectionCount,
		}
		for attempt := 0; attempt < rt.options.RouteAttempts; attempt++ {
			side := sides[attempt%len(sides)]
			if rt.occupiedFaces[faceKey{Component: src.Index, Side: side}] {
				continue
			}
			path := rt.findRouteForSide(src, dst, side)
			if path == nil {
				continue
			}
			connection := rt.buildConnection(src, dst, path, side)
			if connection != nil {
				return connection
			}
		}
	}
	return nil
}

// nextRouteCost returns the cost of a path after one more move. The move costs
// routeStepCost, plus routeTurnPenalty if it changes direction, plus random jitter.
// Each call consumes one value from the router's RNG.
func (rt *router) nextRouteCost(currentCost float64, turned bool) float64 {
	cost := currentCost + routeStepCost
	if turned {
		cost += routeTurnPenalty
	}
	return cost + rt.rng.Float64()*routeCostJitter
}

// findRouteForSide searches for a route whose first step leaves src through
// firstDirection. It scores each move with nextRouteCost, and it randomizes both
// the exploration order and the queue tie-breaking. Other components and points
// too near the edge of the outline are blocked, and a valid route must turn at least once
// and contain minLatticeMoves moves. It returns nil on failure.
func (rt *router) findRouteForSide(src, dst placedComponent, firstDirection int) []hexgrid.GridPosition {
	components := rt.components
	width, height := rt.options.Width, rt.options.Height
	pitch := rt.options.RoutingPitch
	maxSteps, rng := rt.options.MaxRouteSteps, rt.rng

	// Components other than this route's endpoints are impassable lattice cells.
	blocked := make(map[hexgrid.GridPosition]bool)
	for _, component := range components {
		if component.Index != src.Index && component.Index != dst.Index {
			blocked[component.Coord()] = true
		}
	}
	step := rt.axialSteps[firstDirection]
	firstCoord := hexgrid.GridPosition{Q: src.Q + step.Q, R: src.R + step.R}
	outline := rt.options.Outline()
	withinCanvas := func(coord hexgrid.GridPosition) bool {
		p := gridgeom.PositionToPoint(coord.Q, coord.R, width, height, pitch, rt.options.Orientation)
		return outline.Contains(p, width, height, routeCanvasInset)
	}
	if blocked[firstCoord] || !withinCanvas(firstCoord) {
		return nil
	}
	// The first move is fixed by the source side. Search begins in the adjacent cell;
	// Turned tracks whether the route has made the required at-least-one bend so far.
	start := routeState{Q: firstCoord.Q, R: firstCoord.R, LastDir: firstDirection, Turned: false}
	bestCost := map[routeState]float64{start: routeStepCost}
	latticeMoves := map[routeState]int{start: 1}
	cameFrom := make(map[routeState]routeState)
	queue := &routeQueue{}
	heap.Init(queue)
	serial := 0
	heap.Push(queue, routeItem{state: start, priority: routeStepCost + float64(firstCoord.DistanceTo(dst.Coord())), tie: rng.Float64() * routeQueueTieBreakRange, serial: serial})
	var found routeState
	foundOK := false
	for queue.Len() > 0 {
		item := heap.Pop(queue).(routeItem)
		state := item.state
		currentCost := bestCost[state]
		coord := hexgrid.GridPosition{Q: state.Q, R: state.R}
		if coord == dst.Coord() {
			if state.Turned && latticeMoves[state] >= minLatticeMoves {
				found, foundOK = state, true
				break
			}
			continue
		}
		if latticeMoves[state] >= maxSteps {
			continue
		}
		// Only straight-ahead or +/-60-degree turns are allowed. A 60-degree change in
		// heading gives the desired 120-degree interior angle at a polyline corner.
		choices := []int{
			(state.LastDir + hexDirectionCount - 1) % hexDirectionCount,
			state.LastDir,
			(state.LastDir + 1) % hexDirectionCount,
		}
		rng.Shuffle(len(choices), func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })
		for _, nextDirection := range choices {
			delta := rt.axialSteps[nextDirection]
			next := hexgrid.GridPosition{Q: coord.Q + delta.Q, R: coord.R + delta.R}
			if next != dst.Coord() && blocked[next] {
				continue
			}
			if next == src.Coord() || !withinCanvas(next) {
				continue
			}
			turned := nextDirection != state.LastDir
			nextTurned := state.Turned || turned
			nextState := routeState{Q: next.Q, R: next.R, LastDir: nextDirection, Turned: nextTurned}
			tentative := rt.nextRouteCost(currentCost, turned)
			old, exists := bestCost[nextState]
			if exists && tentative >= old {
				continue
			}
			bestCost[nextState] = tentative
			latticeMoves[nextState] = latticeMoves[state] + 1
			cameFrom[nextState] = state
			serial++
			heap.Push(queue, routeItem{state: nextState, priority: tentative + float64(next.DistanceTo(dst.Coord())), tie: rng.Float64() * routeQueueTieBreakRange, serial: serial})
		}
	}
	if !foundOK {
		return nil
	}

	// Follow parent links backward from the goal, then reverse to return source-to-goal order.
	tail := make([]hexgrid.GridPosition, 0)
	state := found
	for {
		tail = append(tail, hexgrid.GridPosition{Q: state.Q, R: state.R})
		parent, ok := cameFrom[state]
		if !ok {
			break
		}
		state = parent
	}
	for i, j := 0, len(tail)-1; i < j; i, j = i+1, j-1 {
		tail[i], tail[j] = tail[j], tail[i]
	}
	return append([]hexgrid.GridPosition{src.Coord()}, tail...)
}

// edgeCandidates builds the order in which component pairs should be connected. It
// lists the placement algorithm's parent/cluster links first, followed by the
// eligible fallback pairs, and it shuffles each of the two groups.
func (rt *router) edgeCandidates() [][2]int {
	components := rt.components
	rng := rt.rng

	seen := make(map[[2]int]bool)
	preferred := make([][2]int, 0, len(rt.preferredEdges))
	for _, edge := range rt.preferredEdges {
		key := orderedPair(edge[0], edge[1])
		if !seen[key] {
			seen[key] = true
			preferred = append(preferred, key)
		}
	}

	// Fallback links join nearby cells that do not lie on a shared axis.
	fallbacks := make([][2]int, 0)
	for a := 0; a < len(components); a++ {
		for b := a + 1; b < len(components); b++ {
			key := [2]int{a, b}
			if seen[key] {
				continue
			}
			d := components[a].Coord().DistanceTo(components[b].Coord())
			if d < minimumFallbackEdgeDistance || d > maximumFallbackEdgeDistance || isAxisAligned(components[a].Coord(), components[b].Coord()) {
				continue
			}
			fallbacks = append(fallbacks, key)
		}
	}

	rng.Shuffle(len(preferred), func(i, j int) { preferred[i], preferred[j] = preferred[j], preferred[i] })
	rng.Shuffle(len(fallbacks), func(i, j int) { fallbacks[i], fallbacks[j] = fallbacks[j], fallbacks[i] })
	return append(preferred, fallbacks...)
}

func orderedPair(a, b int) [2]int {
	if a > b {
		a, b = b, a
	}
	return [2]int{a, b}
}

// completeSceneForRender returns the scene of one layout, which GenerateScene
// returns after it adds the metadata. It converts the generated layout with
// gridSceneForRender, and then it adds the label requests, the label options,
// and the component details to the scene's only layer.
func completeSceneForRender(
	o Options,
	components []placedComponent,
	connections []acceptedConnection,
	seed int64,
) (hexgrid.Scene, error) {
	scene, err := gridSceneForRender(o, components, connections)
	if err != nil {
		return hexgrid.Scene{}, fmt.Errorf("convert circuit layout to hexgrid: %w", err)
	}

	wordList := defaultLabels
	if len(o.LabelWordList) > 0 {
		wordList = o.LabelWordList
	}
	base := &scene.Layers[0]
	if o.ShowLabels && o.LabelProbability > 0 {
		base.Labels = componentLabelRequests(o, base.Components, seed, wordList)
	}
	scene.Options.LabelFontFamily = o.LabelFont
	scene.Options.LabelColor = componentLabelFontColor(o)
	scene.Options.LabelFontSize = o.LabelFontSize
	assignComponentDetails(o, components, base, seed)
	return scene, nil
}

// assignComponentDetails makes randomized visual decisions in the generator. The
// grid renderer receives an explicit ComponentStyle; it does not make random choices.
// A separate RNG stream keeps detail selection from perturbing placement/routing.
// The XOR with a constant keeps that stream from repeating the values that the
// placement RNG draws from the same seed.
func assignComponentDetails(o Options, components []placedComponent, layer *hexgrid.Layer, seed int64) {
	componentByIndex := make(map[int]placedComponent, len(components))
	for _, component := range components {
		componentByIndex[component.Index] = component
	}

	detailRNG := rand.New(rand.NewSource(seed ^ int64(0x44455441494c)))
	for i := range layer.Components {
		visualComponent := &layer.Components[i]
		component, ok := componentByIndex[i]
		if !ok {
			continue
		}

		radiusScale := visualComponent.RadiusScale
		if radiusScale == 0 {
			radiusScale = 1
		}
		radius := o.ComponentRadius * radiusScale
		detailChance := o.DetailProb * componentDetailScale
		if component.Hub {
			detailChance = math.Min(1.0, o.DetailProb*hubDetailScale)
		}
		wantsDetails := radius >= o.ComponentRadius*minimumDetailRadius && detailRNG.Float64() < detailChance
		if wantsDetails {
			// The former nested-detail motif contains an outer, middle, and inner
			// hexagon, so it maps directly to the new triple component style.
			visualComponent.Style = hexgrid.ComponentStyleTriple
		}
	}
}

// gridSceneForRender converts generation policy structures into the high-level
// hexgrid API. Components retain their axial positions and relative radii; each
// accepted route retains its axial path and selected parallel-line count. The
// scene has one layer, which is named "base".
func gridSceneForRender(
	o Options,
	components []placedComponent,
	connections []acceptedConnection,
) (hexgrid.Scene, error) {
	gridOptions := hexgrid.DefaultOptions()
	gridOptions.Width = o.Width
	gridOptions.Height = o.Height
	gridOptions.Orientation = o.Orientation
	gridOptions.Color = o.Color
	gridOptions.GridColor = o.GridColor
	gridOptions.Background = o.Background
	gridOptions.Outline = o.Outline()
	gridOptions.Grid.Pitch = o.RoutingPitch
	gridOptions.Grid.Radius = o.GridRadius
	gridOptions.Grid.StrokeWidth = o.GridWidth
	gridOptions.Grid.OmitPartial = o.OmitPartialGridHexagons
	gridOptions.Tiles = o.Tiles(o.RoutingPitch, o.Seed)
	gridOptions.ComponentRadius = o.ComponentRadius
	gridOptions.ComponentStrokeWidth = o.StrokeWidth
	gridOptions.TraceStrokeWidth = o.TraceWidth
	gridOptions.TraceSpacing = o.ParallelSpacing
	gridOptions.NodeRadius = o.NodeRadius
	gridOptions.TerminalStyle = o.TerminalStyle

	base := hexgrid.Layer{Name: "base", Color: o.Color}
	base.Components = make([]hexgrid.GridComponent, 0, len(components))
	for _, component := range components {
		base.Components = append(base.Components, hexgrid.GridComponent{
			Position:    component.Coord(),
			Style:       hexgrid.ComponentStyleSingle,
			RadiusScale: component.RadiusScale,
		})
	}

	base.Traces = make([]hexgrid.GridTrace, 0, len(connections))
	for i, connection := range connections {
		if len(connection.Path) < 2 {
			return hexgrid.Scene{}, fmt.Errorf("connection %d must contain a source and destination grid position", i)
		}
		if connection.Lines < 1 {
			return hexgrid.Scene{}, fmt.Errorf("connection %d must contain at least one parallel line", i)
		}
		trace := hexgrid.GridTrace{
			Start: connection.Path[0],
			Lines: connection.Lines,
			Path:  make([]hexgrid.GridPosition, 0, len(connection.Path)-1),
		}
		trace.Path = append(trace.Path, connection.Path[1:]...)
		base.Traces = append(base.Traces, trace)
	}
	scene := hexgrid.Scene{Options: gridOptions, Layers: []hexgrid.Layer{base}}
	if o.ShowsRegions() {
		scene.Regions = regions(o, components)
	}
	return scene, nil
}
