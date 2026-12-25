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

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/circuit"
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

// circuitRequest is the JSON request of the circuit page. The page names each
// option after its field in circuit.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type circuitRequest struct {
	circuit.Options
	// outlineWidths holds the outline widths, which the JSON form of Options
	// leaves out when they are zero. options copies them into Options.
	outlineWidths
	// TileDamage takes the place of the field of Options, which JSON leaves out
	// when it is zero. options copies it into Options.
	TileDamage float64
	// frameOptions holds the frame and the wear, which JSON also leaves out when
	// they are zero. options copies them into Options.
	frameOptions
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
	// TrackCountWeights replaces the list in Options with the text of the
	// page's input, which options parses.
	TrackCountWeights string
	// FontColorSpecified reports whether the generator receives FontColor.
	// The color input on the page always holds a value, so the page sends
	// this checkbox as well.
	FontColorSpecified bool
}

// defaultCircuitRequest returns the request that describes
// circuit.DefaultOptions.
func defaultCircuitRequest() circuitRequest { return newCircuitRequest(circuit.DefaultOptions()) }

// newCircuitRequest returns the request that describes o.
func newCircuitRequest(o circuit.Options) circuitRequest {
	weights := make([]string, len(o.TrackCountWeights))
	for i, weight := range o.TrackCountWeights {
		weights[i] = strconv.FormatFloat(weight, 'g', -1, 64)
	}
	request := circuitRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, TrackCountWeights: strings.Join(weights, ","), FontColorSpecified: o.FontColor != ""}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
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
	servePage(w, circuitTemplate, circuitColorPresets, defaultCircuitRequest())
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

	serveScene(w, r, "circuit image", func(ctx context.Context) (hexgrid.Scene, error) {
		scene, _, _, err := circuit.GenerateScene(ctx, options)
		return scene, err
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
	if err := checkBackground(r.Canvas); err != nil {
		return circuit.Options{}, err
	}
	if r.FontColorSpecified && !paintPattern.MatchString(r.FontColor) {
		return circuit.Options{}, fmt.Errorf("font color must be a hex color or a CSS color name")
	}
	// The page has no input for a word list, so the server keeps the
	// built-in words.
	if r.LabelWordList != nil {
		return circuit.Options{}, fmt.Errorf("the web interface does not accept a label word list")
	}
	weights, err := flagvalue.ParseFloatList(r.TrackCountWeights)
	if err != nil {
		return circuit.Options{}, fmt.Errorf("track-count weights must be comma-separated numbers")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return circuit.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return circuit.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	options.GridColor = gridColor
	options.TrackCountWeights = weights
	// The color input on the page always holds a value, so the checkbox decides
	// whether the generator receives that value.
	if !r.FontColorSpecified {
		options.FontColor = ""
	}
	options.Seed = seed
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
	if err := checkCanvasLimits(o.Canvas, o.RoutingPitch); err != nil {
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
