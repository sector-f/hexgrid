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
	"github.com/sector-f/hexgrid/generators/breakout"
)

//go:embed web/breakout.html
var breakoutHTML string

var breakoutTemplate = newPageTemplate("breakout", breakoutHTML)

// breakoutColorPresets is the color preset menu of the breakout page.
var breakoutColorPresets = func() []colorPreset {
	o := breakout.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// breakoutRequest is the JSON request of the breakout page. The page names each
// option after its field in breakout.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type breakoutRequest struct {
	breakout.Options
	// outlineWidths holds the outline widths, which the JSON form of Options
	// leaves out when they are zero. options copies them into Options.
	outlineWidths
	// viewOptions adds the light view and the screen view to the page.
	viewOptions
	// TileDamage takes the place of the field of Options, which JSON leaves out
	// when it is zero. options copies it into Options.
	TileDamage float64
	// The next fields hold the options for boards with short branches, which JSON
	// also leaves out when they are zero. options copies them into Options.
	Reach       float64
	CenterChip  bool
	FilledChips bool
	RingCount   int
	Scatter     float64
	// frameOptions holds the frame and the wear, which JSON also leaves out when
	// they are zero. options copies them into Options.
	frameOptions
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
}

// defaultBreakoutRequest returns the request that describes
// breakout.DefaultOptions.
func defaultBreakoutRequest() breakoutRequest { return newBreakoutRequest(breakout.DefaultOptions()) }

// newBreakoutRequest returns the request that describes o.
func newBreakoutRequest(o breakout.Options) breakoutRequest {
	request := breakoutRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, viewOptions: defaultViewOptions()}
	request.Reach, request.CenterChip = o.Reach, o.CenterChip
	request.FilledChips, request.RingCount, request.Scatter = o.FilledChips, o.RingCount, o.Scatter
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeBreakoutRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultBreakoutRequest gives them.
func decodeBreakoutRequest(body io.Reader) (breakoutRequest, error) {
	request := defaultBreakoutRequest()
	if err := decodeJSON(body, &request); err != nil {
		return breakoutRequest{}, err
	}
	return request, nil
}

func handleBreakoutPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, breakoutTemplate, breakoutColorPresets, defaultBreakoutRequest())
}

func handleBreakoutGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeBreakoutRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveView(w, r, "breakout image", request, request.viewOptions, func(ctx context.Context) (hexgrid.Scene, error) {
		return breakout.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to breakout.Options.Validate.
func (r breakoutRequest) options() (breakout.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	options.Reach, options.CenterChip = r.Reach, r.CenterChip
	options.FilledChips, options.RingCount, options.Scatter = r.FilledChips, r.RingCount, r.Scatter
	if err := checkPalette(options.Palette); err != nil {
		return breakout.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return breakout.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return breakout.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return breakout.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return breakout.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkBreakoutLimits(options); err != nil {
		return breakout.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return breakout.Options{}, err
	}
	return options, nil
}

// checkBreakoutLimits enforces the server's resource limits on breakout options.
// The breakout page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkBreakoutLimits(o breakout.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
