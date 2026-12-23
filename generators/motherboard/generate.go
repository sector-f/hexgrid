package motherboard

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const (
	sqrt3 = 1.7320508075688772935
	// coreScale is the radius of an accent core, as a multiple of the radius
	// of the component or contact that holds it.
	coreScale = 0.36
	// generationAttempts is the number of seeds that GenerateScene tries.
	generationAttempts = 6
	// feedChoices is the number of components nearest to a contact among
	// which a feed chooses its target, so that the feeds vary in length.
	feedChoices = 3
	// connectionReach and interClusterReach are the largest lattice
	// distances between the ends of an extra signal trace and of an
	// inter-cluster trace.
	connectionReach   = 6
	interClusterReach = 8
)

// Generate builds and renders a motherboard image, and it returns the SVG.
func Generate(options Options) (string, error) {
	return GenerateContext(context.Background(), options)
}

// GenerateContext is like Generate, but it stops if ctx is done, in which case it
// returns an error that wraps ctx.Err().
func GenerateContext(ctx context.Context, options Options) (string, error) {
	scene, err := GenerateScene(ctx, options)
	if err != nil {
		return "", err
	}
	svg, err := hexgrid.Render(scene)
	if err != nil {
		return "", fmt.Errorf("render motherboard: %w", err)
	}
	return svg, nil
}

