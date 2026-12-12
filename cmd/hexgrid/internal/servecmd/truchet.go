package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed web/truchet.html
var truchetHTML string

var truchetTemplate = newPageTemplate("truchet", truchetHTML)

// truchetColorPresets is the color preset menu of the Truchet page.
var truchetColorPresets = func() []colorPreset {
	o := truchet.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.BaseColor, Accent: o.AccentColor, Grid: o.GridColor, Background: o.Background})
}()

type truchetRequest struct {
	Width                       float64 `json:"width"`
	Height                      float64 `json:"height"`
	Orientation                 string  `json:"orientation"`
	BaseColor                   string  `json:"baseColor"`
	AccentColor                 string  `json:"accentColor"`
	GridColor                   string  `json:"gridColor"`
	Background                  string  `json:"background"`
	BaseGlow                    bool    `json:"baseGlow"`
	BaseGlowBlurRadius          float64 `json:"baseGlowBlurRadius"`
	BaseGlowOpacity             float64 `json:"baseGlowOpacity"`
	AccentGlow                  bool    `json:"accentGlow"`
	AccentGlowBlurRadius        float64 `json:"accentGlowBlurRadius"`
	AccentGlowOpacity           float64 `json:"accentGlowOpacity"`
	StraightProbability         float64 `json:"straightProbability"`
	OuterArcProbability         float64 `json:"outerArcProbability"`
	EmptyTileProbability        float64 `json:"emptyTileProbability"`
	MinLines                    int     `json:"minLines"`
	MaxLines                    int     `json:"maxLines"`
	AccentLoopProbability       float64 `json:"accentLoopProbability"`
	ViaProbability              float64 `json:"viaProbability"`
	CenterProbability           float64 `json:"centerProbability"`
	Pitch                       float64 `json:"pitch"`
	ComponentStrokeWidth        float64 `json:"componentStrokeWidth"`
	ComponentMiddleHexagonScale float64 `json:"componentMiddleHexagonScale"`
	ComponentInnerHexagonScale  float64 `json:"componentInnerHexagonScale"`
	TraceStrokeWidth            float64 `json:"traceStrokeWidth"`
	TraceSpacing                float64 `json:"traceSpacing"`
	NodeRadius                  float64 `json:"nodeRadius"`
	ShowBackgroundGrid          bool    `json:"showBackgroundGrid"`
	GridStrokeWidth             float64 `json:"gridStrokeWidth"`
	Seed                        string  `json:"seed"`
	SeedSet                     bool    `json:"seedSet"`
}

// defaultTruchetRequest returns the request that describes
// truchet.DefaultOptions.
func defaultTruchetRequest() truchetRequest {
	o := truchet.DefaultOptions()
	return truchetRequest{
		Width:                       o.Width,
		Height:                      o.Height,
		Orientation:                 o.Orientation,
		BaseColor:                   o.BaseColor,
		AccentColor:                 o.AccentColor,
		GridColor:                   o.GridColor,
		Background:                  o.Background,
		BaseGlow:                    o.BaseGlow,
		BaseGlowBlurRadius:          o.BaseGlowBlurRadius,
		BaseGlowOpacity:             o.BaseGlowOpacity,
		AccentGlow:                  o.AccentGlow,
		AccentGlowBlurRadius:        o.AccentGlowBlurRadius,
		AccentGlowOpacity:           o.AccentGlowOpacity,
		StraightProbability:         o.StraightProbability,
		OuterArcProbability:         o.OuterArcProbability,
		EmptyTileProbability:        o.EmptyTileProbability,
		MinLines:                    o.MinLines,
		MaxLines:                    o.MaxLines,
		AccentLoopProbability:       o.AccentLoopProbability,
		ViaProbability:              o.ViaProbability,
		CenterProbability:           o.CenterProbability,
		Pitch:                       o.Pitch,
		ComponentStrokeWidth:        o.ComponentStrokeWidth,
		ComponentMiddleHexagonScale: o.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:  o.ComponentInnerHexagonScale,
		TraceStrokeWidth:            o.TraceStrokeWidth,
		TraceSpacing:                o.TraceSpacing,
		NodeRadius:                  o.NodeRadius,
		ShowBackgroundGrid:          o.ShowBackgroundGrid,
		GridStrokeWidth:             o.GridStrokeWidth,
	}
}

// decodeTruchetRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultTruchetRequest gives them.
func decodeTruchetRequest(body io.Reader) (truchetRequest, error) {
	request := defaultTruchetRequest()
	if err := decodeJSON(body, &request); err != nil {
		return truchetRequest{}, err
	}
	return request, nil
}

func handleTruchetPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, truchetTemplate, truchetColorPresets)
}

func handleTruchetGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeTruchetRequest(r.Body)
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
		return truchet.GenerateContext(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to truchet.Options.Validate.
func (r truchetRequest) options() (truchet.Options, error) {
	gridColor := strings.TrimSpace(r.GridColor)
	if !paintPattern.MatchString(r.BaseColor) || !paintPattern.MatchString(r.AccentColor) {
		return truchet.Options{}, fmt.Errorf("base and accent colors must be hex colors or CSS color names")
	}
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return truchet.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return truchet.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return truchet.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return truchet.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := truchet.Options{
		Width:                       r.Width,
		Height:                      r.Height,
		Orientation:                 r.Orientation,
		BaseColor:                   r.BaseColor,
		AccentColor:                 r.AccentColor,
		GridColor:                   gridColor,
		Background:                  r.Background,
		BaseGlow:                    r.BaseGlow,
		BaseGlowBlurRadius:          r.BaseGlowBlurRadius,
		BaseGlowOpacity:             r.BaseGlowOpacity,
		AccentGlow:                  r.AccentGlow,
		AccentGlowBlurRadius:        r.AccentGlowBlurRadius,
		AccentGlowOpacity:           r.AccentGlowOpacity,
		StraightProbability:         r.StraightProbability,
		OuterArcProbability:         r.OuterArcProbability,
		EmptyTileProbability:        r.EmptyTileProbability,
		MinLines:                    r.MinLines,
		MaxLines:                    r.MaxLines,
		AccentLoopProbability:       r.AccentLoopProbability,
		ViaProbability:              r.ViaProbability,
		CenterProbability:           r.CenterProbability,
		Pitch:                       r.Pitch,
		ComponentStrokeWidth:        r.ComponentStrokeWidth,
		ComponentMiddleHexagonScale: r.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:  r.ComponentInnerHexagonScale,
		TraceStrokeWidth:            r.TraceStrokeWidth,
		TraceSpacing:                r.TraceSpacing,
		NodeRadius:                  r.NodeRadius,
		ShowBackgroundGrid:          r.ShowBackgroundGrid,
		GridStrokeWidth:             r.GridStrokeWidth,
		Seed:                        seed,
	}
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkTruchetLimits(options); err != nil {
		return truchet.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return truchet.Options{}, err
	}
	return options, nil
}

// checkTruchetLimits enforces the server's resource limits on truchet options.
// The truchet page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkTruchetLimits(o truchet.Options) error {
	if o.Width > 100 || o.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if err := weblimit.CheckLatticeCells(o.Width, o.Height, o.Pitch); err != nil {
		return err
	}
	return nil
}
