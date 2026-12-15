// Package hive generates artwork that resembles a honeycomb. Clusters of small
// filled hexagons sit at random places on an otherwise empty canvas. The
// hexagons are slightly smaller than the cells of the lattice, so the gaps
// between neighboring hexagons form a honeycomb of thin dark lines. Optional
// ribbons of parallel traces connect neighboring clusters, and an infection in
// the accent color spreads into some of the clusters.
//
// Each cluster is a honey cluster or a halftone cluster. A honey cluster is
// like a comb that is partly filled with honey: it fills a few compact patches
// of cells and draws outlines for the others. A halftone cluster fills every
// cell but shrinks the cells with their distance from its center.
package hive

import (
	"fmt"
	"math"
	"strings"
)

// Options contains the settings used to generate a hive. All dimensions are
// expressed in inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of the clusters and the traces.
	BaseColor string
	// AccentColor is the color of the infected cells.
	AccentColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the base-color cells and traces.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1. Glow on
	// large filled areas is much stronger than glow on outlines, so the
	// default is lower than in the other generators.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the infected cells.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

	// ClusterCount is the number of clusters (1-16), including the large
	// clusters. The generator places fewer clusters if the canvas has no room
	// for more.
	ClusterCount int
	// LargeClusters is the number of clusters that grow large (0-16). The
	// other clusters are small satellites.
	LargeClusters int
	// MinLargeClusterCells and MaxLargeClusterCells bound the number of cells
	// in each large cluster (1-2000), and MinClusterCells and MaxClusterCells
	// bound the number of cells in each small cluster (1-2000). The generator
	// chooses each cluster's size at random between the bounds. A cluster
	// that runs out of room stays smaller.
	MinLargeClusterCells int
	MaxLargeClusterCells int
	MinClusterCells      int
	MaxClusterCells      int

	// HoneyWeight and HalftoneWeight are the relative weights with which the
	// generator chooses the style of each cluster (0-100). At least one weight
	// must be greater than zero. A honey cluster fills one to three compact
	// patches of cells and draws single outlines for the other cells. A
	// halftone cluster fills every cell but shrinks the cells with their
	// distance from the cluster's center, so that the cluster fades out
	// toward its edge.
	HoneyWeight    int
	HalftoneWeight int
	// HalftoneMinScale is the size of the smallest cells of a halftone
	// cluster or a fringe, as a fraction of the full cell size (0.1-1).
	HalftoneMinScale float64
	// HoneyFill is the fraction of the cells of a honey cluster that its
	// patches fill (0-1).
	HoneyFill float64
	// FringeRings is the width, in cells, of the fringe of each honey cluster
	// (0-8). A fringe shrinks the cells in the outer rings of the cluster, so
	// that the cluster fades out at its edge. A value of 0 turns the fringe
	// off.
	FringeRings int

	// InfectedClusters is the number of clusters that an infection spreads
	// into (0-16). An infection grows from one rim cell of the cluster, where
	// a ribbon enters the cluster if one does, and the generator draws the
	// infected cells in AccentColor.
	InfectedClusters int
	// InfectionFraction is the fraction of the cells of an infected cluster
	// that the infection covers (0-1). The infection always covers the cells
	// where a ribbon enters the cluster. A value of 0 turns the infection off.
	InfectionFraction float64

	// Traces adds the ribbons. If it is false, the hive has no ribbons.
	//
	// A ribbon is a row of parallel traces that leave neighboring rim cells
	// of one cluster, bend together, and end at neighboring rim cells of
	// another cluster. The generator tries to connect every pair of
	// neighboring clusters with a ribbon, the nearest pairs first. Two
	// clusters are neighbors if no other cluster's center lies inside the
	// circle whose diameter joins their centers. The generator skips a pair
	// if no ribbon fits between the two clusters without crossing another
	// trace or a cluster.
	Traces bool
	// RibbonTraces is the greatest number of traces in a ribbon (2-8). A
	// ribbon has fewer traces if the clusters have no room for more.
	RibbonTraces int
	// RibbonLines is the number of parallel lines in each trace of a ribbon
	// (1-4).
	RibbonLines int

	// LoopFill is the fraction of each empty space that loops fill (0-1). A
	// loop is a closed trace whose two ends join without a pad. The
	// first ring of loops runs along the edge of each space between the
	// clusters, the ribbons, and the straight edges of the canvas, and each
	// later ring runs one step inside the ring before it. The straight edges
	// are the top and bottom edges in the pointy orientation and the side
	// edges in the flat orientation. A ring that reaches one of the other
	// edges does not follow it, and its lines run off the canvas instead. A value of 1 fills each space
	// with rings until no room is left, and a value of 0.5 keeps the outer
	// half of those rings. Every space with room for a loop gets at least one
	// ring unless LoopFill is 0, which turns the loops off.
	LoopFill float64
	// LoopLines is the number of parallel lines in each loop (1-4).
	LoopLines int

	// Pitch is the center-to-center spacing of neighboring lattice positions.
	Pitch float64
	// Grout is the width of the dark gap between the hexagons of two
	// neighboring cells. The generator sets the radius of the hexagons so that
	// the gap has this width.
	Grout float64
	// ComponentStrokeWidth is the outline width of the hexagons.
	ComponentStrokeWidth float64
	// TraceStrokeWidth is the width of each line of a ribbon or a loop.
	TraceStrokeWidth float64
	// TraceSpacing is the perpendicular distance between the centerlines of
	// the parallel lines of a ribbon trace or a loop.
	TraceSpacing float64

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Width:                10,
		Height:               8,
		Orientation:          "pointy",
		BaseColor:            "#F2B035",
		AccentColor:          "#3DF2FF",
		Background:           "none",
		BaseGlowBlurRadius:   0.03,
		BaseGlowOpacity:      0.3,
		AccentGlow:           true,
		AccentGlowBlurRadius: 0.04,
		AccentGlowOpacity:    0.35,
		ClusterCount:         8,
		LargeClusters:        2,
		MinLargeClusterCells: 260,
		MaxLargeClusterCells: 420,
		MinClusterCells:      20,
		MaxClusterCells:      70,
		HoneyWeight:          1,
		HalftoneWeight:       1,
		HalftoneMinScale:     0.3,
		HoneyFill:            0.45,
		FringeRings:          2,
		InfectedClusters:     1,
		InfectionFraction:    0.35,
		Traces:               true,
		RibbonTraces:         4,
		RibbonLines:          2,
		Pitch:                0.12,
		Grout:                0.012,
		ComponentStrokeWidth: 0.006,
		TraceStrokeWidth:     0.006,
		TraceSpacing:         0.018,
		LoopLines:            3,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the hive.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions trims the color strings, fills in the defaults for empty