// GenerateScene builds the scene that GenerateContext renders, without
// rendering it. The scene's Metadata holds the options and the seed, as the
// metadata of the SVG does. Like GenerateContext, GenerateScene stops if ctx is
// done, in which case it returns an error that wraps ctx.Err().
func GenerateScene(ctx context.Context, options Options) (hexgrid.Scene, error) {
	o, err := normalizeOptions(options)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	seed := time.Now().UnixNano()
	if o.Seed != nil {
		seed = *o.Seed
	}
	o.Seed = &seed
	metadata, err := genutil.EncodeMetadata(generatorName, AlgorithmVersion, seed, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	canvas := o.Canvas
	o.Canvas = canvas.Design()
	// If a seed leaves a cluster with too few components or power feeds, the
	// generator tries again with seeds that genutil.AttemptSeed derives from
	// seed.
	b, err := genutil.WithSeedAttempts(ctx, generationAttempts, seed, func(attemptSeed int64) (*board, error) {
		return build(ctx, o, rand.New(rand.NewSource(attemptSeed)))
	})
	if err != nil {
		return hexgrid.Scene{}, err
	}
	genopts.NotifyFewerContacts(ctx, "top", len(b.top), o.TopPowerSourceCount)
	genopts.NotifyFewerContacts(ctx, "bottom", len(b.bottom), o.BottomPowerSourceCount)
	scene := b.scene()
	scene.Metadata = metadata
	return o.FrameOptions.Apply(ctx, canvas.Finish(ctx, scene), frameDesign(o, b.facts())), nil
}

// build lays out one board.
func build(ctx context.Context, o Options, rng *rand.Rand) (*board, error) {
	b, err := newBoard(o, rng)
	if err != nil {
		return nil, err
	}
	if err := b.planClusters(); err != nil {
		return nil, err
	}
	if err := b.layOut(ctx); err != nil {
		return nil, err
	}
	// The power feeds come after the signal traces that connect each
	// cluster, because a feed that ran first could cut a narrow region in
	// two.
	if err := b.connectClusters(ctx); err != nil {
		return nil, err
	}
	b.keepLargestGroups()
	if err := b.checkClusterSizes(); err != nil {
		return nil, err
	}
	if err := b.routePower(ctx); err != nil {
		return nil, err
	}
	if err := b.addConnections(ctx); err != nil {
		return nil, err
	}
	// The inter-cluster traces and the filler come last, so that turning them
	// on adds them without changing the rest of the board.
	if err := b.addInterClusterTraces(ctx); err != nil {
		return nil, err
	}
	if err := b.addFiller(ctx); err != nil {
		return nil, err
	}
	return b, nil
}

// routePower gives each cluster a random number of feeds from the contacts
// beside its region. Each feed runs inside the region to a component near
// its contact.
func (b *board) routePower(ctx context.Context) error {
	o := b.o
	for i, c := range b.clusters {
		if len(c.components) == 0 || len(c.contacts) == 0 {
			continue
		}
		most := min(o.MaxPowerSourcesPerCluster, len(c.contacts))
		count := o.MinPowerSourcesPerCluster + b.rng.Intn(most-o.MinPowerSourcesPerCluster+1)
		routed := 0
		for _, k := range b.rng.Perm(len(c.contacts)) {
			if routed == count {
				break
			}
			if err := genutil.CheckContext(ctx); err != nil {
				return err
			}
			contact := c.contacts[k]
			path := b.routeFeed(contact, i)
			if path == nil {
				continue
			}
			b.claim(path)
			target := path[len(path)-1]
			b.power = append(b.power, b.trace(path, min(b.coreLines(contact), b.coreLines(target))))
			b.powered[contact] = true
			b.powered[target] = true
			routed++
		}
		if routed < o.MinPowerSourcesPerCluster {
			return &genutil.RetryableError{Err: fmt.Errorf("cluster %d received only %d of its %d power feeds; add contacts, reduce the minimum power sources per cluster, or reduce the component counts", i+1, routed, o.MinPowerSourcesPerCluster)}
		}
	}
	return nil
}

// routeFeed routes a feed from contact to one of the feedChoices components
// of cluster that lie nearest to it, chosen at random. If none of those
// components can be reached without a long detour, the feed goes to the
// component of the cluster that is cheapest to reach.
func (b *board) routeFeed(contact position, cluster int) []position {
	nearest := slices.Clone(b.clusters[cluster].components)
	slices.SortStableFunc(nearest, func(x, y position) int {
		return compareFloat(b.distance(contact, x), b.distance(contact, y))
	})
	nearest = nearest[:min(feedChoices, len(nearest))]
	b.rng.Shuffle(len(nearest), func(i, j int) { nearest[i], nearest[j] = nearest[j], nearest[i] })
	for _, target := range nearest {
		path := b.route(contact, func(p position) bool { return p == target }, only(cluster), routeLimit(contact, target, 2))
		if path != nil {
			return path
		}
	}
	inCluster := func(p position) bool {
		found, ok := b.components[p]
		return ok && found.cluster == cluster
	}
	return b.route(contact, inCluster, only(cluster), math.Inf(1))
}

// connectClusters connects the components of each cluster with signal
// traces, as Kruskal's algorithm builds a minimum spanning tree: it tries the
// pairs of components from the nearest to the farthest, and it routes a trace
// between two components that no traces connect yet. The first pass rejects
// long detours, and a second pass accepts them for the pairs that remain.
// Both passes stay inside the cluster's region. If a cluster is still split
// after that, which can happen in a narrow region, a last pass over all the
// clusters lets a trace pass through the free cells of any region.
func (b *board) connectClusters(ctx context.Context) error {
	join := func(a, c position, cluster int, inRegion func(int) bool, factor float64) (bool, error) {
		if b.group(a) == b.group(c) {
			return false, nil
		}
		if err := genutil.CheckContext(ctx); err != nil {
			return false, err
		}
		if !b.connect(a, c, cluster, inRegion, factor) {
			return false, nil
		}
		b.groups[b.group(a)] = b.group(c)
		return true, nil
	}
	b.groups = map[position]position{}
	for i, c := range b.clusters {
		for _, factor := range []float64{2.5, math.Inf(1)} {
			for _, pair := range b.pairs(c.components) {
				if _, err := join(pair[0], pair[1], i, only(i), factor); err != nil {
					return err
				}
			}
		}
	}
	anyRegion := func(int) bool { return true }
	for i, c := range b.clusters {
		for _, pair := range b.pairs(c.components) {
			joined, err := join(pair[0], pair[1], i, anyRegion, math.Inf(1))
			if err != nil {
				return err
			}
			if joined {
				b.signalDetour[len(b.signalDetour)-1] = true
			}
		}
	}
	return nil
}

// group returns the component that stands for the group of components that
// the signal traces of connectClusters join to the component at p.
func (b *board) group(p position) position {
	for {
		parent, ok := b.groups[p]
		if !ok || parent == p {
			return p
		}
		p = parent
	}
}

// keepLargestGroups removes from each cluster that connectClusters could not
// connect every component except those of its largest group, together with
// the signal traces of the removed components.
func (b *board) keepLargestGroups() {
	removed := map[position]bool{}
	for i := range b.clusters {
		c := &b.clusters[i]
		size := map[position]int{}
		largest := position{}
		for _, p := range c.components {
			g := b.group(p)
			size[g]++
			if size[g] > size[largest] {
				largest = g
			}
		}
		c.components = slices.DeleteFunc(c.components, func(p position) bool {
			if b.group(p) == largest {
				return false
			}
			removed[p] = true
			delete(b.components, p)
			delete(b.radius, p)
			return true
		})
	}
	if len(removed) == 0 {
		return
	}
	for k := len(b.signal) - 1; k >= 0; k-- {
		if !removed[b.signal[k].Start] {
			continue
		}
		cells := traceCells(b.signal[k])
		for _, p := range cells[1 : len(cells)-1] {
			delete(b.wire, p)
		}
		b.signal = slices.Delete(b.signal, k, k+1)
		b.signalOwner = slices.Delete(b.signalOwner, k, k+1)
		b.signalDetour = slices.Delete(b.signalDetour, k, k+1)
	}
	// The removed components no longer block any step.
	b.conflicts = map[edge][]position{}
}

// traceCells returns every cell that trace passes through, including its
// start and its end.
func traceCells(trace hexgrid.GridTrace) []position {
	cells := []position{trace.Start}
	at := trace.Start
	for _, waypoint := range trace.Path {
		steps := at.DistanceTo(waypoint)
		delta := waypoint.Sub(at)
		step := position{Q: delta.Q / steps, R: delta.R / steps}
		for range steps {
			at = at.Add(step)
			cells = append(cells, at)
		}
	}
	return cells
}

// addInterClusterTraces adds up to Options.InterClusterTraces accent-colored
// traces between components of different clusters. Each trace runs through
// the regions of its two clusters only. The first pass links each pair of
// clusters at most once, so that the traces spread over the board, and a
// second pass allows more links between the same clusters.
func (b *board) addInterClusterTraces(ctx context.Context) error {
	type candidate struct{ a, c position }
	var candidates []candidate
	for i, first := range b.clusters {
		for _, second := range b.clusters[i+1:] {
			for _, a := range first.components {
				for _, c := range second.components {
					if a.DistanceTo(c) <= interClusterReach {
						candidates = append(candidates, candidate{a, c})
					}
				}
			}
		}
	}
	b.rng.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })

	linked := map[[2]int]bool{}
	tried := map[candidate]bool{}
	added := 0
	for pass := range 2 {
		for _, c := range candidates {
			if added == b.o.InterClusterTraces {
				return nil
			}
			clusters := [2]int{b.components[c.a].cluster, b.components[c.c].cluster}
			if tried[c] || pass == 0 && linked[clusters] {
				continue
			}
			tried[c] = true
			if err := genutil.CheckContext(ctx); err != nil {
				return err
			}
			goal := func(p position) bool { return p == c.c }
			path := b.route(c.a, goal, only(clusters[0], clusters[1]), routeLimit(c.a, c.c, 1.8))
			if path == nil {
				continue
			}
			b.claim(path)
			b.interCluster = append(b.interCluster, b.trace(path, min(b.coreLines(c.a), b.coreLines(c.c))))
			b.linked[c.a] = true
			b.linked[c.c] = true
			linked[clusters] = true
			added++
		}
	}
	return nil
}

