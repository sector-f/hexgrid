package servecmd

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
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
	maxEditorLayers      = 32
	maxEditorComponents  = 10_000
	maxEditorTraces      = 10_000
	maxEditorLines       = 8
	maxEditorRadiusScale = 1000
	maxEditorLayerName   = 64
	maxEditorLabelText   = 256
	maxEditorFontFamily  = 256

	// maxEditorRequestBody is the size limit, in bytes, of a render request, which
	// holds the whole layout. The page also saves the layout in the browser's local
	// storage, which holds about 5 MB, so a larger limit would let the user edit
	// drawings that the page cannot save.
	maxEditorRequestBody = 4 << 20 // 4 MiB

	// The default label spacing, in inches, of a new layout.
	defaultEditorLabelGap       = 0.025
	defaultEditorLabelPadding   = 0.005
	defaultEditorLabelObjectGap = 0.01
)

// editorComponentStyles maps the style names that the page sends to the
// component styles of the hexgrid package.
var editorComponentStyles = map[string]hexgrid.ComponentStyle{
	"single": hexgrid.ComponentStyleSingle,
	"double": hexgrid.ComponentStyleDouble,
	"triple": hexgrid.ComponentStyleTriple,
	"filled": hexgrid.ComponentStyleFilled,
}

// editorColorPresets is the color preset menu of the editor. The page
// copies a preset's base color into the first layer and its accent color into
// the second layer.
var editorColorPresets = func() []colorPreset {
	d := defaultEditorRequest()
	return pageColorPresets(colorPreset{Base: d.Layers[0].Color, Accent: d.Layers[1].Color, Grid: d.GridColor, Background: d.Background})
}()

