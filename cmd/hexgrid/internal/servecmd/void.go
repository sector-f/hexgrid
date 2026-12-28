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
	"github.com/sector-f/hexgrid/generators/void"
)

//go:embed web/void.html
var voidHTML string

var voidTemplate = newPageTemplate("void", voidHTML)

// voidColorPresets is the color preset menu of the void page. The page has presets of its own,
// because the thing in the void looks best in a color that is much brighter than the traces.
var voidColorPresets = func() []colorPreset {
	o := void.DefaultOptions()
	const night = "#07070b"
	return []colorPreset{
		sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)[0],
		{Name: "corona", Label: "Corona (violet and gold)", Base: "#6468c8", Accent: "#ffc070", Grid: "#1c1d38", Background: night},
		{Name: "wound", Label: "Wound (teal and pink)", Base: "#2f9ea6", Accent: "#ff2a6d", Grid: "#0f2f32", Background: night},
		{Name: "absence", Label: "Absence (blue and white)", Base: "#3f7fa6", Accent: "#e2f6ff", Grid: "#122735", Background: night},
		{Name: "ember", Label: "Ember (steel and orange)", Base: "#4d86a3", Accent: "#ff7a10", Grid: "#152630", Background: night},
		{Name: "toxic", Label: "Toxic (gray violet and lime)", Base: "#7d78b8", Accent: "#c6ff2e", Grid: "#232138", Background: night},
		{Name: "blood", Label: "Blood moon (gray and red)", Base: "#7c8794", Accent: "#ff3b30", Grid: "#23272c", Background: "#0a0a0c"},
		{Name: "polar", Label: "Polar (green and ice)", Base: "#2f9e74", Accent: "#b8f4ff", Grid: "#0e2f23", Background: night},
		{Name: "blackout", Label: "Blackout (warm white and red)", Base: "#fff4e2", Accent: "#c23a12", Grid: "#1f1d1a", Background: "#050506"},
		{Name: "paper", Label: "Paper (navy and red on cream)", Base: "#16213f", Accent: "#cf2f1f", Grid: "#cfc6b0", Background: "#f2ead8", TileColor: "#ece3cf", TileVariation: 0.08},
	}
}()

// voidRequest is the JSON request of the void page. The page names each
// option after its field in void.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type voidRequest struct {
	void.Options
	// outlineWidths holds the outline widths, which the JSON form of Options
	// leaves out when they are zero. options copies them into Options.
	outlineWidths
	// TileDamage takes the place of the field of Options, which JSON leaves out
	// when it is zero. options copies it into Options.
	TileDamage float64
	// Drain takes the place of the field of Options for the same reason. It is the distance of the
	// power failure even if DrainFrom is noDrain, so that the page has a distance to start with.
	Drain float64
	// DrainFrom takes the place of the field of Options. It can also be noDrain, for traces that
	// keep their power.
	DrainFrom string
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

const (
	// noDrain is the DrainFrom of a request without a power failure.
	noDrain = "none"
	// usualDrain is the distance that the page shows until the user chooses another one.
	usualDrain = 20
)

// defaultVoidRequest returns the request that describes
// void.DefaultOptions.
func defaultVoidRequest() voidRequest {
	return newVoidRequest(void.DefaultOptions())
}

// newVoidRequest returns the request that describes o.
func newVoidRequest(o void.Options) voidRequest {
	request := voidRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, Drain: o.Drain, DrainFrom: o.DrainFrom, viewOptions: defaultViewOptions()}
	if o.Drain == 0 {
		request.Drain, request.DrainFrom = usualDrain, noDrain
	}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeVoidRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultVoidRequest gives them.
func decodeVoidRequest(body io.Reader) (voidRequest, error) {
	request := defaultVoidRequest()
	// A request with only one of the two has a power failure too.
	request.Drain, request.DrainFrom = 0, void.DrainFromVoid
	if err := decodeJSON(body, &request); err != nil {
		return voidRequest{}, err
	}
	return request, nil
}

func handleVoidPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, voidTemplate, voidColorPresets, defaultVoidRequest())
}

func handleVoidGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeVoidRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveView(w, r, "void image", request, request.viewOptions, func(ctx context.Context) (hexgrid.Scene, error) {
		return void.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to void.Options.Validate.
func (r voidRequest) options() (void.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	options.Drain, options.DrainFrom = r.Drain, r.DrainFrom
	if r.DrainFrom == noDrain {
		options.Drain, options.DrainFrom = 0, void.DrainFromVoid
	}
	options.DeadColor = strings.TrimSpace(options.DeadColor)
	if options.DeadColor == strings.TrimSpace(options.BaseColor) {
		options.DeadColor = ""
	}
	if options.DeadColor != "" && !paintPattern.MatchString(options.DeadColor) {
		return void.Options{}, fmt.Errorf("the color without power %q is not a valid color", options.DeadColor)
	}
	if err := checkPalette(options.Palette); err != nil {
		return void.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return void.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return void.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return void.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return void.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkVoidLimits(options); err != nil {
		return void.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return void.Options{}, err
	}
	return options, nil
}

// checkVoidLimits enforces the server's resource limits on void options.
// Callers apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkVoidLimits(o void.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