// addConnections adds up to Options.Connections extra signal traces between
// nearby components of the same cluster.
func (b *board) addConnections(ctx context.Context) error {
	type candidate struct {
		a, c    position
		cluster int
	}
	var candidates []candidate
	for i, c := range b.clusters {
		for _, pair := range b.pairs(c.components) {
			if pair[0].DistanceTo(pair[1]) <= connectionReach {
				candidates = append(candidates, candidate{pair[0], pair[1], i})
			}
		}
	}
	b.rng.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	added := 0
	for _, c := range candidates {
		if added == b.o.Connections {
			return nil
		}
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		if b.connect(c.a, c.c, c.cluster, only(c.cluster), 1.6) {
			added++
		}
	}
	return nil
}

// connect routes a signal trace of cluster from component a to component c
// through the regions that inRegion accepts, and it reports whether it found a
// route.
func (b *board) connect(a, c position, cluster int, inRegion func(int) bool, factor float64) bool {
	path := b.route(a, func(p position) bool { return p == c }, inRegion, routeLimit(a, c, factor))
	if path == nil {
		return false
	}
	b.claim(path)
	b.signal = append(b.signal, b.trace(path, b.lines(a, c)))
	b.signalOwner = append(b.signalOwner, cluster)
	b.signalDetour = append(b.signalDetour, false)
	return true
}

