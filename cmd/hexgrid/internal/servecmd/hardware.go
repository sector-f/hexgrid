package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/hardware"
)

//go:embed web/hardware.html
var hardwareHTML string

var hardwareTemplate = newPageTemplate("hardware", hardwareHTML)

// hardwareColorPresets is the color preset menu of the hardware page. Its presets fill in all five
// colors, so the page does not offer the shared presets, which have two.
var hardwareColorPresets = func() []colorPreset {
	o := hardware.DefaultOptions()
	defaults := sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)[0]
	defaults.Second, defaults.Third, defaults.Fourth = strings.ToLower(o.SecondColor), strings.ToLower(o.ThirdColor), strings.ToLower(o.FourthColor)
	const night = "#04050a"
	return []colorPreset{
		defaults,
		{Name: "brass", Label: "Brass (beige and neon)", Base: "#cdb284", Accent: "#ff2f7e", Second: "#22d3e8", Third: "#ffab2e", Fourth: "#8a5cff", Grid: "#2b2519", Background: night},
		{Name: "steel", Label: "Steel (gray, cyan, and red)", Base: "#8e9db0", Accent: "#28d7f0", Second: "#ff4438", Third: "#f4f1e6", Fourth: "#3f86ff", Grid: "#1c2129", Background: night},
		{Name: "copper", Label: "Copper (copper, teal, and orange)", Base: "#c97f55", Accent: "#24d6b4", Second: "#ff8a2b", Third: "#ffe0a0", Fourth: "#ff4a5e", Grid: "#2c1c14", Background: "#080506"},
		{Name: "amber", Label: "Amber (gold and orange)", Base: "#a98d55", Accent: "#ffb02e", Second: "#ff7a1a", Third: "#ffe08a", Fourth: "#ff4a26", Grid: "#2a2110", Background: "#080603"},
		{Name: "phosphor", Label: "Phosphor (gray green and lime)", Base: "#7f9a7c", Accent: "#3dff7e", Second: "#b4ff5a", Third: "#e8ffd0", Fourth: "#22c9a0", Grid: "#16241a", Background: "#030806"},
		{Name: "violet", Label: "Violet (lavender, pink, and blue)", Base: "#a79ad0", Accent: "#ff4fc3", Second: "#7c6bff", Third: "#ffc2ee", Fourth: "#35c8ff", Grid: "#211c38", Background: "#07050f"},
		{Name: "paper", Label: "Paper (navy, red, and teal on cream)", Base: "#4a4334", Accent: "#cf2f1f", Second: "#0a6a72", Third: "#c07a10", Fourth: "#16213f", Grid: "#cfc6b0", Background: "#f2ead8", TileColor: "#ece3cf", TileVariation: 0.08},
	}
}()

// hardwareRequest is the JSON request of the hardware page. The page names each
// option after its field in hardware.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type hardwareRequest struct {
	hardware.Options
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

// defaultHardwareRequest returns the request that describes
// hardware.DefaultOptions.
func defaultHardwareRequest() hardwareRequest {
	return newHardwareRequest(hardware.DefaultOptions())
}

// newHardwareRequest returns the request that describes o.
func newHardwareRequest(o hardware.Options) hardwareRequest {
	request := hardwareRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, viewOptions: defaultViewOptions()}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeHardwareRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultHardwareRequest gives them.
func decodeHardwareRequest(body io.Reader) (hardwareRequest, error) {
	request := defaultHardwareRequest()
	if err := decodeJSON(body, &request); err != nil {
		return hardwareRequest{}, err
	}
	return request, nil
}

func handleHardwarePage(w http.ResponseWriter, r *http.Request) {
	servePage(w, hardwareTemplate, hardwareColorPresets, defaultHardwareRequest())
}

func handleHardwareGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeHardwareRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveView(w, r, "hardware image", request, request.viewOptions, func(ctx context.Context) (hexgrid.Scene, error) {
		return hardware.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to hardware.Options.Validate.
func (r hardwareRequest) options() (hardware.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return hardware.Options{}, err
	}
	for _, color := range []struct{ name, value string }{
		{"second", options.SecondColor}, {"third", options.ThirdColor}, {"fourth", options.FourthColor},
	} {
		if !paintPattern.MatchString(color.value) {
			return hardware.Options{}, fmt.Errorf("the %s display color must be a hex color or a CSS color name", color.name)
		}
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return hardware.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return hardware.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return hardware.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return hardware.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkHardwareLimits(options); err != nil {
		return hardware.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return hardware.Options{}, err
	}
	return options, nil
}

const (
	// maxHardwarePanels is about how many panels a wall can have.
	maxHardwarePanels = 2500
	// maxHardwareLines is about how long all lines of a wall can be together, in inches.
	maxHardwareLines = 300_000
)

// checkHardwareLimits enforces the server's resource limits on hardware options.
// Callers apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkHardwareLimits(o hardware.Options) error {
	if err := checkCanvasLimits(o.Canvas, o.Pitch); err != nil {
		return err
	}
	design := o.Canvas.Design()
	area := design.Width * design.Height
	// The visible part of a panel is half a hexagon.
	if visible := math.Sqrt(3) / 4 * o.PanelSize * o.PanelSize; o.PanelSize > 0 && area/visible > maxHardwarePanels {
		return fmt.Errorf("the wall would have more than %d panels, so choose a larger panel size or a smaller canvas", maxHardwarePanels)
	}
	if o.TraceSpacing > 0 && area/o.TraceSpacing > maxHardwareLines {
		return fmt.Errorf("the lines are too close together for a canvas of this size, so choose a larger trace spacing, a larger scale, or a smaller canvas")
	}
	return nil
}
