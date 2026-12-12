package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/pcb"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed web/pcb.html
var pcbHTML string

var pcbTemplate = newPageTemplate("pcb", pcbHTML)

// pcbColorPresets is the color preset menu of the PCB page.
var pcbColorPresets = func() []colorPreset {
	o := pcb.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.BaseColor, Accent: o.AccentColor, Grid: o.GridColor, Background: o.Background})
}()

type pcbRequest struct {
	Width                                 float64 `json:"width"`
	Height                                float64 `json:"height"`
	BaseColor                             string  `json:"baseColor"`
	GridColor                             string  `json:"gridColor"`
	AccentColor                           string  `json:"accentColor"`
	BaseGlow                              bool    `json:"baseGlow"`
	BaseGlowBlurRadius                    float64 `json:"baseGlowBlurRadius"`
	BaseGlowOpacity                       float64 `json:"baseGlowOpacity"`
	AccentGlow                            bool    `json:"accentGlow"`
	AccentGlowBlurRadius                  float64 `json:"accentGlowBlurRadius"`
	AccentGlowOpacity                     float64 `json:"accentGlowOpacity"`
	Background                            string  `json:"background"`
	ComponentCount                        int     `json:"componentCount"`
	ClusterCount                          int     `json:"clusterCount"`
	MinComponentsPerCluster               int     `json:"minComponentsPerCluster"`
	MinPowerSourcesPerCluster             int     `json:"minPowerSourcesPerCluster"`
	MaxPowerSourcesPerCluster             int     `json:"maxPowerSourcesPerCluster"`
	ComponentRadius                       float64 `json:"componentRadius"`
	PowerSourceComponentRadius            float64 `json:"powerSourceComponentRadius"`
	ComponentMinRadius                    float64 `json:"componentMinRadius"`
	ComponentMaxRadius                    float64 `json:"componentMaxRadius"`
	ComponentStrokeWidth                  float64 `json:"componentStrokeWidth"`
	ComponentMiddleHexagonScale           float64 `json:"componentMiddleHexagonScale"`
	ComponentInnerHexagonScale            float64 `json:"componentInnerHexagonScale"`
	Connections                           int     `json:"connections"`
	DecorativeTraceCount                  int     `json:"decorativeTraceCount"`
	DecorativeTraceMinLength              int     `json:"decorativeTraceMinLength"`
	DecorativeTraceMaxLength              int     `json:"decorativeTraceMaxLength"`
	DecorativeTraceMaxBends               int     `json:"decorativeTraceMaxBends"`
	InterClusterTraces                    bool    `json:"interClusterTraces"`
	MaxParallel                           int     `json:"maxParallel"`
	RouteAttempts                         int     `json:"routeAttempts"`
	GenerationAttempts                    int     `json:"generationAttempts"`
	Pitch                                 float64 `json:"pitch"`
	TraceStrokeWidth                      float64 `json:"traceStrokeWidth"`
	TraceSpacing                          float64 `json:"traceSpacing"`
	NodeRadius                            float64 `json:"nodeRadius"`
	ShowBackgroundGrid                    bool    `json:"showBackgroundGrid"`
	OmitPartialGridHexagons               bool    `json:"omitPartialGridHexagons"`
	GridRadius                            float64 `json:"gridRadius"`
	GridStrokeWidth                       float64 `json:"gridStrokeWidth"`
	TopPowerSourceCount                   int     `json:"topPowerSourceCount"`
	BottomPowerSourceCount                int     `json:"bottomPowerSourceCount"`
	PowerSourceSpacing                    string  `json:"powerSourceSpacing"`
	PowerSourceStyle                      string  `json:"powerSourceStyle"`
	ConstrainComponentsToPowerSourceSpan  bool    `json:"constrainComponentsToPowerSourceSpan"`
	ConstrainLayoutToPowerSourceTrapezoid bool    `json:"constrainLayoutToPowerSourceTrapezoid"`
	ConnectorInset                        float64 `json:"connectorInset"`
	Seed                                  string  `json:"seed"`
	SeedSet                               bool    `json:"seedSet"`
}