// editorLayer is one layer of an editor layout. Each layer becomes one layer
// of the scene, which the renderer draws above the layers before it. Name is
// the name that the page shows. If Hidden is true, the renderer draws none of
// the layer's components and traces, but the traces of other layers can still
// connect to the layer's components. An empty GlowStyle, as in a layout from
// before the field existed, means a soft glow. Dimming is how much of their light
// all parts of the layer lack, in addition to their own dimming.
type editorLayer struct {
	Name           string  `json:"name"`
	Color          string  `json:"color"`
	Hidden         bool    `json:"hidden"`
	Glow           bool    `json:"glow"`
	GlowStyle      string  `json:"glowStyle,omitempty"`
	GlowBlurRadius float64 `json:"glowBlurRadius"`
	GlowOpacity    float64 `json:"glowOpacity"`
	Dimming        float64 `json:"dimming,omitempty"`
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
// is "single", "double", "triple", or "filled", Scale is the component's radius scale,
// and Layer is the index of the layer that draws the component. Dimming is how
// much of its light the component lacks, as in hexgrid.GridComponent. The page
// shows it as a brightness, which is 1 minus the dimming.
type editorComponent struct {
	Q       int     `json:"q"`
	R       int     `json:"r"`
	Style   string  `json:"style"`
	Scale   float64 `json:"scale"`
	Layer   int     `json:"layer"`
	Dimming float64 `json:"dimming,omitempty"`
}

// editorTrace is one trace that the user drew. It starts at Start and follows
// Path, as a hexgrid.GridTrace does. Either end can be a component or an empty
// cell. Layer is the index of the layer that draws the trace. The components at
// the two ends of the trace can belong to any layer. Dimming is like that of
// editorComponent.
type editorTrace struct {
	Start        editorPosition   `json:"start"`
	Path         []editorPosition `json:"path"`
	Lines        int              `json:"lines"`
	HideTerminal bool             `json:"hideTerminal"`
	Layer        int              `json:"layer"`
	Dimming      float64          `json:"dimming,omitempty"`
}

// editorLabel is one label that the user placed beside or inside a component.
// Q, R, and Layer identify the component, and each component has at most one
// label. Side is the index of the component side that faces the neighbor in
// one of the directions (1, 0), (0, 1), (-1, 1), (-1, 0), (0, -1), and (1, -1),
// in that order. The side therefore follows the grid if the orientation changes.
// If Inside is true, the label sits at the center of the component instead,
// and the server ignores Side.
type editorLabel struct {
	Q      int    `json:"q"`
	R      int    `json:"r"`
	Layer  int    `json:"layer"`
	Side   int    `json:"side"`
	Inside bool   `json:"inside"`
	Text   string `json:"text"`
}

// editorRequest is the layout that the editor sends to be rendered.
// It holds the drawing settings, the layers, and every component, trace, and
// label. If LabelColor is empty, each label uses the color of its layer. If
// TerminalStyle is empty, as in a layout from before the field existed, the
// terminal pads are hollow.
// The server stores the request in the SVG's metadata, so that the page can
// open the SVG again later.
type editorRequest struct {
	Width               float64 `json:"width"`
	Height              float64 `json:"height"`
	Orientation         string  `json:"orientation"`
	GridColor           string  `json:"gridColor"`
	Background          string  `json:"background"`
	Pitch               float64 `json:"pitch"`
	HexRadius           float64 `json:"hexRadius"`
	ShowBackgroundGrid  bool    `json:"showBackgroundGrid"`
	GridStrokeWidth     float64 `json:"gridStrokeWidth"`
	OmitPartialHexagons bool    `json:"omitPartialHexagons"`
	BackgroundTiles     string  `json:"backgroundTiles"`
	TileColor           string  `json:"tileColor"`
	TileVariation       float64 `json:"tileVariation"`
	TileScale           float64 `json:"tileScale"`
	TileOpacity         float64 `json:"tileOpacity"`
	TileDamage          float64 `json:"tileDamage"`
	TileSeed            uint32  `json:"tileSeed"`
	// TileBrightness scales the light of every region, from 0 to 1.
	TileBrightness              float64           `json:"tileBrightness"`
	ComponentRadius             float64           `json:"componentRadius"`
	ComponentStrokeWidth        float64           `json:"componentStrokeWidth"`
	ComponentMiddleHexagonScale float64           `json:"componentMiddleHexagonScale"`
	ComponentInnerHexagonScale  float64           `json:"componentInnerHexagonScale"`
	TraceStrokeWidth            float64           `json:"traceStrokeWidth"`
	TraceSpacing                float64           `json:"traceSpacing"`
	NodeRadius                  float64           `json:"nodeRadius"`
	TerminalStyle               string            `json:"terminalStyle"`
	LabelFontFamily             string            `json:"labelFontFamily"`
	LabelFontSize               float64           `json:"labelFontSize"`
	LabelColor                  string            `json:"labelColor"`
	LabelGap                    float64           `json:"labelGap"`
	LabelPadding                float64           `json:"labelPadding"`
	LabelObjectGap              float64           `json:"labelObjectGap"`
	Layers                      []editorLayer     `json:"layers"`
	Components                  []editorComponent `json:"components"`
	Traces                      []editorTrace     `json:"traces"`
	Labels                      []editorLabel     `json:"labels"`
	Regions                     []editorRegion    `json:"regions"`
	// Frame is a frame style, or genopts.FrameNone. FrameSource describes the
	// imported design that the frame belongs to, and it is nil for a design that
	// the user drew.
	Frame            string             `json:"frame"`
	FrameColor       string             `json:"frameColor"`
	FrameAccentColor string             `json:"frameAccentColor"`
	FrameLabels      []editorFrameLabel `json:"frameLabels"`
	FrameSource      *editorFrameSource `json:"frameSource"`
	Wear             float64            `json:"wear"`
	WearSeed         uint32             `json:"wearSeed"`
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
		BackgroundTiles:             genopts.BackgroundTilesNone,
		TileColor:                   genopts.DefaultTileColor,
		TileVariation:               genopts.DefaultTileVariation,
		TileScale:                   genopts.DefaultTileScale,
		TileOpacity:                 genopts.DefaultTileOpacity,
		TileBrightness:              1,
		ComponentRadius:             o.ComponentRadius,
		ComponentStrokeWidth:        o.ComponentStrokeWidth,
		ComponentMiddleHexagonScale: o.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:  o.ComponentInnerHexagonScale,
		TraceStrokeWidth:            o.TraceStrokeWidth,
		TraceSpacing:                o.TraceSpacing,
		NodeRadius:                  o.NodeRadius,
		TerminalStyle:               o.TerminalStyle,
		LabelFontFamily:             o.LabelFontFamily,
		LabelFontSize:               o.LabelFontSize,
		LabelGap:                    defaultEditorLabelGap,
		LabelPadding:                defaultEditorLabelPadding,
		LabelObjectGap:              defaultEditorLabelObjectGap,
		Layers: []editorLayer{
			{Name: "Base", Color: strings.ToLower(o.Color), GlowBlurRadius: hexgrid.DefaultGlowBlurRadius, GlowOpacity: hexgrid.DefaultGlowOpacity},
			{Name: "Accent", Color: "#2bd9e6", Glow: true, GlowBlurRadius: hexgrid.DefaultGlowBlurRadius, GlowOpacity: hexgrid.DefaultGlowOpacity},
		},
		Components: []editorComponent{},
		Traces:     []editorTrace{},
		Labels:     []editorLabel{},
		Regions:    []editorRegion{},

		Frame:            genopts.FrameNone,
		FrameColor:       strings.ToLower(o.Color),
		FrameAccentColor: "#2bd9e6",
		FrameLabels:      []editorFrameLabel{},
	}
}

