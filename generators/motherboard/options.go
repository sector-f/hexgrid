// Package motherboard generates PCB-inspired artwork. Clusters of components
// spread evenly over the whole board, and accent-colored power feeds run to
// each cluster from rows of contacts along the top and bottom edges.
package motherboard

import (
	"fmt"
	"math"
	"math/rand"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// defaultPowerSourceCount is the default number of contacts along each edge.
const defaultPowerSourceCount = 10

// Options contains the settings of a motherboard image. All lengths are in
// inches.
type Options struct {
	// Canvas holds the canvas size, the outline, and the background. The
	// generator draws only pointy hexagons.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the
	// contacts and, with a hue rotation for each cluster, the clusters.
	// AccentColor draws the power feeds and the inter-cluster traces. The
	// filler uses the base glow settings.
	genopts.Palette
	// Lattice holds the pitch and the stroke widths, trace spacing, and
	// terminal pad size.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// ClusterCount is the number of clusters. The default is 6.
	ClusterCount int
	// MinComponentsPerCluster and MaxComponentsPerCluster bound the random
	// number of components in each cluster. A cluster whose region fills up
	// holds fewer components than it drew, but never fewer than the minimum:
	// Generate returns an error if it finds no board with room for the minimum.
	// The defaults are 8 and 14.
	MinComponentsPerCluster int
	MaxComponentsPerCluster int
	// MinPowerSourcesPerCluster and MaxPowerSourcesPerCluster bound the random
	// number of power feeds that each cluster receives. The defaults are 1 and 1.
	MinPowerSourcesPerCluster int
	MaxPowerSourcesPerCluster int
	// TopPowerSourceCount and BottomPowerSourceCount set the number of contacts
	// in the top and bottom rows. The defaults are 10 and 10.
	TopPowerSourceCount    int
	BottomPowerSourceCount int
	// The generator keeps a count of 10, the default, close to the edge, and it
	// lowers the count if fewer contacts fit there, unless the matching Exact
	// field is true. It moves a row with any other count inward until the row
	// fits, and it returns an error if no row fits. JSON leaves out a false Exact field.
	ExactTopPowerSources    bool `json:",omitempty"`
	ExactBottomPowerSources bool `json:",omitempty"`
	// SeparatePowerSources leaves at least one empty cell between neighboring
	// contacts. The default is true.
	SeparatePowerSources bool
	// Connections is the number of extra signal traces that the generator tries
	// to add inside the clusters. The default is 12.
	Connections int
	// InterClusterTraces is the number of accent-colored traces between
	// neighboring clusters that the generator tries to add. The default is 0.
	InterClusterTraces int
	// MaxParallel is the largest number of lines in one trace. The default is 3.
	MaxParallel int
	// ComponentMinSize and ComponentMaxSize bound the random size of each
	// cluster component. Like every size below, they are circumradii as
	// fractions of the pitch. The defaults are 0.39 and 0.494.
	ComponentMinSize float64
	ComponentMaxSize float64
	// PowerSourceSize is the size of every contact, as a fraction of the
	// pitch. The default is 0.52.
	PowerSourceSize float64
	// ClusterHueVariation is the largest hue rotation, in degrees, between the
	// base color and the color of a cluster. Zero draws every cluster in the
	// base color, and so does a base color that is not a hex color. The
	// default is 12.
	ClusterHueVariation float64
	// FillerDensity is the share, from 0 to 1, of the filler traces that fit
	// on the board that the generator adds. The default is 0.
	FillerDensity float64
	// FillerMaxLines is the largest number of lines in a filler trace. The
	// default is 3.
	FillerMaxLines int
	// FillerViaSize is the size of the vias at the ends of the filler traces,
	// as a fraction of the pitch. The default is 0.182.
	FillerViaSize float64
	// FillerColor is the color of the filler before its hue rotation. If it is
	// empty, the filler uses BaseColor.
	FillerColor string
	// FillerHueVariation is the largest hue rotation, in degrees, of the
	// filler color. All the filler of a board shares one rotation. The
	// default is 12.
	FillerHueVariation float64

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// fresh seed.
	Seed *int64
}

// DefaultOptions returns the default settings.
func DefaultOptions() Options {
	return Options{
		Canvas: genopts.Canvas{
			Width:       10,
			Height:      8,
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
			GridStrokeWidth: 0.0035,
			GridScale:       0.9,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		ClusterCount:              6,
		MinComponentsPerCluster:   8,
		MaxComponentsPerCluster:   14,
		MinPowerSourcesPerCluster: 1,
		MaxPowerSourcesPerCluster: 1,
		TopPowerSourceCount:       defaultPowerSourceCount,
		BottomPowerSourceCount:    defaultPowerSourceCount,
		SeparatePowerSources:      true,
		Connections:               12,
		MaxParallel:               3,
		ComponentMinSize:          0.39,
		ComponentMaxSize:          0.494,
		PowerSourceSize:           0.52,
		ClusterHueVariation:       12,
		FillerMaxLines:            3,
		FillerViaSize:             0.182,
		FillerHueVariation:        12,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the board.
// Generate can still fail for valid options if it finds no layout that
// satisfies them.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions normalizes the shared options, as the Normalize method of
// each genopts type describes, and it checks the options of this generator.
// It also places the contacts and divides them among the clusters, so that it
// reports the errors that the canvas size causes.
func normalizeOptions(o Options) (Options, error) {
	var err error
	if o.Canvas, err = o.Canvas.Normalize(); err != nil {
		return o, err
	}
	if o.Orientation != "pointy" {
		return o, fmt.Errorf("the motherboard generator supports only the %q orientation", "pointy")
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
	switch {
	case o.ClusterCount < 1:
		return o, fmt.Errorf("cluster count must be at least 1")
	case o.MinComponentsPerCluster < 1:
		return o, fmt.Errorf("minimum components per cluster must be at least 1")
	case o.MaxComponentsPerCluster < o.MinComponentsPerCluster:
		return o, fmt.Errorf("maximum components per cluster (%d) cannot be less than the minimum (%d)", o.MaxComponentsPerCluster, o.MinComponentsPerCluster)
	case o.MinPowerSourcesPerCluster < 0:
		return o, fmt.Errorf("minimum power sources per cluster cannot be negative")
	case o.MaxPowerSourcesPerCluster < o.MinPowerSourcesPerCluster:
		return o, fmt.Errorf("maximum power sources per cluster (%d) cannot be less than the minimum (%d)", o.MaxPowerSourcesPerCluster, o.MinPowerSourcesPerCluster)
	case o.TopPowerSourceCount < 0 || o.BottomPowerSourceCount < 0:
		return o, fmt.Errorf("power-source counts cannot be negative")
	case o.Connections < 0:
		return o, fmt.Errorf("connection count cannot be negative")
	case o.InterClusterTraces < 0:
		return o, fmt.Errorf("inter-cluster trace count cannot be negative")
	case o.MaxParallel < 1:
		return o, fmt.Errorf("maximum parallel lines must be at least 1")
	case !isPositive(o.ComponentMinSize):
		return o, fmt.Errorf("minimum component size must be finite and greater than zero")
	case !isFinite(o.ComponentMaxSize) || o.ComponentMaxSize < o.ComponentMinSize:
		return o, fmt.Errorf("maximum component size (%g) must be finite and at least the minimum component size (%g)", o.ComponentMaxSize, o.ComponentMinSize)
	case !isPositive(o.PowerSourceSize):
		return o, fmt.Errorf("power-source size must be finite and greater than zero")
	case !isFinite(o.ClusterHueVariation) || o.ClusterHueVariation < 0:
		return o, fmt.Errorf("cluster hue variation must be finite and zero or greater")
	case !(o.FillerDensity >= 0 && o.FillerDensity <= 1):
		return o, fmt.Errorf("filler density must be between 0 and 1")
	case o.FillerMaxLines < 1:
		return o, fmt.Errorf("maximum filler lines must be at least 1")
	case !isPositive(o.FillerViaSize):
		return o, fmt.Errorf("filler via size must be finite and greater than zero")
	case !isFinite(o.FillerHueVariation) || o.FillerHueVariation < 0:
		return o, fmt.Errorf("filler hue variation must be finite and zero or greater")
	}
	o.FillerColor = strings.TrimSpace(o.FillerColor)

	// Every trace has at least one line, and an accent-colored trace ends
	// inside the accent core of its component or contact.
	if o.TraceStrokeWidth/2 >= o.componentMinRadius()*sqrt3/2 {
		return o, fmt.Errorf("a trace does not fit inside the smallest component; increase the minimum component size or the pitch, or reduce the trace stroke width")
	}
	if o.FillerDensity > 0 && o.TraceStrokeWidth/2 >= o.fillerViaRadius()*sqrt3/2 {
		return o, fmt.Errorf("a trace does not fit inside a filler via; increase the filler via size or the pitch, or reduce the trace stroke width")
	}
	coreReach := o.NodeRadius + o.TraceStrokeWidth/2
	if coreReach >= min(o.componentMinRadius(), o.powerSourceRadius())*coreScale*sqrt3/2 {
		return o, fmt.Errorf("a power feed does not fit inside the accent core of the smallest component or contact; increase the minimum component size, the power-source size, or the pitch, or reduce the terminal radius or the trace stroke width")
	}

	// The contacts and their division among the clusters do not depend on
	// the seed, so any random source finds the errors that they cause.
	design := o
	design.Canvas = o.Canvas.Design()
	b, err := newBoard(design, rand.New(rand.NewSource(0)))
	if err != nil {
		return o, err
	}
	if err := b.planClusters(); err != nil {
		return o, err
	}
	return o, nil
}

// componentMinRadius, componentMaxRadius, powerSourceRadius, and
// fillerViaRadius return the circumradii, in inches, that the sizes set.
func (o Options) componentMinRadius() float64 { return o.ComponentMinSize * o.Pitch }
func (o Options) componentMaxRadius() float64 { return o.ComponentMaxSize * o.Pitch }
func (o Options) powerSourceRadius() float64  { return o.PowerSourceSize * o.Pitch }
func (o Options) fillerViaRadius() float64    { return o.FillerViaSize * o.Pitch }

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func isPositive(value float64) bool {
	return isFinite(value) && value > 0
}