// trace returns a trace that follows path, with a random number of lines up
// to most.
func (b *board) trace(path []position, most int) hexgrid.GridTrace {
	return hexgrid.GridTrace{
		Start:        path[0],
		Path:         latticepath.CompressPath(path),
		Lines:        randomLines(b.rng, most),
		HideTerminal: true,
	}
}

// pairs returns every pair of the given components, from the nearest pair to
// the farthest.
func (b *board) pairs(components []position) [][2]position {
	var pairs [][2]position
	for i, a := range components {
		for _, c := range components[i+1:] {
			pairs = append(pairs, [2]position{a, c})
		}
	}
	slices.SortStableFunc(pairs, func(x, y [2]position) int {
		return compareFloat(b.distance(x[0], x[1]), b.distance(y[0], y[1]))
	})
	return pairs
}

// lines returns the largest number of lines, up to Options.MaxParallel, that
// fit inside both ends of a signal trace.
func (b *board) lines(a, c position) int {
	return b.fittingLines(min(b.radius[a], b.radius[c])*sqrt3/2, b.o.TraceStrokeWidth/2)
}

// coreLines returns the largest number of lines, up to Options.MaxParallel,
// that fit inside the accent core of the component or contact at p.
func (b *board) coreLines(p position) int {
	return b.fittingLines(b.radius[p]*coreScale*sqrt3/2, b.o.NodeRadius+b.o.TraceStrokeWidth/2)
}

// fittingLines returns the largest number of lines, up to Options.MaxParallel,
// whose bundle fits inside a hexagon with the given apothem. The outermost
// lines of a bundle reach extra beyond their centers. fittingLines returns 1
// if not even one line fits.
func (b *board) fittingLines(apothem, extra float64) int {
	o := b.o
	room := apothem - extra
	if room <= 0 {
		return 1
	}
	if o.TraceSpacing == 0 {
		return o.MaxParallel
	}
	// The outermost lines lie (lines-1)*TraceSpacing/2 from the center, which
	// must be less than room.
	lines := math.Ceil(room / (o.TraceSpacing / 2))
	return int(max(1, min(float64(o.MaxParallel), lines)))
}

// randomLines favors single and double tracks and draws an occasional wider
// track.
func randomLines(rng *rand.Rand, maximum int) int {
	roll := rng.Intn(100)
	switch {
	case maximum > 3 && roll >= 88:
		return 3 + rng.Intn(maximum-2)
	case maximum >= 3 && roll >= 88:
		return 3
	case maximum >= 2 && roll >= 48:
		return 2
	}
	return 1
}