// editorRenderRequest is a request to render a layout. The view is not part of the
// layout. The metadata of the SVG holds the settings of the screen view beside the
// layout.
type editorRenderRequest struct {
	editorRequest
	viewOptions
}

func defaultEditorRenderRequest() editorRenderRequest {
	return editorRenderRequest{editorRequest: defaultEditorRequest(), viewOptions: defaultViewOptions()}
}

// decodeEditorRequest reads one JSON request object from body. The fields
// that the object omits keep the values that defaultEditorRenderRequest gives
// them.
func decodeEditorRequest(body io.Reader) (editorRenderRequest, error) {
	request := defaultEditorRenderRequest()
	if err := decodeJSON(body, &request); err != nil {
		return editorRenderRequest{}, err
	}
	return request, nil
}

func handleEditorPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := pageData{
		Presets:    editorColorPresets,
		Page:       editorTemplate.Name(),
		Categories: generatorCategories,
		Editor:     editorPage,
		Views:      true,
		Looks:      screenLooks,
		Defaults:   defaultEditorRenderRequest(),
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

// editorLabelError reports a problem with one label of a layout. The page
// highlights the label whose index is Label.
type editorLabelError struct {
	Label   int
	Message string
}

func (e *editorLabelError) Error() string { return e.Message }

func handleEditorRender(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxEditorRequestBody)
	request, err := decodeEditorRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	if err := request.viewOptions.readExport(r); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	scene, err := request.scene()
	if traceErr, ok := errors.AsType[*editorTraceError](err); ok {
		writeEditorItemError(w, map[string]any{"error": traceErr.Message, "trace": traceErr.Trace})
		return
	}
	if labelErr, ok := errors.AsType[*editorLabelError](err); ok {
		writeEditorItemError(w, map[string]any{"error": labelErr.Message, "label": labelErr.Label})
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if scene.Metadata, err = recordScreen(scene.Metadata, request.Screen); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// scene has already checked the frame.
	_, outdated, _ := request.sceneFrame()

	serveInSlot(w, r, func(ctx context.Context) (editorRenderResponse, error) {
		// hexgrid.Render would build the same geometry, and the response
		// also needs the placed labels from it.
		visual, err := hexgrid.BuildGeometry(scene)
		if err != nil {
			return editorRenderResponse{}, err
		}
		centerlines, err := hexgrid.TraceCenterlines(scene)
		if err != nil {
			return editorRenderResponse{}, err
		}
		svg := geometry.Render(visual)
		view, err := request.viewOptions.render(ctx, visual, svg)
		if err != nil {
			return editorRenderResponse{}, err
		}
		return editorRenderResponse{
			SVG:          svg,
			viewResponse: view,
			Centerlines:  request.traceCenterlines(scene, centerlines),
			Labels:       request.labelBounds(scene, visual),
			Design:       placementOf(visual),
			Frame:        frameFieldsOf(visual.Frame),
			Notices:      frameNotices(outdated),
		}, nil
	})
}

// writeEditorItemError writes a JSON error response that also names the trace
// or label that caused the error.
func writeEditorItemError(w http.ResponseWriter, body map[string]any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(body)
}

// editorRenderResponse is the JSON response of a render request. Centerlines
// holds the centerline of each trace of the request, in the order of the
// request, so that the page can mark a trace where the SVG draws it. A trace
// that the SVG leaves out, because its layer is hidden, has a null centerline.
// Labels holds the bounds of each label of the request, in the order of the
// request. A label that the SVG leaves out has null bounds. The SVG leaves out
// a label if its layer is hidden or if the label does not fit on its side.
type editorRenderResponse struct {
	SVG string `json:"svg"`
	viewResponse
	Centerlines [][]editorPoint `json:"centerlines"`
	Labels      []*editorRect   `json:"labels"`
	// Design is where the SVG shows the design. The centerlines and the bounds of
	// the labels are positions within the design, before the frame shrinks it.
	Design editorPlacement `json:"design"`
	// Frame describes the automatic texts of the frame, if there is one.
	Frame []frameField `json:"frame"`
	// Notices describes the facts that the frame leaves out.
	Notices []string `json:"notices"`
}

// editorRect is a rectangle in inches from the top left corner of the canvas.
type editorRect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// scene converts the request into a hexgrid scene. It enforces the server's
// resource limits, and it returns a *editorTraceError if a single trace is
// invalid.
//
// Each layer of the request becomes a layer of the scene. Each layer can hold
// its own component at a position, so a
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
			return hexgrid.Scene{}, fmt.Errorf("component %d has the unknown style %q; use single, double, triple, or filled", i, c.Style)
		}
		if c.Scale <= 0 || c.Scale > maxEditorRadiusScale {
			return hexgrid.Scene{}, fmt.Errorf("component %d size must be greater than 0 and at most %d", i, maxEditorRadiusScale)
		}
		if c.Layer < 0 || c.Layer >= len(r.Layers) {
			return hexgrid.Scene{}, fmt.Errorf("component %d belongs to layer %d, which does not exist", i, c.Layer)
		}
		if !validDimming(c.Dimming) {
			return hexgrid.Scene{}, fmt.Errorf("the dimming of component %d must be between 0 and 1", i)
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
		cell.byLayer[c.Layer] = hexgrid.GridComponent{Position: position, Style: style, RadiusScale: c.Scale, Dimming: dimBoth(c.Dimming, r.Layers[c.Layer].Dimming)}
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
		if !validDimming(t.Dimming) {
			return hexgrid.Scene{}, &editorTraceError{Trace: i, Message: fmt.Sprintf("the dimming of trace %d must be between 0 and 1", i)}
		}
		if len(t.Path) == 0 {
			return hexgrid.Scene{}, &editorTraceError{Trace: i, Message: fmt.Sprintf("trace %d must contain at least one path position", i)}
		}
		path := make([]hexgrid.GridPosition, len(t.Path))
		for j, p := range t.Path {
			path[j] = p.grid()
		}
		traces[i] = hexgrid.GridTrace{Start: t.Start.grid(), Path: path, Lines: t.Lines, HideTerminal: t.HideTerminal, Dimming: dimBoth(t.Dimming, r.Layers[t.Layer].Dimming)}
	}

	if err := r.checkLabels(cellAt); err != nil {
		return hexgrid.Scene{}, err
	}

	regions, err := r.sceneRegions()
	if err != nil {
		return hexgrid.Scene{}, err
	}

	scene := hexgrid.Scene{Options: options, Regions: regions}
	for layer := range r.Layers {
		layerComponents, layerTraces, visible := r.layerContents(layer, cells, traces)
		// A later layer that draws nothing would add only empty groups and, if
		// it has glow, an unused filter to the SVG. The scene keeps the first
		// layer in any case, because a scene needs at least one layer.
		if layer > 0 && !visible {
			continue
		}
		sceneLayer := r.sceneLayer(layer)
		sceneLayer.Components, sceneLayer.Traces = layerComponents, layerTraces
		if !r.Layers[layer].Hidden {
			sceneLayer.Labels = r.layerLabels(layer)
		}
		scene.Layers = append(scene.Layers, sceneLayer)
	}

	if err := r.checkTraces(scene, options, cellAt, traces); err != nil {
		return hexgrid.Scene{}, err
	}

	// checkTraces needs no frame, because the frame does not change the design.
	if scene.Frame, _, err = r.sceneFrame(); err != nil {
		return hexgrid.Scene{}, err
	}
	scene.Wear = geometry.Wear{Amount: r.Wear, Seed: r.WearSeed}

	metadata, err := genutil.EncodeMetadata("editor", editorMetadataVersion, 0, r)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	scene.Metadata = metadata
	return scene, nil
}

