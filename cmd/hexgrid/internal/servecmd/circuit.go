package servecmd

import (
	"cmp"
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/circuit"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed web/circuit.html
var circuitHTML string

var circuitTemplate = newPageTemplate("circuit", circuitHTML)

// circuitColorPresets is the color preset menu of the circuit page.
var circuitColorPresets = func() []colorPreset {
	o := circuit.DefaultOptions()
	// The circuit generator has no accent color. The preset's accent color goes
	// to the font color input, and the generator uses the stroke color for
	// labels when FontColor is empty.
	return pageColorPresets(colorPreset{Base: o.Color, Accent: cmp.Or(o.FontColor, o.Color), Grid: o.GridColor, Background: o.Background})
}()

type circuitRequest struct {
	Width                   float64 `json:"width"`
	Height                  float64 `json:"height"`
	Color                   string  `json:"color"`
	GridColor               string  `json:"gridColor"`
	Background              string  `json:"background"`
	Orientation             string  `json:"orientation"`
	ComponentCount          int     `json:"componentCount"`
	ComponentRadius         float64 `json:"componentRadius"`
	RoutingPitch            float64 `json:"routingPitch"`
	AutoRoutingPitch        bool    `json:"autoRoutingPitch"`
	GridRadius              float64 `json:"gridRadius"`
	GridGap                 float64 `json:"gridGap"`
	GridWidth               float64 `json:"gridWidth"`
	OmitPartialGridHexagons bool    `json:"omitPartialGridHexagons"`
	Connections             int     `json:"connections"`
	MaxParallel             int     `json:"maxParallel"`
	TrackCountWeights       string  `json:"trackCountWeights"`
	ParallelSpacing         float64 `json:"parallelSpacing"`
	StrokeWidth             float64 `json:"strokeWidth"`
	TraceWidth              float64 `json:"traceWidth"`
	NodeRadius              float64 `json:"nodeRadius"`
	TraceClearance          float64 `json:"traceClearance"`
	DetailProb              float64 `json:"detailProb"`
	ShowLabels              bool    `json:"showLabels"`
	LabelFont               string  `json:"labelFont"`
	LabelFontSize           float64 `json:"labelFontSize"`
	LabelProbability        float64 `json:"labelProbability"`
	FontColor               string  `json:"fontColor"`
	FontColorSpecified      bool    `json:"fontColorSpecified"`
	LabelDistance           float64 `json:"labelDistance"`
	LabelInsideComponents   bool    `json:"labelInsideComponents"`
	MaxRouteSteps           int     `json:"maxRouteSteps"`
	RouteAttempts           int     `json:"routeAttempts"`
	GenerationAttempts      int     `json:"generationAttempts"`
	Seed                    string  `json:"seed"`
	SeedSet                 bool    `json:"seedSet"`
}

// defaultCircuitRequest returns the request that describes circuit.DefaultOptions.
func defaultCircuitRequest() circuitRequest {
	o := circuit.DefaultOptions()
	weights := make([]string, len(o.TrackCountWeights))
	for i, weight := range o.TrackCountWeights {
		weights[i] = strconv.FormatFloat(weight, 'g', -1, 64)
	}
	return circuitRequest{
		Width:                   o.Width,
		Height:                  o.Height,
		Color:                   o.Color,
		GridColor:               o.GridColor,
		Background:              o.Background,
		Orientation:             o.Orientation,
		ComponentCount:          o.ComponentCount,
		ComponentRadius:         o.ComponentRadius,
		RoutingPitch:            o.RoutingPitch,
		AutoRoutingPitch:        o.AutoRoutingPitch,
		GridRadius:              o.GridRadius,
		GridGap:                 o.GridGap,
		GridWidth:               o.GridWidth,
		OmitPartialGridHexagons: o.OmitPartialGridHexagons,
		Connections:             o.Connections,
		MaxParallel:             o.MaxParallel,
		TrackCountWeights:       strings.Join(weights, ","),
		ParallelSpacing:         o.ParallelSpacing,
		StrokeWidth:             o.StrokeWidth,
		TraceWidth:              o.TraceWidth,
		NodeRadius:              o.NodeRadius,
		TraceClearance:          o.TraceClearance,
		DetailProb:              o.DetailProb,
		ShowLabels:              o.ShowLabels,
		LabelFont:               o.LabelFont,
		LabelFontSize:           o.LabelFontSize,
		LabelProbability:        o.LabelProbability,
		FontColor:               o.FontColor,
		LabelDistance:           o.LabelDistance,
		LabelInsideComponents:   o.LabelInsideComponents,
		MaxRouteSteps:           o.MaxRouteSteps,
		RouteAttempts:           o.RouteAttempts,
		GenerationAttempts:      o.GenerationAttempts,
	}
}

// decodeCircuitRequest reads one JSON request object from body. The fields that the
// object omits keep the values that defaultCircuitRequest gives them.
func decodeCircuitRequest(body io.Reader) (circuitRequest, error) {
	request := defaultCircuitRequest()
	if err := decodeJSON(body, &request); err != nil {
		return circuitRequest{}, err
	}
	return request, nil
}

func handleCircuitPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, circuitTemplate, circuitColorPresets)
}

func handleCircuitGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeCircuitRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveGeneration(w, r, func(ctx context.Context) (string, error) {
		svgText, _, _, err := circuit.GenerateContext(ctx, options)
		return svgText, err
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to circuit.Options.Validate.
func (r circuitRequest) options() (circuit.Options, error) {
	if !paintPattern.MatchString(r.Color) {
		return circuit.Options{}, fmt.Errorf("color must be a hex color or a CSS color name")
	}
	gridColor := strings.TrimSpace(r.GridColor)
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return circuit.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return circuit.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}
	if r.FontColorSpecified && !paintPattern.MatchString(r.FontColor) {
		return circuit.Options{}, fmt.Errorf("font color must be a hex color or a CSS color name")
	}
	weights, err := flagvalue.ParseFloatList(r.TrackCountWeights)
	if err != nil {
		return circuit.Options{}, fmt.Errorf("track-count weights must be comma-separated numbers")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return circuit.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return circuit.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	// The color input on the page always holds a value, so the checkbox decides
	// whether the generator receives that value.
	var fontColor string
	if r.FontColorSpecified {
		fontColor = r.FontColor
	}

	options := circuit.Options{
		Width:                   r.Width,
		Height:                  r.Height,
		Color:                   r.Color,
		GridColor:               gridColor,
		Background:              r.Background,
		Orientation:             r.Orientation,
		ComponentCount:          r.ComponentCount,
		ComponentRadius:         r.ComponentRadius,
		RoutingPitch:            r.RoutingPitch,
		AutoRoutingPitch:        r.AutoRoutingPitch,
		GridRadius:              r.GridRadius,
		GridGap:                 r.GridGap,
		GridWidth:               r.GridWidth,
		OmitPartialGridHexagons: r.OmitPartialGridHexagons,
		Connections:             r.Connections,
		MaxParallel:             r.MaxParallel,
		TrackCountWeights:       weights,
		ParallelSpacing:         r.ParallelSpacing,
		StrokeWidth:             r.StrokeWidth,
		TraceWidth:              r.TraceWidth,
		NodeRadius:              r.NodeRadius,
		TraceClearance:          r.TraceClearance,
		DetailProb:              r.DetailProb,
		ShowLabels:              r.ShowLabels,
		LabelFont:               r.LabelFont,
		LabelFontSize:           r.LabelFontSize,
		LabelProbability:        r.LabelProbability,
		FontColor:               fontColor,
		LabelDistance:           r.LabelDistance,
		LabelInsideComponents:   r.LabelInsideComponents,
		MaxRouteSteps:           r.MaxRouteSteps,
		RouteAttempts:           r.RouteAttempts,
		GenerationAttempts:      r.GenerationAttempts,
		Seed:                    seed,
	}
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkCircuitLimits(options); err != nil {
		return circuit.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return circuit.Options{}, err
	}
	return options, nil
}

// checkCircuitLimits enforces the server's resource limits on circuit options.
// The circuit page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkCircuitLimits(o circuit.Options) error {
	if o.Width > 100 || o.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if err := weblimit.CheckLatticeCells(o.Width, o.Height, o.RoutingPitch); err != nil {
		return err
	}
	if o.ComponentCount > 500 {
		return fmt.Errorf("component count cannot exceed 500")
	}
	if o.Connections > 1000 {
		return fmt.Errorf("connections cannot exceed 1000")
	}
	if o.MaxParallel > 12 {
		return fmt.Errorf("max parallel cannot exceed 12")
	}
	if o.MaxRouteSteps > 1000 {
		return fmt.Errorf("max route steps cannot exceed 1000")
	}
	if o.RouteAttempts > 1000 {
		return fmt.Errorf("route attempts cannot exceed 1000")
	}
	return nil
}
