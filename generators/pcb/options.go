// Package pcb generates randomized PCB-inspired artwork on a hexagonal lattice.
package pcb

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

const (
	defaultWidth                  = 10.0
	defaultHeight                 = 8.0
	defaultTopPowerSourceCount    = 10
	defaultBottomPowerSourceCount = 10
	maxGenerationAttempts         = 20
	maxDecorativeTraceCount       = 1000
	powerCoreRadiusScale          = 0.36
	sqrt3                         = 1.7320508075688772935

	// If neither component radius bound is set, a cluster component's radius is
	// ComponentRadius scaled by a value from unrangedMinimumRadiusScale up to
	// unrangedMinimumRadiusScale+unrangedRadiusScaleRange. The hub keeps a scale
	// of 1.
	unrangedMinimumRadiusScale = 0.72
	unrangedRadiusScaleRange   = 0.22
)

// PowerSourceSpacing controls the physical spacing between neighboring contacts
// on the same source row.
type PowerSourceSpacing string

const (
	// PowerSourceSpacingAdjacent places physical contacts in neighboring cells.
	PowerSourceSpacingAdjacent PowerSourceSpacing = "adjacent"
	// PowerSourceSpacingSeparated leaves one empty grid position between physical
	// contacts on the same row.
	PowerSourceSpacingSeparated PowerSourceSpacing = "separated"
)

// PowerSourceStyle controls the base-layer hexagon style used for every rendered
// contact in the top and bottom power-source rows, active or unused.
type PowerSourceStyle string

const (
	// PowerSourceStyleSingle draws one base-layer hexagon per rendered power contact.
	PowerSourceStyleSingle PowerSourceStyle = "single"
	// PowerSourceStyleDouble draws two concentric base-layer hexagons per rendered power contact.
	PowerSourceStyleDouble PowerSourceStyle = "double"
)