func validDimming(dimming float64) bool { return 0 <= dimming && dimming <= 1 }

// dimBoth returns the dimming of a part that two settings dim. The brightness of
// the part is the product of the two.
func dimBoth(a, b float64) float64 { return 1 - (1-a)*(1-b) }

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

// sceneLayer returns a scene layer with the name, color, and glow of the layer
// with the given index, and with no components or traces.
func (r editorRequest) sceneLayer(layer int) hexgrid.Layer {
	l := r.Layers[layer]
	return hexgrid.Layer{
		Name:           layerName(layer),
		Color:          l.Color,
		GlowEnabled:    l.Glow,
		GlowStyle:      l.GlowStyle,
		GlowBlurRadius: l.GlowBlurRadius,
		GlowOpacity:    l.GlowOpacity,
	}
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
// to check them.
//
// The scene leaves out the traces of hidden layers, so checkTraces checks each
// of those traces on its own, in a scene that holds only the trace and the
// components that the trace's layer uses at its two ends.
func (r editorRequest) checkTraces(scene hexgrid.Scene, options hexgrid.Options, cellAt map[hexgrid.GridPosition]*editorCell, traces []hexgrid.GridTrace) error {
	for i, trace := range traces {
		layer := r.Traces[i].Layer
		if !r.Layers[layer].Hidden {
			continue
		}
		only := r.sceneLayer(layer)
		only.Traces = []hexgrid.GridTrace{trace}
		if cell, ok := cellAt[trace.Start]; ok {
			start, _ := cell.component(layer)
			only.Components = append(only.Components, start)
		}
		end := trace.Path[len(trace.Path)-1]
		if cell, ok := cellAt[end]; ok && end != trace.Start {
			destination, _ := cell.component(layer)
			only.Components = append(only.Components, destination)
		}
		single := hexgrid.Scene{Options: options, Layers: []hexgrid.Layer{only}}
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
	traceIndices := r.layerTraceIndices(r.layerIndex(traceErr.Layer))
	if traceErr.Trace >= len(traceIndices) {
		return err
	}
	return traceError(traceIndices[traceErr.Trace], traceErr)
}

// checkLabels returns a *editorLabelError for the first label that does not
// name a component of its own layer, that has no text, or that has an invalid
// side. It also rejects a second label of the same component.
func (r editorRequest) checkLabels(cellAt map[hexgrid.GridPosition]*editorCell) error {
	type owner struct {
		position hexgrid.GridPosition
		layer    int
	}
	labeled := make(map[owner]bool)
	for i, l := range r.Labels {
		fail := func(format string, args ...any) error {
			return &editorLabelError{Label: i, Message: fmt.Sprintf("label %d ", i) + fmt.Sprintf(format, args...)}
		}
		position := hexgrid.GridPosition{Q: l.Q, R: l.R}
		cell := cellAt[position]
		if l.Layer < 0 || l.Layer >= len(r.Layers) || cell == nil {
			return fail("refers to grid position (%d, %d), which has no component", l.Q, l.R)
		}
		if _, ok := cell.byLayer[l.Layer]; !ok {
			return fail("refers to grid position (%d, %d), which has no component on layer %q", l.Q, l.R, r.Layers[l.Layer].Name)
		}
		if labeled[owner{position, l.Layer}] {
			return fail("labels a component that already has a label")
		}
		labeled[owner{position, l.Layer}] = true
		if !l.Inside && (l.Side < 0 || l.Side > 5) {
			return fail("has side %d; the side must be between 0 and 5", l.Side)
		}
		if strings.TrimSpace(l.Text) == "" {
			return fail("has no text")
		}
		if utf8.RuneCountInString(l.Text) > maxEditorLabelText {
			return fail("is longer than %d characters", maxEditorLabelText)
		}
	}
	return nil
}

// layerLabels returns the label requests of one layer. Each request names one
// side, or the inside of the component, so the renderer places the label
// there or leaves it out.
func (r editorRequest) layerLabels(layer int) []hexgrid.GridLabelRequest {
	var requests []hexgrid.GridLabelRequest
	for _, l := range r.Labels {
		if l.Layer != layer {
			continue
		}
		requests = append(requests, hexgrid.GridLabelRequest{
			Component:  hexgrid.GridPosition{Q: l.Q, R: l.R},
			Candidates: []hexgrid.GridLabelCandidate{{Text: l.Text, SideOrder: []int{geometrySide(l.Side, r.Orientation)}}},
			Inside:     l.Inside,
			Gap:        r.LabelGap,
			Padding:    r.LabelPadding,
			ObjectGap:  r.LabelObjectGap,
		})
	}
	return requests
}

// geometrySide converts the side of an editor label into the side number of
// the geometry package. The geometry package numbers the sides clockwise from
// the upper right side in the pointy orientation and from the lower right side
// in the flat orientation. The editor numbers them by the axial directions, and
// direction (1, 0) points east in the pointy orientation and southeast in the
// flat orientation.
func geometrySide(side int, orientation string) int {
	if orientation == "flat" {
		return side
	}
	return (side + 1) % 6
}

// editorSide is the inverse of geometrySide.
func editorSide(side int, orientation string) int {
	if orientation == "flat" {
		return side
	}
	return (side + 5) % 6
}

// labelBounds returns the bounds of each label of the request that the
// renderer placed in visual, in the order of the request, or nil for a label
// that it left out. Each component has at most one label, so the label's
// component identifies it.
func (r editorRequest) labelBounds(scene hexgrid.Scene, visual geometry.Scene) []*editorRect {
	type owner struct {
		position hexgrid.GridPosition
		layer    int
	}
	placed := make(map[owner]*editorRect)
	for j, layer := range visual.Layers {
		index := r.layerIndex(layer.Name)
		components := scene.Layers[j].Components
		for _, label := range layer.Labels {
			b := label.Bounds
			key := owner{components[label.ComponentIndex].Position, index}
			placed[key] = &editorRect{X: b.MinX, Y: b.MinY, Width: b.MaxX - b.MinX, Height: b.MaxY - b.MinY}
		}
	}
	bounds := make([]*editorRect, len(r.Labels))
	for i, l := range r.Labels {
		bounds[i] = placed[owner{hexgrid.GridPosition{Q: l.Q, R: l.R}, l.Layer}]
	}
	return bounds
}

// layerName returns the name of the scene layer that draws the layer with the
// given index. The name becomes part of the SVG's IDs, so it comes from the
// layer's index instead of the name that the user chose.
func layerName(layer int) string {
	return fmt.Sprintf("layer-%d", layer+1)
}

// layerIndex returns the index of the layer that the scene layer with the given
// name draws, or -1 if no layer has that name.
func (r editorRequest) layerIndex(name string) int {
	for layer := range r.Layers {
		if layerName(layer) == name {
			return layer
		}
	}
	return -1
}

// layerTraceIndices returns the indexes in the request of the traces of one
// layer. The scene holds a layer's traces in this order.
func (r editorRequest) layerTraceIndices(layer int) []int {
	var indices []int
	for i, t := range r.Traces {
		if t.Layer == layer {
			indices = append(indices, i)
		}
	}
	return indices
}

// editorPoint is a point of a trace's centerline, in inches from the top left
// corner of the canvas.
type editorPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// traceCenterlines returns the centerline of each trace of the request, in the
// order of the request, from the centerlines of the scene that scene built. A
// trace of a hidden layer has no centerline, because the scene leaves it out.
func (r editorRequest) traceCenterlines(scene hexgrid.Scene, centerlines [][][]geometry.Point) [][]editorPoint {
	result := make([][]editorPoint, len(r.Traces))
	assign := func(layer int, paths [][]geometry.Point) {
		for k, i := range r.layerTraceIndices(layer) {
			if k >= len(paths) {
				return
			}
			for _, p := range paths[k] {
				result[i] = append(result[i], editorPoint{X: p.X, Y: p.Y})
			}
		}
	}
	for j, layer := range scene.Layers {
		assign(r.layerIndex(layer.Name), centerlines[j])
	}
	return result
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
	// Each component has at most one label.
	if len(r.Labels) > maxEditorComponents {
		return fmt.Errorf("a layout can have at most %d labels", maxEditorComponents)
	}
	if utf8.RuneCountInString(r.LabelFontFamily) > maxEditorFontFamily {
		return fmt.Errorf("the label font family is longer than %d characters", maxEditorFontFamily)
	}
	if r.LabelColor != "" && !paintPattern.MatchString(r.LabelColor) {
		return fmt.Errorf("label color must be a hex color or a CSS color name")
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
	switch r.BackgroundTiles {
	case genopts.BackgroundTilesNone, genopts.BackgroundTilesMosaic, genopts.BackgroundTilesRegions,
		genopts.BackgroundTilesShield, genopts.BackgroundTilesHolo:
	default:
		return fmt.Errorf("unknown background tiles %q", r.BackgroundTiles)
	}
	if !paintPattern.MatchString(r.TileColor) {
		return fmt.Errorf("tile color must be a hex color or a CSS color name")
	}
	switch r.Frame {
	case genopts.FrameNone, hexgrid.FrameStyleSchematic, hexgrid.FrameStyleHUD:
	default:
		return fmt.Errorf("unknown frame %q", r.Frame)
	}
	if !paintPattern.MatchString(r.FrameColor) || !paintPattern.MatchString(r.FrameAccentColor) {
		return fmt.Errorf("the colors of the frame must be hex colors or CSS color names")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}
	return nil
}

// checkLayers checks the drawing options together with the color and glow of
// each layer. It builds a scene that holds only the layer, without its
// components and traces, so that the hexgrid package checks every layer the
// same way, and it names the layer in the error by the name that the user
// chose. Checking the options before the traces also keeps checkTraces from
// blaming a trace for an invalid option.
func (r editorRequest) checkLayers(options hexgrid.Options) error {
	for i, layer := range r.Layers {
		if !validDimming(layer.Dimming) {
			return fmt.Errorf("layer %q: the dimming must be between 0 and 1", layer.Name)
		}
		scene := hexgrid.Scene{Options: options, Layers: []hexgrid.Layer{r.sceneLayer(i)}}
		if _, err := hexgrid.BuildGeometry(scene); err != nil {
			// A *hexgrid.LayerError names the layer by its name in the scene.
			if layerErr, ok := errors.AsType[*hexgrid.LayerError](err); ok {
				err = layerErr.Err
			}
			return fmt.Errorf("layer %q: %w", layer.Name, err)
		}
	}
	return nil
}

// options converts the drawing settings of the request into hexgrid options.
// The color of the first layer becomes the options' color, which the
// background grid uses if the request gives no grid color. If the background grid is hidden, the grid's stroke width is zero, which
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
	if r.BackgroundTiles != genopts.BackgroundTilesNone {
		o.Tiles = geometry.Tiles{
			Style:     r.BackgroundTiles,
			Color:     r.TileColor,
			Variation: r.TileVariation,
			Radius:    r.TileScale * r.Pitch / math.Sqrt(3),
			Seed:      r.TileSeed,
		}
		// The page keeps the opacity and the damage while other tiles are chosen.
		switch r.BackgroundTiles {
		case genopts.BackgroundTilesShield:
			o.Tiles.Opacity = r.TileOpacity
		case genopts.BackgroundTilesHolo:
			o.Tiles.Opacity, o.Tiles.Damage = r.TileOpacity, r.TileDamage
		}
	}
	o.ComponentRadius = r.ComponentRadius
	o.ComponentStrokeWidth = r.ComponentStrokeWidth
	o.ComponentMiddleHexagonScale = r.ComponentMiddleHexagonScale
	o.ComponentInnerHexagonScale = r.ComponentInnerHexagonScale
	o.TraceStrokeWidth = r.TraceStrokeWidth
	o.TraceSpacing = r.TraceSpacing
	o.NodeRadius = r.NodeRadius
	o.TerminalStyle = r.TerminalStyle
	o.LabelFontFamily = strings.TrimSpace(r.LabelFontFamily)
	o.LabelFontSize = r.LabelFontSize
	o.LabelColor = r.LabelColor

	o.Color = r.Layers[0].Color
	return o
}
