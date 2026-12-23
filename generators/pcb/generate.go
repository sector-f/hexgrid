package pcb

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

type clusterPlan struct {
	ID           int
	Hub          hexgrid.GridPosition
	Components   []placedComponent
	PowerSources []powerSource
	PowerTargets []hexgrid.GridPosition
	PowerPaths   [][]hexgrid.GridPosition
}

type placedComponent struct {
	Position    hexgrid.GridPosition
	Style       hexgrid.ComponentStyle
	RadiusScale float64
	Parent      *hexgrid.GridPosition
	ClusterID   int
}

type boardPlan struct {
	Components   []hexgrid.GridComponent
	SignalTraces []hexgrid.GridTrace
	PowerCores   []hexgrid.GridComponent
	PowerTraces  []hexgrid.GridTrace
	// InterclusterComponents contains the endpoint cores rendered with inter-cluster traces.
	InterclusterComponents []hexgrid.GridComponent
	// InterClusterTraces remains separate from the power layer so its style can evolve independently.
	InterClusterTraces []hexgrid.GridTrace
	// DecorativeTraces are bent, base-color traces that end at hollow terminal pads.
	DecorativeTraces []hexgrid.GridTrace
	PowerRoutes      [][]hexgrid.GridPosition // Full cell paths, retained for no-crossing tests.
	Clusters         []clusterPlan
	// Branches describes the branch traces, which the trace lists above also
	// hold. It is retained for tests.
	Branches []branchRecord
}

// Generate constructs and renders a PCB-inspired illustration.
// It returns the SVG, the number of rendered base-layer components (cluster
// components plus every configured top- and bottom-row source contact), the
// number of rendered trace bundles (signal, power, inter-cluster, branch, and decorative), and any generation error.
func Generate(options Options) (string, int, int, error) {
	return GenerateContext(context.Background(), options)
}

// GenerateContext is like Generate, but it stops if ctx is done, in which case it
// returns an error that wraps ctx.Err().
func GenerateContext(ctx context.Context, options Options) (string, int, int, error) {
	scene, components, bundles, err := GenerateScene(ctx, options)
	if err != nil {
		return "", 0, 0, err
	}
	svg, err := hexgrid.Render(scene)
	if err != nil {
		return "", 0, 0, fmt.Errorf("render PCB: %w", err)
	}
	return svg, components, bundles, nil
}

// GenerateScene builds the scene that GenerateContext renders, without
// rendering it. It returns the same counts as Generate. The scene's Metadata
// holds the options and the seed, as the metadata of the SVG does. Like
// GenerateContext, GenerateScene stops if ctx is done, in which case it returns
// an error that wraps ctx.Err().
func GenerateScene(ctx context.Context, options Options) (hexgrid.Scene, int, int, error) {
	o, err := normalizeOptions(options)
	if err != nil {
		return hexgrid.Scene{}, 0, 0, err
	}

	seed := time.Now().UnixNano()
	if o.Seed != nil {
		seed = *o.Seed
	}
	canvas := o.Canvas
	o.Canvas = canvas.Design()
	topSources, bottomSources, err := powerSourcePositions(o)
	if err != nil {
		return hexgrid.Scene{}, 0, 0, err
	}
	if available, required := len(topSources)+len(bottomSources), o.ClusterCount*o.MinPowerSourcesPerCluster; available < required {
		return hexgrid.Scene{}, 0, 0, fmt.Errorf("only %d power-source contacts fit, which cannot satisfy %d clusters with a minimum of %d power sources each; reduce the cluster count, use adjacent spacing, or enlarge the canvas", available, o.ClusterCount, o.MinPowerSourcesPerCluster)
	}
	genopts.NotifyFewerContacts(ctx, "top", len(topSources), o.TopPowerSourceCount)
	genopts.NotifyFewerContacts(ctx, "bottom", len(bottomSources), o.BottomPowerSourceCount)
	// The metadata records the master seed, because every attempt seed derives
	// from it.
	o.Seed = &seed
	recorded := o
	recorded.Canvas = canvas
	metadata, err := genutil.EncodeMetadata(generatorName, AlgorithmVersion, seed, recorded)
	if err != nil {
		return hexgrid.Scene{}, 0, 0, err
	}
	plan, err := genutil.WithSeedAttempts(ctx, o.GenerationAttempts, seed, func(attemptSeed int64) (boardPlan, error) {
		rng := rand.New(rand.NewSource(attemptSeed))
		return buildBoard(ctx, o, rng, topSources, bottomSources)
	})
	if err != nil {
		return hexgrid.Scene{}, 0, 0, err
	}
	bundles := len(plan.SignalTraces) + len(plan.PowerTraces) + len(plan.InterClusterTraces) + len(plan.DecorativeTraces)
	scene := canvas.Finish(ctx, boardScene(o, plan, metadata))
	scene = o.FrameOptions.Apply(ctx, scene, frameDesign(o, plan.facts(len(topSources)+len(bottomSources))))
	return scene, len(plan.Components), bundles, nil
}