// Options contains the settings used to generate a PCB-inspired illustration.
// All dimensions are expressed in inches. ComponentCount excludes power-source
// row contacts; Generate reports all configured physical source contacts.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws
	// ordinary components, all source-contact outlines, and signal traces, and
	// AccentColor draws the power feeds, their connected terminals, and the
	// optional inter-cluster traces.
	genopts.Palette
	// Lattice holds the pitch and the outline widths, trace sizes, and terminal
	// pad size. ComponentRadius and the other radius options set the component
	// sizes.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// ComponentCount is the number of components placed in clusters, excluding power-source contacts.
	ComponentCount int
	// ClusterCount is the number of independent component clusters.
	ClusterCount int
	// MinComponentsPerCluster is the minimum number of components assigned to each cluster.
	// A value of 1 permits single-component clusters.
	MinComponentsPerCluster int
	// MinPowerSourcesPerCluster and MaxPowerSourcesPerCluster bound the randomized
	// number of active power feeds assigned to each cluster. Zero permits unpowered clusters.
	// The current generator supports at most six feeds per cluster.
	MinPowerSourcesPerCluster int
	MaxPowerSourcesPerCluster int
	// Connections is the target number of additional signal connections beyond the
	// spanning-tree connections required to connect every multi-component cluster.
	Connections int
	// DecorativeTraceCount is the best-effort target number of decorative traces.
	// Zero disables decorative traces.
	DecorativeTraceCount int
	// DecorativeTraceMinLength and DecorativeTraceMaxLength bound trace length in grid steps.
	DecorativeTraceMinLength int
	DecorativeTraceMaxLength int
	// DecorativeTraceMaxBends is the maximum number of direction changes per trace.
	DecorativeTraceMaxBends int
	// InterClusterTraces enables a randomized number of accent-colored traces
	// connecting components in different clusters. Generation may produce none.
	InterClusterTraces bool
	// ComponentBranchCount and PadBranchCount are the best-effort numbers of
	// branch traces that end at components and at terminal pads on empty cells.
	// A branch leaves a cluster component through the same side as an
	// inter-cluster trace or a routed signal trace, runs beside that trace, and
	// turns off toward its own destination at one of the trace's bends. Branches
	// never start at power-source contacts. A branch has the color of the trace
	// that it splits from. Zero disables each kind.
	// The fields are omitted from the generation metadata when they are zero, so
	// that the metadata of boards without branches stays the same.
	ComponentBranchCount int `json:",omitempty"`
	PadBranchCount       int `json:",omitempty"`
	// MaxParallel is the maximum requested number of parallel tracks in a bundle (1-3).
	// A bundle automatically uses fewer tracks when it does not fit inside its
	// endpoint components or cores.
	MaxParallel int
	// RouteAttempts is the number of randomized passes over all power feeds per placement.
	RouteAttempts int
	// GenerationAttempts is the number of complete board-generation attempts. The first
	// uses the configured seed; later attempts use seeds deterministically derived from it.
	GenerationAttempts int

	// ComponentRadius is the base circumradius for cluster components and the
	// fallback for either cluster-component radius bound.
	ComponentRadius float64
	// PowerSourceComponentRadius is the fixed circumradius of physical power-source contacts.
	PowerSourceComponentRadius float64
	// ComponentMinRadius and ComponentMaxRadius bound randomized cluster-component
	// circumradii. A zero bound falls back to ComponentRadius.
	ComponentMinRadius float64
	ComponentMaxRadius float64

	// OmitPartialGridHexagons omits background hexagons that extend beyond the canvas.
	OmitPartialGridHexagons bool

	// TopPowerSourceCount and BottomPowerSourceCount are the numbers of physical
	// contact positions in the top and bottom power-source rows. Active contacts
	// are assigned to clusters within the Min/MaxPowerSourcesPerCluster limits.
	// In separated mode, neighboring contacts are two lattice cells apart.
	TopPowerSourceCount    int
	BottomPowerSourceCount int
	// The generator keeps a count of 10, the default, close to the edge, and it
	// lowers the count if fewer contacts fit there, unless the matching Exact
	// field is true. It moves a row with any other count inward until the row
	// fits, and it returns an error if no row fits. JSON leaves out a false Exact field.
	ExactTopPowerSources    bool `json:",omitempty"`
	ExactBottomPowerSources bool `json:",omitempty"`
	// PowerSourceSpacing selects whether physical contacts may be adjacent or must
	// have one empty grid position between neighboring contacts in each row.
	PowerSourceSpacing PowerSourceSpacing
	// PowerSourceStyle controls the base-layer style of every contact in both rows.
	PowerSourceStyle PowerSourceStyle
	// ConstrainComponentsToPowerSourceSpan restricts components and their routes to
	// the horizontal interval between the leftmost and rightmost active power sources.
	// If no feeds are active, configured physical contacts define the span.
	ConstrainComponentsToPowerSourceSpan bool
	// ConnectorInset is the requested gap between each power-source row and its
	// nearest canvas edge. Lattice snapping and component clearance may leave a larger gap.
	ConnectorInset float64

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// fresh seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Canvas: genopts.Canvas{
			Width:       defaultWidth,
			Height:      defaultHeight,
			Orientation: "pointy",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#396CF8",
			AccentColor:          "#FF6A00",
			BaseGlowBlurRadius:   0.05,
			BaseGlowOpacity:      0.55,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.55,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.50,
			ComponentStrokeWidth:        0.012,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.009,
			TraceSpacing:                0.032,
			NodeRadius:                  0.014,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			ShowBackgroundGrid: false,
			GridStrokeWidth:    0.0035,
			GridScale:          0.9,
			TileOptions:        genopts.DefaultTileOptions(),
		},
		ComponentCount:                       38,
		ClusterCount:                         6,
		MinComponentsPerCluster:              1,
		MinPowerSourcesPerCluster:            1,
		MaxPowerSourcesPerCluster:            1,
		Connections:                          18,
		DecorativeTraceCount:                 0,
		DecorativeTraceMinLength:             4,
		DecorativeTraceMaxLength:             10,
		DecorativeTraceMaxBends:              3,
		InterClusterTraces:                   false,
		MaxParallel:                          3,
		RouteAttempts:                        12,
		GenerationAttempts:                   4,
		ComponentRadius:                      0.26,
		PowerSourceComponentRadius:           0.26,
		OmitPartialGridHexagons:              false,
		TopPowerSourceCount:                  defaultTopPowerSourceCount,
		BottomPowerSourceCount:               defaultBottomPowerSourceCount,
		PowerSourceSpacing:                   PowerSourceSpacingSeparated,
		PowerSourceStyle:                     PowerSourceStyleSingle,
		ConstrainComponentsToPowerSourceSpan: false,
		ConnectorInset:                       0.25,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the image.
