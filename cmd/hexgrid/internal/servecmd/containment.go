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
	"github.com/sector-f/hexgrid/generators/containment"
	"github.com/sector-f/hexgrid/generators/genopts"
)

//go:embed web/containment.html
var containmentHTML string

var containmentTemplate = newPageTemplate("containment", containmentHTML)

// containmentColorPresets is the color preset menu of the containment page.
var containmentColorPresets = func() []colorPreset {
	o := containment.DefaultOptions()
	return labColorPresets(o.Canvas, o.Palette, o.SecondColor, o.BackgroundGrid)
}()

// labColorPresets returns the color preset menu of the containment page and of the
// collision page. Its presets fill in all three colors, so these pages do not offer the
// shared presets, which have two. The arguments are the defaults of the page's generator.
func labColorPresets(canvas genopts.Canvas, palette genopts.Palette, second string, grid genopts.BackgroundGrid) []colorPreset {
	defaults := sharedColorPresetsFor(canvas, palette, grid)[0]
	defaults.Second = strings.ToLower(second)
	const night = "#07070f"
	return []colorPreset{
		defaults,
		{Name: "neon", Label: "Neon (violet, gold, and pink)", Base: "#8f5cff", Accent: "#ffc23a", Second: "#ff3fa4", Grid: "#2a1f4d", Background: night},
		{Name: "acid", Label: "Acid (lime, red, and teal)", Base: "#c8f52e", Accent: "#ff2a6d", Second: "#12b8d0", Grid: "#33400f", Background: night},
		{Name: "toxic", Label: "Toxic (green, magenta, and blue)", Base: "#1fe08a", Accent: "#ff35c8", Second: "#2a8cf0", Grid: "#0f3d29", Background: night},
		{Name: "alarm", Label: "Alarm (red, cyan, and orange)", Base: "#ff3b4e", Accent: "#2ef2ff", Second: "#ff9a2e", Grid: "#4a141b", Background: night},
		{Name: "steel", Label: "Steel (pale blue, orange, and red)", Base: "#7fb4d0", Accent: "#ff7a1a", Second: "#ff4a3a", Grid: "#22333d", Background: night},
		{Name: "amber", Label: "Amber (amber, green, and red)", Base: "#ffa01e", Accent: "#5dff6a", Second: "#ff5a2e", Grid: "#4a3210", Background: night},
		{Name: "mono", Label: "Monochrome (gray, white, and red)", Base: "#9aa3ad", Accent: "#ff3b30", Second: "#ffffff", Grid: "#2e3338", Background: "#111315"},
		{Name: "paper", Label: "Paper (navy, red, and teal on cream)", Base: "#16213f", Accent: "#cf2f1f", Second: "#0a6a72", Grid: "#cfc6b0", Background: "#f2ead8", TileColor: "#ece3cf", TileVariation: 0.08},
	}
}

// containmentRequest is the JSON request of the containment page. The page names each
// option after its field in containment.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type containmentRequest struct {
	containment.Options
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

// defaultContainmentRequest returns the request that describes
// containment.DefaultOptions.
func defaultContainmentRequest() containmentRequest {
	return newContainmentRequest(containment.DefaultOptions())
}

// newContainmentRequest returns the request that describes o.
func newContainmentRequest(o containment.Options) containmentRequest {
	request := containmentRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, viewOptions: defaultViewOptions()}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeContainmentRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultContainmentRequest gives them.
func decodeContainmentRequest(body io.Reader) (containmentRequest, error) {
	request := defaultContainmentRequest()
	if err := decodeJSON(body, &request); err != nil {
		return containmentRequest{}, err
	}
	return request, nil
}

func handleContainmentPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, containmentTemplate, containmentColorPresets, defaultContainmentRequest())
}

func handleContainmentGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeContainmentRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveView(w, r, "containment image", request, request.viewOptions, func(ctx context.Context) (hexgrid.Scene, error) {
		return containment.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to containment.Options.Validate.
func (r containmentRequest) options() (containment.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return containment.Options{}, err
	}
	if !paintPattern.MatchString(options.SecondColor) {
		return containment.Options{}, fmt.Errorf("the second color must be a hex color or a CSS color name")
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return containment.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return containment.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return containment.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return containment.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkContainmentLimits(options); err != nil {
		return containment.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return containment.Options{}, err
	}
	return options, nil
}

// checkContainmentLimits enforces the server's resource limits on containment options.
// The containment page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkContainmentLimits(o containment.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