func buildBoard(
	ctx context.Context,
	o Options,
	rng *rand.Rand,
	topSources, bottomSources []hexgrid.GridPosition,
) (boardPlan, error) {
	placements, clusters, err := placeClusters(ctx, o, rng, topSources, bottomSources)
	if err != nil {
		return boardPlan{}, err
	}

	plan := boardPlan{Clusters: clusters}
	allPositions := make(map[hexgrid.GridPosition]bool, len(placements)+len(topSources)+len(bottomSources))
	componentRadiusScales := make(map[hexgrid.GridPosition]float64, len(placements))
	for _, p := range placements {
		allPositions[p.Position] = true
		componentRadiusScales[p.Position] = p.RadiusScale
		plan.Components = append(plan.Components, hexgrid.GridComponent{
			Position:    p.Position,
			Style:       p.Style,
			RadiusScale: p.RadiusScale,
		})
	}

	// Every configured physical contact is rendered. In separated mode, the
	// unused lattice cell between neighboring contacts is not a contact.
	sourceStyle := powerSourceComponentStyle(o.PowerSourceStyle)
	for _, source := range topSources {
		allPositions[source] = true
		plan.Components = append(plan.Components, hexgrid.GridComponent{
			Position:    source,
			Style:       sourceStyle,
			RadiusScale: powerSourceComponentRadiusScale(o),
		})
	}
	for _, source := range bottomSources {
		allPositions[source] = true
		plan.Components = append(plan.Components, hexgrid.GridComponent{
			Position:    source,
			Style:       sourceStyle,
			RadiusScale: powerSourceComponentRadiusScale(o),
		})
	}

	reserved := make(map[hexgrid.GridPosition]bool)
	for _, cluster := range clusters {
		endpointCores := make(map[hexgrid.GridPosition]bool)
		for i, source := range cluster.PowerSources {
			path := cluster.PowerPaths[i]
			if len(path) < 2 {
				return boardPlan{}, fmt.Errorf("cluster %d power feed %d has no complete route", cluster.ID+1, i+1)
			}
			target := cluster.PowerTargets[i]
			if path[0] != source.Position || path[len(path)-1] != target {
				return boardPlan{}, fmt.Errorf("cluster %d power feed %d route does not connect its source to its assigned component", cluster.ID+1, i+1)
			}
			maxParallel := powerFeedMaxParallel(o, componentRadiusScales[target])
			if maxParallel == 0 {
				return boardPlan{}, fmt.Errorf("cluster %d power feed %d has no component core large enough for a single track", cluster.ID+1, i+1)
			}
			plan.PowerRoutes = append(plan.PowerRoutes, append([]hexgrid.GridPosition(nil), path...))
			plan.PowerTraces = append(plan.PowerTraces, hexgrid.GridTrace{
				Start:        source.Position,
				Path:         compressPath(path),
				Lines:        randomLines(rng, maxParallel),
				HideTerminal: true,
			})
			for _, position := range path {
				reserved[position] = true
			}
			plan.PowerCores = append(plan.PowerCores,
				hexgrid.GridComponent{
					Position:    source.Position,
					Style:       hexgrid.ComponentStyleSingle,
					RadiusScale: powerSourceComponentRadiusScale(o) * powerCoreRadiusScale,
				},
			)
			if !endpointCores[target] {
				plan.PowerCores = append(plan.PowerCores,
					hexgrid.GridComponent{
						Position:    target,
						Style:       hexgrid.ComponentStyleSingle,
						RadiusScale: clusterPowerCoreRadiusScale(o, componentRadiusScales[target]),
					},
				)
				endpointCores[target] = true
			}
		}
	}

	blocked := allPositions
	// Every cluster already has a connected placement tree. Convert its parent
	// relationships into mandatory local signal traces before adding optional links.
	for _, cluster := range clusters {
		for _, component := range cluster.Components {
			if component.Parent == nil {
				continue
			}
			maxLines := maxLinesBetween(o,
				componentPhysicalRadius(o, componentRadiusScales[*component.Parent]),
				componentPhysicalRadius(o, component.RadiusScale),
			)
			plan.SignalTraces = append(plan.SignalTraces, hexgrid.GridTrace{
				Start:        *component.Parent,
				Path:         []hexgrid.GridPosition{component.Position},
				Lines:        randomLines(rng, maxLines),
				HideTerminal: true,
			})
		}
	}

	// signalRoutes holds the cells that signal, inter-cluster, and decorative traces
	// may use. It stays nil when none of those traces are requested.
	var signalRoutes map[hexgrid.GridPosition]bool
	branches := o.ComponentBranchCount > 0 || o.PadBranchCount > 0
	if o.Connections > 0 || o.InterClusterTraces || o.DecorativeTraceCount > 0 || branches {
		signalRoutes, err = signalRoutingCells(o, clusters, topSources, bottomSources)
		if err != nil {
			return boardPlan{}, err
		}
		if o.Connections > 0 {
			extra, err := addExtraSignalConnections(ctx, o, rng, clusters, signalRoutes, blocked, reserved)
			if err != nil {
				return boardPlan{}, err
			}
			plan.SignalTraces = append(plan.SignalTraces, extra...)
		}
		if o.InterClusterTraces {
			plan.InterClusterTraces, err = addInterClusterConnections(ctx, o, rng, clusters, signalRoutes, blocked, reserved)
			if err != nil {
				return boardPlan{}, err
			}
			seenEndpoints := make(map[hexgrid.GridPosition]bool)
			for _, trace := range plan.InterClusterTraces {
				if len(trace.Path) == 0 {
					continue
				}
				for _, position := range []hexgrid.GridPosition{
					trace.Start,
					trace.Path[len(trace.Path)-1],
				} {
					if seenEndpoints[position] {
						continue
					}
					plan.InterclusterComponents = append(plan.InterclusterComponents, hexgrid.GridComponent{
						Position:    position,
						Style:       hexgrid.ComponentStyleSingle,
						RadiusScale: clusterPowerCoreRadiusScale(o, componentRadiusScales[position]),
					})
					seenEndpoints[position] = true
				}
			}
		}
	}

	if branches {
		if err := addBranchTraces(ctx, o, rng, &plan, signalRoutes, blocked, reserved); err != nil {
			return boardPlan{}, err
		}
	}

	if o.DecorativeTraceCount > 0 {
		decorativeReserved := decorativeRouteReservations(plan.PowerRoutes, plan.InterClusterTraces, plan.SignalTraces)
		plan.DecorativeTraces, err = addDecorativeTraces(
			ctx, o, rng, clusters, plan.PowerRoutes, plan.InterClusterTraces,
			signalRoutes, blocked, decorativeReserved,
		)
		if err != nil {
			return boardPlan{}, err
		}
	}

	adjustBaseComponentStylesForAccentCores(o, plan.Components, plan.Clusters, plan.PowerCores, plan.InterclusterComponents)

	return plan, nil
}