// Generate can still fail for valid options if it finds no layout that satisfies
// them.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions normalizes the shared options, as the Normalize method of
// each genopts type describes, and it checks the options of this generator.
// The generator draws only pointy hexagons, so it rejects the flat
// orientation.
func normalizeOptions(o Options) (Options, error) {
	var err error
	if o.Canvas, err = o.Canvas.Normalize(); err != nil {
		return o, err
	}
	if o.Orientation != "pointy" {
		return o, fmt.Errorf("the pcb generator supports only the %q orientation", "pointy")
	}
	if o.Palette, err = o.Palette.Normalize(); err != nil {
		return o, err
	}
	if o.Lattice, err = o.Lattice.Normalize(); err != nil {
		return o, err
	}
	if o.BackgroundGrid, err = o.BackgroundGrid.Normalize(); err != nil {
		return o, err
	}
	if o.FrameOptions, err = o.FrameOptions.Normalize(); err != nil {
		return o, err
	}

	if o.PowerSourceComponentRadius == 0 {
		o.PowerSourceComponentRadius = o.ComponentRadius
	}
	if o.PowerSourceSpacing == "" {
		o.PowerSourceSpacing = PowerSourceSpacingSeparated
	}
	if o.PowerSourceStyle == "" {
		o.PowerSourceStyle = PowerSourceStyleSingle
	}

	positive := []struct {
		name  string
		value float64
	}{
		{"component radius", o.ComponentRadius},
		{"power-source component radius", o.PowerSourceComponentRadius},
		{"connector inset", o.ConnectorInset},
	}
	for _, item := range positive {
		if !isFinite(item.value) || item.value <= 0 {
			return o, fmt.Errorf("%s must be finite and greater than zero", item.name)
		}
	}
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"minimum component radius", o.ComponentMinRadius},
		{"maximum component radius", o.ComponentMaxRadius},
	} {
		if !isFinite(item.value) || item.value < 0 {
			return o, fmt.Errorf("%s must be finite and greater than or equal to zero", item.name)
		}
	}
	minimumComponentRadius, maximumComponentRadius := clusterComponentRadiusBounds(o)
	if minimumComponentRadius > maximumComponentRadius {
		return o, fmt.Errorf("minimum component radius (%g) cannot exceed maximum component radius (%g)", minimumComponentRadius, maximumComponentRadius)
	}
	if o.ComponentCount < 1 {
		return o, fmt.Errorf("component count must be at least 1")
	}
	if o.ClusterCount < 1 {
		return o, fmt.Errorf("cluster count must be at least 1")
	}
	if o.MinComponentsPerCluster < 1 {
		return o, fmt.Errorf("minimum components per cluster must be at least 1")
	}
	if o.MinPowerSourcesPerCluster < 0 {
		return o, fmt.Errorf("minimum power sources per cluster cannot be negative")
	}
	if o.MaxPowerSourcesPerCluster < o.MinPowerSourcesPerCluster {
		return o, fmt.Errorf("maximum power sources per cluster (%d) cannot be less than the minimum (%d)", o.MaxPowerSourcesPerCluster, o.MinPowerSourcesPerCluster)
	}
	if o.MaxPowerSourcesPerCluster > 6 {
		return o, fmt.Errorf("maximum power sources per cluster cannot exceed 6")
	}
	if o.ClusterCount > o.ComponentCount/o.MinComponentsPerCluster {
		return o, fmt.Errorf("component count (%d) cannot satisfy %d clusters with a minimum of %d components each", o.ComponentCount, o.ClusterCount, o.MinComponentsPerCluster)
	}
	if o.Connections < 0 {
		return o, fmt.Errorf("additional connection count cannot be negative")
	}
	if o.DecorativeTraceCount < 0 || o.DecorativeTraceCount > maxDecorativeTraceCount {
		return o, fmt.Errorf("decorative-trace count must be between 0 and %d", maxDecorativeTraceCount)
	}
	if o.DecorativeTraceMinLength < 3 || o.DecorativeTraceMaxLength < o.DecorativeTraceMinLength || o.DecorativeTraceMaxLength > 100 {
		return o, fmt.Errorf("decorative-trace lengths must satisfy 3 <= minimum <= maximum <= 100 grid steps")
	}
	if o.DecorativeTraceMaxBends < 1 || o.DecorativeTraceMaxBends > 10 {
		return o, fmt.Errorf("decorative-trace maximum bends must be between 1 and 10")
	}
	if o.ComponentBranchCount < 0 || o.ComponentBranchCount > maxBranchCount {
		return o, fmt.Errorf("component branch count must be between 0 and %d", maxBranchCount)
	}
	if o.PadBranchCount < 0 || o.PadBranchCount > maxBranchCount {
		return o, fmt.Errorf("pad branch count must be between 0 and %d", maxBranchCount)
	}
	if o.MaxParallel < 1 || o.MaxParallel > 3 {
		return o, fmt.Errorf("maximum parallel track count must be between 1 and 3")
	}
	if o.RouteAttempts < 1 {
		return o, fmt.Errorf("route attempts must be at least 1")
	}
	if o.GenerationAttempts < 1 || o.GenerationAttempts > maxGenerationAttempts {
		return o, fmt.Errorf("generation attempts must be between 1 and %d", maxGenerationAttempts)
	}
	if o.TopPowerSourceCount < 0 || o.BottomPowerSourceCount < 0 {
		return o, fmt.Errorf("top and bottom power-source counts cannot be negative")
	}
	availablePowerSources := o.TopPowerSourceCount + o.BottomPowerSourceCount
	minimumRequiredPowerSources := o.ClusterCount * o.MinPowerSourcesPerCluster
	if availablePowerSources < minimumRequiredPowerSources {
		return o, fmt.Errorf("total power-source contacts (%d top + %d bottom = %d) cannot satisfy %d clusters with a minimum of %d power sources each",
			o.TopPowerSourceCount, o.BottomPowerSourceCount, availablePowerSources,
			o.ClusterCount, o.MinPowerSourcesPerCluster)
	}
	if o.PowerSourceSpacing != PowerSourceSpacingAdjacent && o.PowerSourceSpacing != PowerSourceSpacingSeparated {
		return o, fmt.Errorf("power-source spacing must be %q or %q", PowerSourceSpacingAdjacent, PowerSourceSpacingSeparated)
	}
	if o.PowerSourceStyle != PowerSourceStyleSingle && o.PowerSourceStyle != PowerSourceStyleDouble {
		return o, fmt.Errorf("power-source style must be %q or %q", PowerSourceStyleSingle, PowerSourceStyleDouble)
	}
	// The mandatory signal traces connect every pair of parent and child
	// components, so a single line must fit inside the smallest component.
	if smallest := smallestClusterComponentRadius(o); o.TraceStrokeWidth/2 >= smallest*sqrt3/2 {
		return o, fmt.Errorf("a single trace does not fit inside the smallest cluster component (radius %.6g); increase the component radius or reduce the trace stroke width", smallest)
	}
	if o.ConnectorInset >= o.Design().Height/2 {
		return o, fmt.Errorf("connector inset must be less than half the canvas height, divided by the scale")
	}
	minimumComponentSpacing := math.Sqrt(3)*maximumComponentRadius + o.ComponentStrokeWidth
	if o.TopPowerSourceCount+o.BottomPowerSourceCount > 0 {
		sourceClusterSpacing := (math.Sqrt(3)/2*(o.PowerSourceComponentRadius+maximumComponentRadius) + o.ComponentStrokeWidth) / (1.6 * math.Sqrt(3) / 2)
		minimumComponentSpacing = math.Max(minimumComponentSpacing, sourceClusterSpacing)
	}
	if o.Pitch <= minimumComponentSpacing {
		return o, fmt.Errorf("pitch must be greater than %.6g to prevent component overlap (maximum cluster radius %.6g)", minimumComponentSpacing, maximumComponentRadius)
	}
	if availablePowerSources > 0 && o.MaxPowerSourcesPerCluster > 0 {
		if maxParallelTracksForCore(o, sourcePowerCoreRadius(o)) == 0 {
			return o, fmt.Errorf("a single track does not fit inside the fixed source power core; increase power-source component radius or reduce trace spacing, node radius, or trace stroke width")
		}
		if maxParallelTracksForCore(o, maximumClusterPowerCoreRadius(o)) == 0 {
			return o, fmt.Errorf("a single track does not fit inside even the largest cluster power core; increase the maximum component radius or reduce trace spacing, node radius, or trace stroke width")
		}
	}
	if _, _, err := powerSourcePositions(o); err != nil {
		return o, err
	}
	if o.ConstrainComponentsToPowerSourceSpan && availablePowerSources == 0 {
		return o, fmt.Errorf("power-source span constraint requires at least one configured power-source contact")
	}
	return o, nil
}