// defaultPCBRequest returns the request that describes pcb.DefaultOptions.
func defaultPCBRequest() pcbRequest {
	o := pcb.DefaultOptions()
	return pcbRequest{
		Width:                                 o.Width,
		Height:                                o.Height,
		BaseColor:                             o.BaseColor,
		GridColor:                             o.GridColor,
		AccentColor:                           o.AccentColor,
		BaseGlow:                              o.BaseGlow,
		BaseGlowBlurRadius:                    o.BaseGlowBlurRadius,
		BaseGlowOpacity:                       o.BaseGlowOpacity,
		AccentGlow:                            o.AccentGlow,
		AccentGlowBlurRadius:                  o.AccentGlowBlurRadius,
		AccentGlowOpacity:                     o.AccentGlowOpacity,
		Background:                            o.Background,
		ComponentCount:                        o.ComponentCount,
		ClusterCount:                          o.ClusterCount,
		MinComponentsPerCluster:               o.MinComponentsPerCluster,
		MinPowerSourcesPerCluster:             o.MinPowerSourcesPerCluster,
		MaxPowerSourcesPerCluster:             o.MaxPowerSourcesPerCluster,
		ComponentRadius:                       o.ComponentRadius,
		PowerSourceComponentRadius:            o.PowerSourceComponentRadius,
		ComponentMinRadius:                    o.ComponentMinRadius,
		ComponentMaxRadius:                    o.ComponentMaxRadius,
		ComponentStrokeWidth:                  o.ComponentStrokeWidth,
		ComponentMiddleHexagonScale:           o.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:            o.ComponentInnerHexagonScale,
		Connections:                           o.Connections,
		DecorativeTraceCount:                  o.DecorativeTraceCount,
		DecorativeTraceMinLength:              o.DecorativeTraceMinLength,
		DecorativeTraceMaxLength:              o.DecorativeTraceMaxLength,
		DecorativeTraceMaxBends:               o.DecorativeTraceMaxBends,
		InterClusterTraces:                    o.InterClusterTraces,
		MaxParallel:                           o.MaxParallel,
		RouteAttempts:                         o.RouteAttempts,
		GenerationAttempts:                    o.GenerationAttempts,
		Pitch:                                 o.Pitch,
		TraceStrokeWidth:                      o.TraceStrokeWidth,
		TraceSpacing:                          o.TraceSpacing,
		NodeRadius:                            o.NodeRadius,
		ShowBackgroundGrid:                    o.ShowBackgroundGrid,
		OmitPartialGridHexagons:               o.OmitPartialGridHexagons,
		GridRadius:                            o.GridRadius,
		GridStrokeWidth:                       o.GridStrokeWidth,
		TopPowerSourceCount:                   o.TopPowerSourceCount,
		BottomPowerSourceCount:                o.BottomPowerSourceCount,
		PowerSourceSpacing:                    string(o.PowerSourceSpacing),
		PowerSourceStyle:                      string(o.PowerSourceStyle),
		ConstrainComponentsToPowerSourceSpan:  o.ConstrainComponentsToPowerSourceSpan,
		ConstrainLayoutToPowerSourceTrapezoid: o.ConstrainLayoutToPowerSourceTrapezoid,
		ConnectorInset:                        o.ConnectorInset,
	}
}

// decodePCBRequest reads one JSON request object from body. The fields that the
// object omits keep the values that defaultPCBRequest gives them.
func decodePCBRequest(body io.Reader) (pcbRequest, error) {
	request := defaultPCBRequest()
	if err := decodeJSON(body, &request); err != nil {
		return pcbRequest{}, err
	}
	return request, nil
}

func handlePCBPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, pcbTemplate, pcbColorPresets)
}

func handlePCBGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodePCBRequest(r.Body)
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
		svgText, _, _, err := pcb.GenerateContext(ctx, options)
		return svgText, err
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to pcb.Options.Validate.
func (r pcbRequest) options() (pcb.Options, error) {
	gridColor := strings.TrimSpace(r.GridColor)
	if !paintPattern.MatchString(r.BaseColor) || !paintPattern.MatchString(r.AccentColor) {
		return pcb.Options{}, fmt.Errorf("base and accent colors must be hex colors or CSS color names")
	}
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return pcb.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return pcb.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return pcb.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return pcb.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := pcb.Options{
		Width:                                 r.Width,
		Height:                                r.Height,
		BaseColor:                             r.BaseColor,
		GridColor:                             gridColor,
		AccentColor:                           r.AccentColor,
		BaseGlow:                              r.BaseGlow,
		BaseGlowBlurRadius:                    r.BaseGlowBlurRadius,
		BaseGlowOpacity:                       r.BaseGlowOpacity,
		AccentGlow:                            r.AccentGlow,
		AccentGlowBlurRadius:                  r.AccentGlowBlurRadius,
		AccentGlowOpacity:                     r.AccentGlowOpacity,
		Background:                            r.Background,
		ComponentCount:                        r.ComponentCount,
		ClusterCount:                          r.ClusterCount,
		MinComponentsPerCluster:               r.MinComponentsPerCluster,
		MinPowerSourcesPerCluster:             r.MinPowerSourcesPerCluster,
		MaxPowerSourcesPerCluster:             r.MaxPowerSourcesPerCluster,
		Connections:                           r.Connections,
		DecorativeTraceCount:                  r.DecorativeTraceCount,
		DecorativeTraceMinLength:              r.DecorativeTraceMinLength,
		DecorativeTraceMaxLength:              r.DecorativeTraceMaxLength,
		DecorativeTraceMaxBends:               r.DecorativeTraceMaxBends,
		InterClusterTraces:                    r.InterClusterTraces,
		MaxParallel:                           r.MaxParallel,
		RouteAttempts:                         r.RouteAttempts,
		GenerationAttempts:                    r.GenerationAttempts,
		Pitch:                                 r.Pitch,
		ComponentRadius:                       r.ComponentRadius,
		PowerSourceComponentRadius:            r.PowerSourceComponentRadius,
		ComponentMinRadius:                    r.ComponentMinRadius,
		ComponentMaxRadius:                    r.ComponentMaxRadius,
		ComponentStrokeWidth:                  r.ComponentStrokeWidth,
		ComponentMiddleHexagonScale:           r.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:            r.ComponentInnerHexagonScale,
		TraceStrokeWidth:                      r.TraceStrokeWidth,
		TraceSpacing:                          r.TraceSpacing,
		NodeRadius:                            r.NodeRadius,
		ShowBackgroundGrid:                    r.ShowBackgroundGrid,
		OmitPartialGridHexagons:               r.OmitPartialGridHexagons,
		GridRadius:                            r.GridRadius,
		GridStrokeWidth:                       r.GridStrokeWidth,
		TopPowerSourceCount:                   r.TopPowerSourceCount,
		BottomPowerSourceCount:                r.BottomPowerSourceCount,
		PowerSourceSpacing:                    pcb.PowerSourceSpacing(r.PowerSourceSpacing),
		PowerSourceStyle:                      pcb.PowerSourceStyle(r.PowerSourceStyle),
		ConstrainComponentsToPowerSourceSpan:  r.ConstrainComponentsToPowerSourceSpan,
		ConstrainLayoutToPowerSourceTrapezoid: r.ConstrainLayoutToPowerSourceTrapezoid,
		ConnectorInset:                        r.ConnectorInset,
		Seed:                                  seed,
	}
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkPCBLimits(options); err != nil {
		return pcb.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return pcb.Options{}, err
	}
	return options, nil
}

// checkPCBLimits enforces the server's resource limits on pcb options.
// The pcb page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkPCBLimits(o pcb.Options) error {
	if o.Width > 100 || o.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if err := weblimit.CheckLatticeCells(o.Width, o.Height, o.Pitch); err != nil {
		return err
	}
	if o.ComponentCount > 500 {
		return fmt.Errorf("component count cannot exceed 500")
	}
	if o.ClusterCount > 50 {
		return fmt.Errorf("cluster count cannot exceed 50")
	}
	if o.Connections > 1000 {
		return fmt.Errorf("extra connection count cannot exceed 1000")
	}
	if o.RouteAttempts > 1000 {
		return fmt.Errorf("route attempts cannot exceed 1000")
	}
	if o.TopPowerSourceCount > 100 || o.BottomPowerSourceCount > 100 {
		return fmt.Errorf("top and bottom contact counts cannot exceed 100")
	}
	return nil
}