// strings, and checks every value.
func normalizeOptions(o Options) (Options, error) {
	o.BaseColor = strings.TrimSpace(o.BaseColor)
	o.AccentColor = strings.TrimSpace(o.AccentColor)
	o.Background = strings.TrimSpace(o.Background)
	if o.BaseColor == "" {
		return o, fmt.Errorf("base color cannot be empty")
	}
	if o.AccentColor == "" {
		return o, fmt.Errorf("accent color cannot be empty")
	}
	if o.Background == "" {
		o.Background = "none"
	}
	if o.Orientation == "" {
		o.Orientation = "pointy"
	}
	if o.Orientation != "pointy" && o.Orientation != "flat" {
		return o, fmt.Errorf("orientation must be either %q or %q", "pointy", "flat")
	}

	for _, item := range []struct {
		name  string
		value float64
	}{
		{"width", o.Width},
		{"height", o.Height},
		{"pitch", o.Pitch},
		{"grout", o.Grout},
		{"component stroke width", o.ComponentStrokeWidth},
		{"trace stroke width", o.TraceStrokeWidth},
		{"trace spacing", o.TraceSpacing},
	} {
		if !isFinite(item.value) || item.value <= 0 {
			return o, fmt.Errorf("%s must be finite and greater than zero", item.name)
		}
	}
	for _, glow := range []struct {
		name    string
		enabled bool
		radius  float64
		opacity float64
	}{
		{"base", o.BaseGlow, o.BaseGlowBlurRadius, o.BaseGlowOpacity},
		{"accent", o.AccentGlow, o.AccentGlowBlurRadius, o.AccentGlowOpacity},
	} {
		if !isFinite(glow.radius) || glow.radius < 0 {
			return o, fmt.Errorf("%s glow blur radius must be finite and greater than or equal to zero", glow.name)
		}
		if !isFinite(glow.opacity) || glow.opacity < 0 || glow.opacity > 1 {
			return o, fmt.Errorf("%s glow opacity must be between 0 and 1", glow.name)
		}
		if glow.enabled && (glow.radius == 0 || glow.opacity == 0) {
			return o, fmt.Errorf("enabled %s glow requires a positive blur radius and opacity", glow.name)
		}
	}

	for _, item := range []struct {
		name      string
		value     int
		low, high int
	}{
		{"cluster count", o.ClusterCount, 1, 16},
		{"large cluster count", o.LargeClusters, 0, 16},
		{"minimum large cluster cells", o.MinLargeClusterCells, 1, 2000},
		{"maximum large cluster cells", o.MaxLargeClusterCells, 1, 2000},
		{"minimum cluster cells", o.MinClusterCells, 1, 2000},
		{"maximum cluster cells", o.MaxClusterCells, 1, 2000},
		{"honey weight", o.HoneyWeight, 0, 100},
		{"halftone weight", o.HalftoneWeight, 0, 100},
		{"fringe rings", o.FringeRings, 0, 8},
		{"infected cluster count", o.InfectedClusters, 0, 16},
		{"ribbon trace count", o.RibbonTraces, 2, 8},
		{"ribbon line count", o.RibbonLines, 1, 4},
		{"loop line count", o.LoopLines, 1, 4},
	} {
		if item.value < item.low || item.value > item.high {
			return o, fmt.Errorf("%s must be from %d to %d", item.name, item.low, item.high)
		}
	}
	if o.LargeClusters > o.ClusterCount {
		return o, fmt.Errorf("large cluster count cannot be greater than the cluster count")
	}
	if o.MinClusterCells > o.MaxClusterCells || o.MinLargeClusterCells > o.MaxLargeClusterCells {
		return o, fmt.Errorf("the minimum number of cluster cells cannot be greater than the maximum")
	}
	if o.HoneyWeight+o.HalftoneWeight == 0 {
		return o, fmt.Errorf("at least one cluster style weight must be greater than zero")
	}
	if !isFinite(o.HalftoneMinScale) || o.HalftoneMinScale < 0.1 || o.HalftoneMinScale > 1 {
		return o, fmt.Errorf("halftone minimum scale must be from 0.1 to 1")
	}
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"honey fill", o.HoneyFill},
		{"infection fraction", o.InfectionFraction},
		{"loop fill", o.LoopFill},
	} {
		if !isFinite(item.value) || item.value < 0 || item.value > 1 {
			return o, fmt.Errorf("%s must be between 0 and 1", item.name)
		}
	}

	if cellRadius(o) <= 0 {
		return o, fmt.Errorf("grout and component stroke width must together be less than the pitch")
	}
	// A ribbon trace ends at a cell of full size, so its lines must fit inside
	// one.
	if bundleHalfWidth(o, o.RibbonLines) >= bundleFitScale*cellApothem(o) {
		return o, fmt.Errorf("a ribbon trace of %d lines is too wide for the cells at pitch %g; reduce the trace spacing or the ribbon line count, or increase the pitch", o.RibbonLines, o.Pitch)
	}
	// Neighboring rings of loops run one pitch apart, and the first ring runs
	// one pitch from the clusters, so the lines of a loop must fit inside one
	// cell of full size to stay clear of them. The check applies only if the
	// hive has loops, so that the default LoopLines does not reject options
	// that never draw a loop.
	if o.LoopFill > 0 && bundleHalfWidth(o, o.LoopLines) >= bundleFitScale*cellApothem(o) {
		return o, fmt.Errorf("a loop of %d lines is too wide for the cells at pitch %g; reduce the trace spacing or the loop line count, or increase the pitch", o.LoopLines, o.Pitch)
	}
	return o, nil
}

// cellRadius returns the outer radius of a hexagon of full size. Two
// neighboring hexagons face each other with parallel sides, and the outer
// edges of their outlines are Grout apart.
func cellRadius(o Options) float64 {
	return (o.Pitch - o.Grout - o.ComponentStrokeWidth) / sqrt3
}

// cellApothem returns the distance from the center of a hexagon of full size
// to the middle of one of its sides.
func cellApothem(o Options) float64 {
	return cellRadius(o) * sqrt3 / 2
}

// bundleHalfWidth returns half the width of a bundle of the given number of
// traces, measured from its centerline to the outer edge of its outer traces.
func bundleHalfWidth(o Options, lines int) float64 {
	return float64(lines-1)*o.TraceSpacing/2 + o.TraceStrokeWidth/2
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