// smallestClusterComponentRadius returns the smallest circumradius that a cluster
// component can have.
func smallestClusterComponentRadius(o Options) float64 {
	if o.ComponentMinRadius == 0 && o.ComponentMaxRadius == 0 {
		return o.ComponentRadius * unrangedMinimumRadiusScale
	}
	minimum, _ := clusterComponentRadiusBounds(o)
	return minimum
}

// maxLinesBetween returns the largest line count, up to MaxParallel, of a bundle
// that fits inside both of its endpoint components. The radii are physical
// circumradii. A destinationRadius of zero means that the bundle ends at a free
// terminal. maxLinesBetween returns zero if not even one line fits. The fit rule
// matches the one that hexgrid.Render applies.
func maxLinesBetween(o Options, sourceRadius, destinationRadius float64) int {
	for lines := o.MaxParallel; lines >= 1; lines-- {
		maxOffset := float64(lines-1) * o.TraceSpacing / 2
		reach := maxOffset + o.TraceStrokeWidth/2
		if reach < sourceRadius*sqrt3/2 && (destinationRadius <= 0 || reach < destinationRadius*sqrt3/2) {
			return lines
		}
	}
	return 0
}

// componentPhysicalRadius converts a component's radius scale into its
// circumradius. As in hexgrid, a scale of zero means 1.
func componentPhysicalRadius(o Options, radiusScale float64) float64 {
	if radiusScale == 0 {
		radiusScale = 1
	}
	return o.ComponentRadius * radiusScale
}

