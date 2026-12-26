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
	"github.com/sector-f/hexgrid/generators/console"
)

// maxWebPanelCount is the largest panel count that a web request may ask for. The
// time that the wiring takes grows with the number of panels.
const maxWebPanelCount = 200

//go:embed web/console.html
var consoleHTML string

var consoleTemplate = newPageTemplate("console", consoleHTML)

// consoleColorPresets is the color preset menu of the console page.
var consoleColorPresets = func() []colorPreset {
	o := console.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// consoleRequest is the JSON request of the console page. The page names each
// option after its field in console.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type consoleRequest struct {
	console.Options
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

// defaultConsoleRequest returns the request that describes
// console.DefaultOptions.
func defaultConsoleRequest() consoleRequest { return newConsoleRequest(console.DefaultOptions()) }

// newConsoleRequest returns the request that describes o.
func newConsoleRequest(o console.Options) consoleRequest {
	request := consoleRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, viewOptions: defaultViewOptions()}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeConsoleRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultConsoleRequest gives them.
func decodeConsoleRequest(body io.Reader) (consoleRequest, error) {
	request := defaultConsoleRequest()
	if err := decodeJSON(body, &request); err != nil {
		return consoleRequest{}, err
	}
	return request, nil
}

func handleConsolePage(w http.ResponseWriter, r *http.Request) {
	servePage(w, consoleTemplate, consoleColorPresets, defaultConsoleRequest())
}

func handleConsoleGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeConsoleRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveView(w, r, "console image", request, request.viewOptions, func(ctx context.Context) (hexgrid.Scene, error) {
		return console.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to console.Options.Validate.
func (r consoleRequest) options() (console.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return console.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return console.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return console.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return console.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return console.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkConsoleLimits(options); err != nil {
		return console.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return console.Options{}, err
	}
	return options, nil
}

// checkConsoleLimits enforces the server's resource limits on console options.
// The console page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkConsoleLimits(o console.Options) error {
	if err := checkCanvasLimits(o.Canvas, o.Pitch); err != nil {
		return err
	}
	if o.PanelCount > maxWebPanelCount {
		return fmt.Errorf("panel count cannot exceed %d", maxWebPanelCount)
	}
	return nil
}
