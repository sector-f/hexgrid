package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed freeform.html
var freeformHTML string

var freeformTemplate = newPageTemplate("freeform", freeformHTML)

const (
	// freeformMetadataVersion is the version of the layout that the Freeform
	// page stores in the metadata of each SVG. The page reads the layout back
	// when the user opens a saved SVG.
	freeformMetadataVersion = 1

	// The following limits bound the cost of one render request.
	maxFreeformLayers      = 8
	maxFreeformComponents  = 10_000
	maxFreeformTraces      = 10_000
	maxFreeformLines       = 8
	maxFreeformRadiusScale = 10
	maxFreeformLayerName   = 64

	// freeEndAnchorScale is the radius scale of the hidden component that an
	// overlay places at the free end of each of its traces. The scale is large
	// so that the library's checks of whether a bundle fits inside its
	// destination never reject a free end. The base layer has no component at
	// a free end, so the library does not check the free ends of base traces
	// either.
	freeEndAnchorScale = 100
)

// freeformComponentStyles maps the style names that the page sends to the
// component styles of the hexgrid package.
var freeformComponentStyles = map[string]hexgrid.ComponentStyle{
	"single": hexgrid.ComponentStyleSingle,
	"double": hexgrid.ComponentStyleDouble,
	"triple": hexgrid.ComponentStyleTriple,
}

// freeformColorPresets is the color preset menu of the Freeform page. The page
// copies a preset's base color into the first layer and its accent color into
// the second layer.
var freeformColorPresets = func() []colorPreset {
	d := defaultFreeformRequest()
	return pageColorPresets(colorPreset{Base: d.Layers[0].Color, Accent: d.Layers[1].Color, Grid: d.GridColor, Background: d.Background})
}()

// freeformLayer is one layer of a Freeform layout. The first layer of a layout
// is the scene's base layer, and each later layer is an overlay that the
// renderer draws above the layers before it. Name is the name that the page
// shows. If Hidden is true, the renderer draws none of the layer's components
// and traces, but the traces of other layers can still connect to the layer's
// components.
type freeformLayer struct {
	Name           string  `json:"name"`
	Color          string  `json:"color"`
	Hidden         bool    `json:"hidden"`
	Glow           bool    `json:"glow"`
	GlowBlurRadius float64 `json:"glowBlurRadius"`
	GlowOpacity    float64 `json:"glowOpacity"`
}

// freeformPosition is an axial grid position in a Freeform layout.
type freeformPosition struct {
	Q int `json:"q"`
	R int `json:"r"`
}

func (p freeformPosition) grid() hexgrid.GridPosition {
	return hexgrid.GridPosition{Q: p.Q, R: p.R}
}

// freeformComponent is one component that the user placed on the grid. Style
// is "single", "double", or "triple", Scale is the component's radius scale,
// and Layer is the index of the layer that draws the component.
type freeformComponent struct {
	Q     int     `json:"q"`
	R     int     `json:"r"`
	Style string  `json:"style"`
	Scale float64 `json:"scale"`
	Layer int     `json:"layer"`
}

// freeformTrace is one trace that the user drew. It starts at a component and
// follows Path, as a hexgrid.GridTrace does. Layer is the index of the layer
// that draws the trace. The components at the two ends of the trace can belong
// to any layer.
type freeformTrace struct {
	Start        freeformPosition   `json:"start"`
	Path         []freeformPosition `json:"path"`
	Lines        int                `json:"lines"`
	HideTerminal bool               `json:"hideTerminal"`
	Layer        int                `json:"layer"`
}