// scene returns the scene that draws the board. The contacts form one layer
// in the base color, each cluster forms a layer in its own color, the filler
// forms a layer in the filler color, and the power feeds and the
// inter-cluster traces form two layers in the accent color.
func (b *board) scene() hexgrid.Scene {
	o := b.o
	base := hexgrid.DefaultOptions()
	base.Width = o.Width
	base.Height = o.Height
	base.Orientation = "pointy"
	base.Color = o.BaseColor
	base.GridColor = o.GridColor
	base.Background = o.Background
	base.Outline = o.Outline()
	base.Grid.Pitch = o.Pitch
	base.Grid.Radius = o.GridRadius(o.Pitch)
	base.Tiles = o.Tiles(o.Pitch, o.Seed)
	base.Grid.StrokeWidth = 0
	if o.ShowBackgroundGrid {
		base.Grid.StrokeWidth = o.GridStrokeWidth
	}
	base.ComponentRadius = o.componentMaxRadius()
	base.ComponentStrokeWidth = o.ComponentStrokeWidth
	base.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	base.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	base.TraceStrokeWidth = o.TraceStrokeWidth
	base.TraceSpacing = o.TraceSpacing
	base.NodeRadius = o.NodeRadius
	base.TerminalStyle = o.TerminalStyle

	scale := func(p position) float64 { return b.radius[p] / o.componentMaxRadius() }
	baseLayer := func(name, color string) hexgrid.Layer {
		return hexgrid.Layer{
			Name:           name,
			Color:          color,
			GlowEnabled:    o.BaseGlow,
			GlowBlurRadius: o.BaseGlowBlurRadius,
			GlowOpacity:    o.BaseGlowOpacity,
			GlowStyle:      o.BaseGlowStyle,
		}
	}
	accentLayer := func(name string) hexgrid.Layer {
		return hexgrid.Layer{
			Name:           name,
			Color:          o.AccentColor,
			GlowEnabled:    o.AccentGlow,
			GlowBlurRadius: o.AccentGlowBlurRadius,
			GlowOpacity:    o.AccentGlowOpacity,
			GlowStyle:      o.AccentGlowStyle,
		}
	}
	core := func(p position) hexgrid.GridComponent {
		return hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleSingle, RadiusScale: scale(p) * coreScale}
	}

	contacts := baseLayer("contacts", o.BaseColor)
	for _, p := range b.contacts() {
		contacts.Components = append(contacts.Components, hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleSingle, RadiusScale: scale(p)})
	}
	scene := hexgrid.Scene{Options: base, Layers: []hexgrid.Layer{contacts}}

	power, interCluster := accentLayer("power"), accentLayer("inter-cluster")
	for i, c := range b.clusters {
		layer := baseLayer(fmt.Sprintf("cluster-%d", i+1), c.color)
		for _, p := range c.components {
			style := b.components[p].style
			if b.powered[p] || b.linked[p] {
				// The inner hexagon of a triple component would cross the
				// accent core.
				if style == hexgrid.ComponentStyleTriple {
					style = hexgrid.ComponentStyleDouble
				}
			}
			if b.powered[p] {
				power.Components = append(power.Components, core(p))
			}
			if b.linked[p] {
				interCluster.Components = append(interCluster.Components, core(p))
			}
			layer.Components = append(layer.Components, hexgrid.GridComponent{Position: p, Style: style, RadiusScale: scale(p)})
		}
		for k, t := range b.signal {
			if b.signalOwner[k] == i {
				layer.Traces = append(layer.Traces, t)
			}
		}
		scene.Layers = append(scene.Layers, layer)
	}
	for _, p := range b.contacts() {
		if b.powered[p] {
			power.Components = append(power.Components, core(p))
		}
	}
	if len(b.filler) > 0 {
		filler := baseLayer("filler", b.fillerColor)
		for _, p := range b.vias {
			filler.Components = append(filler.Components, hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleSingle, RadiusScale: scale(p)})
		}
		filler.Traces = b.filler
		scene.Layers = append(scene.Layers, filler)
	}
	power.Traces = b.power
	interCluster.Traces = b.interCluster
	if o.ShowsRegions() {
		scene.Regions = b.regions()
	}
	for _, layer := range []hexgrid.Layer{power, interCluster} {
		if len(layer.Traces) > 0 {
			scene.Layers = append(scene.Layers, layer)
		}
	}
	return scene
}