// signalRoutingCells returns the cells that lie between the power-source rows and
// that satisfy the layout constraints that o enables.
func signalRoutingCells(
	o Options,
	clusters []clusterPlan,
	topSources, bottomSources []hexgrid.GridPosition,
) (map[hexgrid.GridPosition]bool, error) {
	cells := routingCellsWithinPowerSourceCorridor(
		routingCellsWithoutPowerSourceRows(o, topSources, bottomSources), topSources, bottomSources, o,
	)
	if o.ConstrainComponentsToPowerSourceSpan {
		activeSources := make([]powerSource, 0)
		for _, cluster := range clusters {
			activeSources = append(activeSources, cluster.PowerSources...)
		}
		spanSources := powerSourceSpanAssignments(activeSources, toPowerSources(topSources, powerSideTop), toPowerSources(bottomSources, powerSideBottom))
		cells = routingCellsWithinPowerSourceSpan(cells, spanSources, o)
	}
	return cells, nil
}

func sortClustersByX(clusters []clusterPlan, o Options) {
	// The list is small; insertion sort avoids another package dependency and keeps
	// this helper deterministic for equal horizontal coordinates.
	for i := 1; i < len(clusters); i++ {
		for j := i; j > 0; j-- {
			a := gridgeom.PositionToPoint(clusters[j-1].Hub.Q, clusters[j-1].Hub.R, o.Width, o.Height, o.Pitch, "pointy")
			b := gridgeom.PositionToPoint(clusters[j].Hub.Q, clusters[j].Hub.R, o.Width, o.Height, o.Pitch, "pointy")
			if a.X <= b.X {
				break
			}
			clusters[j-1], clusters[j] = clusters[j], clusters[j-1]
		}
	}
}