// freeformRequest is the layout that the Freeform page sends to be rendered.
// It holds the drawing settings, the layers, and every component and trace.
// The server stores the request in the SVG's metadata, so that the page can
// open the SVG again later.
type freeformRequest struct {
	Width                       float64             `json:"width"`
	Height                      float64             `json:"height"`
	Orientation                 string              `json:"orientation"`
	GridColor                   string              `json:"gridColor"`
	Background                  string              `json:"background"`
	Pitch                       float64             `json:"pitch"`
	HexRadius                   float64             `json:"hexRadius"`
	ShowBackgroundGrid          bool                `json:"showBackgroundGrid"`
	GridStrokeWidth             float64             `json:"gridStrokeWidth"`
	OmitPartialHexagons         bool                `json:"omitPartialHexagons"`
	ComponentRadius             float64             `json:"componentRadius"`
	ComponentStrokeWidth        float64             `json:"componentStrokeWidth"`
	ComponentMiddleHexagonScale float64             `json:"componentMiddleHexagonScale"`
	ComponentInnerHexagonScale  float64             `json:"componentInnerHexagonScale"`
	TraceStrokeWidth            float64             `json:"traceStrokeWidth"`
	TraceSpacing                float64             `json:"traceSpacing"`
	NodeRadius                  float64             `json:"nodeRadius"`
	Layers                      []freeformLayer     `json:"layers"`
	Components                  []freeformComponent `json:"components"`
	Traces                      []freeformTrace     `json:"traces"`
}

// defaultFreeformRequest returns an empty layout with the drawing settings of
// hexgrid.DefaultOptions. It has two layers. The first layer uses the color
// of hexgrid.DefaultOptions, and the second layer uses a cyan accent color
// with glow. The layout also has a dark background, which
// hexgrid.DefaultOptions does not have.
func defaultFreeformRequest() freeformRequest {
	o := hexgrid.DefaultOptions()
	return freeformRequest{
		Width:                       o.Width,
		Height:                      o.Height,
		Orientation:                 o.Orientation,
		GridColor:                   o.GridColor,
		Background:                  "#0b0b16",
		Pitch:                       o.Grid.Pitch,
		HexRadius:                   o.Grid.Radius,
		ShowBackgroundGrid:          true,
		GridStrokeWidth:             o.Grid.StrokeWidth,
		OmitPartialHexagons:         o.Grid.OmitPartial,
		ComponentRadius:             o.ComponentRadius,
		ComponentStrokeWidth:        o.ComponentStrokeWidth,
		ComponentMiddleHexagonScale: o.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:  o.ComponentInnerHexagonScale,
		TraceStrokeWidth:            o.TraceStrokeWidth,
		TraceSpacing:                o.TraceSpacing,
		NodeRadius:                  o.NodeRadius,
		Layers: []freeformLayer{
			{Name: "Base", Color: strings.ToLower(o.Color), Glow: o.GlowEnabled, GlowBlurRadius: o.GlowBlurRadius, GlowOpacity: o.GlowOpacity},
			{Name: "Accent", Color: "#2bd9e6", Glow: true, GlowBlurRadius: o.GlowBlurRadius, GlowOpacity: o.GlowOpacity},
		},
		Components: []freeformComponent{},
		Traces:     []freeformTrace{},
	}
}

// decodeFreeformRequest reads one JSON request object from body. The fields
// that the object omits keep the values that defaultFreeformRequest gives them.
func decodeFreeformRequest(body io.Reader) (freeformRequest, error) {
	request := defaultFreeformRequest()
	if err := decodeJSON(body, &request); err != nil {
		return freeformRequest{}, err
	}
	return request, nil
}

// freeformPageData is the data of the Freeform page's template. Defaults is
// the layout that the page starts with if the browser has no saved layout.
type freeformPageData struct {
	pageData
	Defaults freeformRequest
}

func handleFreeformPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := freeformPageData{
		pageData: pageData{
			Presets:    freeformColorPresets,
			Page:       freeformTemplate.Name(),
			Generators: generatorPages,
		},
		Defaults: defaultFreeformRequest(),
	}
	if err := freeformTemplate.Execute(w, data); err != nil {
		log.Printf("render %s template: %v", freeformTemplate.Name(), err)
	}
}

// freeformTraceError reports a problem with one trace of a layout. The page
// highlights the trace whose index is Trace.
type freeformTraceError struct {
	Trace   int
	Message string
}

func (e *freeformTraceError) Error() string { return e.Message }

