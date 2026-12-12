package servecmd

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

//go:embed web/editor.html
var editorHTML string

var editorTemplate = newPageTemplate("editor", editorHTML)

const (
	// editorMetadataVersion is the version of the layout that the Editor
	// page stores in the metadata of each SVG. The page reads the layout back
	// when the user opens a saved SVG.
	editorMetadataVersion = 1

	// The following limits bound the cost of one render request.
	maxEditorLayers      = 8
	maxEditorComponents  = 10_000
	maxEditorTraces      = 10_000
	maxEditorLines       = 8
	maxEditorRadiusScale = 10
	maxEditorLayerName   = 64
)

// editorComponentStyles maps the style names that the page sends to the
// component styles of the hexgrid package.
var editorComponentStyles = map[string]hexgrid.ComponentStyle{
	"single": hexgrid.ComponentStyleSingle,
	"double": hexgrid.ComponentStyleDouble,
	"triple": hexgrid.ComponentStyleTriple,
}

// editorColorPresets is the color preset menu of the editor. The page
// copies a preset's base color into the first layer and its accent color into
// the second layer.
var editorColorPresets = func() []colorPreset {
	d := defaultEditorRequest()
	return pageColorPresets(colorPreset{Base: d.Layers[0].Color, Accent: d.Layers[1].Color, Grid: d.GridColor, Background: d.Background})
}()

// editorLayer is one layer of an editor layout. The first layer of a layout
// is the scene's base layer, and each later layer is an overlay that the
// renderer draws above the layers before it. Name is the name that the page
// shows. If Hidden is true, the renderer draws none of the layer's components
// and traces, but the traces of other layers can still connect to the layer's
// components.
type editorLayer struct {
	Name           string  `json:"name"`
	Color          string  `json:"color"`
	Hidden         bool    `json:"hidden"`
	Glow           bool    `json:"glow"`
	GlowBlurRadius float64 `json:"glowBlurRadius"`
	GlowOpacity    float64 `json:"glowOpacity"`
}

// editorPosition is an axial grid position in an editor layout.
type editorPosition struct {
	Q int `json:"q"`
	R int `json:"r"`
}

func (p editorPosition) grid() hexgrid.GridPosition {
	return hexgrid.GridPosition{Q: p.Q, R: p.R}
}

// editorComponent is one component that the user placed on the grid. Style
// is "single", "double", or "triple", Scale is the component's radius scale,
// and Layer is the index of the layer that draws the component.
type editorComponent struct {
	Q     int     `json:"q"`
	R     int     `json:"r"`
	Style string  `json:"style"`
	Scale float64 `json:"scale"`
	Layer int     `json:"layer"`
}

// editorTrace is one trace that the user drew. It starts at a component and
// follows Path, as a hexgrid.GridTrace does. Layer is the index of the layer
// that draws the trace. The components at the two ends of the trace can belong
// to any layer.
type editorTrace struct {
	Start        editorPosition   `json:"start"`
	Path         []editorPosition `json:"path"`
	Lines        int              `json:"lines"`
	HideTerminal bool             `json:"hideTerminal"`
	Layer        int              `json:"layer"`
}

// editorRequest is the layout that the editor sends to be rendered.
// It holds the drawing settings, the layers, and every component and trace.
// The server stores the request in the SVG's metadata, so that the page can
// open the SVG again later.
type editorRequest struct {
	Width                       float64           `json:"width"`
	Height                      float64           `json:"height"`
	Orientation                 string            `json:"orientation"`
	GridColor                   string            `json:"gridColor"`
	Background                  string            `json:"background"`
	Pitch                       float64           `json:"pitch"`
	HexRadius                   float64           `json:"hexRadius"`
	ShowBackgroundGrid          bool              `json:"showBackgroundGrid"`
	GridStrokeWidth             float64           `json:"gridStrokeWidth"`
	OmitPartialHexagons         bool              `json:"omitPartialHexagons"`
	ComponentRadius             float64           `json:"componentRadius"`
	ComponentStrokeWidth        float64           `json:"componentStrokeWidth"`
	ComponentMiddleHexagonScale float64           `json:"componentMiddleHexagonScale"`
	ComponentInnerHexagonScale  float64           `json:"componentInnerHexagonScale"`
	TraceStrokeWidth            float64           `json:"traceStrokeWidth"`
	TraceSpacing                float64           `json:"traceSpacing"`
	NodeRadius                  float64           `json:"nodeRadius"`
	Layers                      []editorLayer     `json:"layers"`
	Components                  []editorComponent `json:"components"`
	Traces                      []editorTrace     `json:"traces"`
}

