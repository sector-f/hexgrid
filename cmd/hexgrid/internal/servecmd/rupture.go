package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/rupture"
)

//go:embed web/rupture.html
var ruptureHTML string

var ruptureTemplate = newPageTemplate("rupture", ruptureHTML)

// ruptureColorPresets is the color preset menu of the rupture page. Its presets fill in
// all three colors, so the page does not offer the shared presets, which have two.
var ruptureColorPresets = func() []colorPreset {
	o := rupture.DefaultOptions()
	defaults := sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)[0]
	defaults.Second = strings.ToLower(o.SecondColor)
	const night = "#07070f"
	return []colorPreset{
		defaults,
		{Name: "reactor", Label: "Reactor (teal, amber, and red)", Base: "#22c4d6", Accent: "#ff3a30", Second: "#ffb43a", Grid: "#123a40", Background: night},
		{Name: "violet", Label: "Violet (violet, cyan, and pink)", Base: "#7f74ff", Accent: "#ff3a94", Second: "#35e6e0", Grid: "#26234d", Background: night},
		{Name: "ice", Label: "Ice (blue, sky blue, and orange)", Base: "#3a8dff", Accent: "#ff7a1a", Second: "#7ff0ff", Grid: "#142c50", Background: night},
		{Name: "amber", Label: "Amber (amber, cream, and red)", Base: "#ffa62e", Accent: "#ff3322", Second: "#ffe08a", Grid: "#4a3210", Background: night},
		{Name: "phosphor", Label: "Phosphor (green, pale green, and orange)", Base: "#2fd86a", Accent: "#ff5a1f", Second: "#d2ffb4", Grid: "#114023", Background: night},
		{Name: "mono", Label: "Monochrome (gray, white, and red)", Base: "#9aa3ad", Accent: "#ff3b30", Second: "#ffffff", Grid: "#2e3338", Background: "#111315"},
		{Name: "paper", Label: "Paper (navy, teal, and red on cream)", Base: "#16213f", Accent: "#cf2f1f", Second: "#0a6a72", Grid: "#cfc6b0", Background: "#f2ead8", TileColor: "#ece3cf", TileVariation: 0.08},
	}
}()

// ruptureRequest is the JSON request of the rupture page. The page names each
// option after its field in rupture.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type ruptureRequest struct {
	rupture.Options
	// outlineWidths holds the outline widths, which the JSON form of Options
	// leaves out when they are zero. options copies them into Options.
	outlineWidths
	// TileDamage takes the place of the field of Options, which JSON leaves out
	// when it is zero. options copies it into Options.
	TileDamage float64
	// frameOptions holds the frame and the wear, which JSON also leaves out when
	// they are zero. options copies them into Options.
	frameOptions
	// viewOptions adds the light view and the screen view to the page.
	viewOptions
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
}

// defaultRuptureRequest returns the request that describes
// rupture.DefaultOptions.
func defaultRuptureRequest() ruptureRequest { return newRuptureRequest(rupture.DefaultOptions()) }

// newRuptureRequest returns the request that describes o.
func newRuptureRequest(o rupture.Options) ruptureRequest {
	request := ruptureRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, viewOptions: defaultViewOptions()}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeRuptureRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultRuptureRequest gives them.
func decodeRuptureRequest(body io.Reader) (ruptureRequest, error) {
	request := defaultRuptureRequest()
	if err := decodeJSON(body, &request); err != nil {
		return ruptureRequest{}, err
	}
	return request, nil
}

func handleRupturePage(w http.ResponseWriter, r *http.Request) {
	servePage(w, ruptureTemplate, ruptureColorPresets, defaultRuptureRequest())
}

func handleRuptureGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeRuptureRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveView(w, r, "rupture image", request, request.viewOptions, func(ctx context.Context) (hexgrid.Scene, error) {
		return rupture.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to rupture.Options.Validate.
func (r ruptureRequest) options() (rupture.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return rupture.Options{}, err
	}
	if !paintPattern.MatchString(options.SecondColor) {
		return rupture.Options{}, fmt.Errorf("the second line color must be a hex color or a CSS color name")
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return rupture.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return rupture.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return rupture.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return rupture.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkRuptureLimits(options); err != nil {
		return rupture.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return rupture.Options{}, err
	}
	return options, nil
}

// checkRuptureLimits enforces the server's resource limits on rupture options.
// The rupture page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkRuptureLimits(o rupture.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