func handleFreeformRender(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeFreeformRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	scene, err := request.scene()
	if traceErr, ok := errors.AsType[*freeformTraceError](err); ok {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": traceErr.Message, "trace": traceErr.Trace})
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveGeneration(w, r, func(context.Context) (string, error) {
		return hexgrid.Render(scene)
	})
}

// scene converts the request into a hexgrid scene. It enforces the server's
// resource limits, and it returns a *freeformTraceError if a single trace is
// invalid.
//
// The first layer becomes the scene's base layer, and each later layer becomes
// an overlay. Each layer can hold its own component at a position, so a
// component in a higher layer can sit on top of a component in a lower layer.
// A trace can connect components of different layers, so every layer holds a
// component at every position where any layer has one. If the layer has no
// component of its own there, it holds a hidden copy of the position's
// highest component. An overlay trace must end at a component of the overlay,
// so each overlay also holds a hidden component at the free end of each of its
// traces.
func (r freeformRequest) scene() (hexgrid.Scene, error) {
	if err := r.checkLimits(); err != nil {
		return hexgrid.Scene{}, err
	}
	options := r.options()
	if err := r.checkLayers(options); err != nil {
		return hexgrid.Scene{}, err
	}

	var cells []*freeformCell
	cellAt := make(map[hexgrid.GridPosition]*freeformCell)
	for i, c := range r.Components {
		style, ok := freeformComponentStyles[c.Style]
		if !ok {
			return hexgrid.Scene{}, fmt.Errorf("component %d has the unknown style %q; use single, double, or triple", i, c.Style)
		}
		if c.Scale <= 0 || c.Scale > maxFreeformRadiusScale {
			return hexgrid.Scene{}, fmt.Errorf("component %d size must be greater than 0 and at most %d", i, maxFreeformRadiusScale)
		}
		if c.Layer < 0 || c.Layer >= len(r.Layers) {
			return hexgrid.Scene{}, fmt.Errorf("component %d belongs to layer %d, which does not exist", i, c.Layer)
		}
		position := hexgrid.GridPosition{Q: c.Q, R: c.R}
		cell := cellAt[position]
		if cell == nil {
			cell = &freeformCell{byLayer: make(map[int]hexgrid.GridComponent), top: c.Layer}
			cellAt[position] = cell
			cells = append(cells, cell)
		}
		if _, exists := cell.byLayer[c.Layer]; exists {
			return hexgrid.Scene{}, fmt.Errorf("multiple components of layer %q occupy grid position (%d, %d)", r.Layers[c.Layer].Name, c.Q, c.R)
		}
		cell.byLayer[c.Layer] = hexgrid.GridComponent{Position: position, Style: style, RadiusScale: c.Scale}
		cell.top = max(cell.top, c.Layer)
	}

	traces := make([]hexgrid.GridTrace, len(r.Traces))
	for i, t := range r.Traces {
		if t.Layer < 0 || t.Layer >= len(r.Layers) {
			return hexgrid.Scene{}, &freeformTraceError{Trace: i, Message: fmt.Sprintf("trace %d belongs to layer %d, which does not exist", i, t.Layer)}
		}
		if t.Lines > maxFreeformLines {
			return hexgrid.Scene{}, &freeformTraceError{Trace: i, Message: fmt.Sprintf("trace %d can have at most %d lines", i, maxFreeformLines)}
		}
		if len(t.Path) == 0 {
			return hexgrid.Scene{}, &freeformTraceError{Trace: i, Message: fmt.Sprintf("trace %d must contain at least one path position", i)}
		}
		path := make([]hexgrid.GridPosition, len(t.Path))
		for j, p := range t.Path {
			path[j] = p.grid()
		}
		traces[i] = hexgrid.GridTrace{Start: t.Start.grid(), Path: path, Lines: t.Lines, HideTerminal: t.HideTerminal}
	}
	if err := r.checkTraces(options, cellAt, traces); err != nil {
		return hexgrid.Scene{}, err
	}

	scene := hexgrid.Scene{Options: options}
	for layer := range r.Layers {
		layerComponents, layerTraces, visible := r.layerContents(layer, cells, cellAt, traces)
		if layer == 0 {
			scene.Components, scene.Traces = layerComponents, layerTraces
			continue
		}
		// An overlay that draws nothing would add only an empty group and,
		// if it has glow, an unused filter to the SVG.
		if !visible {
			continue
		}
		l := r.Layers[layer]
		scene.Overlays = append(scene.Overlays, hexgrid.GridOverlay{
			// The overlay name becomes part of the SVG's IDs, so it comes from
			// the layer's index instead of the name that the user chose.
			Name:           fmt.Sprintf("layer-%d", layer+1),
			Color:          l.Color,
			GlowEnabled:    l.Glow,
			GlowBlurRadius: l.GlowBlurRadius,
			GlowOpacity:    l.GlowOpacity,
			Components:     layerComponents,
			Traces:         layerTraces,
		})
	}

	metadata, err := genutil.EncodeMetadata("freeform", freeformMetadataVersion, 0, r)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	scene.Metadata = metadata
	return scene, nil
}

// freeformCell holds the components at one grid position, with at most one
// component in each layer. The field top is the highest layer that has a
// component at the position.
type freeformCell struct {
	byLayer map[int]hexgrid.GridComponent
	top     int
}

// component returns the component that a layer uses at the cell. That is the
// layer's own component if the layer has one at the cell. Otherwise, it is a
// hidden copy of the cell's highest component, and own is false.
func (c *freeformCell) component(layer int) (component hexgrid.GridComponent, own bool) {
	if component, ok := c.byLayer[layer]; ok {
		return component, true
	}
	component = c.byLayer[c.top]
	component.Hidden = true
	return component, false
}

// layerContents returns the components and traces of one layer of the scene.
// The layer holds the component that it uses at each cell, which is either
// its own component or a hidden copy of another layer's component. It also
// holds the traces that belong to it. An overlay gets a hidden component at
// the free end of each of its traces. If the layer is hidden, every component
// is hidden and the layer has no traces. The result visible reports whether
// the layer draws anything.
func (r freeformRequest) layerContents(layer int, cells []*freeformCell, cellAt map[hexgrid.GridPosition]*freeformCell, traces []hexgrid.GridTrace,
) (layerComponents []hexgrid.GridComponent, layerTraces []hexgrid.GridTrace, visible bool) {
	shown := !r.Layers[layer].Hidden
	for _, cell := range cells {
		c, own := cell.component(layer)
		if own {
			c.Hidden = !shown
		}
		visible = visible || !c.Hidden
		layerComponents = append(layerComponents, c)
	}
	if !shown {
		return layerComponents, nil, visible
	}

	anchored := make(map[hexgrid.GridPosition]bool)
	for i, t := range traces {
		if r.Traces[i].Layer != layer {
			continue
		}
		visible = true
		layerTraces = append(layerTraces, t)

		end := t.Path[len(t.Path)-1]
		if _, isComponent := cellAt[end]; layer > 0 && !isComponent && !anchored[end] {
			anchored[end] = true
			layerComponents = append(layerComponents, hexgrid.GridComponent{
				Position:    end,
				Style:       hexgrid.ComponentStyleSingle,
				RadiusScale: freeEndAnchorScale,
				Hidden:      true,
			})
		}
	}
	return layerComponents, layerTraces, visible
}

// checkTraces checks each trace on its own, in a scene that holds only the
// trace and the components that the trace's layer uses at its two ends. It
// returns a *freeformTraceError for the first trace that the hexgrid package
// rejects. Checking each trace separately tells the page which trace to
// highlight.
func (r freeformRequest) checkTraces(options hexgrid.Options, cellAt map[hexgrid.GridPosition]*freeformCell, traces []hexgrid.GridTrace) error {
	for i, trace := range traces {
		layer := r.Traces[i].Layer
		scene := hexgrid.Scene{Options: options, Traces: []hexgrid.GridTrace{trace}}
		if cell, ok := cellAt[trace.Start]; ok {
			start, _ := cell.component(layer)
			scene.Components = append(scene.Components, start)
		}
		end := trace.Path[len(trace.Path)-1]
		if cell, ok := cellAt[end]; ok && end != trace.Start {
			destination, _ := cell.component(layer)
			scene.Components = append(scene.Components, destination)
		}

		if _, err := hexgrid.BuildGeometry(scene); err != nil {
			// The scene holds only this trace, so the hexgrid package calls it
			// "trace 0". Replace that index with the trace's index in the layout.
			message := strings.TrimPrefix(err.Error(), "trace 0 ")
			return &freeformTraceError{Trace: i, Message: fmt.Sprintf("trace %d %s", i, message)}
		}
	}
	return nil
}

// checkLimits enforces the server's resource limits and the checks of the
// colors and layer names that apply only to web requests. It leaves the other
// checks to the hexgrid package.
func (r freeformRequest) checkLimits() error {
	if r.Width > 100 || r.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	// Rendering the background grid examines every lattice cell, so this check
	// applies even if the background grid is hidden.
	if err := weblimit.CheckLatticeCells(r.Width, r.Height, r.Pitch); err != nil {
		return err
	}
	if len(r.Layers) == 0 || len(r.Layers) > maxFreeformLayers {
		return fmt.Errorf("a layout must have between 1 and %d layers", maxFreeformLayers)
	}
	if len(r.Components) > maxFreeformComponents {
		return fmt.Errorf("a layout can have at most %d components", maxFreeformComponents)
	}
	if len(r.Traces) > maxFreeformTraces {
		return fmt.Errorf("a layout can have at most %d traces", maxFreeformTraces)
	}
	for i, layer := range r.Layers {
		if utf8.RuneCountInString(layer.Name) > maxFreeformLayerName {
			return fmt.Errorf("the name of layer %d is longer than %d characters", i+1, maxFreeformLayerName)
		}
		if !paintPattern.MatchString(layer.Color) {
			return fmt.Errorf("the color of layer %q must be a hex color or a CSS color name", layer.Name)
		}
	}
	if gridColor := strings.TrimSpace(r.GridColor); gridColor != "" && !paintPattern.MatchString(gridColor) {
		return fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}
	return nil
}

// checkLayers checks the drawing options together with the color and glow of
// each layer. It gives the base options each layer's color and glow in turn,
// so that the hexgrid package checks every layer the same way, and it names
// the layer in the error. Checking the options before the traces also keeps
// checkFreeformTraces from blaming a trace for an invalid option.
func (r freeformRequest) checkLayers(options hexgrid.Options) error {
	for _, layer := range r.Layers {
		o := options
		o.Color = layer.Color
		o.GlowEnabled = layer.Glow
		o.GlowBlurRadius = layer.GlowBlurRadius
		o.GlowOpacity = layer.GlowOpacity
		if _, err := hexgrid.BuildGeometry(hexgrid.Scene{Options: o}); err != nil {
			return fmt.Errorf("layer %q: %w", layer.Name, err)
		}
	}
	return nil
}

// options converts the drawing settings of the request into hexgrid options.
// The color and glow of the first layer become the options' color and glow.
// If the background grid is hidden, the grid's stroke width is zero, which
// tells the renderer to omit the grid.
func (r freeformRequest) options() hexgrid.Options {
	gridStrokeWidth := 0.0
	if r.ShowBackgroundGrid {
		gridStrokeWidth = r.GridStrokeWidth
	}
	o := hexgrid.DefaultOptions()
	o.Width = r.Width
	o.Height = r.Height
	o.Orientation = r.Orientation
	o.GridColor = strings.TrimSpace(r.GridColor)
	o.Background = r.Background
	o.Grid = geometry.Grid{
		Pitch:       r.Pitch,
		Radius:      r.HexRadius,
		StrokeWidth: gridStrokeWidth,
		OmitPartial: r.OmitPartialHexagons,
	}
	o.ComponentRadius = r.ComponentRadius
	o.ComponentStrokeWidth = r.ComponentStrokeWidth
	o.ComponentMiddleHexagonScale = r.ComponentMiddleHexagonScale
	o.ComponentInnerHexagonScale = r.ComponentInnerHexagonScale
	o.TraceStrokeWidth = r.TraceStrokeWidth
	o.TraceSpacing = r.TraceSpacing
	o.NodeRadius = r.NodeRadius

	base := r.Layers[0]
	o.Color = base.Color
	o.GlowEnabled = base.Glow
	o.GlowBlurRadius = base.GlowBlurRadius
	o.GlowOpacity = base.GlowOpacity
	return o
}