// defaultEditorRequest returns an empty layout with the drawing settings of
// hexgrid.DefaultOptions. It has two layers. The first layer uses the color
// of hexgrid.DefaultOptions, and the second layer uses a cyan accent color
// with glow. The layout also has a dark background, which
// hexgrid.DefaultOptions does not have.
func defaultEditorRequest() editorRequest {
	o := hexgrid.DefaultOptions()
	return editorRequest{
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
		Layers: []editorLayer{
			{Name: "Base", Color: strings.ToLower(o.Color), Glow: o.GlowEnabled, GlowBlurRadius: o.GlowBlurRadius, GlowOpacity: o.GlowOpacity},
			{Name: "Accent", Color: "#2bd9e6", Glow: true, GlowBlurRadius: o.GlowBlurRadius, GlowOpacity: o.GlowOpacity},
		},
		Components: []editorComponent{},
		Traces:     []editorTrace{},
	}
}

// decodeEditorRequest reads one JSON request object from body. The fields
// that the object omits keep the values that defaultEditorRequest gives them.
func decodeEditorRequest(body io.Reader) (editorRequest, error) {
	request := defaultEditorRequest()
	if err := decodeJSON(body, &request); err != nil {
		return editorRequest{}, err
	}
	return request, nil
}

func handleEditorPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := pageData{
		Presets:    editorColorPresets,
		Page:       editorTemplate.Name(),
		Generators: generatorPages,
		Editor:     editorPage,
		Defaults:   defaultEditorRequest(),
	}
	if err := editorTemplate.Execute(w, data); err != nil {
		log.Printf("render %s template: %v", editorTemplate.Name(), err)
	}
}

// editorTraceError reports a problem with one trace of a layout. The page
// highlights the trace whose index is Trace.
type editorTraceError struct {
	Trace   int
	Message string
}

func (e *editorTraceError) Error() string { return e.Message }