func clusterComponentRadiusBounds(o Options) (float64, float64) {
	minimum, maximum := o.ComponentMinRadius, o.ComponentMaxRadius
	if minimum == 0 {
		minimum = o.ComponentRadius
	}
	if maximum == 0 {
		maximum = o.ComponentRadius
	}
	return minimum, maximum
}

func maxParallelTracksForCore(o Options, coreRadius float64) int {
	if coreRadius <= 0 || !isFinite(coreRadius) {
		return 0
	}
	coreApothem := coreRadius * math.Sqrt(3) / 2
	for tracks := o.MaxParallel; tracks >= 1; tracks-- {
		bundleReach := float64(tracks-1)*o.TraceSpacing/2 + o.NodeRadius + o.TraceStrokeWidth/2
		if bundleReach < coreApothem {
			return tracks
		}
	}
	return 0
}

func sourcePowerCoreRadius(o Options) float64 {
	return o.PowerSourceComponentRadius * powerCoreRadiusScale
}

func clusterPowerCorePhysicalRadius(o Options, componentRadiusScale float64) float64 {
	return o.ComponentRadius * clusterPowerCoreRadiusScale(o, componentRadiusScale)
}

func maximumClusterPowerCoreRadius(o Options) float64 {
	_, maximumComponentRadius := clusterComponentRadiusBounds(o)
	return clusterPowerCorePhysicalRadius(o, maximumComponentRadius/o.ComponentRadius)
}

func powerFeedMaxParallel(o Options, destinationRadiusScale float64) int {
	return min(
		maxParallelTracksForCore(o, sourcePowerCoreRadius(o)),
		maxParallelTracksForCore(o, clusterPowerCorePhysicalRadius(o, destinationRadiusScale)),
	)
}

// maximumLayoutComponentRadius includes cluster components and fixed-size
// power-source contacts when calculating canvas-edge clearance.
func maximumLayoutComponentRadius(o Options) float64 {
	_, clusterMaximum := clusterComponentRadiusBounds(o)
	return math.Max(o.PowerSourceComponentRadius, clusterMaximum)
}

// powerSourceComponentRadiusScale converts the independent power-source radius
// to the cluster renderer's ComponentRadius-relative scale.
func powerSourceComponentRadiusScale(o Options) float64 {
	return o.PowerSourceComponentRadius / o.ComponentRadius
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