func clusterPowerCoreRadiusScale(o Options, componentRadiusScale float64) float64 {
	if o.ComponentMinRadius == 0 && o.ComponentMaxRadius == 0 {
		return powerCoreRadiusScale
	}
	return componentRadiusScale * powerCoreRadiusScale
}

func randomLines(rng *rand.Rand, maximum int) int {
	if maximum <= 1 {
		return 1
	}
	// Favor single and double tracks while retaining occasional dense bundles.
	roll := rng.Intn(100)
	if maximum >= 3 && roll >= 88 {
		return 3
	}
	if maximum >= 2 && roll >= 48 {
		return 2
	}
	return 1
}

// boardScene returns the scene that draws plan, with metadata stored in it.
func boardScene(o Options, plan boardPlan, metadata string) hexgrid.Scene {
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
	base.Grid.OmitPartial = o.OmitPartialGridHexagons
	if o.ShowBackgroundGrid {
		base.Grid.StrokeWidth = o.GridStrokeWidth
	}
	base.ComponentRadius = o.ComponentRadius
	base.ComponentStrokeWidth = o.ComponentStrokeWidth
	base.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	base.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	base.TraceStrokeWidth = o.TraceStrokeWidth
	base.TraceSpacing = o.TraceSpacing
	base.NodeRadius = o.NodeRadius
	base.TerminalStyle = o.TerminalStyle

	baseTraces := append(append([]hexgrid.GridTrace(nil), plan.SignalTraces...), plan.DecorativeTraces...)
	scene := hexgrid.Scene{
		Options: base,
		Layers: []hexgrid.Layer{{
			Name:           "base",
			Color:          o.BaseColor,
			GlowEnabled:    o.BaseGlow,
			GlowBlurRadius: o.BaseGlowBlurRadius,
			GlowOpacity:    o.BaseGlowOpacity,
			GlowStyle:      o.BaseGlowStyle,
			Components:     plan.Components,
			Traces:         baseTraces,
		}},
		Metadata: metadata,
	}
	if o.ShowsRegions() {
		scene.Regions = plan.regions(o)
	}
	if len(plan.PowerTraces) > 0 {
		scene.Layers = append(scene.Layers, accentLayer(o, "power", plan.PowerCores, plan.PowerTraces))
	}
	if len(plan.InterClusterTraces) > 0 {
		scene.Layers = append(scene.Layers, accentLayer(o, "inter-cluster", plan.InterclusterComponents, plan.InterClusterTraces))
	}
	return scene
}

// accentLayer returns a layer that is drawn above the base board in the accent
// color and with the accent glow settings.
func accentLayer(o Options, name string, components []hexgrid.GridComponent, traces []hexgrid.GridTrace) hexgrid.Layer {
	return hexgrid.Layer{
		Name:           name,
		Color:          o.AccentColor,
		GlowEnabled:    o.AccentGlow,
		GlowBlurRadius: o.AccentGlowBlurRadius,
		GlowOpacity:    o.AccentGlowOpacity,
		GlowStyle:      o.AccentGlowStyle,
		Components:     components,
		Traces:         traces,
	}
}