func handleEditorRender(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeEditorRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	scene, err := request.scene()
	if traceErr, ok := errors.AsType[*editorTraceError](err); ok {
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
// resource limits, and it returns a *editorTraceError if a single trace is
// invalid.
//
// The first layer becomes the scene's base layer, and each later layer becomes
// an overlay. Each layer can hold its own component at a position, so a
// component in a higher layer can sit on top of a component in a lower layer.
// A trace can connect components of different layers, so every layer holds a
// component at every position where any layer has one. If the layer has no
// component of its own there, it holds a hidden copy of the position's
// highest component.
func (r editorRequest) scene() (hexgrid.Scene, error) {
	if err := r.checkLimits(); err != nil {
		return hexgrid.Scene{}, err
	}
	options := r.options()
	if err := r.checkLayers(options); err != nil {
		return hexgrid.Scene{}, err
	}

	var cells []*editorCell
	cellAt := make(map[hexgrid.GridPosition]*editorCell)
	for i, c := range r.Components {
		style, ok := editorComponentStyles[c.Style]
		if !ok {
			return hexgrid.Scene{}, fmt.Errorf("component %d has the unknown style %q; use single, double, or triple", i, c.Style)
		}
		if c.Scale <= 0 || c.Scale > maxEditorRadiusScale {
			return hexgrid.Scene{}, fmt.Errorf("component %d size must be greater than 0 and at most %d", i, maxEditorRadiusScale)
		}
		if c.Layer < 0 || c.Layer >= len(r.Layers) {
			return hexgrid.Scene{}, fmt.Errorf("component %d belongs to layer %d, which does not exist", i, c.Layer)
		}
		position := hexgrid.GridPosition{Q: c.Q, R: c.R}
		cell := cellAt[position]
		if cell == nil {
			cell = &editorCell{byLayer: make(map[int]hexgrid.GridComponent), top: c.Layer}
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
			return hexgrid.Scene{}, &editorTraceError{Trace: i, Message: fmt.Sprintf("trace %d belongs to layer %d, which does not exist", i, t.Layer)}
		}
		if t.Lines > maxEditorLines {
			return hexgrid.Scene{}, &editorTraceError{Trace: i, Message: fmt.Sprintf("trace %d can have at most %d lines", i, maxEditorLines)}
		}
		if len(t.Path) == 0 {
			return hexgrid.Scene{}, &editorTraceError{Trace: i, Message: fmt.Sprintf("trace %d must contain at least one path position", i)}
		}
		path := make([]hexgrid.GridPosition, len(t.Path))
		for j, p := range t.Path {
			path[j] = p.grid()
		}
		traces[i] = hexgrid.GridTrace{Start: t.Start.grid(), Path: path, Lines: t.Lines, HideTerminal: t.HideTerminal}
	}

	scene := hexgrid.Scene{Options: options}
	// overlayLayers holds the index of the layer that each overlay draws.
	var overlayLayers []int
	for layer := range r.Layers {
		layerComponents, layerTraces, visible := r.layerContents(layer, cells, traces)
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
		overlayLayers = append(overlayLayers, layer)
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

	if err := r.checkTraces(scene, overlayLayers, options, cellAt, traces); err != nil {
		return hexgrid.Scene{}, err
	}

	metadata, err := genutil.EncodeMetadata("editor", editorMetadataVersion, 0, r)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	scene.Metadata = metadata
	return scene, nil
}

// editorCell holds the components at one grid position, with at most one
// component in each layer. The field top is the highest layer that has a
// component at the position.
type editorCell struct {
	byLayer map[int]hexgrid.GridComponent
	top     int
}

// component returns the component that a layer uses at the cell. That is the
// layer's own component if the layer has one at the cell. Otherwise, it is a
// hidden copy of the cell's highest component, and own is false.
func (c *editorCell) component(layer int) (component hexgrid.GridComponent, own bool) {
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
// holds the traces that belong to it. If the layer is hidden, every component
// is hidden and the layer has no traces. The result visible reports whether
// the layer draws anything.
func (r editorRequest) layerContents(layer int, cells []*editorCell, traces []hexgrid.GridTrace,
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
	for i, t := range traces {
		if r.Traces[i].Layer == layer {
			visible = true
			layerTraces = append(layerTraces, t)
		}
	}
	return layerComponents, layerTraces, visible
}

// checkTraces returns a *editorTraceError for the first trace that the
// hexgrid package rejects, so that the page can highlight that trace.
//
// The scene holds the traces of the shown layers, and traces that share a side
// of a component depend on each other, so checkTraces builds the whole scene
// to check them. overlayLayers holds the index of the layer that each of the
// scene's overlays draws, which identifies the trace that an error names.
//
// The scene leaves out the traces of hidden layers, so checkTraces checks each
// of those traces on its own, in a scene that holds only the trace and the
// components that the trace's layer uses at its two ends.
func (r editorRequest) checkTraces(scene hexgrid.Scene, overlayLayers []int, options hexgrid.Options, cellAt map[hexgrid.GridPosition]*editorCell, traces []hexgrid.GridTrace) error {
	for i, trace := range traces {
		layer := r.Traces[i].Layer
		if !r.Layers[layer].Hidden {
			continue
		}
		single := hexgrid.Scene{Options: options, Traces: []hexgrid.GridTrace{trace}}
		if cell, ok := cellAt[trace.Start]; ok {
			start, _ := cell.component(layer)
			single.Components = append(single.Components, start)
		}
		end := trace.Path[len(trace.Path)-1]
		if cell, ok := cellAt[end]; ok && end != trace.Start {
			destination, _ := cell.component(layer)
			single.Components = append(single.Components, destination)
		}
		if _, err := hexgrid.BuildGeometry(single); err != nil {
			return traceError(i, err)
		}
	}

	_, err := hexgrid.BuildGeometry(scene)
	traceErr, ok := errors.AsType[*hexgrid.TraceError](err)
	if !ok {
		// Render reports any other error.
		return nil
	}
	layer := 0
	for j, overlay := range scene.Overlays {
		if overlay.Name == traceErr.Overlay {
			layer = overlayLayers[j]
		}
	}
	// The layer holds its traces in the order of the request.
	count := 0
	for i, t := range r.Traces {
		if t.Layer != layer {
			continue
		}
		if count == traceErr.Trace {
			return traceError(i, traceErr)
		}
		count++
	}
	return err
}

// traceError returns a *editorTraceError that reports err for the trace with
// the given index in the request. If err is a *hexgrid.TraceError, the message
// names the trace by that index instead of its index within its layer.
func traceError(trace int, err error) error {
	message := err.Error()
	if traceErr, ok := errors.AsType[*hexgrid.TraceError](err); ok {
		message = fmt.Sprintf("trace %d %v", trace, traceErr.Err)
	}
	return &editorTraceError{Trace: trace, Message: message}
}

// checkLimits enforces the server's resource limits and the checks of the
// colors and layer names that apply only to web requests. It leaves the other
// checks to the hexgrid package.
func (r editorRequest) checkLimits() error {
	if r.Width > 100 || r.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	// Rendering the background grid examines every lattice cell, so this check
	// applies even if the background grid is hidden.
	if err := weblimit.CheckLatticeCells(r.Width, r.Height, r.Pitch); err != nil {
		return err
	}
	if len(r.Layers) == 0 || len(r.Layers) > maxEditorLayers {
		return fmt.Errorf("a layout must have between 1 and %d layers", maxEditorLayers)
	}
	if len(r.Components) > maxEditorComponents {
		return fmt.Errorf("a layout can have at most %d components", maxEditorComponents)
	}
	if len(r.Traces) > maxEditorTraces {
		return fmt.Errorf("a layout can have at most %d traces", maxEditorTraces)
	}
	for i, layer := range r.Layers {
		if utf8.RuneCountInString(layer.Name) > maxEditorLayerName {
			return fmt.Errorf("the name of layer %d is longer than %d characters", i+1, maxEditorLayerName)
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
// checkEditorTraces from blaming a trace for an invalid option.
func (r editorRequest) checkLayers(options hexgrid.Options) error {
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
func (r editorRequest) options() hexgrid.Options {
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
