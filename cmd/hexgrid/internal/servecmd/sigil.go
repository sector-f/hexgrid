package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed web/sigil.html
var sigilHTML string

var sigilTemplate = newPageTemplate("sigil", sigilHTML)

// sigilColorPresets is the color preset menu of the sigil page.
var sigilColorPresets = func() []colorPreset {
	o := sigil.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.BaseColor, Accent: o.AccentColor, Grid: o.GridColor, Background: o.Background})
}()

type sigilRequest struct {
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
	BreachColor                 string  `json:"breachColor"`
	BreachGlow                  bool    `json:"breachGlow"`
	BreachGlowBlurRadius        float64 `json:"breachGlowBlurRadius"`
	BreachGlowOpacity           float64 `json:"breachGlowOpacity"`
	Symmetry                    string  `json:"symmetry"`
	ComponentGroups             int     `json:"componentGroups"`
	CenterRadius                float64 `json:"centerRadius"`
	MinComponentRadius          float64 `json:"minComponentRadius"`
	MaxComponentRadius          float64 `json:"maxComponentRadius"`
	ExtraConnections            int     `json:"extraConnections"`
	MinLines                    int     `json:"minLines"`
	MaxLines                    int     `json:"maxLines"`
	RayProbability              float64 `json:"rayProbability"`
	AccentProbability           float64 `json:"accentProbability"`
	AccentCenter                bool    `json:"accentCenter"`
	Corruption                  float64 `json:"corruption"`
	Breaches                    int     `json:"breaches"`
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

// defaultSigilRequest returns the request that describes
// sigil.DefaultOptions.
func defaultSigilRequest() sigilRequest {
	o := sigil.DefaultOptions()
	return sigilRequest{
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
		BreachColor:                 o.BreachColor,
		BreachGlow:                  o.BreachGlow,
		BreachGlowBlurRadius:        o.BreachGlowBlurRadius,
		BreachGlowOpacity:           o.BreachGlowOpacity,
		Symmetry:                    o.Symmetry,
		ComponentGroups:             o.ComponentGroups,
		CenterRadius:                o.CenterRadius,
		MinComponentRadius:          o.MinComponentRadius,
		MaxComponentRadius:          o.MaxComponentRadius,
		ExtraConnections:            o.ExtraConnections,
		MinLines:                    o.MinLines,
		MaxLines:                    o.MaxLines,
		RayProbability:              o.RayProbability,
		AccentProbability:           o.AccentProbability,
		AccentCenter:                o.AccentCenter,
		Corruption:                  o.Corruption,
		Breaches:                    o.Breaches,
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

// decodeSigilRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultSigilRequest gives them.
func decodeSigilRequest(body io.Reader) (sigilRequest, error) {
	request := defaultSigilRequest()
	if err := decodeJSON(body, &request); err != nil {
		return sigilRequest{}, err
	}
	return request, nil
}

func handleSigilPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, sigilTemplate, sigilColorPresets)
}

func handleSigilGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeSigilRequest(r.Body)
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
		return sigil.GenerateContext(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to sigil.Options.Validate.
func (r sigilRequest) options() (sigil.Options, error) {
	gridColor := strings.TrimSpace(r.GridColor)
	if !paintPattern.MatchString(r.BaseColor) || !paintPattern.MatchString(r.AccentColor) || !paintPattern.MatchString(r.BreachColor) {
		return sigil.Options{}, fmt.Errorf("base, accent, and breach colors must be hex colors or CSS color names")
	}
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return sigil.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return sigil.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return sigil.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return sigil.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := sigil.Options{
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
		BreachColor:                 r.BreachColor,
		BreachGlow:                  r.BreachGlow,
		BreachGlowBlurRadius:        r.BreachGlowBlurRadius,
		BreachGlowOpacity:           r.BreachGlowOpacity,
		Symmetry:                    r.Symmetry,
		ComponentGroups:             r.ComponentGroups,
		CenterRadius:                r.CenterRadius,
		MinComponentRadius:          r.MinComponentRadius,
		MaxComponentRadius:          r.MaxComponentRadius,
		ExtraConnections:            r.ExtraConnections,
		MinLines:                    r.MinLines,
		MaxLines:                    r.MaxLines,
		RayProbability:              r.RayProbability,
		AccentProbability:           r.AccentProbability,
		AccentCenter:                r.AccentCenter,
		Corruption:                  r.Corruption,
		Breaches:                    r.Breaches,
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
	if err := checkSigilLimits(options); err != nil {
		return sigil.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return sigil.Options{}, err
	}
	return options, nil
}

// checkSigilLimits enforces the server's resource limits on sigil options.
// The sigil page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkSigilLimits(o sigil.Options) error {
	if o.Width > 100 || o.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if err := weblimit.CheckLatticeCells(o.Width, o.Height, o.Pitch); err != nil {
		return err
	}
	return nil
}
