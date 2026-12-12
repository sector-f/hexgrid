package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/dendrite"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed web/dendrite.html
var dendriteHTML string

var dendriteTemplate = newPageTemplate("dendrite", dendriteHTML)

// dendriteColorPresets is the color preset menu of the dendrite page.
var dendriteColorPresets = func() []colorPreset {
	o := dendrite.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.BaseColor, Accent: o.AccentColor, Grid: o.GridColor, Background: o.Background})
}()

type dendriteRequest struct {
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
	Growth                      string  `json:"growth"`
	RootCount                   int     `json:"rootCount"`
	RootPlacement               string  `json:"rootPlacement"`
	GrowthStep                  int     `json:"growthStep"`
	Density                     float64 `json:"density"`
	Stickiness                  float64 `json:"stickiness"`
	Reach                       int     `json:"reach"`
	BranchThreshold             int     `json:"branchThreshold"`
	MaxLines                    int     `json:"maxLines"`
	AccentTrees                 int     `json:"accentTrees"`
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

// defaultDendriteRequest returns the request that describes
// dendrite.DefaultOptions.
func defaultDendriteRequest() dendriteRequest {
	o := dendrite.DefaultOptions()
	return dendriteRequest{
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
		Growth:                      o.Growth,
		RootCount:                   o.RootCount,
		RootPlacement:               o.RootPlacement,
		GrowthStep:                  o.GrowthStep,
		Density:                     o.Density,
		Stickiness:                  o.Stickiness,
		Reach:                       o.Reach,
		BranchThreshold:             o.BranchThreshold,
		MaxLines:                    o.MaxLines,
		AccentTrees:                 o.AccentTrees,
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

// decodeDendriteRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultDendriteRequest gives them.
func decodeDendriteRequest(body io.Reader) (dendriteRequest, error) {
	request := defaultDendriteRequest()
	if err := decodeJSON(body, &request); err != nil {
		return dendriteRequest{}, err
	}
	return request, nil
}

func handleDendritePage(w http.ResponseWriter, r *http.Request) {
	servePage(w, dendriteTemplate, dendriteColorPresets)
}

func handleDendriteGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeDendriteRequest(r.Body)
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
		return dendrite.GenerateContext(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to dendrite.Options.Validate.
func (r dendriteRequest) options() (dendrite.Options, error) {
	gridColor := strings.TrimSpace(r.GridColor)
	if !paintPattern.MatchString(r.BaseColor) || !paintPattern.MatchString(r.AccentColor) {
		return dendrite.Options{}, fmt.Errorf("base and accent colors must be hex colors or CSS color names")
	}
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return dendrite.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return dendrite.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return dendrite.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return dendrite.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := dendrite.Options{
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
		Growth:                      r.Growth,
		RootCount:                   r.RootCount,
		RootPlacement:               r.RootPlacement,
		GrowthStep:                  r.GrowthStep,
		Density:                     r.Density,
		Stickiness:                  r.Stickiness,
		Reach:                       r.Reach,
		BranchThreshold:             r.BranchThreshold,
		MaxLines:                    r.MaxLines,
		AccentTrees:                 r.AccentTrees,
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
	if err := checkDendriteLimits(options); err != nil {
		return dendrite.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return dendrite.Options{}, err
	}
	return options, nil
}

// checkDendriteLimits enforces the server's resource limits on dendrite options.
// The dendrite page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkDendriteLimits(o dendrite.Options) error {
	if o.Width > 100 || o.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if err := weblimit.CheckLatticeCells(o.Width, o.Height, o.Pitch); err != nil {
		return err
	}
	return nil
}
